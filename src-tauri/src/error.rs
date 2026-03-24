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
}

pub type Result<T> = std::result::Result<T, MyBarError>;
