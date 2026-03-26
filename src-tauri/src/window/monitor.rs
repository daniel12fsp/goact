use crate::error::{MyBarError, Result};
use serde::{Deserialize, Serialize};
use std::collections::HashMap;
use std::process::Command;
use std::sync::{Arc, Mutex};
use std::time::{Duration, Instant};
use tokio::time::interval;
use tracing::{debug, error, info, warn};

/// Information about a single monitor
#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub struct MonitorInfo {
    pub id: String,
    pub name: String,
    pub width: u32,
    pub height: u32,
    pub x: i32,
    pub y: i32,
    pub is_primary: bool,
    pub scale_factor: f64,
    pub refresh_rate: f64,
    pub rotation: Rotation,
    pub is_connected: bool,
}

/// Monitor rotation/orientation
#[derive(Debug, Clone, Copy, Serialize, Deserialize, PartialEq)]
pub enum Rotation {
    Normal,
    Left,
    Right,
    Inverted,
}

impl Rotation {
    pub fn from_xrandr(rotation: &str) -> Self {
        match rotation {
            "left" => Rotation::Left,
            "right" => Rotation::Right,
            "inverted" => Rotation::Inverted,
            _ => Rotation::Normal,
        }
    }

    pub fn from_wayland(transform: u32) -> Self {
        match transform {
            1 => Rotation::Left,
            2 => Rotation::Right,
            3 => Rotation::Inverted,
            _ => Rotation::Normal,
        }
    }
}

impl Default for MonitorInfo {
    fn default() -> Self {
        MonitorInfo {
            id: String::new(),
            name: String::new(),
            width: 1920,
            height: 1080,
            x: 0,
            y: 0,
            is_primary: false,
            scale_factor: 1.0,
            refresh_rate: 60.0,
            rotation: Rotation::Normal,
            is_connected: true,
        }
    }
}

/// Per-monitor configuration
#[derive(Debug, Clone, Serialize, Deserialize, Default)]
pub struct MonitorConfig {
    pub modules: Vec<String>,
    pub position: Option<String>,
    pub height: Option<u32>,
    pub width: Option<u32>,
    pub offset_x: Option<i32>,
    pub offset_y: Option<i32>,
    pub enabled: bool,
}

/// Global multi-monitor configuration
#[derive(Debug, Clone, Serialize, Deserialize, Default)]
pub struct MultiMonitorConfig {
    /// Default config for all monitors
    pub all: Option<MonitorConfig>,
    /// Per-monitor configs keyed by monitor name
    pub monitors: HashMap<String, MonitorConfig>,
    /// Update interval for hot-plug detection in milliseconds
    pub hotplug_poll_interval_ms: u64,
}

impl MultiMonitorConfig {
    pub fn get_config_for_monitor(&self, monitor_name: &str) -> MonitorConfig {
        let mut config = self.all.clone().unwrap_or_default();

        if let Some(monitor_specific) = self.monitors.get(monitor_name) {
            if !monitor_specific.modules.is_empty() {
                config.modules = monitor_specific.modules.clone();
            }
            if monitor_specific.position.is_some() {
                config.position = monitor_specific.position.clone();
            }
            if monitor_specific.height.is_some() {
                config.height = monitor_specific.height;
            }
            if monitor_specific.width.is_some() {
                config.width = monitor_specific.width;
            }
            if monitor_specific.offset_x.is_some() {
                config.offset_x = monitor_specific.offset_x;
            }
            if monitor_specific.offset_y.is_some() {
                config.offset_y = monitor_specific.offset_y;
            }
            config.enabled = monitor_specific.enabled;
        }

        config
    }

    pub fn is_monitor_enabled(&self, monitor_name: &str) -> bool {
        self.get_config_for_monitor(monitor_name).enabled
    }
}

/// Monitor manager that handles detection and hot-plug events
#[derive(Clone)]
pub struct MonitorManager {
    monitors: Arc<Mutex<Vec<MonitorInfo>>>,
    primary_monitor: Arc<Mutex<Option<String>>>,
    hotplug_callback: Arc<Mutex<Option<Box<dyn Fn(MonitorEvent) + Send + 'static>>>>,
    last_detection: Arc<Mutex<Instant>>,
}

/// Events emitted when monitor configuration changes
#[derive(Debug, Clone, Serialize)]
pub enum MonitorEvent {
    Added(MonitorInfo),
    Removed(String),
    Changed(MonitorInfo),
    PrimaryChanged(String),
}

