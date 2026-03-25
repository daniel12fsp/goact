use mybar_lib::platform::{detect_display_server, DisplayServer};

#[test]
fn test_platform_detection() {
    // This test will depend on the environment
    let platform = detect_display_server();
    // Should not panic
    println!("Detected platform: {:?}", platform);
}

#[test]
fn test_display_server_variants() {
    // Test that DisplayServer enum variants exist
    let _x11 = DisplayServer::X11;
    let _wayland = DisplayServer::Wayland;
    let _unknown = DisplayServer::Unknown;

    // Test equality
    assert_eq!(DisplayServer::X11, DisplayServer::X11);
    assert_eq!(DisplayServer::Wayland, DisplayServer::Wayland);
    assert_eq!(DisplayServer::Unknown, DisplayServer::Unknown);
    assert_ne!(DisplayServer::X11, DisplayServer::Wayland);
}
