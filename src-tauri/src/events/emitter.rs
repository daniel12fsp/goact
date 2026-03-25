use crate::events::types::constants::{
    CHANNEL_CAPACITY, DEFAULT_DEBOUNCE_MS, HIGH_FREQ_DEBOUNCE_MS,
};
use std::collections::HashMap;
use std::sync::{Arc, Mutex};
use std::time::{Duration, Instant};
use tauri::{AppHandle, Emitter};
use tokio::sync::broadcast;
use tracing::{debug, error, info, warn};

pub type EventPayload = serde_json::Value;

#[derive(Clone)]
pub struct EventEmitter {
    pub(crate) sender: broadcast::Sender<EventPayload>,
    debounce_map: Arc<Mutex<HashMap<String, Instant>>>,
    debounce_intervals: Arc<HashMap<String, u64>>,
    dropped_events: Arc<Mutex<Vec<DroppedEvent>>>,
    pub(crate) recovery_enabled: bool,
}

#[derive(Clone, Debug)]
pub struct DroppedEvent {
    pub event_name: String,
    pub payload: EventPayload,
    pub timestamp: Instant,
    pub retry_count: u32,
}

impl EventEmitter {
    pub fn new() -> Self {
        let (sender, _) = broadcast::channel(CHANNEL_CAPACITY);
        let mut debounce_intervals = HashMap::new();

        debounce_intervals.insert("system:info".to_string(), HIGH_FREQ_DEBOUNCE_MS);
        debounce_intervals.insert("clock:update".to_string(), DEFAULT_DEBOUNCE_MS);
        debounce_intervals.insert("battery:update".to_string(), HIGH_FREQ_DEBOUNCE_MS);

        Self {
            sender,
            debounce_map: Arc::new(Mutex::new(HashMap::new())),
            debounce_intervals: Arc::new(debounce_intervals),
            dropped_events: Arc::new(Mutex::new(Vec::new())),
            recovery_enabled: true,
        }
    }

    pub fn emit<T: serde::Serialize>(&self, app: &AppHandle, event_name: &str, data: T) {
        if self.should_debounce(event_name) {
            debug!("Event {} debounced", event_name);
            return;
        }

        match serde_json::to_value(&data) {
            Ok(value) => {
                self.send_with_recovery(app, event_name, value);
            }
            Err(e) => {
                error!("Failed to serialize event data for {}: {}", event_name, e);
            }
        }
    }

    pub fn emit_undebounced<T: serde::Serialize>(
        &self,
        app: &AppHandle,
        event_name: &str,
        data: T,
    ) {
        match serde_json::to_value(&data) {
            Ok(value) => {
                self.send_with_recovery(app, event_name, value);
            }
            Err(e) => {
                error!("Failed to serialize event data for {}: {}", event_name, e);
            }
        }
    }

    fn send_with_recovery(&self, app: &AppHandle, event_name: &str, value: EventPayload) {
        let payload = value.clone();

        match app.emit(event_name, &payload) {
            Ok(_) => {
                debug!(
                    "Emitted event: {} with payload size: {} bytes",
                    event_name,
                    payload.to_string().len()
                );

                let _ = self.sender.send(payload);

                if self.recovery_enabled {
                    self.retry_dropped_events(app);
                }
            }
            Err(e) => {
                error!("Failed to emit event {}: {}", event_name, e);

                if self.recovery_enabled {
                    self.queue_dropped_event(event_name, value);
                }
            }
        }
    }

    pub(crate) fn should_debounce(&self, event_name: &str) -> bool {
        let interval = self.debounce_intervals.get(event_name).copied();

        if let Some(interval_ms) = interval {
            let mut debounce_map = self.debounce_map.lock().unwrap();
            let now = Instant::now();

            if let Some(last_emitted) = debounce_map.get(event_name) {
                if now.duration_since(*last_emitted) < Duration::from_millis(interval_ms) {
                    return true;
                }
            }

            debounce_map.insert(event_name.to_string(), now);
        }

        false
    }

    pub(crate) fn queue_dropped_event(&self, event_name: &str, payload: EventPayload) {
        let mut dropped = self.dropped_events.lock().unwrap();

        if dropped.len() >= 100 {
            dropped.remove(0);
            warn!("Dropped events queue exceeded limit, removed oldest entry");
        }

        dropped.push(DroppedEvent {
            event_name: event_name.to_string(),
            payload,
            timestamp: Instant::now(),
            retry_count: 0,
        });

        debug!(
            "Queued dropped event: {} (queue size: {})",
            event_name,
            dropped.len()
        );
    }

