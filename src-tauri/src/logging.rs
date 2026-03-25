use std::fs;
use std::path::PathBuf;
use tracing_subscriber::{layer::SubscriberExt, util::SubscriberInitExt, EnvFilter};

const MAX_LOG_SIZE: u64 = 10 * 1024 * 1024; // 10 MB
const MAX_LOG_FILES: usize = 5;

pub fn setup_logging() {
    let log_dir = get_log_dir();
    if let Err(e) = fs::create_dir_all(&log_dir) {
        eprintln!(
            "Failed to create log directory: {}, logging to console only",
            e
        );
        setup_console_only_logging();
        return;
    }

    // Rotate logs if needed
    if let Err(e) = rotate_logs(&log_dir) {
        eprintln!("Failed to rotate logs: {}", e);
    }

    let log_file = log_dir.join("mybar.log");

    let file_appender = tracing_subscriber::fmt::layer()
        .with_writer(move || -> Box<dyn std::io::Write> {
            std::fs::OpenOptions::new()
                .create(true)
                .append(true)
                .open(&log_file)
                .map(|f| Box::new(f) as Box<dyn std::io::Write>)
                .unwrap_or_else(|_| Box::new(std::io::sink()))
        })
        .with_ansi(false);

    let stdout_layer = tracing_subscriber::fmt::layer().with_ansi(true);

    tracing_subscriber::registry()
        .with(EnvFilter::try_from_default_env().unwrap_or_else(|_| EnvFilter::new("info")))
        .with(file_appender)
        .with(stdout_layer)
        .init();
}

fn setup_console_only_logging() {
    let stdout_layer = tracing_subscriber::fmt::layer().with_ansi(true);

    tracing_subscriber::registry()
        .with(EnvFilter::try_from_default_env().unwrap_or_else(|_| EnvFilter::new("info")))
        .with(stdout_layer)
        .init();
}

fn rotate_logs(log_dir: &PathBuf) -> std::io::Result<()> {
    let log_file = log_dir.join("mybar.log");

    if !log_file.exists() {
        return Ok(());
    }

    let metadata = fs::metadata(&log_file)?;
    if metadata.len() < MAX_LOG_SIZE {
        return Ok(());
    }

    // Remove oldest log file if exists
    let oldest = log_dir.join(format!("mybar.log.{}", MAX_LOG_FILES));
    if oldest.exists() {
        fs::remove_file(&oldest)?;
    }

    // Shift existing log files
    for i in (1..MAX_LOG_FILES).rev() {
        let old_path = log_dir.join(format!("mybar.log.{}", i));
        let new_path = log_dir.join(format!("mybar.log.{}", i + 1));
        if old_path.exists() {
            fs::rename(&old_path, &new_path)?;
        }
    }

    // Rename current log to .1
    fs::rename(&log_file, log_dir.join("mybar.log.1"))?;

    Ok(())
}

fn get_log_dir() -> PathBuf {
    dirs::data_local_dir()
        .unwrap_or_else(|| PathBuf::from("/tmp"))
        .join("mybar")
        .join("logs")
}

#[cfg(test)]
mod tests {
    use super::*;
    use tempfile::TempDir;

    #[test]
    fn test_log_rotation() {
        let temp_dir = TempDir::new().unwrap();
        let log_dir = temp_dir.path().to_path_buf();

        // Create a log file larger than MAX_LOG_SIZE
        let log_file = log_dir.join("mybar.log");
        let content = vec![b'x'; (MAX_LOG_SIZE + 1000) as usize];
        fs::write(&log_file, &content).unwrap();

        // Rotate logs
        rotate_logs(&log_dir).unwrap();

        // Check that mybar.log.1 exists and mybar.log is gone
        assert!(log_dir.join("mybar.log.1").exists());
        assert!(!log_file.exists());
    }

    #[test]
    fn test_log_rotation_chain() {
        let temp_dir = TempDir::new().unwrap();
        let log_dir = temp_dir.path().to_path_buf();

        // Create existing rotated logs
        for i in 1..=3 {
            let file = log_dir.join(format!("mybar.log.{}", i));
            fs::write(&file, format!("content {}", i)).unwrap();
        }

        // Create current log larger than MAX_LOG_SIZE
        let log_file = log_dir.join("mybar.log");
        let content = vec![b'x'; (MAX_LOG_SIZE + 1000) as usize];
        fs::write(&log_file, &content).unwrap();

        // Rotate logs
        rotate_logs(&log_dir).unwrap();

        // Check all logs shifted properly
        assert!(!log_file.exists());
        for i in 1..=4 {
            assert!(log_dir.join(format!("mybar.log.{}", i)).exists());
        }
    }

    #[test]
    fn test_get_log_dir() {
        let log_dir = get_log_dir();
        assert!(log_dir.to_string_lossy().contains("mybar"));
        assert!(log_dir.to_string_lossy().contains("logs"));
    }
}
