pub mod error;
mod logging;
pub mod platform;
mod shutdown;
pub mod state;
mod events;
mod config;
pub mod window;
mod modules;

use std::collections::HashMap;
use std::sync::{Arc, Mutex};
use logging::setup_logging;
use platform::detect_display_server;
use state::AppState;
use tauri::{Emitter, Manager, WebviewUrl, WebviewWindow};
use tracing::{error, info, warn, debug};

use modules::i3_ipc::{I3IpcManager, WorkspaceData, WindowData};
use modules::tray::{init_tray_watcher, TrayItem, TrayMenuItem};
use window::monitor::{MonitorManager, MonitorInfo, MonitorEvent, MultiMonitorConfig};
use window::dock::{DockConfig, DockPosition};

/// Manages all bar windows across multiple monitors
pub struct WindowManager {
    monitor_manager: Arc<MonitorManager>,
    windows: Arc<Mutex<HashMap<String, WebviewWindow>>>,
    config: Arc<Mutex<state::Config>>,
}

impl WindowManager {
    pub fn new() -> Self {
        WindowManager {
            monitor_manager: Arc::new(MonitorManager::new()),
            windows: Arc::new(Mutex::new(HashMap::new())),
            config: Arc::new(Mutex::new(state::Config::default())),
        }
    }

    /// Initialize and create windows for all monitors
    pub fn initialize_windows(&self, app: &tauri::App) -> Result<(), Box<dyn std::error::Error>> {
        let app_handle = app.handle();

        // Load configuration
        let config = config::load_config().unwrap_or_default();
        *self.config.lock().unwrap() = config.clone();

        // Detect all monitors
        let monitors = self.monitor_manager.detect_monitors()
            .map_err(|e| format!("Failed to detect monitors: {}", e))?;

        info!("Initializing windows for {} monitors", monitors.len());

        // Create a window for each monitor
        for monitor in &monitors {
            if !self.should_show_on_monitor(&monitor.name, &config.monitors) {
                info!("Monitor {} is disabled, skipping", monitor.name);
                continue;
            }

            if let Err(e) = self.create_window_for_monitor(app, monitor, &config) {
                warn!("Failed to create window for monitor {}: {}", monitor.name, e);
            }
        }

        // Set up hot-plug detection
        self.setup_hotplug_detection(app_handle.clone());

        // Store monitor manager in app state for access from commands
        app.manage(self.monitor_manager.clone());

        Ok(())
    }

    /// Check if a bar should be shown on a specific monitor
    fn should_show_on_monitor(&self, monitor_name: &str, multi_config: &MultiMonitorConfig) -> bool {
        // Check if monitor is explicitly disabled
        if let Some(monitor_config) = multi_config.monitors.get(monitor_name) {
            return monitor_config.enabled;
        }

        // Otherwise, use default (enabled unless explicitly disabled)
        true
    }

