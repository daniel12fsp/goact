use std::fs;
use std::path::PathBuf;
use tracing_subscriber::{layer::SubscriberExt, util::SubscriberInitExt, EnvFilter};

pub fn setup_logging() {
    let log_dir = get_log_dir();
    if let Err(e) = fs::create_dir_all(&log_dir) {
        eprintln!("Failed to create log directory: {}", e);
        return;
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

fn get_log_dir() -> PathBuf {
    dirs::data_local_dir()
        .unwrap_or_else(|| PathBuf::from("/tmp"))
        .join("mybar")
        .join("logs")
}
