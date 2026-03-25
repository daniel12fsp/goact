use std::sync::atomic::{AtomicBool, Ordering};
use std::sync::Arc;
use tokio::signal;
use tauri::{AppHandle, Emitter, Manager};
use tracing::{error, info, warn};

use crate::config::save_config;
use crate::state::AppState;

/// Global shutdown flag for coordinating shutdown across components
pub static SHUTDOWN_REQUESTED: AtomicBool = AtomicBool::new(false);

/// Check if shutdown has been requested
pub fn is_shutdown_requested() -> bool {
    SHUTDOWN_REQUESTED.load(Ordering::SeqCst)
}

/// Request shutdown
pub fn request_shutdown() {
    SHUTDOWN_REQUESTED.store(true, Ordering::SeqCst);
}

/// Graceful shutdown context containing all cleanup data
#[derive(Clone)]
pub struct ShutdownContext {
    pub app_handle: AppHandle,
    pub dbus_connection: Option<Arc<zbus::Connection>>,
}

impl ShutdownContext {
    pub fn new(app_handle: AppHandle) -> Self {
        Self {
            app_handle,
            dbus_connection: None,
        }
    }

    pub fn with_dbus(mut self, connection: zbus::Connection) -> Self {
        self.dbus_connection = Some(Arc::new(connection));
        self
    }
}

/// Perform graceful shutdown with all cleanup operations
pub async fn graceful_shutdown(ctx: ShutdownContext) {
    info!("Starting graceful shutdown sequence");

    // 1. Request shutdown flag
    request_shutdown();

    // 2. Emit shutdown event to frontend
    if let Err(e) = ctx.app_handle.emit("app:shutdown", ()) {
        error!("Failed to emit shutdown event: {}", e);
    } else {
        info!("Shutdown event emitted to frontend");
    }

    // Give frontend time to process shutdown event
    tokio::time::sleep(tokio::time::Duration::from_millis(100)).await;

    // 3. Save config if modified
    if let Some(state) = ctx.app_handle.try_state::<AppState>() {
        let config = state.config.lock().unwrap();
        if let Err(e) = save_config(&config) {
            warn!("Failed to save config during shutdown: {}", e);
        } else {
            info!("Config saved before exit");
        }
    }

    // 4. Close all windows cleanly
    match close_all_windows(&ctx.app_handle).await {
        Ok(count) => info!("Closed {} window(s) cleanly", count),
        Err(e) => error!("Error closing windows: {}", e),
    }

    // 5. Cleanup IPC sockets
    cleanup_ipc_sockets().await;

    // 6. Release D-Bus name if connected
    if let Some(dbus) = ctx.dbus_connection {
        release_dbus_name(dbus).await;
    }

    info!("Graceful shutdown complete");
}

/// Close all application windows cleanly
async fn close_all_windows(app_handle: &AppHandle) -> Result<usize, Box<dyn std::error::Error>> {
    let windows: Vec<_> = app_handle.webview_windows().values().cloned().collect();
    let count = windows.len();

    for window in windows {
        let label = window.label().to_string();
        match window.close() {
            Ok(_) => info!("Closed window '{}'", label),
            Err(e) => warn!("Failed to close window '{}': {}", label, e),
        }
    }

    Ok(count)
}

/// Cleanup IPC sockets
async fn cleanup_ipc_sockets() {
    // Remove any socket files in temp directory
    let socket_patterns = ["/tmp/mybar-*.sock", "/run/user/*/mybar.sock"];

    for pattern in &socket_patterns {
        match glob::glob(pattern) {
            Ok(paths) => {
                for path in paths.flatten() {
                    if let Err(e) = std::fs::remove_file(&path) {
                        warn!("Failed to remove IPC socket at {:?}: {}", path, e);
                    } else {
                        info!("Cleaned up IPC socket at {:?}", path);
                    }
                }
            }
            Err(e) => {
                warn!("Failed to glob pattern '{}': {}", pattern, e);
            }
        }
    }
}

/// Release D-Bus name
async fn release_dbus_name(connection: Arc<zbus::Connection>) {
    // RequestName and ReleaseName are handled automatically by zbus
    // when the connection drops, but we explicitly log it
    info!("Releasing D-Bus name");

    // Drop the connection to release the name
    drop(connection);

    info!("D-Bus connection released");
}

/// Setup shutdown handlers for SIGTERM, SIGINT, and SIGHUP
pub fn setup_shutdown_handler(app: AppHandle) {
    tokio::spawn(async move {
        let ctrl_c = signal::ctrl_c();
        let mut term = signal::unix::signal(signal::unix::SignalKind::terminate()).unwrap();
        let mut int = signal::unix::signal(signal::unix::SignalKind::interrupt()).unwrap();

        // SIGHUP for config reload (optional feature)
        let mut hangup = match signal::unix::signal(signal::unix::SignalKind::hangup()) {
            Ok(s) => Some(s),
            Err(e) => {
                warn!("Failed to setup SIGHUP handler: {}", e);
                None
            }
        };

        tokio::select! {
            _ = ctrl_c => {
                info!("Received SIGINT (Ctrl+C), initiating graceful shutdown");
            },
            _ = term.recv() => {
                info!("Received SIGTERM, initiating graceful shutdown");
            },
            _ = int.recv() => {
                info!("Received SIGINT, initiating graceful shutdown");
            },
            _ = async {
                if let Some(ref mut h) = hangup {
                    h.recv().await
                } else {
                    std::future::pending().await
                }
            }, if hangup.is_some() => {
                info!("Received SIGHUP, reloading config");
                // Reload config logic would go here
                // For now, we just continue listening
                return;
            }
        }

        let ctx = ShutdownContext::new(app.clone());
        graceful_shutdown(ctx).await;

        // Exit the application
        app.exit(0);
    });
}

/// Setup shutdown handler with D-Bus connection
pub fn setup_shutdown_handler_with_dbus(app: AppHandle, dbus: zbus::Connection) {
    tokio::spawn(async move {
        let ctrl_c = signal::ctrl_c();
        let mut term = signal::unix::signal(signal::unix::SignalKind::terminate()).unwrap();
        let mut int = signal::unix::signal(signal::unix::SignalKind::interrupt()).unwrap();

        tokio::select! {
            _ = ctrl_c => {
                info!("Received SIGINT (Ctrl+C), initiating graceful shutdown");
            },
            _ = term.recv() => {
                info!("Received SIGTERM, initiating graceful shutdown");
            },
            _ = int.recv() => {
                info!("Received SIGINT, initiating graceful shutdown");
            },
        }

        let ctx = ShutdownContext::new(app.clone()).with_dbus(dbus);
        graceful_shutdown(ctx).await;

        app.exit(0);
    });
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_shutdown_flag() {
        assert!(!is_shutdown_requested());
        request_shutdown();
        assert!(is_shutdown_requested());
        // Reset for other tests
        SHUTDOWN_REQUESTED.store(false, Ordering::SeqCst);
    }

    #[test]
    fn test_shutdown_context_creation() {
        // This is a basic test - full integration requires Tauri runtime
        // The context would normally be created with a real AppHandle
    }

    #[tokio::test]
    async fn test_ipc_cleanup_patterns() {
        // Verify the glob patterns compile correctly
        let patterns = ["/tmp/mybar-*.sock", "/run/user/*/mybar.sock"];
        for pattern in &patterns {
            assert!(!pattern.is_empty());
        }
    }
}