impl MonitorManager {
    pub fn new() -> Self {
        MonitorManager {
            monitors: Arc::new(Mutex::new(Vec::new())),
            primary_monitor: Arc::new(Mutex::new(None)),
            hotplug_callback: Arc::new(Mutex::new(None)),
            last_detection: Arc::new(Mutex::new(Instant::now())),
        }
    }

    /// Get current list of monitors
    pub fn get_monitors(&self) -> Vec<MonitorInfo> {
        self.monitors.lock().unwrap().clone()
    }

    /// Get the primary monitor
    pub fn get_primary_monitor(&self) -> Option<MonitorInfo> {
        let primary_name = self.primary_monitor.lock().unwrap().clone()?;
        self.monitors
            .lock()
            .unwrap()
            .iter()
            .find(|m| m.name == primary_name)
            .cloned()
    }

    /// Get monitor by name
    pub fn get_monitor_by_name(&self, name: &str) -> Option<MonitorInfo> {
        self.monitors
            .lock()
            .unwrap()
            .iter()
            .find(|m| m.name == name)
            .cloned()
    }

    /// Get monitor by ID
    pub fn get_monitor_by_id(&self, id: &str) -> Option<MonitorInfo> {
        self.monitors
            .lock()
            .unwrap()
            .iter()
            .find(|m| m.id == id)
            .cloned()
    }

    /// Set callback for hot-plug events
    pub fn on_hotplug<F>(&self, callback: F)
    where
        F: Fn(MonitorEvent) + Send + 'static,
    {
        *self.hotplug_callback.lock().unwrap() = Some(Box::new(callback));
    }

    /// Initial detection of all monitors
    pub fn detect_monitors(&self) -> Result<Vec<MonitorInfo>> {
        let monitors = match crate::platform::detect_display_server() {
            crate::platform::DisplayServer::X11 => self.detect_x11_monitors(),
            crate::platform::DisplayServer::Wayland => self.detect_wayland_monitors(),
            crate::platform::DisplayServer::Unknown => self.detect_fallback_monitors(),
        }?;

        let primary = monitors.iter().find(|m| m.is_primary).map(|m| m.name.clone());
        *self.primary_monitor.lock().unwrap() = primary;
        *self.monitors.lock().unwrap() = monitors.clone();
        *self.last_detection.lock().unwrap() = Instant::now();

        info!("Detected {} monitors", monitors.len());
        for monitor in &monitors {
            info!(
                "  Monitor: {} ({}x{} @ {}Hz, scale: {:.2}, primary: {})",
                monitor.name,
                monitor.width,
                monitor.height,
                monitor.refresh_rate,
                monitor.scale_factor,
                monitor.is_primary
            );
        }

        Ok(monitors)
    }

