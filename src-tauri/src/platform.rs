use tracing::info;

#[derive(Debug, Clone, Copy, PartialEq)]
pub enum DisplayServer {
    X11,
    Wayland,
    Unknown,
}

pub fn detect_display_server() -> DisplayServer {
    if std::env::var("WAYLAND_DISPLAY").is_ok() {
        info!("Detected Wayland display server");
        DisplayServer::Wayland
    } else if std::env::var("DISPLAY").is_ok() {
        info!("Detected X11 display server");
        DisplayServer::X11
    } else {
        info!("Unknown display server");
        DisplayServer::Unknown
    }
}
