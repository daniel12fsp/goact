use std::path::PathBuf;
use tracing::{debug, info, warn};
use crate::error::{MyBarError, Result};

pub fn find_ipc_socket() -> Option<PathBuf> {
    if let Ok(sock) = std::env::var("SWAYSOCK") {
        info!("Found SWAYSOCK environment variable");
        return Some(PathBuf::from(sock));
    }
    
    if let Ok(sock) = std::env::var("I3SOCK") {
        info!("Found I3SOCK environment variable");
        return Some(PathBuf::from(sock));
    }
    
    let uid = unsafe { libc::getuid() };
    
    let sway_pattern = format!("/run/user/{}/sway-ipc.*", uid);
    if let Ok(entries) = glob::glob(&sway_pattern) {
        for entry in entries.flatten() {
            info!("Found Sway IPC socket: {:?}", entry);
            return Some(entry);
        }
    }
    
    let i3_pattern = format!("/run/user/{}/i3/ipc-socket.*", uid);
    if let Ok(entries) = glob::glob(&i3_pattern) {
        for entry in entries.flatten() {
            info!("Found i3 IPC socket: {:?}", entry);
            return Some(entry);
        }
    }
    
    warn!("No i3/Sway IPC socket found");
    None
}

pub async fn connect_to_i3() -> Result<()> {
    if let Some(socket) = find_ipc_socket() {
        debug!("Connecting to i3/Sway IPC at {:?}", socket);
        Ok(())
    } else {
        Err(MyBarError::IpcSocketNotFound { 
            path: "No i3/Sway socket found".to_string() 
        })
    }
}