    /// Create a window for a specific monitor
    fn create_window_for_monitor(
        &self,
        app: &tauri::App,
        monitor: &MonitorInfo,
        config: &state::Config,
    ) -> Result<(), Box<dyn std::error::Error>> {
        let window_id = format!("bar-{}", monitor.name);
        let monitor_config = config.monitors.get_config_for_monitor(&monitor.name);

        // Get position and height from monitor config or global config
        let position = monitor_config
            .position
            .as_ref()
            .map(|p| DockPosition::from_str(p).ok())
            .flatten()
            .unwrap_or(DockPosition::from_str(&config.position).unwrap_or(DockPosition::Top));

        let height = monitor_config.height.unwrap_or(config.height);
        let width = monitor_config.width.unwrap_or(monitor.width);

        // Calculate physical dimensions accounting for scale factor
        let physical_width = (width as f64 * monitor.scale_factor) as u32;
        let physical_height = (height as f64 * monitor.scale_factor) as u32;

        // Calculate position with offsets
        let x = monitor.x + monitor_config.offset_x.unwrap_or(0);
        let y = if position == DockPosition::Bottom {
            monitor.y + monitor.height as i32 - physical_height as i32 - monitor_config.offset_y.unwrap_or(0)
        } else {
            monitor.y + monitor_config.offset_y.unwrap_or(0)
        };

        info!(
            "Creating window for monitor {}: {}x{} @ ({}, {}), scale: {:.2}",
            monitor.name, physical_width, physical_height, x, y, monitor.scale_factor
        );

        // Build window with monitor-specific properties
        let window_builder = WebviewWindow::builder(
            app,
            &window_id,
            WebviewUrl::App("/".into()),
        )
        .title(format!("mybar - {}", monitor.name))
        .inner_size(physical_width as f64, physical_height as f64)
        .position(x as f64, y as f64)
        .decorations(false)
        .transparent(true)
        .always_on_top(true)
        .skip_taskbar(true)
        .resizable(false);

        let window = window_builder.build()?;

        // Apply dock mode
        let dock_config = DockConfig {
            position,
            size: physical_height,
            monitor_id: Some(monitor.name.clone()),
            auto_exclusive_zone: true,
            namespace: Some(format!("mybar-{}", monitor.name)),
        };

        if let Err(e) = window::dock::set_dock_mode_with_config(&window, &dock_config) {
            warn!("Failed to set dock mode for monitor {}: {}", monitor.name, e);
        }

        // Emit monitor info to the window
        let monitor_info_json = serde_json::json!({
            "id": monitor.id,
            "name": monitor.name,
            "width": monitor.width,
            "height": monitor.height,
            "scale_factor": monitor.scale_factor,
            "is_primary": monitor.is_primary,
            "modules": monitor_config.modules,
        });

        if let Err(e) = window.emit("monitor:info", monitor_info_json) {
            warn!("Failed to emit monitor info: {}", e);
        }

        // Store window reference
        self.windows.lock().unwrap().insert(monitor.name.clone(), window);

        info!("Created window for monitor {}", monitor.name);
        Ok(())
    }

    /// Close window for a monitor
    fn close_window(&self, monitor_name: &str) {
        let mut windows = self.windows.lock().unwrap();
        if let Some(window) = windows.remove(monitor_name) {
            if let Err(e) = window.close() {
                warn!("Failed to close window for monitor {}: {}", monitor_name, e);
            } else {
                info!("Closed window for monitor {}", monitor_name);
            }
        }
    }

    /// Handle monitor hot-plug events
    fn setup_hotplug_detection(&self, app_handle: tauri::AppHandle) {
        let windows = self.windows.clone();
        let monitor_manager = self.monitor_manager.clone();
        let config = self.config.clone();

        let monitor_manager_for_callback = monitor_manager.clone();
        monitor_manager.on_hotplug(move |event| {
            debug!("Monitor event: {:?}", event);

            let app_handle = app_handle.clone();
            let config = config.lock().unwrap().clone();

            match event {
                MonitorEvent::Added(monitor) => {
                    if monitor_manager_for_callback.should_show_on_monitor(&monitor.name, &config.monitors) {
                        // Need to create window from main thread
                        let _ = app_handle.run_on_main_thread(move || {
                            // We need to get app reference here - this is a simplified version
                            // In practice, we might need to queue this and handle in setup
                            info!("Monitor {} added, window will be created on restart", monitor.name);
                        });
                    }
                }
                MonitorEvent::Removed(name) => {
                    if let Some(window) = windows.lock().unwrap().remove(&name) {
                        let _ = window.close();
                        info!("Monitor {} removed, window closed", name);
                    }
                }
                MonitorEvent::Changed(monitor) => {
                    if let Some(window) = windows.lock().unwrap().get(&monitor.name) {
                        // Update window position/size if needed
                        let _ = window.emit("monitor:changed", serde_json::json!({
                            "name": monitor.name,
                            "width": monitor.width,
                            "height": monitor.height,
                            "scale_factor": monitor.scale_factor,
                        }));
                        info!("Monitor {} changed, updated window", monitor.name);
                    }
                }
                MonitorEvent::PrimaryChanged(name) => {
                    // Update all windows about primary monitor change
                    for (monitor_name, window) in windows.lock().unwrap().iter() {
                        let _ = window.emit("monitor:primary_changed", serde_json::json!({
                            "primary_monitor": &name,
                            "is_primary": monitor_name == &name,
                        }));
                    }
                    info!("Primary monitor changed to {}", name);
                }
            }
        });

        // Start hot-plug detection loop
        self.monitor_manager.start_hotplug_detection();
    }

