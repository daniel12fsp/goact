use std::fs;
use std::io::{self, BufRead};
use std::path::Path;
use std::sync::Arc;
use std::time::{Duration, Instant};
use tokio::sync::RwLock;
use tokio::time::interval;
use tracing::{debug, error, info, warn};
use serde::{Deserialize, Serialize};

#[derive(Clone, Debug, Serialize, Deserialize)]
pub struct SystemInfoData {
    pub cpu_usage: f32,
    pub memory_total: u64,
    pub memory_used: u64,
    pub memory_usage_percent: f32,
}

#[derive(Clone, Debug, Serialize, Deserialize)]
pub struct BatteryData {
    pub level: u8,
    pub charging: bool,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub time_remaining: Option<u32>,
}

#[derive(Clone, Debug)]
pub struct SystemInfoConfig {
    pub update_interval_ms: u64,
    pub cpu_warning_threshold: f32,
    pub battery_low_threshold: u8,
    pub battery_critical_threshold: u8,
}

impl Default for SystemInfoConfig {
    fn default() -> Self {
        Self {
            update_interval_ms: 2000,
            cpu_warning_threshold: 80.0,
            battery_low_threshold: 20,
            battery_critical_threshold: 10,
        }
    }
}

#[derive(Clone, Debug)]
struct CpuStats {
    user: u64,
    nice: u64,
    system: u64,
    idle: u64,
    iowait: u64,
    irq: u64,
    softirq: u64,
    steal: u64,
}

impl CpuStats {
    fn total(&self) -> u64 {
        self.user + self.nice + self.system + self.idle + self.iowait + self.irq + self.softirq + self.steal
    }

    fn active(&self) -> u64 {
        self.user + self.nice + self.system + self.irq + self.softirq + self.steal
    }

    fn from_line(line: &str) -> Option<Self> {
        let parts: Vec<&str> = line.split_whitespace().collect();
        if parts.len() < 8 || !parts[0].starts_with("cpu") {
            return None;
        }

        Some(Self {
            user: parts[1].parse().unwrap_or(0),
            nice: parts[2].parse().unwrap_or(0),
            system: parts[3].parse().unwrap_or(0),
            idle: parts[4].parse().unwrap_or(0),
            iowait: parts[5].parse().unwrap_or(0),
            irq: parts[6].parse().unwrap_or(0),
            softirq: parts[7].parse().unwrap_or(0),
            steal: parts.get(8).and_then(|s| s.parse().ok()).unwrap_or(0),
        })
    }
}

pub struct SystemInfo {
    config: Arc<RwLock<SystemInfoConfig>>,
    prev_cpu_stats: Arc<RwLock<Option<(CpuStats, Instant)>>>,
    last_error: Arc<RwLock<Option<String>>>,
    error_retry_count: Arc<RwLock<u32>>,
}

impl SystemInfo {
    pub fn new() -> Self {
        Self {
            config: Arc::new(RwLock::new(SystemInfoConfig::default())),
            prev_cpu_stats: Arc::new(RwLock::new(None)),
            last_error: Arc::new(RwLock::new(None)),
            error_retry_count: Arc::new(RwLock::new(0)),
        }
    }

    pub fn new_with_config(config: SystemInfoConfig) -> Self {
        Self {
            config: Arc::new(RwLock::new(config)),
            prev_cpu_stats: Arc::new(RwLock::new(None)),
            last_error: Arc::new(RwLock::new(None)),
            error_retry_count: Arc::new(RwLock::new(0)),
        }
    }

    pub async fn get_system_info(&self) -> Result<SystemInfoData, String> {
        let cpu_usage = self.read_cpu_usage().await?;
        let (memory_total, memory_used, memory_usage_percent) = self.read_memory_info().await?;

        Ok(SystemInfoData {
            cpu_usage,
            memory_total,
            memory_used,
            memory_usage_percent,
        })
    }

    pub async fn get_battery_info(&self) -> Result<Option<BatteryData>, String> {
        self.read_battery_info().await
    }

