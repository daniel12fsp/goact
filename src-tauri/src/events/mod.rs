pub mod emitter;
pub mod types;

#[cfg(test)]
mod event_tests;

pub use emitter::{DroppedEvent, EventEmitter, EventPayload};
pub use types::constants;
pub use types::{
    BatteryData, DebounceConfig, ErrorData, EventPayload as EventPayloadTrait, EventType,
    SystemEvent, SystemInfoData, TimeData, TrayData, TrayItem, WorkspaceData,
};
