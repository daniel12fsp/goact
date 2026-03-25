use std::collections::HashMap;
use std::sync::Arc;
use tokio::sync::{mpsc, RwLock};
use tracing::{error, info, warn};
use zbus::fdo::DBusProxy;
use zbus::names::WellKnownName;
use zbus::{interface, Connection, Proxy, Result as ZbusResult};

use crate::error::{MyBarError, Result};
use serde::{Deserialize, Serialize};

const SNW_SERVICE: &str = "org.kde.StatusNotifierWatcher";
const SNW_PATH: &str = "org/kde/StatusNotifierWatcher";
const SNW_IFACE: &str = "org.kde.StatusNotifierWatcher";
const SNI_IFACE: &str = "org.kde.StatusNotifierItem";
const MENU_IFACE: &str = "com.canonical.dbusmenu";

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct TrayItem {
    pub id: String,
    pub service: String,
    pub object_path: String,
    pub icon_name: Option<String>,
    pub icon_pixmap: Option<Vec<u8>>,
    pub tooltip: Option<String>,
    pub status: String,
    pub menu_path: Option<String>,
    pub title: Option<String>,
    pub category: Option<String>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct TrayMenuItem {
    pub id: i32,
    pub label: String,
    pub enabled: bool,
    pub visible: bool,
    pub icon_name: Option<String>,
    pub children: Vec<TrayMenuItem>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct TrayUpdate {
    pub items: Vec<TrayItem>,
    pub added: Option<TrayItem>,
    pub removed: Option<String>,
    pub updated: Option<TrayItem>,
}

type TrayUpdateSender = mpsc::UnboundedSender<TrayUpdate>;

pub struct StatusNotifierWatcher {
    items: Arc<RwLock<HashMap<String, TrayItem>>>,
    update_sender: Option<TrayUpdateSender>,
    connection: Option<Connection>,
    is_available: bool,
}

#[derive(Debug)]
struct StatusNotifierWatcherInterface {
    items: Arc<RwLock<HashMap<String, TrayItem>>>,
    update_sender: Option<TrayUpdateSender>,
}

#[interface(name = "org.kde.StatusNotifierWatcher")]
impl StatusNotifierWatcherInterface {
    async fn register_status_notifier_item(&self, service: &str, #[zbus(connection)] conn: &Connection) {
        info!("Registering StatusNotifierItem: {}", service);
        
        let (service_name, object_path) = if service.starts_with('/') {
            let sender = conn.unique_name().map(|s| s.to_string()).unwrap_or_default();
            (sender, service.to_string())
        } else {
            (service.to_string(), "/StatusNotifierItem".to_string())
        };

        let item = match fetch_tray_item(conn, &service_name, &object_path).await {
            Ok(item) => item,
            Err(e) => {
                error!("Failed to fetch tray item {}: {}", service, e);
                return;
            }
        };

        let id = format!("{}:{}", service_name, object_path);
        
        {
            let mut items = self.items.write().await;
            items.insert(id.clone(), item.clone());
        }

        if let Some(sender) = &self.update_sender {
            let update = TrayUpdate {
                items: self.items.read().await.values().cloned().collect(),
                added: Some(item),
                removed: None,
                updated: None,
            };
            let _ = sender.send(update);
        }
    }

    #[zbus(property)]
    async fn registered_status_notifier_items(&self) -> Vec<String> {
        self.items.read().await.keys().cloned().collect()
    }

    #[zbus(property)]
    async fn is_status_notifier_host_registered(&self) -> bool {
        true
    }

    #[zbus(property)]
    async fn protocol_version(&self) -> i32 {
        0
    }
}

async fn fetch_tray_item(
    _conn: &Connection,
    service: &str,
    object_path: &str,
) -> ZbusResult<TrayItem> {
    // Simplified implementation - would use Proxy with proper types in production
    let id = format!("{}:{}", service, object_path);

    Ok(TrayItem {
        id,
        service: service.to_string(),
        object_path: object_path.to_string(),
        icon_name: None,
        icon_pixmap: None,
        tooltip: None,
        status: "Active".to_string(),
        menu_path: None,
        title: None,
        category: None,
    })
}

impl StatusNotifierWatcher {
    pub async fn new() -> Result<Self> {
        Ok(Self {
            items: Arc::new(RwLock::new(HashMap::new())),
            update_sender: None,
            connection: None,
            is_available: false,
        })
    }

    pub async fn start(&mut self, update_sender: TrayUpdateSender) -> Result<()> {
        self.update_sender = Some(update_sender);

        let connection = match Connection::session().await {
            Ok(conn) => conn,
            Err(e) => {
                warn!("D-Bus not available: {}", e);
                return Ok(());
            }
        };

        if !Self::check_dbus_available(&connection).await {
            info!("D-Bus available but StatusNotifierWatcher not registering - another bar may be running");
            return Ok(());
        }

        self.is_available = true;
        
        let interface = StatusNotifierWatcherInterface {
            items: self.items.clone(),
            update_sender: self.update_sender.clone(),
        };

        match connection.object_server().at("/StatusNotifierWatcher", interface).await {
            Ok(_) => {
                info!("StatusNotifierWatcher registered at /StatusNotifierWatcher");
            }
            Err(e) => {
                warn!("Failed to register StatusNotifierWatcher: {}", e);
                return Ok(());
            }
        }

        let dbus_proxy = DBusProxy::new(&connection).await?;
        let well_known_name = WellKnownName::try_from(SNW_SERVICE)
            .map_err(|e| MyBarError::ModuleFailed { module: "tray".to_string(), reason: e.to_string() })?;
        match dbus_proxy.request_name(well_known_name, Default::default()).await {
            Ok(_) => {
                info!("Claimed StatusNotifierWatcher service name: {}", SNW_SERVICE);
            }
            Err(e) => {
                warn!("Could not claim StatusNotifierWatcher name (another bar running?): {}", e);
                return Ok(());
            }
        }

        self.connection = Some(connection.clone());
        
        self.start_name_monitor(connection).await;
        
        Ok(())
    }

    async fn check_dbus_available(conn: &Connection) -> bool {
        match DBusProxy::new(conn).await {
            Ok(proxy) => {
                let bus_name = match zbus::names::BusName::try_from(SNW_SERVICE) {
                    Ok(name) => name,
                    Err(_) => return false,
                };
                match proxy.name_has_owner(bus_name).await {
                    Ok(true) => {
                        warn!("StatusNotifierWatcher already registered by another process");
                        false
                    }
                    Ok(false) => true,
                    Err(_) => true,
                }
            }
            Err(_) => false,
        }
    }

    async fn start_name_monitor(&self, _connection: Connection) {
        // Simplified name monitoring - in production this would monitor D-Bus name changes
        // and remove tray items when applications exit
        // For now, items will be cleaned up when the bar restarts
    }

    pub fn is_available(&self) -> bool {
        self.is_available
    }

    pub async fn get_items(&self) -> Vec<TrayItem> {
        self.items.read().await.values().cloned().collect()
    }

    pub async fn activate_item(&self, _id: &str, _x: i32, _y: i32) -> Result<()> {
        // Placeholder for activation - would use Proxy with proper types
        Ok(())
    }

    pub async fn secondary_activate_item(&self, _id: &str, _x: i32, _y: i32) -> Result<()> {
        // Placeholder for secondary activation
        Ok(())
    }

    pub async fn get_menu(&self, _id: &str) -> Result<Vec<TrayMenuItem>> {
        // Placeholder for menu fetching
        Ok(Vec::new())
    }

    pub async fn menu_event(&self, _id: &str, _menu_id: i32, _event: &str) -> Result<()> {
        // Menu events are handled by the frontend - placeholder for future implementation
        Ok(())
    }
}

async fn fetch_menu_items(
    _conn: &Connection,
    _service: &str,
    _menu_path: &str,
    _parent_id: i32,
) -> Result<Vec<TrayMenuItem>> {
    // Simplified implementation - would fetch menu items via D-Bus in production
    Ok(Vec::new())
}

pub async fn init_tray_watcher() -> Result<(StatusNotifierWatcher, mpsc::UnboundedReceiver<TrayUpdate>)> {
    let (tx, rx) = mpsc::unbounded_channel();
    let mut watcher = StatusNotifierWatcher::new().await?;
    watcher.start(tx).await?;
    Ok((watcher, rx))
}

#[cfg(test)]
mod tests {
    use super::*;

    #[tokio::test]
    async fn test_tray_watcher_creation() {
        let watcher = StatusNotifierWatcher::new().await;
        assert!(watcher.is_ok());
    }

    #[test]
    fn test_tray_item_serialization() {
        let item = TrayItem {
            id: "test:id".to_string(),
            service: "test".to_string(),
            object_path: "/test".to_string(),
            icon_name: Some("test-icon".to_string()),
            icon_pixmap: None,
            tooltip: Some("Test tooltip".to_string()),
            status: "Active".to_string(),
            menu_path: None,
            title: Some("Test".to_string()),
            category: Some("ApplicationStatus".to_string()),
        };

        let json = serde_json::to_string(&item).unwrap();
        assert!(json.contains("test-icon"));
        assert!(json.contains("Active"));
    }
}
