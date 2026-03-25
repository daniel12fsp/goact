use std::path::PathBuf;
use std::sync::Arc;
use std::time::Duration;
use tokio::sync::RwLock;
use tokio::time::sleep;
use tracing::{debug, error, info, warn};
use serde::{Deserialize, Serialize};
use i3ipc::{I3Connection, I3EventListener, Subscription, event::Event, reply};

use crate::error::{MyBarError, Result};

/// Workspace data structure for frontend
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

/// Window data structure for focused window
#[derive(Clone, Debug, Serialize, Deserialize)]
pub struct WindowData {
    pub id: i64,
    pub title: String,
    pub app_name: String,
    pub class: String,
}

/// I3/Sway connection state
#[derive(Clone, Debug, PartialEq, Serialize)]
pub enum ConnectionState {
    Disconnected,
    Connecting,
    Connected,
    Failed(String),
}

/// I3 IPC manager for workspace and window tracking
pub struct I3IpcManager {
    state: Arc<RwLock<ConnectionState>>,
    workspaces: Arc<RwLock<Vec<WorkspaceData>>>,
    focused_window: Arc<RwLock<Option<WindowData>>>,
    socket_path: Arc<RwLock<Option<PathBuf>>>,
    retry_count: Arc<RwLock<u32>>,
    max_retries: u32,
}

impl I3IpcManager {
    pub fn new() -> Self {
        Self {
            state: Arc::new(RwLock::new(ConnectionState::Disconnected)),
            workspaces: Arc::new(RwLock::new(Vec::new())),
            focused_window: Arc::new(RwLock::new(None)),
            socket_path: Arc::new(RwLock::new(None)),
            retry_count: Arc::new(RwLock::new(0)),
            max_retries: 3,
        }
    }

    /// Find the IPC socket with the priority order:
    /// 1. SWAYSOCK env var
    /// 2. I3SOCK env var  
    /// 3. /run/user/{uid}/sway-ipc.*
    /// 4. /run/user/{uid}/i3/ipc-socket.*
    pub fn find_ipc_socket() -> Option<PathBuf> {
        // Priority 1: SWAYSOCK environment variable
        if let Ok(sock) = std::env::var("SWAYSOCK") {
            let path = PathBuf::from(sock);
            if path.exists() {
                info!("Found SWAYSOCK environment variable: {:?}", path);
                return Some(path);
            }
        }

        // Priority 2: I3SOCK environment variable
        if let Ok(sock) = std::env::var("I3SOCK") {
            let path = PathBuf::from(sock);
            if path.exists() {
                info!("Found I3SOCK environment variable: {:?}", path);
                return Some(path);
            }
        }

        let uid = unsafe { libc::getuid() };

        // Priority 3: Sway IPC socket in /run/user/{uid}/
        let sway_pattern = format!("/run/user/{}/sway-ipc.*", uid);
        if let Ok(entries) = glob::glob(&sway_pattern) {
            for entry in entries.flatten() {
                if entry.exists() {
                    info!("Found Sway IPC socket: {:?}", entry);
                    return Some(entry);
                }
            }
        }

        // Priority 4: i3 IPC socket in /run/user/{uid}/i3/
        let i3_pattern = format!("/run/user/{}/i3/ipc-socket.*", uid);
        if let Ok(entries) = glob::glob(&i3_pattern) {
            for entry in entries.flatten() {
                if entry.exists() {
                    info!("Found i3 IPC socket: {:?}", entry);
                    return Some(entry);
                }
            }
        }

        warn!("No i3/Sway IPC socket found");
        None
    }

    /// Check if running under i3 or Sway
    pub fn is_available() -> bool {
        Self::find_ipc_socket().is_some()
    }

    /// Get current connection state
    pub async fn get_state(&self) -> ConnectionState {
        self.state.read().await.clone()
    }

    /// Get current workspaces
    pub async fn get_workspaces(&self) -> Vec<WorkspaceData> {
        self.workspaces.read().await.clone()
    }

    /// Get focused window
    pub async fn get_focused_window(&self) -> Option<WindowData> {
        self.focused_window.read().await.clone()
    }

    /// Switch to a workspace by name
    pub async fn switch_to_workspace(&self, workspace_name: &str) -> Result<()> {
        let socket_path = self.socket_path.read().await.clone();
        
        if let Some(path) = socket_path {
            // Set the socket path via environment variable before connecting
            if path.to_string_lossy().contains("sway") {
                std::env::set_var("SWAYSOCK", &path);
            } else {
                std::env::set_var("I3SOCK", &path);
            }
            
            let mut conn = I3Connection::connect()
                .map_err(|e| MyBarError::ModuleFailed {
                    module: "i3_ipc".to_string(),
                    reason: format!("Failed to connect: {}", e),
                })?;

            let command = format!("workspace {}", workspace_name);
            conn.run_command(&command)
                .map_err(|e| MyBarError::ModuleFailed {
                    module: "i3_ipc".to_string(),
                    reason: format!("Failed to switch workspace: {}", e),
                })?;

            info!("Switched to workspace: {}", workspace_name);
            Ok(())
        } else {
            Err(MyBarError::IpcSocketNotFound {
                path: "No i3/Sway socket found".to_string(),
            })
        }
    }

