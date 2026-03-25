use crate::error::{MyBarError, Result};
use std::ffi::CString;
use tracing::{debug, info, warn};

#[derive(Debug, Clone, Copy)]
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

    pub fn to_layer_shell_edge(&self) -> gtk_layer_shell::Edge {
        match self {
            DockPosition::Top => gtk_layer_shell::Edge::Top,
            DockPosition::Bottom => gtk_layer_shell::Edge::Bottom,
            DockPosition::Left => gtk_layer_shell::Edge::Left,
            DockPosition::Right => gtk_layer_shell::Edge::Right,
        }
    }

    pub fn is_horizontal(&self) -> bool {
        matches!(self, DockPosition::Top | DockPosition::Bottom)
    }
}

pub struct WaylandDockManager;

impl WaylandDockManager {
    pub fn new() -> Result<Self> {
        if !gtk_layer_shell::is_supported() {
            return Err(MyBarError::WaylandError(
                "gtk-layer-shell is not supported on this compositor".to_string(),
            ));
        }

        info!("Wayland dock manager initialized with gtk-layer-shell support");
        Ok(WaylandDockManager)
    }

    pub fn is_layer_shell_supported() -> bool {
        gtk_layer_shell::is_supported()
    }

    pub fn set_dock_properties(
        &self,
        gtk_window: &gtk4::Window,
        position: DockPosition,
        size: u32,
        monitor_id: Option<&str>,
    ) -> Result<()> {
        debug!(
            "Setting Wayland layer-shell properties for window at {:?} with size {}",
            position, size
        );

        gtk_layer_shell::init_for_window(gtk_window);

        gtk_layer_shell::set_layer(gtk_window, gtk_layer_shell::Layer::Top);

        gtk_layer_shell::set_exclusive_zone(gtk_window, size as i32);

        gtk_layer_shell::set_anchor(
            gtk_window,
            gtk_layer_shell::Edge::Top,
            position == DockPosition::Top,
        );
        gtk_layer_shell::set_anchor(
            gtk_window,
            gtk_layer_shell::Edge::Bottom,
            position == DockPosition::Bottom,
        );
        gtk_layer_shell::set_anchor(
            gtk_window,
            gtk_layer_shell::Edge::Left,
            position == DockPosition::Left,
        );
        gtk_layer_shell::set_anchor(
            gtk_window,
            gtk_layer_shell::Edge::Right,
            position == DockPosition::Right,
        );

        if let Some(_id) = monitor_id {
            // TODO: On Wayland, we need to find the monitor by name using wlr-output-management
            // For now, we keep the current monitor based on surface position
            if let Some(display) = gtk4::gdk::Display::default() {
                if let Some(monitor) = display.monitor_at_surface(&gtk_window.surface()) {
                    gtk_layer_shell::set_monitor(gtk_window, &monitor);
                    debug!("Set monitor for {}", _id);
                }
            }
        }

        info!(
            "Successfully configured layer-shell for {:?} position with exclusive zone {}",
            position, size
        );

        Ok(())
    }

    pub fn set_auto_exclusive_zone(&self, gtk_window: &gtk4::Window, enabled: bool) {
        gtk_layer_shell::auto_exclusive_zone_enable(gtk_window);
        debug!("Auto exclusive zone enabled: {}", enabled);
    }

    pub fn set_keyboard_interactivity(&self, gtk_window: &gtk4::Window, enabled: bool) {
        let mode = if enabled {
            gtk_layer_shell::KeyboardMode::OnDemand
        } else {
            gtk_layer_shell::KeyboardMode::None
        };
        gtk_layer_shell::set_keyboard_mode(gtk_window, mode);
    }

    pub fn set_namespace(&self, gtk_window: &gtk4::Window, namespace: &str) -> Result<()> {
        let c_str = CString::new(namespace)
            .map_err(|e| MyBarError::WaylandError(format!("Invalid namespace: {}", e)))?;
        gtk_layer_shell::set_namespace(gtk_window, &c_str);
        debug!("Set layer-shell namespace to: {}", namespace);
        Ok(())
    }
}

pub struct WaylandDockManagerStub;

impl WaylandDockManagerStub {
    pub fn new() -> Result<Self> {
        warn!("gtk-layer-shell not available, using stub Wayland dock manager");
        Ok(WaylandDockManagerStub)
    }

    pub fn is_layer_shell_supported() -> bool {
        false
    }

    pub fn set_dock_properties(
        &self,
        _gtk_window: &gtk4::Window,
        position: DockPosition,
        _size: u32,
        _monitor_id: Option<&str>,
    ) -> Result<()> {
        warn!(
            "Cannot set dock properties on Wayland without gtk-layer-shell (position: {:?})",
            position
        );
        Ok(())
    }
}

#[cfg(feature = "wayland")]
pub type WaylandDock = WaylandDockManager;

#[cfg(not(feature = "wayland"))]
pub type WaylandDock = WaylandDockManagerStub;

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
    fn test_dock_position_is_horizontal() {
        assert!(DockPosition::Top.is_horizontal());
        assert!(DockPosition::Bottom.is_horizontal());
        assert!(!DockPosition::Left.is_horizontal());
        assert!(!DockPosition::Right.is_horizontal());
    }
}
