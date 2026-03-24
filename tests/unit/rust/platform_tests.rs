#[cfg(test)]
mod tests {
    use super::super::*;

    #[test]
    fn test_platform_detection() {
        // This test will depend on the environment
        let platform = detect_display_server();
        // Should not panic
        println!("Detected platform: {:?}", platform);
    }
}