    /// Start the IPC manager with event subscription
    pub async fn start<F1, Fut1, F2, Fut2>(
        self: Arc<Self>,
        on_workspaces: F1,
        on_window: F2,
    ) where
        F1: Fn(Vec<WorkspaceData>) -> Fut1 + Send + Sync + 'static,
        Fut1: std::future::Future<Output = ()> + Send + 'static,
        F2: Fn(Option<WindowData>) -> Fut2 + Send + Sync + 'static,
        Fut2: std::future::Future<Output = ()> + Send + 'static,
    {
        if !Self::is_available() {
            info!("Not running under i3/Sway, hiding workspace module");
            return;
        }

        loop {
            match self.connect_and_run(&on_workspaces, &on_window).await {
                Ok(_) => {
                    info!("i3/Sway IPC connection closed gracefully");
                    break;
                }
                Err(e) => {
                    let mut retry = self.retry_count.write().await;
                    *retry += 1;
                    
                    if *retry >= self.max_retries {
                        error!("i3/Sway IPC connection failed after {} retries: {}", 
                               self.max_retries, e);
                        let mut state = self.state.write().await;
                        *state = ConnectionState::Failed(e.to_string());
                        break;
                    }

                    warn!("i3/Sway IPC connection lost (attempt {}/{}), retrying in 1s...", 
                          *retry, self.max_retries);
                    drop(retry);
                    sleep(Duration::from_secs(1)).await;
                }
            }
        }
    }

    async fn connect_and_run<F1, Fut1, F2, Fut2>(
        &self,
        on_workspaces: &F1,
        on_window: &F2,
    ) -> Result<()>
    where
        F1: Fn(Vec<WorkspaceData>) -> Fut1 + Send + Sync,
        Fut1: std::future::Future<Output = ()> + Send,
        F2: Fn(Option<WindowData>) -> Fut2 + Send + Sync,
        Fut2: std::future::Future<Output = ()> + Send,
    {
        let socket_path = Self::find_ipc_socket().ok_or_else(|| MyBarError::IpcSocketNotFound {
            path: "No i3/Sway socket found".to_string(),
        })?;

        {
            let mut path_guard = self.socket_path.write().await;
            *path_guard = Some(socket_path.clone());
        }

        {
            let mut state = self.state.write().await;
            *state = ConnectionState::Connecting;
        }

        // Set the socket path via environment variable before connecting
        if socket_path.to_string_lossy().contains("sway") {
            std::env::set_var("SWAYSOCK", &socket_path);
        } else {
            std::env::set_var("I3SOCK", &socket_path);
        }

        // Create connection for initial fetch
        let mut conn = I3Connection::connect()
            .map_err(|e| MyBarError::ModuleFailed {
                module: "i3_ipc".to_string(),
                reason: format!("Failed to connect: {}", e),
            })?;

        // Subscribe to events using a separate listener
        let mut listener = I3EventListener::connect()
            .map_err(|e| MyBarError::ModuleFailed {
                module: "i3_ipc".to_string(),
                reason: format!("Failed to create event listener: {}", e),
            })?;

        // Subscribe to workspace and window events
        listener.subscribe(&[Subscription::Workspace, Subscription::Window])
            .map_err(|e| MyBarError::ModuleFailed {
                module: "i3_ipc".to_string(),
                reason: format!("Failed to subscribe to events: {}", e),
            })?;

        {
            let mut state = self.state.write().await;
            *state = ConnectionState::Connected;
        }

        {
            let mut retry = self.retry_count.write().await;
            *retry = 0;
        }

        info!("Connected to i3/Sway IPC at {:?}", socket_path);

        // Initial workspace and window fetch
        self.fetch_and_emit_workspaces(&mut conn, on_workspaces).await?;
        self.fetch_and_emit_focused_window(&mut conn, on_window).await?;

        // Event loop - listen for workspace events
        for event_result in listener.listen() {
            match event_result {
                Ok(Event::WorkspaceEvent(_evt)) => {
                    debug!("Workspace event received");
                    // Re-fetch workspaces after any workspace event
                    if let Err(e) = self.fetch_and_emit_workspaces(&mut conn, on_workspaces).await {
                        warn!("Failed to fetch workspaces after event: {}", e);
                    }
                }
                Ok(Event::WindowEvent(_evt)) => {
                    debug!("Window event received");
                    // Re-fetch focused window after window events
                    if let Err(e) = self.fetch_and_emit_focused_window(&mut conn, on_window).await {
                        warn!("Failed to fetch window after event: {}", e);
                    }
                }
                Ok(Event::BindingEvent(_)) => {
                    // Ignore binding events
                }
                Ok(_) => {
                    // Ignore other events (including shutdown)
                }
                Err(e) => {
                    return Err(MyBarError::ModuleFailed {
                        module: "i3_ipc".to_string(),
                        reason: format!("Event error: {}", e),
                    });
                }
            }
        }
        
        // Iterator ended
        Ok(())
    }

