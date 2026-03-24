mod error;
mod logging;
mod platform;
mod shutdown;
mod state;
mod events;
mod config;
mod window;
mod modules;

use error::MyBarError;
use logging::setup_logging;
use platform::detect_display_server;
use state::AppState;
use tauri::Manager;
use tracing::{info, warn};

pub fn run() {
    setup_logging();
    
    let display_server = detect_display_server();
    info!("Detected display server: {:?}", display_server);

    tauri::Builder::default()
        .manage(AppState::new())
        .invoke_handler(tauri::generate_handler![
            get_platform,
            get_config,
            set_config,
        ])
        .setup(|app| {
            let app_handle = app.handle();
            
            let platform = match detect_display_server() {
                platform::DisplayServer::X11 => "x11",
                platform::DisplayServer::Wayland => "wayland",
                platform::DisplayServer::Unknown => {
                    warn!("Unknown display server, running as regular window");
                    "unknown"
                }
            };
            
            app_handle.emit_all("platform:detected", platform)?;
            
            shutdown::setup_shutdown_handler(app_handle.clone());
            
            info!("mybar initialized successfully");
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
    let config: config::Config = serde_json::from_str(&config)
        .map_err(|e| format!("Invalid JSON: {}", e))?;
    config::save_config(&config)
        .map_err(|e| e.to_string())
}
