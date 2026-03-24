use serde::{Deserialize, Serialize};
use std::sync::Mutex;

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Config {
    pub position: String,
    pub height: u32,
    pub monitor: String,
    pub theme: ThemeConfig,
    pub modules: Vec<ModuleConfig>,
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
