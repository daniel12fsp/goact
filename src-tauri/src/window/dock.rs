use crate::error::Result;
use crate::platform::DisplayServer;
use tauri::Window;

pub fn set_dock_mode(
    window: &Window,
    position: &str,
    height: u32,
    monitor_id: Option<u32>,
) -> Result<()> {
    match crate::platform::detect_display_server() {
        DisplayServer::X11 => set_x11_dock_mode(window, position, height, monitor_id),
        DisplayServer::Wayland => set_wayland_dock_mode(window, position, height, monitor_id),
        DisplayServer::Unknown => {
            tracing::warn!("Unknown display server, running as regular window");
            Ok(())
        }
    }
}

fn set_x11_dock_mode(
    _window: &Window,
    _position: &str,
    _height: u32,
    _monitor_id: Option<u32>,
) -> Result<()> {
    tracing::info!("Setting X11 dock mode");
    Ok(())
}

fn set_wayland_dock_mode(
    _window: &Window,
    _position: &str,
    _height: u32,
    _monitor_id: Option<u32>,
) -> Result<()> {
    tracing::info!("Setting Wayland dock mode");
    Ok(())
}