    async fn fetch_and_emit_workspaces<F, Fut>(
        &self,
        conn: &mut I3Connection,
        on_workspaces: &F,
    ) -> Result<()>
    where
        F: Fn(Vec<WorkspaceData>) -> Fut + Send + Sync,
        Fut: std::future::Future<Output = ()> + Send,
    {
        let workspaces = conn.get_workspaces()
            .map_err(|e| MyBarError::ModuleFailed {
                module: "i3_ipc".to_string(),
                reason: format!("Failed to fetch workspaces: {}", e),
            })?;

        let workspace_data: Vec<WorkspaceData> = workspaces.workspaces
            .into_iter()
            .map(|ws| WorkspaceData {
                id: ws.num as i32, // Use num as id since reply::Workspace doesn't have id
                name: ws.name,
                num: Some(ws.num as i32),
                is_active: ws.visible,
                is_urgent: ws.urgent,
                is_focused: ws.focused,
                output: ws.output,
                window_count: 0, // Will be calculated from tree if needed
            })
            .collect();

        {
            let mut workspaces_guard = self.workspaces.write().await;
            *workspaces_guard = workspace_data.clone();
        }

        on_workspaces(workspace_data).await;
        Ok(())
    }

    async fn fetch_and_emit_focused_window<F, Fut>(
        &self,
        conn: &mut I3Connection,
        on_window: &F,
    ) -> Result<()>
    where
        F: Fn(Option<WindowData>) -> Fut + Send + Sync,
        Fut: std::future::Future<Output = ()> + Send,
    {
        let tree = conn.get_tree()
            .map_err(|e| MyBarError::ModuleFailed {
                module: "i3_ipc".to_string(),
                reason: format!("Failed to fetch tree: {}", e),
            })?;

        let window_data = find_focused_window(&tree);

        {
            let mut window_guard = self.focused_window.write().await;
            *window_guard = window_data.clone();
        }

        on_window(window_data).await;
        Ok(())
    }
}

fn find_focused_window(node: &reply::Node) -> Option<WindowData> {
    // Check if this node is a focused window
    if node.focused && node.window.is_some() {
        let app_name = node.window_properties
            .as_ref()
            .and_then(|props| props.get(&reply::WindowProperty::Instance))
            .cloned()
            .unwrap_or_default();
        
        let class = node.window_properties
            .as_ref()
            .and_then(|props| props.get(&reply::WindowProperty::Class))
            .cloned()
            .unwrap_or_default();
        
        return Some(WindowData {
            id: node.id,
            title: node.name.clone().unwrap_or_default(),
            app_name,
            class,
        });
    }

    // Recursively search in child nodes
    for child in &node.nodes {
        if let Some(window) = find_focused_window(child) {
            return Some(window);
        }
    }

    // Also check floating nodes
    for child in &node.floating_nodes {
        if let Some(window) = find_focused_window(child) {
            return Some(window);
        }
    }

    None
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_find_ipc_socket_env_var() {
        // This test will only work if running under i3/Sway
        // Otherwise it tests that the function returns None gracefully
        let result = I3IpcManager::find_ipc_socket();
        // Just make sure it doesn't panic
        println!("IPC socket result: {:?}", result);
    }

    #[test]
    fn test_is_available() {
        // This should not panic
        let _available = I3IpcManager::is_available();
    }

    #[test]
    fn test_workspace_data_serialization() {
        let workspace = WorkspaceData {
            id: 1,
            name: "1: web".to_string(),
            num: Some(1),
            is_active: true,
            is_urgent: false,
            is_focused: true,
            output: "HDMI-1".to_string(),
            window_count: 3,
        };

        let json = serde_json::to_string(&workspace).unwrap();
        assert!(json.contains("1: web"));
        assert!(json.contains("HDMI-1"));
        assert!(json.contains("true"));
    }

    #[test]
    fn test_window_data_serialization() {
        let window = WindowData {
            id: 12345,
            title: "Terminal".to_string(),
            app_name: "alacritty".to_string(),
            class: "Alacritty".to_string(),
        };

        let json = serde_json::to_string(&window).unwrap();
        assert!(json.contains("Terminal"));
        assert!(json.contains("alacritty"));
    }

    #[test]
    fn test_connection_state() {
        let state = ConnectionState::Connected;
        let json = serde_json::to_string(&state).unwrap();
        assert!(json.contains("Connected"));
    }
}
