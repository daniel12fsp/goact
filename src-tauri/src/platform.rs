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

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_display_server_variants() {
        // Test that DisplayServer enum variants exist
        let _x11 = DisplayServer::X11;
        let _wayland = DisplayServer::Wayland;
        let _unknown = DisplayServer::Unknown;

        // Test equality
        assert_eq!(DisplayServer::X11, DisplayServer::X11);
        assert_eq!(DisplayServer::Wayland, DisplayServer::Wayland);
        assert_eq!(DisplayServer::Unknown, DisplayServer::Unknown);
        assert_ne!(DisplayServer::X11, DisplayServer::Wayland);
    }

    #[test]
    fn test_display_server_clone() {
        let server = DisplayServer::X11;
        let cloned = server.clone();
        assert_eq!(server, cloned);
    }

    #[test]
    fn test_display_server_debug() {
        let server = DisplayServer::Wayland;
        let debug_str = format!("{:?}", server);
        assert_eq!(debug_str, "Wayland");
    }
}
