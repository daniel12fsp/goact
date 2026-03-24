#[cfg(test)]
mod tests {
    use crate::config::{load_config, save_config, Config};
    use std::fs;
    use tempfile::tempdir;

    #[test]
    fn test_default_config() {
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
    }
}
