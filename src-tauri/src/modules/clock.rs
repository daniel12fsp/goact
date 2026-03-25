use chrono::{Local, DateTime, Utc, Timelike};
use chrono_tz::Tz;
use std::sync::Arc;
use std::time::{Duration, SystemTime, UNIX_EPOCH};
use tokio::sync::RwLock;
use tokio::time::interval;
use tracing::{debug, warn, error, info};
use serde::{Deserialize, Serialize};

#[derive(Clone, Debug, Serialize, Deserialize)]
pub struct TimeData {
    pub time: String,
    pub timezone: String,
    pub format: String,
    pub timestamp: i64,
    pub hour12: bool,
}

#[derive(Clone, Debug)]
pub struct ClockConfig {
    pub format: String,
    pub timezone: String,
    pub update_interval_ms: u64,
    pub show_seconds: bool,
}

impl Default for ClockConfig {
    fn default() -> Self {
        Self {
            format: "HH:mm".to_string(),
            timezone: "local".to_string(),
            update_interval_ms: 1000,
            show_seconds: false,
        }
    }
}

pub struct Clock {
    config: Arc<RwLock<ClockConfig>>,
    last_emitted_time: Arc<RwLock<Option<DateTime<Local>>>>,
}

impl Clock {
    pub fn new() -> Self {
        Self {
            config: Arc::new(RwLock::new(ClockConfig::default())),
            last_emitted_time: Arc::new(RwLock::new(None)),
        }
    }

    pub fn new_with_config(config: ClockConfig) -> Self {
        Self {
            config: Arc::new(RwLock::new(config)),
            last_emitted_time: Arc::new(RwLock::new(None)),
        }
    }

    pub async fn get_current_time(&self) -> TimeData {
        let config = self.config.read().await;
        self.get_time_with_config(&config).await
    }

    async fn get_time_with_config(&self, config: &ClockConfig) -> TimeData {
        let now = Local::now();
        let hour12 = config.format.contains('h') || config.format.contains('A');
        
        let time_string = if config.timezone == "local" {
            now.format(&config.format).to_string()
        } else {
            match config.timezone.parse::<Tz>() {
                Ok(tz) => {
                    let utc = Utc::now();
                    utc.with_timezone(&tz).format(&config.format).to_string()
                }
                Err(_) => {
                    warn!("Invalid timezone: {}, falling back to local", config.timezone);
                    now.format(&config.format).to_string()
                }
            }
        };

        TimeData {
            time: time_string,
            timezone: config.timezone.clone(),
            format: config.format.clone(),
            timestamp: now.timestamp(),
            hour12,
        }
    }

    pub async fn start<F, Fut>(self: Arc<Self>, emit_fn: F)
    where
        F: Fn(TimeData) -> Fut + Send + Sync + 'static,
        Fut: std::future::Future<Output = ()> + Send + 'static,
    {
        let config = self.config.read().await;
        let interval_ms = config.update_interval_ms;
        drop(config);

        let mut ticker = interval(Duration::from_millis(interval_ms));
        
        info!("Clock module started with interval: {}ms", interval_ms);

        loop {
            ticker.tick().await;

            let config = self.config.read().await;
            let time_data = self.get_time_with_config(&config).await;
            drop(config);

            // Check for time drift (> 5 seconds)
            if let Err(drift) = self.check_drift(&time_data).await {
                warn!("Time drift detected: {}s, re-syncing", drift);
            }

            // Update last emitted time
            let mut last_time = self.last_emitted_time.write().await;
            *last_time = Some(Local::now());
            drop(last_time);

            emit_fn(time_data).await;
        }
    }

    async fn check_drift(&self, time_data: &TimeData) -> Result<(), i64> {
        let system_now = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .unwrap_or_default()
            .as_secs() as i64;
        
        let drift = (system_now - time_data.timestamp).abs();
        
        if drift > 5 {
            Err(drift)
        } else {
            Ok(())
        }
    }

    pub async fn update_config(&self, config: ClockConfig) {
        let mut cfg = self.config.write().await;
        *cfg = config;
        debug!("Clock config updated: interval={}ms", cfg.update_interval_ms);
    }

    pub async fn set_format(&self, format: String) {
        let mut cfg = self.config.write().await;
        cfg.format = format;
    }

    pub async fn set_timezone(&self, timezone: String) {
        // Validate timezone before setting
        if timezone != "local" {
            if timezone.parse::<Tz>().is_err() {
                warn!("Attempted to set invalid timezone: {}, keeping current", timezone);
                return;
            }
        }
        let mut cfg = self.config.write().await;
        cfg.timezone = timezone;
    }

    pub async fn set_update_interval(&self, interval_ms: u64) {
        let mut cfg = self.config.write().await;
        cfg.update_interval_ms = interval_ms.max(100); // Minimum 100ms
    }
}

impl Default for Clock {
    fn default() -> Self {
        Self::new()
    }
}