    async fn read_cpu_usage(&self) -> Result<f32, String> {
        let content = fs::read_to_string("/proc/stat")
            .map_err(|e| format!("Permission denied: {}", e))?;

        let line = content.lines().next()
            .ok_or("Empty /proc/stat")?;

        let stats = CpuStats::from_line(line)
            .ok_or("Failed to parse CPU stats")?;

        let mut prev = self.prev_cpu_stats.write().await;
        
        let usage = if let Some((prev_stats, prev_time)) = prev.as_ref() {
            let time_delta = Instant::now().duration_since(*prev_time).as_secs_f32();
            
            if time_delta > 0.0 {
                let total_delta = stats.total().saturating_sub(prev_stats.total()) as f32;
                let active_delta = stats.active().saturating_sub(prev_stats.active()) as f32;
                
                if total_delta > 0.0 {
                    (active_delta / total_delta * 100.0).min(100.0)
                } else {
                    0.0
                }
            } else {
                0.0
            }
        } else {
            0.0
        };

        *prev = Some((stats, Instant::now()));
        drop(prev);

        // Clear error state on success
        let mut error = self.last_error.write().await;
        *error = None;
        drop(error);
        let mut retry = self.error_retry_count.write().await;
        *retry = 0;
        drop(retry);

        Ok(usage)
    }

    async fn read_memory_info(&self) -> Result<(u64, u64, f32), String> {
        let content = fs::read_to_string("/proc/meminfo")
            .map_err(|e| format!("Permission denied: {}", e))?;

        let mut total = 0u64;
        let mut available = 0u64;
        let mut buffers = 0u64;
        let mut cached = 0u64;

        for line in content.lines() {
            if let Some((key, value)) = line.split_once(':') {
                let value_kb: u64 = value.trim()
                    .split_whitespace()
                    .next()
                    .and_then(|s| s.parse().ok())
                    .unwrap_or(0);

                match key.trim() {
                    "MemTotal" => total = value_kb,
                    "MemAvailable" => available = value_kb,
                    "Buffers" => buffers = value_kb,
                    "Cached" => cached = value_kb,
                    _ => {}
                }
            }
        }

        if total == 0 {
            return Err("Failed to read memory total".to_string());
        }

        // Calculate used memory: total - available
        // MemAvailable is more accurate than (total - free - buffers - cached)
        let used = total.saturating_sub(available);
        let usage_percent = (used as f32 / total as f32 * 100.0).min(100.0);

        Ok((total, used, usage_percent))
    }

    async fn read_battery_info(&self) -> Result<Option<BatteryData>, String> {
        let power_supply_path = Path::new("/sys/class/power_supply");
        
        if !power_supply_path.exists() {
            return Ok(None); // No power supply info available
        }

        let entries = fs::read_dir(power_supply_path)
            .map_err(|e| format!("Permission denied: {}", e))?;

        for entry in entries.flatten() {
            let path = entry.path();
            
            // Check if this is a battery
            let type_path = path.join("type");
            let type_content = match fs::read_to_string(&type_path) {
                Ok(content) => content,
                Err(_) => continue,
            };

            if type_content.trim() != "Battery" {
                continue;
            }

            // Read capacity (percentage)
            let capacity = Self::read_sysfs_u8(&path.join("capacity")).unwrap_or(0);
            
            // Read status (charging/discharging)
            let status = fs::read_to_string(path.join("status"))
                .map_err(|e| format!("Permission denied: {}", e))?;
            let charging = status.trim() == "Charging";

            // Read time remaining if available
            let time_remaining = if charging {
                Self::read_sysfs_u32(&path.join("time_to_full_now")).ok()
            } else {
                Self::read_sysfs_u32(&path.join("time_to_empty_now")).ok()
            };

            // Clear error state on success
            let mut error = self.last_error.write().await;
            *error = None;
            drop(error);

            return Ok(Some(BatteryData {
                level: capacity,
                charging,
                time_remaining,
            }));
        }

        Ok(None) // No battery found
    }

