#[cfg(test)]
mod event_bridge_tests {
    use crate::events::{
        constants::{EVENT_TIME_UPDATE, EVENT_WORKSPACE_UPDATE},
        emitter::{EventEmitter, EventPayload},
        BatteryData, ErrorData, EventType, SystemEvent, SystemInfoData, TimeData, TrayData,
        TrayItem, WorkspaceData,
    };
    use serde_json::json;
    use std::thread;
    use std::time::{Duration, Instant};

    #[test]
    fn test_system_event_creation() {
        let data = TimeData {
            time: "12:00".to_string(),
            timezone: "UTC".to_string(),
            format: "%H:%M".to_string(),
        };

        let event = SystemEvent::new("clock", data);
        assert_eq!(event.module, "clock");
        assert!(!event.event_id.is_empty());
        assert!(event.timestamp > 0);
    }

    #[test]
    fn test_workspace_data_serialization() {
        let workspace = WorkspaceData {
            id: 1,
            name: "1".to_string(),
            num: Some(1),
            is_active: true,
            is_urgent: false,
            is_focused: true,
            output: "HDMI-1".to_string(),
            window_count: 2,
        };

        let json_str = serde_json::to_string(&workspace).unwrap();
        assert!(json_str.contains("\"id\":1"));
        assert!(json_str.contains("\"is_active\":true"));
        assert!(json_str.contains("\"is_focused\":true"));
    }

    #[test]
    fn test_event_type_serialization() {
        let event = EventType::TimeUpdate(TimeData {
            time: "14:30".to_string(),
            timezone: "Europe/London".to_string(),
            format: "%H:%M".to_string(),
        });

        let json_str = serde_json::to_string(&event).unwrap();
        assert!(json_str.contains("\"event_type\":\"TimeUpdate\""));
        assert!(json_str.contains("\"time\":\"14:30\""));
    }

    #[test]
    fn test_system_info_data() {
        let info = SystemInfoData {
            cpu_usage: 45.5,
            memory_total: 16_000_000_000,
            memory_used: 8_000_000_000,
            memory_usage_percent: 50.0,
        };

        let json = serde_json::to_value(&info).unwrap();
        assert_eq!(json["cpu_usage"], 45.5);
        assert_eq!(json["memory_usage_percent"], 50.0);
    }

    #[test]
    fn test_tray_data_with_items() {
        let tray_item = TrayItem {
            id: "nm-applet".to_string(),
            service: "org.kde.StatusNotifierItem-1234".to_string(),
            object_path: "/StatusNotifierItem".to_string(),
            icon_name: "network-wireless".to_string(),
            icon_pixmap: None,
            tooltip: Some("Connected to WiFi".to_string()),
            status: "Active".to_string(),
            menu_path: Some("/MenuBar".to_string()),
        };

        let tray = TrayData {
            items: vec![tray_item],
        };

        let json = serde_json::to_value(&tray).unwrap();
        assert_eq!(json["items"].as_array().unwrap().len(), 1);
        assert_eq!(json["items"][0]["icon_name"], "network-wireless");
    }

    #[test]
    fn test_battery_data() {
        let battery = BatteryData {
            level: 85,
            charging: true,
            time_remaining: Some(120),
        };

        let json = serde_json::to_value(&battery).unwrap();
        assert_eq!(json["level"], 85);
        assert_eq!(json["charging"], true);
        assert_eq!(json["time_remaining"], 120);
    }

    #[test]
    fn test_error_data() {
        let error = ErrorData {
            module: "i3_ipc".to_string(),
            message: "Connection failed".to_string(),
            details: Some("Socket not found".to_string()),
            recoverable: true,
        };

        let json = serde_json::to_value(&error).unwrap();
        assert_eq!(json["module"], "i3_ipc");
        assert_eq!(json["recoverable"], true);
    }

    #[test]
    fn test_error_data_without_details() {
        let error = ErrorData {
            module: "battery".to_string(),
            message: "No battery".to_string(),
            details: None,
            recoverable: false,
        };

        let json = serde_json::to_value(&error).unwrap();
        assert!(json.get("details").is_none() || json["details"].is_null());
    }

    #[test]
    fn test_event_emitter_creation() {
        let emitter = EventEmitter::new();
        assert_eq!(emitter.get_dropped_count(), 0);
    }

    #[test]
    fn test_event_emitter_subscribe() {
        let emitter = EventEmitter::new();
        let mut receiver = emitter.subscribe();

        let _ = emitter.sender.send(json!({"test": "data"}));

        let received = receiver.try_recv();
        assert!(received.is_ok());
    }

    #[test]
    fn test_event_emitter_multiple_subscribers() {
        let emitter = EventEmitter::new();
        let mut rx1 = emitter.subscribe();
        let mut rx2 = emitter.subscribe();

        let _ = emitter.sender.send(json!({"event": "test"}));

        assert!(rx1.try_recv().is_ok());
        assert!(rx2.try_recv().is_ok());
    }

    #[test]
    fn test_debounce_system_info() {
        let emitter = EventEmitter::new();

        assert!(!emitter.should_debounce(EVENT_TIME_UPDATE));
        assert!(emitter.should_debounce(EVENT_TIME_UPDATE));
        assert!(emitter.should_debounce(EVENT_TIME_UPDATE));

        thread::sleep(Duration::from_millis(150));
        assert!(!emitter.should_debounce(EVENT_TIME_UPDATE));
    }

