use serde::{Deserialize, Serialize};
use std::time::{SystemTime, UNIX_EPOCH};

pub trait EventPayload: Clone + Serialize + Send + Sync + 'static {}
impl<T: Clone + Serialize + Send + Sync + 'static> EventPayload for T {}

#[derive(Clone, Debug, Serialize, Deserialize)]
pub struct SystemEvent<T: EventPayload> {
    pub timestamp: u64,
    pub module: String,
    pub event_id: String,
    pub data: T,
}

impl<T: EventPayload> SystemEvent<T> {
    pub fn new(module: impl Into<String>, data: T) -> Self {
        let timestamp = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .unwrap_or_default()
            .as_millis() as u64;
        let event_id = format!("{}-{}", timestamp, uuid::Uuid::new_v4());

        Self {
            timestamp,
            module: module.into(),
            event_id,
            data,
        }
    }
}

#[derive(Clone, Debug, Serialize, Deserialize)]
#[serde(tag = "event_type", content = "payload")]
pub enum EventType {
    WorkspaceUpdate(WorkspaceData),
    TimeUpdate(TimeData),
    SystemInfo(SystemInfoData),
    TrayUpdate(TrayData),
    BatteryUpdate(BatteryData),
    Error(ErrorData),
}

#[derive(Clone, Debug, Serialize, Deserialize)]
pub struct WorkspaceData {
    pub id: i32,
    pub name: String,
    pub num: Option<i32>,
    pub is_active: bool,
    pub is_urgent: bool,
    pub is_focused: bool,
    pub output: String,
    pub window_count: i32,
}

#[derive(Clone, Debug, Serialize, Deserialize)]
pub struct TimeData {
    pub time: String,
    pub timezone: String,
    pub format: String,
}

#[derive(Clone, Debug, Serialize, Deserialize)]
pub struct SystemInfoData {
    pub cpu_usage: f32,
    pub memory_total: u64,
    pub memory_used: u64,
    pub memory_usage_percent: f32,
}

#[derive(Clone, Debug, Serialize, Deserialize)]
pub struct TrayData {
    pub items: Vec<TrayItem>,
}

#[derive(Clone, Debug, Serialize, Deserialize)]
pub struct TrayItem {
    pub id: String,
    pub service: String,
    pub object_path: String,
    pub icon_name: String,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub icon_pixmap: Option<Vec<u8>>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub tooltip: Option<String>,
    pub status: String,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub menu_path: Option<String>,
}

#[derive(Clone, Debug, Serialize, Deserialize)]
pub struct BatteryData {
    pub level: u8,
    pub charging: bool,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub time_remaining: Option<u32>,
}

#[derive(Clone, Debug, Serialize, Deserialize)]
pub struct ErrorData {
    pub module: String,
    pub message: String,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub details: Option<String>,
    pub recoverable: bool,
}

#[derive(Clone, Debug, Serialize, Deserialize)]
pub struct DebounceConfig {
    pub event_name: String,
    pub interval_ms: u64,
}

pub mod constants {
    pub const CHANNEL_CAPACITY: usize = 256;
    pub const DEFAULT_DEBOUNCE_MS: u64 = 50;
    pub const HIGH_FREQ_DEBOUNCE_MS: u64 = 100;

    pub const EVENT_WORKSPACE_UPDATE: &str = "workspace:update";
    pub const EVENT_TIME_UPDATE: &str = "clock:update";
    pub const EVENT_SYSTEM_INFO: &str = "system:info";
    pub const EVENT_TRAY_UPDATE: &str = "tray:update";
    pub const EVENT_BATTERY_UPDATE: &str = "battery:update";
    pub const EVENT_ERROR: &str = "module:error";
}
