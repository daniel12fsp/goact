use crate::error::Result;
use crate::state::Config;
use notify::{Config, Event, RecommendedWatcher, RecursiveMode, Watcher};
use std::fs;
use std::path::PathBuf;
use std::sync::mpsc::channel;
use std::thread;
use std::time::Duration;
use tracing::{debug, error, info, warn};

pub const CONFIG_VERSION: &str = "1.0";

pub fn get_config_path() -> PathBuf {
    dirs::config_dir()
        .unwrap_or_else(|| PathBuf::from("~/.config"))
        .join("mybar")
        .join("config.json")
}

pub fn get_config_backup_path() -> PathBuf {
    dirs::config_dir()
        .unwrap_or_else(|| PathBuf::from("~/.config"))
        .join("mybar")
        .join(format!(
            "config.json.backup.{}",
            chrono::Local::now().timestamp()
        ))
}

pub fn load_config() -> Result<Config> {
    let path = get_config_path();

    if !path.exists() {
        tracing::info!("Config file not found, using defaults");
        let default_config = Config::default();
        // Save default config
        let _ = save_config(&default_config);
        return Ok(default_config);
    }

    let content = fs::read_to_string(&path)?;

    // Try to parse config
    let mut config: Config = match serde_json::from_str(&content) {
        Ok(c) => c,
        Err(e) => {
            warn!("Failed to parse config: {}. Using defaults.", e);
            return Ok(Config::default());
        }
    };

    // Check and migrate if needed
    config = migrate_config_if_needed(config)?;

    Ok(config)
}

pub fn save_config(config: &Config) -> Result<()> {
    let path = get_config_path();

    if let Some(parent) = path.parent() {
        fs::create_dir_all(parent)?;
    }

    let content = serde_json::to_string_pretty(config)?;
    fs::write(&path, content)?;

    tracing::info!("Config saved to {:?}", path);
    Ok(())
}

/// Migrate config from old versions to current version
fn migrate_config_if_needed(mut config: Config) -> Result<Config> {
    let current_version = CONFIG_VERSION.parse::<f64>().unwrap_or(1.0);
    let config_version = config
        .version
        .as_deref()
        .unwrap_or("0.0")
        .parse::<f64>()
        .unwrap_or(0.0);

    if config_version >= current_version {
        return Ok(config);
    }

    info!(
        "Migrating config from version {} to {}",
        config_version, current_version
    );

    // Backup old config
    let backup_path = get_config_backup_path();
    if let Err(e) = fs::copy(get_config_path(), &backup_path) {
        warn!("Failed to backup old config: {}", e);
    } else {
        info!("Backed up old config to {:?}", backup_path);
    }

    // Migration logic for version 0.x -> 1.0
    if config_version < 1.0 {
        // Set default values for new fields
        if config.monitors.monitors.is_empty() {
            // Ensure monitors config exists
            info!("Initializing monitors configuration");
        }
    }

    // Update version
    config.version = Some(CONFIG_VERSION.to_string());

    // Save migrated config
    save_config(&config)?;
    info!("Config migrated successfully");

    Ok(config)
}

/// Start watching config file for changes
pub fn start_config_watcher<F>(on_change: F) -> Result<()>
where
    F: Fn() + Send + 'static,
{
    let config_path = get_config_path();
    let parent_dir = config_path.parent().ok_or_else(|| {
        std::io::Error::new(std::io::ErrorKind::InvalidData, "Invalid config path")
    })?;

    thread::spawn(move || {
        let (tx, rx) = channel();

        let mut watcher: RecommendedWatcher = match Watcher::new(
            tx,
            Config::default().with_poll_interval(Duration::from_millis(500)),
        ) {
            Ok(w) => w,
            Err(e) => {
                error!("Failed to create config watcher: {}", e);
                return;
            }
        };

        if let Err(e) = watcher.watch(parent_dir, RecursiveMode::NonRecursive) {
            error!("Failed to watch config directory: {}", e);
            return;
        }

        info!("Config watcher started for {:?}", parent_dir);

        loop {
            match rx.recv() {
                Ok(Ok(Event { paths, kind, .. })) => {
                    // Check if our config file was modified
                    if paths.iter().any(|p| p.ends_with("config.json")) {
                        if kind.is_modify() || kind.is_create() {
                            debug!("Config file changed, triggering reload");
                            // Debounce: wait 100ms to avoid triggering on incomplete writes
                            thread::sleep(Duration::from_millis(100));
                            on_change();
                        }
                    }
                }
                Ok(Err(e)) => {
                    error!("Config watch error: {:?}", e);
                }
                Err(e) => {
                    error!("Config watcher channel error: {:?}", e);
                    break;
                }
            }
        }
    });

    Ok(())
}

/// Validate config and return detailed error message
pub fn validate_config(content: &str) -> Result<Config, String> {
    let config: Config = serde_json::from_str(content).map_err(|e| {
        format!(
            "Invalid JSON: {} at line {} column {}",
            e,
            e.line(),
            e.column()
        )
    })?;

    // Additional validation
    if config.height < 10 || config.height > 100 {
        return Err("height must be between 10 and 100".to_string());
    }

    Ok(config)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_config_path() {
        let path = get_config_path();
        assert!(path.file_name().unwrap() == "config.json");
    }

    #[test]
    fn test_migrate_config_version() {
        // Create old config
        let mut old_config = Config::default();
        old_config.version = Some("0.5".to_string());

        // Migrate should update version
        let migrated = migrate_config_if_needed(old_config).unwrap();
        assert_eq!(migrated.version, Some(CONFIG_VERSION.to_string()));
    }

    #[test]
    fn test_validate_config_valid() {
        let valid_json = r#"{"height": 28, "position": "top", "modules": []}"#;
        assert!(validate_config(valid_json).is_ok());
    }

    #[test]
    fn test_validate_config_invalid_height() {
        let invalid_json = r#"{"height": 5, "position": "top", "modules": []}"#;
        assert!(validate_config(invalid_json).is_err());
    }

    #[test]
    fn test_validate_config_invalid_json() {
        let invalid_json = r#"{"height": }"#;
        assert!(validate_config(invalid_json).is_err());
    }
}
