pub fn detect_monitors() -> Vec<MonitorInfo> {
    vec![]
}

pub struct MonitorInfo {
    pub id: u32,
    pub name: String,
    pub width: u32,
    pub height: u32,
    pub is_primary: bool,
    pub scale_factor: f32,
}
