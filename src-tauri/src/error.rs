use thiserror::Error;

#[derive(Debug, Error)]
pub enum MyBarError {
    #[error("Platform not supported: {0}")]
    PlatformUnsupported(String),

    #[error("IPC socket not found at {path}")]
    IpcSocketNotFound { path: String },

    #[error("D-Bus error: {source}")]
    DbusError {
        #[from]
        source: zbus::Error,
    },

    #[error("Config validation failed: {0}")]
    ConfigInvalid(String),

    #[error("Module {module} failed: {reason}")]
    ModuleFailed { module: String, reason: String },

    #[error("Resource unavailable: {resource}")]
    ResourceUnavailable { resource: String },

    #[error("IO error: {0}")]
    Io(#[from] std::io::Error),

    #[error("JSON error: {0}")]
    Json(#[from] serde_json::Error),

    #[error("X11 error: {0}")]
    X11Error(String),

    #[error("Wayland error: {0}")]
    WaylandError(String),

    #[error("Dock error: {0}")]
    DockError(String),

    #[error("Invalid dock position: {0}")]
    InvalidDockPosition(String),

    #[error("Monitor error: {0}")]
    MonitorError(String),
}

pub type Result<T> = std::result::Result<T, MyBarError>;

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_error_display() {
        let err = MyBarError::PlatformUnsupported("Unknown".to_string());
        assert!(err.to_string().contains("Platform not supported"));

        let err = MyBarError::ConfigInvalid("missing field".to_string());
        assert!(err.to_string().contains("Config validation failed"));
    }

    #[test]
    fn test_module_error() {
        let err = MyBarError::ModuleFailed {
            module: "clock".to_string(),
            reason: "failed to initialize".to_string(),
        };
        assert!(err.to_string().contains("clock"));
    }

    #[test]
    fn test_io_error_conversion() {
        let io_err = std::io::Error::new(std::io::ErrorKind::NotFound, "file not found");
        let err: MyBarError = io_err.into();
        assert!(matches!(err, MyBarError::Io(_)));
    }

    #[test]
    fn test_json_error_conversion() {
        let json_err = serde_json::from_str::<serde_json::Value>("invalid json").unwrap_err();
        let err: MyBarError = json_err.into();
        assert!(matches!(err, MyBarError::Json(_)));
    }
}
