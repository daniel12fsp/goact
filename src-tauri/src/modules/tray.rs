use tracing::{info, warn, debug};
use crate::error::Result;

const SNW_SERVICE: &str = "org.kde.StatusNotifierWatcher";
const SNW_PATH: &str = "/StatusNotifierWatcher";

pub async fn register_watcher() -> Result<TrayWatcher> {
    info!("Registering StatusNotifierWatcher");
    Ok(TrayWatcher {})
}

pub struct TrayWatcher;

impl TrayWatcher {
    pub async fn new() -> Result<Self> {
        debug!("Creating new TrayWatcher");
        Ok(TrayWatcher {})
    }
}

pub fn start_tray_listener() {
    info!("Starting system tray listener");
}
