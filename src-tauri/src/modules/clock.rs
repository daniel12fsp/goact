use chrono::{FixedOffset, Local, TimeZone, Utc};
use chrono_tz::Tz;
use tracing::{debug, warn};

pub fn get_current_time(timezone: &str, format: &str) -> String {
    let now = if timezone == "local" {
        Local::now()
    } else {
        match timezone.parse::<Tz>() {
            Ok(tz) => Utc::now().with_timezone(&tz),
            Err(_) => {
                warn!("Invalid timezone: {}, falling back to local", timezone);
                Local::now()
            }
        }
    };

    now.format(format).to_string()
}

pub fn start_clock_emitter() {
    debug!("Clock module initialized");
}
