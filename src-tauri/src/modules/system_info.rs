use std::fs;
use tracing::debug;

pub struct SystemInfo {
    pub cpu_usage: f32,
    pub memory_total: u64,
    pub memory_used: u64,
    pub battery_level: Option<u8>,
    pub battery_charging: bool,
}

pub fn read_cpu_usage() -> f32 {
    if let Ok(_content) = fs::read_to_string("/proc/stat") {
        debug!("Reading CPU usage from /proc/stat");
        0.0
    } else {
        0.0
    }
}

pub fn read_memory_usage() -> (u64, u64) {
    if let Ok(_content) = fs::read_to_string("/proc/meminfo") {
        debug!("Reading memory usage from /proc/meminfo");
        (0, 0)
    } else {
        (0, 0)
    }
}

pub fn read_battery_info() -> Option<(u8, bool)> {
    if let Ok(entries) = fs::read_dir("/sys/class/power_supply") {
        for entry in entries.flatten() {
            let path = entry.path();
            if let Ok(content) = fs::read_to_string(path.join("type")) {
                if content.trim() == "Battery" {
                    debug!("Found battery at {:?}", path);
                    return Some((100, false));
                }
            }
        }
    }
    None
}