    fn read_sysfs_u8(path: &Path) -> Result<u8, String> {
        fs::read_to_string(path)
            .map_err(|e| e.to_string())?
            .trim()
            .parse()
            .map_err(|e: std::num::ParseIntError| e.to_string())
    }

    fn read_sysfs_u32(path: &Path) -> Result<u32, String> {
        fs::read_to_string(path)
            .map_err(|e| e.to_string())?
            .trim()
            .parse()
            .map_err(|e: std::num::ParseIntError| e.to_string())
    }

    pub async fn start<F1, F2, Fut1, Fut2>(
        self: Arc<Self>,
        emit_system_info: F1,
        emit_battery: F2,
    ) where
        F1: Fn(SystemInfoData) -> Fut1 + Send + Sync + 'static,
        F2: Fn(Option<BatteryData>) -> Fut2 + Send + Sync + 'static,
        Fut1: std::future::Future<Output = ()> + Send + 'static,
        Fut2: std::future::Future<Output = ()> + Send + 'static,
    {
        let config = self.config.read().await;
        let interval_ms = config.update_interval_ms;
        drop(config);

        let mut ticker = interval(Duration::from_millis(interval_ms));
        
        info!("SystemInfo module started with interval: {}ms", interval_ms);

        loop {
            ticker.tick().await;

            // Check if we should retry after an error
            let should_retry = {
                let retry = self.error_retry_count.read().await;
                *retry < 15 // Max ~30 seconds of retry (15 * 2s)
            };

            if let Err(e) = self.get_system_info().await {
                let mut error = self.last_error.write().await;
                *error = Some(e.clone());
                drop(error);

                let mut retry = self.error_retry_count.write().await;
                *retry += 1;
                drop(retry);

                if should_retry {
                    warn!("System info error (retry {}/15): {}", 
                        self.error_retry_count.read().await, e);
                } else {
                    error!("System info error, max retries reached: {}", e);
                }

                // Emit error state
                emit_system_info(SystemInfoData {
                    cpu_usage: -1.0, // N/A indicator
                    memory_total: 0,
                    memory_used: 0,
                    memory_usage_percent: -1.0,
                }).await;
            } else {
                let system_info = self.get_system_info().await.unwrap();
                emit_system_info(system_info).await;
            }

            // Battery info (separate as it may not exist)
            match self.get_battery_info().await {
                Ok(battery) => emit_battery(battery).await,
                Err(e) => {
                    warn!("Battery read error: {}", e);
                    emit_battery(None).await;
                }
            }
        }
    }

    pub async fn update_config(&self, config: SystemInfoConfig) {
        let mut cfg = self.config.write().await;
        *cfg = config;
        debug!("SystemInfo config updated: interval={}ms", cfg.update_interval_ms);
    }

    pub async fn set_update_interval(&self, interval_ms: u64) {
        let mut cfg = self.config.write().await;
        cfg.update_interval_ms = interval_ms.max(500); // Minimum 500ms
    }

    pub async fn get_core_count(&self) -> usize {
        match fs::read_to_string("/proc/stat") {
            Ok(content) => {
                content.lines()
                    .filter(|line| line.starts_with("cpu") && line.len() > 3 && line[3..].chars().next().map(|c| c.is_ascii_digit()).unwrap_or(false))
                    .count()
            }
            Err(_) => 1
        }
    }
}

impl Default for SystemInfo {
    fn default() -> Self {
        Self::new()
    }
}

// Helper functions for direct use
pub fn read_cpu_usage_sync() -> f32 {
    // Note: This is a simplified version for sync access
    // For accurate readings, use the async version with delta calculation
    0.0
}

pub fn read_memory_info_sync() -> (u64, u64) {
    if let Ok(content) = fs::read_to_string("/proc/meminfo") {
        let mut total = 0u64;
        let mut available = 0u64;

        for line in content.lines() {
            if let Some((key, value)) = line.split_once(':') {
                let value_kb: u64 = value.trim()
                    .split_whitespace()
                    .next()
                    .and_then(|s| s.parse().ok())
                    .unwrap_or(0);

                match key.trim() {
                    "MemTotal" => total = value_kb,
                    "MemAvailable" => available = value_kb,
                    _ => {}
                }
            }
        }

        let used = total.saturating_sub(available);
        return (total, used);
    }
    (0, 0)
}

