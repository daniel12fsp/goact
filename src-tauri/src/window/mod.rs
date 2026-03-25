pub mod dock;
pub mod monitor;

#[cfg(feature = "x11")]
pub mod x11;

#[cfg(feature = "wayland")]
pub mod wayland;

pub use dock::{set_dock_mode, set_dock_mode_with_config, DockConfig, DockPosition};
pub use monitor::{MonitorManager, MonitorInfo, MonitorEvent, MonitorConfig, MultiMonitorConfig};