    /// Update configuration and refresh windows
    pub fn update_config(&self, new_config: state::Config) {
        let mut config = self.config.lock().unwrap();
        *config = new_config;
        // Windows will pick up new config on next update
    }
}

pub fn run() {
    setup_logging();

    let display_server = detect_display_server();
    info!("Detected display server: {:?}", display_server);

    let window_manager = Arc::new(WindowManager::new());

    tauri::Builder::default()
        .manage(AppState::new())
        .invoke_handler(tauri::generate_handler![
            get_platform,
            get_config,
            set_config,
            get_monitors,
            get_primary_monitor,
            switch_workspace,
            get_workspaces,
            get_focused_window,
            window::dock::cmd_set_dock_mode,
            window::dock::cmd_get_dock_config,
            get_tray_items,
            activate_tray_item,
            secondary_activate_tray_item,
            get_tray_menu,
            send_tray_menu_event,
        ])
        .setup(move |app| {
            let app_handle = app.handle();
            let window_manager = window_manager.clone();

            let platform = match detect_display_server() {
                platform::DisplayServer::X11 => "x11",
                platform::DisplayServer::Wayland => "wayland",
                platform::DisplayServer::Unknown => {
                    warn!("Unknown display server, running as regular window");
                    "unknown"
                }
            };

            app_handle.emit("platform:detected", platform)?;

            // Initialize windows for all monitors
            if let Err(e) = window_manager.initialize_windows(app) {
                error!("Failed to initialize windows: {}", e);
            }

            // Start i3/Sway IPC manager if available
            if I3IpcManager::is_available() {
                info!("i3/Sway detected, starting IPC manager");
                let i3_manager = Arc::new(I3IpcManager::new());
                let app_handle_workspaces = app_handle.clone();
                let app_handle_window = app_handle.clone();

                tokio::spawn(async move {
                    let workspaces_emitter = move |workspaces: Vec<WorkspaceData>| {
                        let app_handle = app_handle_workspaces.clone();
                        async move {
                            debug!("Emitting workspace update with {} workspaces", workspaces.len());
                            let _ = app_handle.emit("workspace:update", serde_json::json!({
                                "data": workspaces,
                                "timestamp": std::time::SystemTime::now()
                                    .duration_since(std::time::UNIX_EPOCH)
                                    .unwrap_or_default()
                                    .as_millis() as u64,
                                "module": "i3_ipc",
                            }));
                        }
                    };

                    let window_emitter = move |window: Option<WindowData>| {
                        let app_handle = app_handle_window.clone();
                        async move {
                            debug!("Emitting window update");
                            let _ = app_handle.emit("window:update", serde_json::json!({
                                "data": window,
                                "timestamp": std::time::SystemTime::now()
                                    .duration_since(std::time::UNIX_EPOCH)
                                    .unwrap_or_default()
                                    .as_millis() as u64,
                                "module": "i3_ipc",
                            }));
                        }
                    };

                    i3_manager.start(workspaces_emitter, window_emitter).await;
                });
            } else {
                info!("Not running under i3/Sway, skipping IPC manager");
            }

            shutdown::setup_shutdown_handler(app_handle.clone());

            // Start system tray watcher
            let app_handle_tray = app_handle.clone();
            tokio::spawn(async move {
                match init_tray_watcher().await {
                    Ok((watcher, mut rx)) => {
                        if watcher.is_available() {
                            info!("System tray watcher initialized");

                            while let Some(update) = rx.recv().await {
                                let event_data = serde_json::json!({
                                    "data": update,
                                    "timestamp": std::time::SystemTime::now()
                                        .duration_since(std::time::UNIX_EPOCH)
                                        .unwrap_or_default()
                                        .as_millis() as u64,
                                    "module": "tray",
                                });

                                let _ = app_handle_tray.emit("tray:update", event_data);
                            }
                        } else {
                            info!("System tray not available - D-Bus may be unavailable or another bar is running");
                        }
                    }
                    Err(e) => {
                        warn!("Failed to initialize tray watcher: {}", e);
                    }
                }
            });

            info!("mybar initialized successfully with multi-monitor support");
            Ok(())
        })
        .run(tauri::generate_context!())
        .expect("error while running tauri application");
}