    /// Detect monitors on X11 using xrandr
    fn detect_x11_monitors(&self) -> Result<Vec<MonitorInfo>> {
        let output = Command::new("xrandr")
            .args(&["--query"])
            .output()
            .map_err(|e| MyBarError::MonitorError(format!("Failed to run xrandr: {}", e)))?;

        if !output.status.success() {
            return Err(MyBarError::MonitorError(
                "xrandr command failed".to_string(),
            ));
        }

        let stdout = String::from_utf8_lossy(&output.stdout);
        let mut monitors = Vec::new();
        let mut current_monitor: Option<MonitorInfo> = None;

        for line in stdout.lines() {
            let line = line.trim();

            // Parse connected output line
            if line.contains(" connected ") || line.contains(" disconnected ") {
                // Save previous monitor if exists
                if let Some(monitor) = current_monitor.take() {
                    if monitor.is_connected {
                        monitors.push(monitor);
                    }
                }

                let parts: Vec<&str> = line.split_whitespace().collect();
                if parts.len() < 2 {
                    continue;
                }

                let name = parts[0].to_string();
                let is_connected = line.contains(" connected ");
                let is_primary = line.contains(" primary ");

                let mut monitor = MonitorInfo {
                    id: name.clone(),
                    name: name.clone(),
                    is_primary,
                    is_connected,
                    ..Default::default()
                };

                // Parse geometry if connected
                if is_connected {
                    let geometry_regex = regex::Regex::new(
                        r"(\d+)x(\d+)\+(\d+)\+(\d+)",
                    );
                    if let Ok(re) = geometry_regex {
                        if let Some(caps) = re.captures(line) {
                            monitor.width = caps[1].parse().unwrap_or(1920);
                            monitor.height = caps[2].parse().unwrap_or(1080);
                            monitor.x = caps[3].parse().unwrap_or(0);
                            monitor.y = caps[4].parse().unwrap_or(0);
                        }
                    }

                    // Parse rotation
                    for rotation in &["left", "right", "inverted"] {
                        if line.contains(rotation) {
                            monitor.rotation = Rotation::from_xrandr(rotation);
                            break;
                        }
                    }
                }

                current_monitor = Some(monitor);
            }
            // Parse resolution line (for refresh rate)
            else if line.starts_with("  ") && line.contains("Hz") && current_monitor.is_some() {
                if let Some(ref mut monitor) = current_monitor {
                    let refresh_regex = regex::Regex::new(r"(\d+\.?\d*)\*?\s*Hz");
                    if let Ok(re) = refresh_regex {
                        if let Some(caps) = re.captures(line) {
                            if let Ok(rate) = caps[1].parse::<f64>() {
                                monitor.refresh_rate = rate;
                            }
                        }
                    }
                }
            }
        }

        // Save last monitor
        if let Some(monitor) = current_monitor {
            if monitor.is_connected {
                monitors.push(monitor);
            }
        }

        // If no primary monitor found, mark the first one as primary
        if !monitors.is_empty() && !monitors.iter().any(|m| m.is_primary) {
            monitors[0].is_primary = true;
        }

        // Get scale factors using xdpyinfo or calculate from DPI
        self.apply_x11_scale_factors(&mut monitors)?;

        Ok(monitors)
    }

    fn apply_x11_scale_factors(&self, monitors: &mut [MonitorInfo]) -> Result<()> {
        // Try to get DPI from xdpyinfo
        if let Ok(output) = Command::new("xdpyinfo").output() {
            let stdout = String::from_utf8_lossy(&output.stdout);
            for line in stdout.lines() {
                if line.contains("resolution:") && line.contains("dots per inch") {
                    let dpi_regex = regex::Regex::new(r"(\d+)x\d+\s+dots per inch");
                    if let Ok(re) = dpi_regex {
                        if let Some(caps) = re.captures(line) {
                            if let Ok(dpi) = caps[1].parse::<f64>() {
                                let scale = dpi / 96.0; // 96 DPI is standard
                                for monitor in monitors.iter_mut() {
                                    monitor.scale_factor = scale.round() / 1.0; // Round to nearest integer
                                    if monitor.scale_factor < 1.0 {
                                        monitor.scale_factor = 1.0;
                                    }
                                }
                            }
                        }
                    }
                }
            }
        }

        // Try to get per-monitor scale using xrandr --listactivemonitors
        if let Ok(output) = Command::new("xrandr").args(&["--listactivemonitors"]).output() {
            let stdout = String::from_utf8_lossy(&output.stdout);
            for line in stdout.lines().skip(1) {
                // Skip header
                let parts: Vec<&str> = line.split_whitespace().collect();
                if parts.len() >= 4 {
                    // Format: 0: +*DP-1 1920/508x1080/286+0+0  DP-1
                    if let Some(scale_str) = parts.get(2) {
                        if let Some(monitor_name) = parts.last() {
                            if let Some(monitor) = monitors.iter_mut().find(|m| &m.name == *monitor_name) {
                                // Parse the scale from the geometry string like "1920/508"
                                let geo_parts: Vec<&str> = scale_str.split('/').collect();
                                if geo_parts.len() == 2 {
                                    if let (Ok(px_width), Ok(mm_width)) = (
                                        geo_parts[0].parse::<f64>(),
                                        geo_parts[1].parse::<f64>(),
                                    ) {
                                        if mm_width > 0.0 {
                                            let dpi = (px_width / mm_width) * 25.4;
                                            monitor.scale_factor = (dpi / 96.0).round();
                                            if monitor.scale_factor < 1.0 {
                                                monitor.scale_factor = 1.0;
                                            }
                                        }
                                    }
                                }
                            }
                        }
                    }
                }
            }
        }

        Ok(())
    }

