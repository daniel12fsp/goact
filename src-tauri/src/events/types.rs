use chrono::{DateTime, Utc};
use serde::Serialize;

#[derive(Clone, Serialize)]
pub struct SystemEvent<T> {
    pub timestamp: u64,
    pub module: String,
    pub data: T,
}

#[derive(Clone, Serialize)]
#[serde(tag = "type")]
pub enum EventType {
    WorkspaceUpdate(WorkspaceData),
    TimeUpdate(TimeData),
    SystemInfo(SystemInfoData),
    TrayUpdate(TrayData),
    BatteryUpdate(BatteryData),
    Error { module: String, message: String },
}

#[derive(Clone, Serialize)]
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

#[derive(Clone, Serialize)]
pub struct TimeData {
    pub time: String,
    pub timezone: String,
    pub format: String,
}

#[derive(Clone, Serialize)]
pub struct SystemInfoData {
    pub cpu_usage: f32,
    pub memory_total: u64,
    pub memory_used: u64,
    pub memory_usage_percent: f32,
}

#[derive(Clone, Serialize)]
pub struct TrayData {
    pub items: Vec<TrayItem>,
}

#[derive(Clone, Serialize)]
pub struct TrayItem {
    pub id: String,
    pub service: String,
    pub object_path: String,
    pub icon_name: String,
    pub icon_pixmap: Option<Vec<u8>>,
    pub tooltip: Option<String>,
    pub status: String,
    pub menu_path: Option<String>,
}

#[derive(Clone, Serialize)]
pub struct BatteryData {
    pub level: u8,
    pub charging: bool,
    pub time_remaining: Option<u32>,
}