#[tauri::command]
fn get_platform() -> String {
    match detect_display_server() {
        platform::DisplayServer::X11 => "x11".to_string(),
        platform::DisplayServer::Wayland => "wayland".to_string(),
        platform::DisplayServer::Unknown => "unknown".to_string(),
    }
}

#[tauri::command]
fn get_config() -> Result<String, String> {
    config::load_config()
        .map(|c| serde_json::to_string(&c).unwrap_or_default())
        .map_err(|e| e.to_string())
}

#[tauri::command]
fn set_config(config: String) -> Result<(), String> {
    let config: state::Config = serde_json::from_str(&config)
        .map_err(|e| format!("Invalid JSON: {}", e))?;
    config::save_config(&config)
        .map_err(|e| e.to_string())
}

#[tauri::command]
fn get_monitors(state: tauri::State<'_, Arc<MonitorManager>>) -> Result<Vec<MonitorInfo>, String> {
    Ok(state.get_monitors())
}

#[tauri::command]
fn get_primary_monitor(state: tauri::State<'_, Arc<MonitorManager>>) -> Result<Option<MonitorInfo>, String> {
    Ok(state.get_primary_monitor())
}

#[tauri::command]
async fn switch_workspace(workspace_name: String) -> Result<(), String> {
    let manager = I3IpcManager::new();
    manager.switch_to_workspace(&workspace_name).await
        .map_err(|e| e.to_string())
}

#[tauri::command]
async fn get_workspaces() -> Result<Vec<WorkspaceData>, String> {
    let manager = I3IpcManager::new();
    if !I3IpcManager::is_available() {
        return Err("i3/Sway not available".to_string());
    }
    Ok(manager.get_workspaces().await)
}

#[tauri::command]
async fn get_focused_window() -> Result<Option<WindowData>, String> {
    let manager = I3IpcManager::new();
    if !I3IpcManager::is_available() {
        return Err("i3/Sway not available".to_string());
    }
    Ok(manager.get_focused_window().await)
}

#[tauri::command]
async fn get_tray_items() -> Result<Vec<TrayItem>, String> {
    Ok(Vec::new())
}

#[tauri::command]
async fn activate_tray_item(id: String, x: i32, y: i32) -> Result<(), String> {
    info!("Activating tray item: {} at ({}, {})", id, x, y);
    Ok(())
}

#[tauri::command]
async fn secondary_activate_tray_item(id: String, x: i32, y: i32) -> Result<(), String> {
    info!("Secondary activate tray item: {} at ({}, {})", id, x, y);
    Ok(())
}

#[tauri::command]
async fn get_tray_menu(id: String) -> Result<Vec<TrayMenuItem>, String> {
    info!("Getting tray menu for: {}", id);
    Ok(Vec::new())
}

#[tauri::command]
async fn send_tray_menu_event(id: String, menu_id: i32, event: String) -> Result<(), String> {
    info!("Sending tray menu event: {} -> {} ({})", id, menu_id, event);
    Ok(())
}