    /// Detect monitors on Wayland using wlr-randr or similar
    fn detect_wayland_monitors(&self) -> Result<Vec<MonitorInfo>> {
        // Try wlr-randr first (wlroots-based compositors)
        if let Ok(output) = Command::new("wlr-randr").output() {
            return self.parse_wlr_randr_output(&output.stdout);
        }

        // Try kscreen-doctor for KDE
        if let Ok(output) = Command::new("kscreen-doctor").args(&["-o"]).output() {
            return self.parse_kscreen_output(&output.stdout);
        }

        // Try gnome-randr for GNOME (though GNOME doesn't support wlr-output-management well)
        if let Ok(output) = Command::new("gnome-randr").output() {
            return self.parse_gnome_randr_output(&output.stdout);
        }

        // Fallback: try to read from environment or use defaults
        warn!("No Wayland output management tool found, using fallback detection");
        self.detect_fallback_monitors()
    }

    fn parse_wlr_randr_output(&self, stdout: &[u8]) -> Result<Vec<MonitorInfo>> {
        let stdout = String::from_utf8_lossy(stdout);
        let mut monitors = Vec::new();
        let mut current_monitor: Option<MonitorInfo> = None;

        for line in stdout.lines() {
            let line = line.trim();

            if line.is_empty() {
                if let Some(monitor) = current_monitor.take() {
                    monitors.push(monitor);
                }
                continue;
            }

            // New monitor entry
            if !line.starts_with("Position:")
                && !line.starts_with("Scale:")
                && !line.starts_with("Transform:")
                && !line.starts_with("Available modes:")
                && !line.starts_with("  ")
            {
                if current_monitor.is_some() {
                    if let Some(monitor) = current_monitor.take() {
                        monitors.push(monitor);
                    }
                }

                let parts: Vec<&str> = line.split_whitespace().collect();
                if parts.len() >= 2 {
                    let name = parts[0].to_string();
                    let is_enabled = !line.contains("(disabled)");

                    current_monitor = Some(MonitorInfo {
                        id: name.clone(),
                        name,
                        is_connected: is_enabled,
                        ..Default::default()
                    });
                }
            }
            // Parse properties
            else if let Some(ref mut monitor) = current_monitor {
                if line.starts_with("Position:") {
                    let pos_regex = regex::Regex::new(r"Position:\s*(\d+),(\d+)");
                    if let Ok(re) = pos_regex {
                        if let Some(caps) = re.captures(line) {
                            monitor.x = caps[1].parse().unwrap_or(0);
                            monitor.y = caps[2].parse().unwrap_or(0);
                        }
                    }
                } else if line.starts_with("Scale:") {
                    let scale_regex = regex::Regex::new(r"Scale:\s*(\d+\.?\d*)");
                    if let Ok(re) = scale_regex {
                        if let Some(caps) = re.captures(line) {
                            monitor.scale_factor = caps[1].parse().unwrap_or(1.0);
                        }
                    }
                } else if line.starts_with("Transform:") {
                    let transform_regex = regex::Regex::new(r"Transform:\s*(\w+)");
                    if let Ok(re) = transform_regex {
                        if let Some(caps) = re.captures(line) {
                            monitor.rotation = match &caps[1] {
                                "90" => Rotation::Right,
                                "270" => Rotation::Left,
                                "180" => Rotation::Inverted,
                                _ => Rotation::Normal,
                            };
                        }
                    }
                } else if line.contains("px") && line.contains('@') {
                    // Parse mode line like "1920x1080 px, 60.000000 Hz"
                    let mode_regex = regex::Regex::new(r"(\d+)x(\d+)\s+px,\s*(\d+\.?\d*)\s*Hz");
                    if let Ok(re) = mode_regex {
                        if let Some(caps) = re.captures(line) {
                            monitor.width = caps[1].parse().unwrap_or(1920);
                            monitor.height = caps[2].parse().unwrap_or(1080);
                            monitor.refresh_rate = caps[3].parse().unwrap_or(60.0);
                        }
                    }
                }
            }
        }

        if let Some(monitor) = current_monitor {
            monitors.push(monitor);
        }

        // Mark first monitor as primary if none specified
        if !monitors.is_empty() && !monitors.iter().any(|m| m.is_primary) {
            monitors[0].is_primary = true;
        }

        Ok(monitors)
    }

    fn parse_kscreen_output(&self, _stdout: &[u8]) -> Result<Vec<MonitorInfo>> {
        // KDE kscreen-doctor output parsing would go here
        // For now, fallback to default
        warn!("KDE kscreen-doctor parsing not yet implemented, using fallback");
        self.detect_fallback_monitors()
    }