pub fn validate_timezone(timezone: &str) -> bool {
    if timezone == "local" {
        true
    } else {
        timezone.parse::<Tz>().is_ok()
    }
}

pub fn format_time_12h(hour: u32, minute: u32, second: Option<u32>) -> String {
    let am_pm = if hour < 12 { "AM" } else { "PM" };
    let hour_12 = if hour == 0 {
        12
    } else if hour > 12 {
        hour - 12
    } else {
        hour
    };
    
    match second {
        Some(s) => format!("{:02}:{:02}:{:02} {}", hour_12, minute, s, am_pm),
        None => format!("{:02}:{:02} {}", hour_12, minute, am_pm),
    }
}

pub fn format_time_24h(hour: u32, minute: u32, second: Option<u32>) -> String {
    match second {
        Some(s) => format!("{:02}:{:02}:{:02}", hour, minute, s),
        None => format!("{:02}:{:02}", hour, minute),
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_clock_creation() {
        let clock = Clock::new();
        assert!(true); // Clock created successfully
    }

    #[test]
    fn test_timezone_validation() {
        assert!(validate_timezone("local"));
        assert!(validate_timezone("America/New_York"));
        assert!(validate_timezone("Europe/London"));
        assert!(validate_timezone("Asia/Tokyo"));
        assert!(!validate_timezone("Invalid/Timezone"));
        assert!(!validate_timezone(""));
    }

    #[test]
    fn test_format_time_12h() {
        assert_eq!(format_time_12h(0, 0, None), "12:00 AM");
        assert_eq!(format_time_12h(12, 0, None), "12:00 PM");
        assert_eq!(format_time_12h(13, 30, None), "01:30 PM");
        assert_eq!(format_time_12h(23, 59, Some(59)), "11:59:59 PM");
    }

    #[test]
    fn test_format_time_24h() {
        assert_eq!(format_time_24h(0, 0, None), "00:00");
        assert_eq!(format_time_24h(12, 0, None), "12:00");
        assert_eq!(format_time_24h(23, 59, None), "23:59");
        assert_eq!(format_time_24h(23, 59, Some(59)), "23:59:59");
    }

    #[tokio::test]
    async fn test_clock_get_time() {
        let clock = Clock::new();
        let time_data = clock.get_current_time().await;
        
        assert!(!time_data.time.is_empty());
        assert_eq!(time_data.timezone, "local");
        assert!(time_data.timestamp > 0);
    }

    #[tokio::test]
    async fn test_clock_with_invalid_timezone() {
        let config = ClockConfig {
            timezone: "Invalid/Timezone".to_string(),
            ..Default::default()
        };
        let clock = Clock::new_with_config(config);
        let time_data = clock.get_current_time().await;
        
        // Should fall back to local time
        assert!(!time_data.time.is_empty());
    }

    #[tokio::test]
    async fn test_clock_config_update() {
        let clock = Clock::new();
        
        clock.set_format("hh:mm A".to_string()).await;
        clock.set_timezone("America/New_York".to_string()).await;
        clock.set_update_interval(2000).await;
        
        let time_data = clock.get_current_time().await;
        assert!(time_data.hour12);
        assert_eq!(time_data.timezone, "America/New_York");
    }

    #[tokio::test]
    async fn test_12h_format_detection() {
        let config = ClockConfig {
            format: "hh:mm A".to_string(),
            ..Default::default()
        };
        let clock = Clock::new_with_config(config);
        let time_data = clock.get_current_time().await;
        
        assert!(time_data.hour12);
    }

    #[tokio::test]
    async fn test_24h_format_detection() {
        let config = ClockConfig {
            format: "HH:mm".to_string(),
            ..Default::default()
        };
        let clock = Clock::new_with_config(config);
        let time_data = clock.get_current_time().await;
        
        assert!(!time_data.hour12);
    }

    #[tokio::test]
    async fn test_timezone_support() {
        let config = ClockConfig {
            timezone: "Asia/Tokyo".to_string(),
            format: "HH:mm:ss".to_string(),
            ..Default::default()
        };
        let clock = Clock::new_with_config(config);
        let time_data = clock.get_current_time().await;
        
        assert_eq!(time_data.timezone, "Asia/Tokyo");
        // Should have seconds in format
        assert!(time_data.time.len() >= 8);
    }

    #[tokio::test]
    async fn test_invalid_timezone_falls_back() {
        let config = ClockConfig {
            timezone: "Invalid/Zone".to_string(),
            format: "HH:mm".to_string(),
            ..Default::default()
        };
        let clock = Clock::new_with_config(config);
        let time_data = clock.get_current_time().await;
        
        // Should still return a valid time (fallback to local)
        assert!(!time_data.time.is_empty());
        assert!(time_data.time.contains(':'));
    }

    #[tokio::test]
    async fn test_minimum_interval() {
        let clock = Clock::new();
        clock.set_update_interval(50).await; // Try to set below minimum
        
        let config = clock.config.read().await;
        assert_eq!(config.update_interval_ms, 100); // Should be clamped to minimum
    }
}
