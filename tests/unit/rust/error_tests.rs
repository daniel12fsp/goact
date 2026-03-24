use crate::error::MyBarError;

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_error_display() {
        let err = MyBarError::PlatformUnsupported("Unknown".to_string());
        assert!(err.to_string().contains("Platform not supported"));

        let err = MyBarError::ConfigInvalid("missing field".to_string());
        assert!(err.to_string().contains("Config validation failed"));
    }

    #[test]
    fn test_module_error() {
        let err = MyBarError::ModuleFailed {
            module: "clock".to_string(),
            reason: "failed to initialize".to_string(),
        };
        assert!(err.to_string().contains("clock"));
    }
}
