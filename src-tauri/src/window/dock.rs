use crate::error::{MyBarError, Result};
use crate::platform::DisplayServer;
use serde::{Deserialize, Serialize};
use tracing::{info, warn};

#[derive(Debug, Clone, Copy, Serialize, Deserialize, PartialEq)]
pub enum DockPosition {
    Top,
    Bottom,
    Left,
    Right,
}

impl DockPosition {
    pub fn from_str(s: &str) -> Result<Self> {
        match s.to_lowercase().as_str() {
            "top" => Ok(DockPosition::Top),
            "bottom" => Ok(DockPosition::Bottom),
            "left" => Ok(DockPosition::Left),
            "right" => Ok(DockPosition::Right),
            _ => Err(MyBarError::InvalidDockPosition(s.to_string())),
        }
    }

    pub fn as_str(&self) -> &'static str {
        match self {
            DockPosition::Top => "top",
            DockPosition::Bottom => "bottom",
            DockPosition::Left => "left",
            DockPosition::Right => "right",
        }
    }

    pub fn is_horizontal(&self) -> bool {
        matches!(self, DockPosition::Top | DockPosition::Bottom)
    }
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct DockConfig {
    pub position: DockPosition,
    pub size: u32,
    pub monitor_id: Option<String>,
    pub auto_exclusive_zone: bool,
    pub namespace: Option<String>,
}

impl Default for DockConfig {
    fn default() -> Self {
        DockConfig {
            position: DockPosition::Top,
            size: 28,
            monitor_id: None,
            auto_exclusive_zone: true,
            namespace: Some("mybar".to_string()),
        }
    }
}

pub fn set_dock_mode(
    window: &tauri::WebviewWindow,
    position: &str,
    size: u32,
    monitor_id: Option<String>,
) -> Result<()> {
    let pos = DockPosition::from_str(position)?;
    let config = DockConfig {
        position: pos,
        size,
        monitor_id,
        ..Default::default()
    };

    set_dock_mode_with_config(window, &config)
}

pub fn set_dock_mode_with_config(window: &tauri::WebviewWindow, config: &DockConfig) -> Result<()> {
    info!(
        "Setting dock mode: position={:?}, size={}, monitor={:?}",
        config.position, config.size, config.monitor_id
    );

    match crate::platform::detect_display_server() {
        DisplayServer::X11 => set_x11_dock_mode(window, config),
        DisplayServer::Wayland => set_wayland_dock_mode(window, config),
        DisplayServer::Unknown => {
            warn!("Unknown display server, running as regular floating window");
            set_fallback_dock_mode(window, config)
        }
    }
}

#[cfg(feature = "x11")]
fn set_x11_dock_mode(window: &tauri::WebviewWindow, config: &DockConfig) -> Result<()> {
    use crate::window::x11::{DockPosition as X11DockPosition, X11DockManager};

    info!("Configuring X11 dock mode");

    let manager = X11DockManager::new()?;

    let x11_position = match config.position {
        DockPosition::Top => X11DockPosition::Top,
        DockPosition::Bottom => X11DockPosition::Bottom,
        DockPosition::Left => X11DockPosition::Left,
        DockPosition::Right => X11DockPosition::Right,
    };

    // Get the native window ID using platform-specific methods
    let window_id = get_native_window_id(window)?;

    manager.set_dock_properties(window_id, x11_position, config.size, config.monitor_id.as_deref())?;

    if manager.verify_struts(window_id)? {
        info!("X11 dock mode configured successfully with verified struts");
    } else {
        warn!("X11 dock mode configured but struts could not be verified");
    }

    Ok(())
}

