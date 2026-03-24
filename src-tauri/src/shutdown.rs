use tokio::signal;
use tauri::{AppHandle, Emitter};
use tracing::info;

pub fn setup_shutdown_handler(app: AppHandle) {
    tokio::spawn(async move {
        let ctrl_c = signal::ctrl_c();
        let mut term = signal::unix::signal(signal::unix::SignalKind::terminate()).unwrap();
        let mut int = signal::unix::signal(signal::unix::SignalKind::interrupt()).unwrap();
        
        tokio::select! {
            _ = ctrl_c => {
                info!("Received SIGINT, shutting down gracefully");
            },
            _ = term.recv() => {
                info!("Received SIGTERM, shutting down gracefully");
            },
            _ = int.recv() => {
                info!("Received SIGINT, shutting down gracefully");
            },
        }
        
        app.emit("shutdown", ()).ok();
        app.exit(0);
    });
}
