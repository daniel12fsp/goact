use crate::error::{MyBarError, Result};
use std::sync::Arc;
use tracing::{debug, info, warn};
use x11rb::connection::Connection;
use x11rb::protocol::xproto::ConnectionExt;
use x11rb::protocol::xproto::{Atom, PropMode, Screen, Window};
use x11rb::rust_connection::RustConnection;
use x11rb::wrapper::ConnectionExt as WrapperConnectionExt;

// X11 predefined atom values
const XA_ATOM: u32 = 4;
const XA_CARDINAL: u32 = 6;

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

    pub fn is_horizontal(&self) -> bool {
        matches!(self, DockPosition::Top | DockPosition::Bottom)
    }
}

pub struct X11DockManager {
    conn: Arc<RustConnection>,
    screen_num: usize,
}

impl X11DockManager {
    pub fn new() -> Result<Self> {
        let (conn, screen_num) = RustConnection::connect(None)
            .map_err(|e| MyBarError::X11Error(format!("Failed to connect to X11: {}", e)))?;

        info!("Connected to X11 display, screen {}", screen_num);

        Ok(X11DockManager {
            conn: Arc::new(conn),
            screen_num,
        })
    }

    pub fn set_dock_properties(
        &self,
        window_id: u32,
        position: DockPosition,
        size: u32,
        monitor_id: Option<&str>,
    ) -> Result<()> {
        let window = window_id as Window;
        let screen = &self.conn.setup().roots[self.screen_num];

        debug!(
            "Setting X11 dock properties for window {} at {:?} with size {}",
            window_id, position, size
        );

        self.set_window_type_dock(window, screen)?;
        self.set_struts(window, screen, position, size, monitor_id)?;

        info!(
            "Successfully set X11 dock properties for window {}",
            window_id
        );
        Ok(())
    }

    fn set_window_type_dock(&self, window: Window, screen: &Screen) -> Result<()> {
        let net_wm_window_type = self.intern_atom("_NET_WM_WINDOW_TYPE")?;
        let net_wm_window_type_dock = self.intern_atom("_NET_WM_WINDOW_TYPE_DOCK")?;

        self.conn
            .change_property32(
                PropMode::REPLACE,
                window,
                net_wm_window_type,
                XA_ATOM,
                &[net_wm_window_type_dock],
            )
            .map_err(|e| MyBarError::X11Error(format!("Failed to set window type: {}", e)))?;

        self.conn
            .flush()
            .map_err(|e| MyBarError::X11Error(format!("Failed to flush: {}", e)))?;

        debug!("Set _NET_WM_WINDOW_TYPE_DOCK for window {}", window);
        Ok(())
    }

    fn set_struts(
        &self,
        window: Window,
        screen: &Screen,
        position: DockPosition,
        size: u32,
        _monitor_id: Option<&str>,
    ) -> Result<()> {
        let net_wm_strut = self.intern_atom("_NET_WM_STRUT")?;
        let net_wm_strut_partial = self.intern_atom("_NET_WM_STRUT_PARTIAL")?;

        let screen_width = screen.width_in_pixels as u32;
        let screen_height = screen.height_in_pixels as u32;

        let (left, right, top, bottom) = match position {
            DockPosition::Left => (size, 0, 0, 0),
            DockPosition::Right => (0, size, 0, 0),
            DockPosition::Top => (0, 0, size, 0),
            DockPosition::Bottom => (0, 0, 0, size),
        };

        let strut_values = vec![left, right, top, bottom];

        self.conn
            .change_property32(
                PropMode::REPLACE,
                window,
                net_wm_strut,
                XA_CARDINAL,
                &strut_values,
            )
            .map_err(|e| MyBarError::X11Error(format!("Failed to set struts: {}", e)))?;

        let strut_partial_values = vec![left, right, top, bottom, 0, 0, 0, 0, 0, 0, 0, 0];

        self.conn
            .change_property32(
                PropMode::REPLACE,
                window,
                net_wm_strut_partial,
                XA_CARDINAL,
                &strut_partial_values,
            )
            .map_err(|e| MyBarError::X11Error(format!("Failed to set partial struts: {}", e)))?;

        self.conn
            .flush()
            .map_err(|e| MyBarError::X11Error(format!("Failed to flush: {}", e)))?;

        info!(
            "Set struts for window {}: left={}, right={}, top={}, bottom={}",
            window, left, right, top, bottom
        );
        Ok(())
    }

    fn intern_atom(&self, name: &str) -> Result<Atom> {
        self.conn
            .intern_atom(false, name.as_bytes())
            .map_err(|e| MyBarError::X11Error(format!("Failed to intern atom '{}': {}", name, e)))?
            .reply()
            .map_err(|e| {
                MyBarError::X11Error(format!("Failed to get atom reply '{}': {}", name, e))
            })
            .map(|r| r.atom)
    }

    pub fn verify_struts(&self, window_id: u32) -> Result<bool> {
        let window = window_id as Window;
        let net_wm_strut = self.intern_atom("_NET_WM_STRUT")?;

        match self
            .conn
            .get_property(false, window, net_wm_strut, XA_CARDINAL, 0, 4)
        {
            Ok(cookie) => match cookie.reply() {
                Ok(reply) => {
                    if reply.value.len() >= 4 {
                        let values: Vec<u32> =
                            reply.value32().map(|i| i.collect()).unwrap_or_default();
                        info!("Verified struts for window {}: {:?}", window_id, values);
                        return Ok(true);
                    }
                }
                Err(e) => {
                    warn!("Failed to get strut reply: {}", e);
                }
            },
            Err(e) => {
                warn!("Failed to get strut property: {}", e);
            }
        }

        Ok(false)
    }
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
    fn test_dock_position_is_horizontal() {
        assert!(DockPosition::Top.is_horizontal());
        assert!(DockPosition::Bottom.is_horizontal());
        assert!(!DockPosition::Left.is_horizontal());
        assert!(!DockPosition::Right.is_horizontal());
    }
}