    fn parse_gnome_randr_output(&self, _stdout: &[u8]) -> Result<Vec<MonitorInfo>> {
        // GNOME output parsing would go here
        // For now, fallback to default
        warn!("GNOME output parsing not yet implemented, using fallback");
        self.detect_fallback_monitors()
    }

    /// Fallback detection when no native method is available
    fn detect_fallback_monitors(&self) -> Result<Vec<MonitorInfo>> {
        // Try to get display from environment or use a single default monitor
        let monitor = MonitorInfo {
            id: "fallback-0".to_string(),
            name: "Fallback".to_string(),
            width: 1920,
            height: 1080,
            x: 0,
            y: 0,
            is_primary: true,
            scale_factor: 1.0,
            refresh_rate: 60.0,
            rotation: Rotation::Normal,
            is_connected: true,
        };

        Ok(vec![monitor])
    }

    /// Start hot-plug detection loop
    pub fn start_hotplug_detection(&self) {
        let manager = self.clone();

        tokio::spawn(async move {
            let mut interval = interval(Duration::from_secs(2));

            loop {
                interval.tick().await;

                if let Err(e) = manager.check_hotplug_changes().await {
                    warn!("Error during hot-plug detection: {}", e);
                }
            }
        });
    }

    /// Check for monitor configuration changes
    async fn check_hotplug_changes(&self) -> Result<()> {
        let current_monitors = self.detect_monitors()?;
        let previous_monitors = self.monitors.lock().unwrap().clone();
        let previous_primary = self.primary_monitor.lock().unwrap().clone();

        let mut events = Vec::new();

        // Find added and changed monitors
        for monitor in &current_monitors {
            match previous_monitors.iter().find(|m| m.name == monitor.name) {
                None => {
                    events.push(MonitorEvent::Added(monitor.clone()));
                    info!("Monitor added: {}", monitor.name);
                }
                Some(prev) if prev != monitor => {
                    events.push(MonitorEvent::Changed(monitor.clone()));
                    info!("Monitor changed: {}", monitor.name);
                }
                _ => {}
            }
        }

        // Find removed monitors
        for prev in &previous_monitors {
            if !current_monitors.iter().any(|m| m.name == prev.name) {
                events.push(MonitorEvent::Removed(prev.name.clone()));
                info!("Monitor removed: {}", prev.name);
            }
        }

        // Check for primary monitor change
        let new_primary = current_monitors
            .iter()
            .find(|m| m.is_primary)
            .map(|m| m.name.clone());

        if new_primary != previous_primary {
            if let Some(ref name) = new_primary {
                events.push(MonitorEvent::PrimaryChanged(name.clone()));
                info!("Primary monitor changed to: {}", name);
            }
            *self.primary_monitor.lock().unwrap() = new_primary;
        }

        // Update stored monitors
        *self.monitors.lock().unwrap() = current_monitors;
        *self.last_detection.lock().unwrap() = Instant::now();

        // Emit events
        if let Some(callback) = self.hotplug_callback.lock().unwrap().as_ref() {
            for event in events {
                callback(event);
            }
        }

        Ok(())
    }

    /// Get time since last detection
    pub fn last_detection_time(&self) -> Duration {
        self.last_detection.lock().unwrap().elapsed()
    }

    /// Check if a bar should be shown on a specific monitor based on configuration
    pub fn should_show_on_monitor(&self, monitor_name: &str, multi_config: &MultiMonitorConfig) -> bool {
        // Check if monitor is explicitly disabled
        if let Some(monitor_config) = multi_config.monitors.get(monitor_name) {
            return monitor_config.enabled;
        }

        // Otherwise, use default (enabled unless explicitly disabled)
        true
    }
}

