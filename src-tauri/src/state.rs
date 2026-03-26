use crate::window::monitor::MultiMonitorConfig;
use serde::{Deserialize, Serialize};
use std::collections::HashMap;
use std::sync::Mutex;

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Config {
    #[serde(default)]
    pub version: Option<String>,
    pub position: String,
    pub height: u32,
    pub monitor: String,
    pub theme: ThemeConfig,
    pub modules: Vec<ModuleConfig>,
    #[serde(default)]
    pub monitors: MultiMonitorConfig,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ThemeConfig {
    pub background: String,
    pub foreground: String,
    pub accent: String,
    pub warning: String,
    pub error: String,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ModuleConfig {
    pub r#type: String,
    pub enabled: bool,
    pub position: String,
    pub config: serde_json::Value,
}

impl Default for Config {
    fn default() -> Self {
        Config {
            version: Some("1.0".to_string()),
            position: "top".to_string(),
            height: 28,
            monitor: "all".to_string(),
            theme: ThemeConfig {
                background: "#1e1e2e".to_string(),
                foreground: "#cdd6f4".to_string(),
                accent: "#89b4fa".to_string(),
                warning: "#f9e2af".to_string(),
                error: "#f38ba8".to_string(),
            },
            modules: vec![],
            monitors: MultiMonitorConfig {
                all: Some(crate::window::monitor::MonitorConfig {
                    modules: vec![],
                    position: Some("top".to_string()),
                    height: Some(28),
                    width: None,
                    offset_x: None,
                    offset_y: None,
                    enabled: true,
                }),
                monitors: HashMap::new(),
                hotplug_poll_interval_ms: 2000,
            },
        }
    }
}

pub struct AppState {
    pub config: Mutex<Config>,
}

impl AppState {
    pub fn new() -> Self {
        AppState {
            config: Mutex::new(Config::default()),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_config_default() {
        let config = Config::default();
        assert_eq!(config.position, "top");
        assert_eq!(config.height, 28);
        assert_eq!(config.monitor, "all");
    }

    #[test]
    fn test_config_serialization() {
        let config = Config::default();
        let json = serde_json::to_string(&config).unwrap();
        assert!(json.contains("position"));
        assert!(json.contains("height"));
        assert!(json.contains("monitor"));
        assert!(json.contains("theme"));
    }

    #[test]
    fn test_config_deserialization() {
        let config = Config::default();
        let json = serde_json::to_string(&config).unwrap();
        let deserialized: Config = serde_json::from_str(&json).unwrap();

        assert_eq!(config.position, deserialized.position);
        assert_eq!(config.height, deserialized.height);
        assert_eq!(config.monitor, deserialized.monitor);
    }

    #[test]
    fn test_theme_config_default() {
        let config = Config::default();
        assert_eq!(config.theme.background, "#1e1e2e");
        assert_eq!(config.theme.foreground, "#cdd6f4");
        assert_eq!(config.theme.accent, "#89b4fa");
        assert_eq!(config.theme.warning, "#f9e2af");
        assert_eq!(config.theme.error, "#f38ba8");
    }

    #[test]
    fn test_app_state_new() {
        let app_state = AppState::new();
        let config = app_state.config.lock().unwrap();
        assert_eq!(config.position, "top");
        assert_eq!(config.height, 28);
    }

    #[test]
    fn test_module_config_creation() {
        let module = ModuleConfig {
            r#type: "clock".to_string(),
            enabled: true,
            position: "center".to_string(),
            config: serde_json::json!({"format": "HH:mm"}),
        };

        assert_eq!(module.r#type, "clock");
        assert!(module.enabled);
        assert_eq!(module.position, "center");
    }

    #[test]
    fn test_module_config_serialization() {
        let module = ModuleConfig {
            r#type: "clock".to_string(),
            enabled: true,
            position: "center".to_string(),
            config: serde_json::json!({"format": "HH:mm"}),
        };

        let json = serde_json::to_string(&module).unwrap();
        assert!(json.contains("clock"));
        assert!(json.contains("center"));
    }
}
