use tauri::{AppHandle, Emitter};
use tokio::sync::broadcast;
use tracing::{debug, error};

pub struct EventEmitter {
    sender: broadcast::Sender<serde_json::Value>,
}

impl EventEmitter {
    pub fn new() -> Self {
        let (sender, _) = broadcast::channel(100);
        EventEmitter { sender }
    }

    pub fn emit<T: serde::Serialize>(&self, app: &AppHandle, event_name: &str, data: T) {
        match serde_json::to_value(&data) {
            Ok(value) => {
                if let Err(e) = app.emit(event_name, &value) {
                    error!("Failed to emit event {}: {}", event_name, e);
                } else {
                    debug!("Emitted event: {}", event_name);
                }
                let _ = self.sender.send(value);
            }
            Err(e) => {
                error!("Failed to serialize event data: {}", e);
            }
        }
    }

    pub fn subscribe(&self) -> broadcast::Receiver<serde_json::Value> {
        self.sender.subscribe()
    }
}

impl Default for EventEmitter {
    fn default() -> Self {
        Self::new()
    }
}
