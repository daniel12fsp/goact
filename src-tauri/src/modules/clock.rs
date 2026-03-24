use chrono::Local;
use chrono_tz::Tz;
use tracing::{debug, warn};

pub fn get_current_time(timezone: &str, format: &str) -> String {
    if timezone == "local" {
        Local::now().format(format).to_string()
    } else {
        match timezone.parse::<Tz>() {
            Ok(tz) => {
                let utc = chrono::Utc::now();
                utc.with_timezone(&tz).format(format).to_string()
            }
            Err(_) => {
                warn!("Invalid timezone: {}, falling back to local", timezone);
                Local::now().format(format).to_string()
            }
        }
    }
}

pub fn start_clock_emitter() {
    debug!("Clock module initialized");
}