    fn retry_dropped_events(&self, app: &AppHandle) {
        let mut dropped = self.dropped_events.lock().unwrap();
        let mut recovered = Vec::new();

        for (idx, event) in dropped.iter_mut().enumerate() {
            if event.retry_count >= 3 {
                warn!(
                    "Event {} exceeded max retry attempts, discarding",
                    event.event_name
                );
                recovered.push(idx);
                continue;
            }

            event.retry_count += 1;

            match app.emit(&event.event_name, &event.payload) {
                Ok(_) => {
                    info!(
                        "Recovered dropped event: {} (attempt {})",
                        event.event_name, event.retry_count
                    );
                    recovered.push(idx);
                }
                Err(e) => {
                    debug!(
                        "Retry {} failed for event {}: {}",
                        event.retry_count, event.event_name, e
                    );
                }
            }
        }

        for idx in recovered.iter().rev() {
            dropped.remove(*idx);
        }
    }

    pub fn subscribe(&self) -> broadcast::Receiver<EventPayload> {
        self.sender.subscribe()
    }

    pub fn get_dropped_count(&self) -> usize {
        self.dropped_events.lock().unwrap().len()
    }

    pub fn clear_dropped_events(&self) {
        self.dropped_events.lock().unwrap().clear();
    }

    pub fn set_debounce_interval(&mut self, event_name: impl Into<String>, interval_ms: u64) {
        let mut intervals = HashMap::clone(&*self.debounce_intervals);
        intervals.insert(event_name.into(), interval_ms);
        self.debounce_intervals = Arc::new(intervals);
    }

    pub fn set_recovery_enabled(&mut self, enabled: bool) {
        self.recovery_enabled = enabled;
    }
}

impl Default for EventEmitter {
    fn default() -> Self {
        Self::new()
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use serde_json::json;
    use std::thread;

    #[test]
    fn test_event_emitter_creation() {
        let emitter = EventEmitter::new();
        assert_eq!(emitter.get_dropped_count(), 0);
    }

    #[test]
    fn test_subscribe_receives_events() {
        let emitter = EventEmitter::new();
        let mut receiver = emitter.subscribe();

        // Send via broadcast channel directly
        let _ = emitter.sender.send(json!({"test": "data"}));

        let received = receiver.try_recv();
        assert!(received.is_ok());
        assert_eq!(received.unwrap(), json!({"test": "data"}));
    }

    #[test]
    fn test_multiple_subscribers() {
        let emitter = EventEmitter::new();
        let mut rx1 = emitter.subscribe();
        let mut rx2 = emitter.subscribe();

        let _ = emitter.sender.send(json!({"event": "test"}));

        assert!(rx1.try_recv().is_ok());
        assert!(rx2.try_recv().is_ok());
    }

    #[test]
    fn test_debounce_logic() {
        let emitter = EventEmitter::new();

        let event_name = "system:info";
        assert!(!emitter.should_debounce(event_name));
        assert!(emitter.should_debounce(event_name));

        thread::sleep(Duration::from_millis(150));
        assert!(!emitter.should_debounce(event_name));
    }

    #[test]
    fn test_dropped_event_queue() {
        let emitter = EventEmitter::new();

        emitter.queue_dropped_event("test:event", json!({"data": 1}));
        emitter.queue_dropped_event("test:event", json!({"data": 2}));

        assert_eq!(emitter.get_dropped_count(), 2);

        emitter.clear_dropped_events();
        assert_eq!(emitter.get_dropped_count(), 0);
    }

    #[test]
    fn test_debounce_config() {
        let mut emitter = EventEmitter::new();

        emitter.set_debounce_interval("custom:event", 500);

        assert!(!emitter.should_debounce("custom:event"));
        assert!(emitter.should_debounce("custom:event"));

        thread::sleep(Duration::from_millis(550));
        assert!(!emitter.should_debounce("custom:event"));
    }

    #[test]
    fn test_sender_public_access() {
        let emitter = EventEmitter::new();
        let mut rx = emitter.subscribe();

        // The sender is pub(crate), so we need to test via subscribe/send
        let payload = json!({"direct": "send"});
        let _ = emitter.sender.send(payload.clone());

        let received = rx.try_recv();
        assert!(received.is_ok());
        assert_eq!(received.unwrap(), payload);
    }

    #[test]
    fn test_recovery_toggle() {
        let mut emitter = EventEmitter::new();

        assert!(emitter.recovery_enabled);
        emitter.set_recovery_enabled(false);
        assert!(!emitter.recovery_enabled);
        emitter.set_recovery_enabled(true);
        assert!(emitter.recovery_enabled);
    }
}