#[cfg(feature = "x11")]
fn get_native_window_id(window: &tauri::WebviewWindow) -> Result<u32> {
    // Use raw_window_handle to get the window ID on X11
    use raw_window_handle::{HasWindowHandle, RawWindowHandle};

    let handle = window
        .window_handle()
        .map_err(|e| MyBarError::DockError(format!("Failed to get window handle: {:?}", e)))?;

    match handle.as_raw() {
        RawWindowHandle::Xlib(xlib) => Ok(xlib.window as u32),
        RawWindowHandle::Xcb(xcb) => Ok(u32::from(xcb.window)),
        _ => Err(MyBarError::DockError(
            "Unsupported window handle type for X11".to_string(),
        )),
    }
}

#[cfg(not(feature = "x11"))]
fn set_x11_dock_mode(_window: &tauri::WebviewWindow, _config: &DockConfig) -> Result<()> {
    warn!("X11 support not compiled in, using fallback mode");
    Ok(())
}

#[cfg(feature = "wayland")]
fn set_wayland_dock_mode(window: &tauri::WebviewWindow, config: &DockConfig) -> Result<()> {
    use crate::window::wayland::{DockPosition as WaylandDockPosition, WaylandDock};

    info!("Configuring Wayland dock mode with layer-shell");

    if !WaylandDock::is_layer_shell_supported() {
        warn!("gtk-layer-shell not supported by compositor, using fallback mode");
        return set_fallback_dock_mode(window, config);
    }

    let manager = WaylandDock::new()?;

    let wayland_position = match config.position {
        DockPosition::Top => WaylandDockPosition::Top,
        DockPosition::Bottom => WaylandDockPosition::Bottom,
        DockPosition::Left => WaylandDockPosition::Left,
        DockPosition::Right => WaylandDockPosition::Right,
    };

    if let Some(raw_window) = window.gtk_window() {
        if let Some(gtk_window) = raw_window.downcast_ref::<gtk4::Window>() {
            manager.set_dock_properties(
                gtk_window,
                wayland_position,
                config.size,
                config.monitor_id.as_deref(),
            )?;

            if config.auto_exclusive_zone {
                manager.set_auto_exclusive_zone(gtk_window, true);
            }

            if let Some(ref namespace) = config.namespace {
                manager.set_namespace(gtk_window, namespace)?;
            }

            info!("Wayland dock mode configured successfully with layer-shell");
        } else {
            return Err(MyBarError::WaylandError(
                "Failed to cast to GTK4 window".to_string(),
            ));
        }
    } else {
        return Err(MyBarError::WaylandError(
            "Failed to get GTK window from Tauri window".to_string(),
        ));
    }

    Ok(())
}

#[cfg(not(feature = "wayland"))]
fn set_wayland_dock_mode(window: &tauri::WebviewWindow, config: &DockConfig) -> Result<()> {
    warn!("Wayland support not compiled in, using fallback mode");
    set_fallback_dock_mode(window, config)
}

fn set_fallback_dock_mode(window: &tauri::WebviewWindow, config: &DockConfig) -> Result<()> {
    info!("Configuring fallback dock mode (regular window)");

    // Get monitor size for positioning
    let monitor = window
        .current_monitor()
        .map_err(|e| MyBarError::DockError(format!("Failed to get monitor: {}", e)))?
        .ok_or_else(|| MyBarError::DockError("No monitor found".to_string()))?;

    let monitor_size = monitor.size();
    let monitor_position = monitor.position();

    let (x, y, width, height) = match config.position {
        DockPosition::Top => (
            monitor_position.x,
            monitor_position.y,
            monitor_size.width,
            config.size,
        ),
        DockPosition::Bottom => (
            monitor_position.x,
            monitor_position.y + monitor_size.height as i32 - config.size as i32,
            monitor_size.width,
            config.size,
        ),
        DockPosition::Left => (
            monitor_position.x,
            monitor_position.y,
            config.size,
            monitor_size.height,
        ),
        DockPosition::Right => (
            monitor_position.x + monitor_size.width as i32 - config.size as i32,
            monitor_position.y,
            config.size,
            monitor_size.height,
        ),
    };

    window
        .set_decorations(false)
        .map_err(|e| MyBarError::DockError(format!("Failed to remove decorations: {}", e)))?;

    window
        .set_always_on_top(true)
        .map_err(|e| MyBarError::DockError(format!("Failed to set always on top: {}", e)))?;

    window
        .set_skip_taskbar(true)
        .map_err(|e| MyBarError::DockError(format!("Failed to set skip taskbar: {}", e)))?;

    window
        .set_position(tauri::Position::Physical(tauri::PhysicalPosition { x, y }))
        .map_err(|e| MyBarError::DockError(format!("Failed to set position: {}", e)))?;

    window
        .set_size(tauri::Size::Physical(tauri::PhysicalSize { width, height }))
        .map_err(|e| MyBarError::DockError(format!("Failed to set size: {}", e)))?;

    window
        .set_resizable(false)
        .map_err(|e| MyBarError::DockError(format!("Failed to set non-resizable: {}", e)))?;

    info!(
        "Fallback dock mode configured: position=({}, {}), size={}x{}",
        x, y, width, height
    );

    Ok(())
}