    #[test]
    fn test_debounce_configurable() {
        let mut emitter = EventEmitter::new();
        emitter.set_debounce_interval("custom:event", 200);

        assert!(!emitter.should_debounce("custom:event"));
        assert!(emitter.should_debounce("custom:event"));

        thread::sleep(Duration::from_millis(250));
        assert!(!emitter.should_debounce("custom:event"));
    }

    #[test]
    fn test_no_debounce_for_non_configured_events() {
        let emitter = EventEmitter::new();

        assert!(!emitter.should_debounce("unconfigured:event"));
        assert!(!emitter.should_debounce("unconfigured:event"));
        assert!(!emitter.should_debounce("unconfigured:event"));
    }

    #[test]
    fn test_dropped_event_queue() {
        let emitter = EventEmitter::new();

        emitter.queue_dropped_event(EVENT_WORKSPACE_UPDATE, json!({"data": 1}));
        emitter.queue_dropped_event(EVENT_WORKSPACE_UPDATE, json!({"data": 2}));

        assert_eq!(emitter.get_dropped_count(), 2);
    }

    #[test]
    fn test_clear_dropped_events() {
        let emitter = EventEmitter::new();

        emitter.queue_dropped_event("test", json!({}));
        emitter.queue_dropped_event("test", json!({}));

        emitter.clear_dropped_events();
        assert_eq!(emitter.get_dropped_count(), 0);
    }

    #[test]
    fn test_dropped_event_limit() {
        let emitter = EventEmitter::new();

        for i in 0..110 {
            emitter.queue_dropped_event("test", json!({"index": i}));
        }

        assert!(emitter.get_dropped_count() <= 100);
    }

    #[test]
    fn test_recovery_enabled_toggle() {
        let mut emitter = EventEmitter::new();

        emitter.set_recovery_enabled(false);
        assert!(!emitter.recovery_enabled);

        emitter.set_recovery_enabled(true);
        assert!(emitter.recovery_enabled);
    }

    #[test]
    fn test_latency_requirement() {
        let emitter = EventEmitter::new();
        let start = Instant::now();

        let _ = emitter.sender.send(json!({"test": "latency"}));

        let mut receiver = emitter.subscribe();
        let _ = receiver.try_recv();

        let elapsed = start.elapsed();
        assert!(
            elapsed < Duration::from_millis(50),
            "Event emission latency exceeded 50ms: {:?}",
            elapsed
        );
    }

    #[test]
    fn test_high_frequency_debounce() {
        let emitter = EventEmitter::new();

        // First call should pass
        assert!(
            !emitter.should_debounce(EVENT_TIME_UPDATE),
            "First call should not be debounced"
        );

        // Immediate subsequent calls should be debounced
        assert!(
            emitter.should_debounce(EVENT_TIME_UPDATE),
            "Immediate call should be debounced"
        );
        assert!(
            emitter.should_debounce(EVENT_TIME_UPDATE),
            "Another immediate call should be debounced"
        );

        // Wait for debounce window to clear
        thread::sleep(Duration::from_millis(150));

        // After debounce window, should pass again
        assert!(
            !emitter.should_debounce(EVENT_TIME_UPDATE),
            "After debounce window, should pass"
        );
        assert!(
            emitter.should_debounce(EVENT_TIME_UPDATE),
            "Should be debounced again"
        );
    }

    #[test]
    fn test_type_safety_across_enum() {
        let time_event = EventType::TimeUpdate(TimeData {
            time: "10:00".to_string(),
            timezone: "UTC".to_string(),
            format: "%H:%M".to_string(),
        });

        match time_event {
            EventType::TimeUpdate(data) => {
                assert_eq!(data.time, "10:00");
            }
            _ => panic!("Wrong event type"),
        }
    }

    #[test]
    fn test_all_event_types_serializable() {
        let events = vec![
            EventType::WorkspaceUpdate(WorkspaceData {
                id: 1,
                name: "1".to_string(),
                num: Some(1),
                is_active: true,
                is_urgent: false,
                is_focused: true,
                output: "eDP-1".to_string(),
                window_count: 1,
            }),
            EventType::TimeUpdate(TimeData {
                time: "12:00".to_string(),
                timezone: "local".to_string(),
                format: "%H:%M".to_string(),
            }),
            EventType::SystemInfo(SystemInfoData {
                cpu_usage: 10.0,
                memory_total: 8_000_000_000,
                memory_used: 4_000_000_000,
                memory_usage_percent: 50.0,
            }),
            EventType::TrayUpdate(TrayData { items: vec![] }),
            EventType::BatteryUpdate(BatteryData {
                level: 50,
                charging: false,
                time_remaining: None,
            }),
            EventType::Error(ErrorData {
                module: "test".to_string(),
                message: "test error".to_string(),
                details: None,
                recoverable: true,
            }),
        ];

        for event in events {
            let json = serde_json::to_string(&event);
            assert!(json.is_ok(), "Failed to serialize event: {:?}", event);
        }
    }
}