impl Default for MonitorManager {
    fn default() -> Self {
        Self::new()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_monitor_info_default() {
        let info = MonitorInfo::default();
        assert_eq!(info.width, 1920);
        assert_eq!(info.height, 1080);
        assert_eq!(info.scale_factor, 1.0);
        assert!(!info.is_primary);
    }

    #[test]
    fn test_rotation_from_xrandr() {
        assert!(matches!(Rotation::from_xrandr("normal"), Rotation::Normal));
        assert!(matches!(Rotation::from_xrandr("left"), Rotation::Left));
        assert!(matches!(Rotation::from_xrandr("right"), Rotation::Right));
        assert!(matches!(Rotation::from_xrandr("inverted"), Rotation::Inverted));
        assert!(matches!(Rotation::from_xrandr("unknown"), Rotation::Normal));
    }

    #[test]
    fn test_monitor_config_get_config() {
        let multi_config = MultiMonitorConfig {
            all: Some(MonitorConfig {
                modules: vec!["clock".to_string(), "workspaces".to_string()],
                position: Some("top".to_string()),
                height: Some(30),
                enabled: true,
                ..Default::default()
            }),
            monitors: {
                let mut map = HashMap::new();
                map.insert(
                    "HDMI-1".to_string(),
                    MonitorConfig {
                        modules: vec!["clock".to_string()],
                        position: Some("bottom".to_string()),
                        enabled: true,
                        ..Default::default()
                    },
                );
                map
            },
            ..Default::default()
        };

        // Test default config
        let default = multi_config.get_config_for_monitor("eDP-1");
        assert_eq!(default.modules, vec!["clock", "workspaces"]);
        assert_eq!(default.position, Some("top".to_string()));
        assert_eq!(default.height, Some(30));

        // Test monitor-specific config
        let hdmi = multi_config.get_config_for_monitor("HDMI-1");
        assert_eq!(hdmi.modules, vec!["clock"]);
        assert_eq!(hdmi.position, Some("bottom".to_string()));
    }

    #[test]
    fn test_monitor_manager_new() {
        let manager = MonitorManager::new();
        assert!(manager.get_monitors().is_empty());
        assert!(manager.get_primary_monitor().is_none());
    }

    #[test]
    fn test_monitor_event_serialization() {
        let info = MonitorInfo {
            name: "DP-1".to_string(),
            width: 1920,
            height: 1080,
            is_primary: true,
            ..Default::default()
        };

        let event = MonitorEvent::Added(info);
        let json = serde_json::to_string(&event).unwrap();
        assert!(json.contains("Added"));
        assert!(json.contains("DP-1"));
    }

    #[test]
    fn test_monitor_event_variants() {
        let info = MonitorInfo::default();
        
        let added = MonitorEvent::Added(info.clone());
        let removed = MonitorEvent::Removed("test".to_string());
        let changed = MonitorEvent::Changed(info.clone());
        let primary = MonitorEvent::PrimaryChanged("DP-1".to_string());

        // Just verify they can be created without panicking
        let _ = serde_json::to_string(&added).unwrap();
        let _ = serde_json::to_string(&removed).unwrap();
        let _ = serde_json::to_string(&changed).unwrap();
        let _ = serde_json::to_string(&primary).unwrap();
    }

    #[test]
    fn test_monitor_comparison() {
        let info1 = MonitorInfo {
            name: "DP-1".to_string(),
            width: 1920,
            ..Default::default()
        };
        let info2 = MonitorInfo {
            name: "DP-1".to_string(),
            width: 1920,
            ..Default::default()
        };
        let info3 = MonitorInfo {
            name: "DP-2".to_string(),
            width: 2560,
            ..Default::default()
        };

        assert_eq!(info1, info2);
        assert_ne!(info1, info3);
    }

    #[test]
    fn test_multi_monitor_config_serialization() {
        let mut config = MultiMonitorConfig {
            hotplug_poll_interval_ms: 2000,
            ..Default::default()
        };
        
        config.all = Some(MonitorConfig {
            modules: vec!["clock".to_string()],
            position: Some("top".to_string()),
            height: Some(28),
            enabled: true,
            ..Default::default()
        });

        let json = serde_json::to_string_pretty(&config).unwrap();
        assert!(json.contains("hotplug_poll_interval_ms"));
        assert!(json.contains("monitors"));
        assert!(json.contains("all"));
    }

    #[test]
    fn test_monitor_manager_last_detection() {
        let manager = MonitorManager::new();
        // Before any detection, last_detection should be recent
        let elapsed = manager.last_detection_time();
        assert!(elapsed.as_secs() < 1);
    }

    #[test]
    fn test_detect_x11_monitors_parsing() {
        let manager = MonitorManager::new();
        // This test will use xrandr if available, otherwise skip
        if let Ok(monitors) = manager.detect_x11_monitors() {
            assert!(!monitors.is_empty());
            for monitor in monitors {
                assert!(!monitor.name.is_empty());
                assert!(monitor.width > 0);
                assert!(monitor.height > 0);
                assert!(monitor.scale_factor >= 1.0);
            }
        }
    }
}