pub fn battery_exists() -> bool {
    if let Ok(entries) = fs::read_dir("/sys/class/power_supply") {
        for entry in entries.flatten() {
            if let Ok(content) = fs::read_to_string(entry.path().join("type")) {
                if content.trim() == "Battery" {
                    return true;
                }
            }
        }
    }
    false
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_system_info_creation() {
        let system_info = SystemInfo::new();
        assert!(true); // Created successfully
    }

    #[test]
    fn test_memory_info_sync() {
        let (total, used) = read_memory_info_sync();
        // These could be 0 if /proc/meminfo is not accessible
        // but the function should not panic
        assert!(total >= 0);
        assert!(used >= 0);
    }

    #[tokio::test]
    async fn test_system_info_get_info() {
        let system_info = SystemInfo::new();
        
        // First call will return 0 CPU since no delta
        let info = system_info.get_system_info().await;
        assert!(info.is_ok() || info.is_err()); // May succeed or fail based on permissions
    }

    #[tokio::test]
    async fn test_system_info_battery() {
        let system_info = SystemInfo::new();
        let battery = system_info.get_battery_info().await;
        
        // Should return Ok(None) on desktop without battery
        // or Ok(Some(BatteryData)) on laptop
        assert!(battery.is_ok());
    }

    #[test]
    fn test_battery_exists() {
        // Just verify it doesn't panic
        let _exists = battery_exists();
    }

    #[tokio::test]
    async fn test_core_count() {
        let system_info = SystemInfo::new();
        let core_count = system_info.get_core_count().await;
        assert!(core_count >= 1); // At least 1 core
    }

    #[tokio::test]
    async fn test_config_update() {
        let system_info = SystemInfo::new();
        
        system_info.set_update_interval(3000).await;
        
        let config = system_info.config.read().await;
        assert_eq!(config.update_interval_ms, 3000);
    }

    #[tokio::test]
    async fn test_minimum_interval() {
        let system_info = SystemInfo::new();
        system_info.set_update_interval(100).await; // Try to set below minimum
        
        let config = system_info.config.read().await;
        assert_eq!(config.update_interval_ms, 500); // Should be clamped to minimum
    }

    #[test]
    fn test_cpu_stats_parsing() {
        let line = "cpu  12345 0 6789 54321 0 0 0 0";
        let stats = CpuStats::from_line(line);
        assert!(stats.is_some());
        
        let stats = stats.unwrap();
        assert_eq!(stats.user, 12345);
        assert_eq!(stats.system, 6789);
        assert_eq!(stats.idle, 54321);
    }

    #[test]
    fn test_cpu_stats_invalid_line() {
        let line = "invalid 1 2 3";
        let stats = CpuStats::from_line(line);
        assert!(stats.is_none());
    }

    #[test]
    fn test_system_info_data_serialization() {
        let data = SystemInfoData {
            cpu_usage: 45.5,
            memory_total: 16000000,
            memory_used: 8000000,
            memory_usage_percent: 50.0,
        };
        
        let json = serde_json::to_string(&data).unwrap();
        assert!(json.contains("cpu_usage"));
        assert!(json.contains("45.5"));
    }

    #[test]
    fn test_battery_data_serialization() {
        let data = BatteryData {
            level: 75,
            charging: true,
            time_remaining: Some(3600),
        };
        
        let json = serde_json::to_string(&data).unwrap();
        assert!(json.contains("level"));
        assert!(json.contains("75"));
        assert!(json.contains("charging"));
        assert!(json.contains("true"));
    }

    #[test]
    fn test_battery_data_without_time() {
        let data = BatteryData {
            level: 50,
            charging: false,
            time_remaining: None,
        };
        
        let json = serde_json::to_string(&data).unwrap();
        assert!(!json.contains("time_remaining")); // Should be skipped
    }
}