pub fn update_dock_position(window: &tauri::WebviewWindow, position: DockPosition) -> Result<()> {
    let mut config = DockConfig::default();
    config.position = position;
    set_dock_mode_with_config(window, &config)
}

pub fn update_dock_size(window: &tauri::WebviewWindow, size: u32) -> Result<()> {
    let mut config = DockConfig::default();
    config.size = size;
    set_dock_mode_with_config(window, &config)
}

pub fn update_dock_monitor(window: &tauri::WebviewWindow, monitor_id: Option<String>) -> Result<()> {
    let mut config = DockConfig::default();
    config.monitor_id = monitor_id;
    set_dock_mode_with_config(window, &config)
}

#[tauri::command]
pub async fn cmd_set_dock_mode(
    window: tauri::State<'_, tauri::WebviewWindow>,
    position: String,
    size: u32,
    monitor_id: Option<String>,
) -> std::result::Result<(), String> {
    set_dock_mode(&window, &position, size, monitor_id).map_err(|e| e.to_string())
}

#[tauri::command]
pub fn cmd_get_dock_config() -> String {
    serde_json::to_string(&DockConfig::default()).unwrap_or_default()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_dock_position_from_str() {
        assert!(matches!(
            DockPosition::from_str("top").unwrap(),
            DockPosition::Top
        ));
        assert!(matches!(
            DockPosition::from_str("bottom").unwrap(),
            DockPosition::Bottom
        ));
        assert!(matches!(
            DockPosition::from_str("left").unwrap(),
            DockPosition::Left
        ));
        assert!(matches!(
            DockPosition::from_str("right").unwrap(),
            DockPosition::Right
        ));
        assert!(DockPosition::from_str("invalid").is_err());
    }

    #[test]
    fn test_dock_position_as_str() {
        assert_eq!(DockPosition::Top.as_str(), "top");
        assert_eq!(DockPosition::Bottom.as_str(), "bottom");
        assert_eq!(DockPosition::Left.as_str(), "left");
        assert_eq!(DockPosition::Right.as_str(), "right");
    }

    #[test]
    fn test_dock_position_is_horizontal() {
        assert!(DockPosition::Top.is_horizontal());
        assert!(DockPosition::Bottom.is_horizontal());
        assert!(!DockPosition::Left.is_horizontal());
        assert!(!DockPosition::Right.is_horizontal());
    }

    #[test]
    fn test_dock_config_default() {
        let config = DockConfig::default();
        assert!(matches!(config.position, DockPosition::Top));
        assert_eq!(config.size, 28);
        assert_eq!(config.monitor_id, None);
        assert!(config.auto_exclusive_zone);
        assert_eq!(config.namespace, Some("mybar".to_string()));
    }

    #[test]
    fn test_dock_config_serialization() {
        let config = DockConfig::default();
        let json = serde_json::to_string(&config).unwrap();
        assert!(json.contains("Top"));
        assert!(json.contains("28"));
    }
}
