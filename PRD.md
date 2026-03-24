# mybar: Task-Oriented Product Requirements Document

## Project Overview
**mybar** is a Rust-based Tauri application providing a customizable status bar for Linux (X11/Wayland) with React frontend and real-time system integration.

---

## Architecture Overview

| Layer | Technology | Responsibility |
|-------|------------|----------------|
| Backend | Rust + Tauri 2.0 | System calls, IPC, D-Bus, window management |
| Frontend | React 18 + Tailwind + Zustand | UI components, state management, layouts |
| Bridge | Tauri Events/Invokes | Real-time data streaming |
| Testing | Vitest + cargo test | Unit and integration tests |

---

## Constants & Default Values

| Constant | Value | Location |
|----------|-------|----------|
| I3 IPC Socket | `/run/user/{uid}/i3/ipc-socket.*` | `src-tauri/src/modules/i3_ipc.rs` |
| Sway IPC Socket | `/run/user/{uid}/sway-ipc.*` | `src-tauri/src/modules/i3_ipc.rs` |
| D-Bus SNW Service | `org.kde.StatusNotifierWatcher` | `src-tauri/src/modules/tray.rs` |
| Config Path | `~/.config/mybar/config.json` | `src-tauri/src/config.rs` |
| Default Bar Height | 28px | `src-tauri/src/config.rs` |
| Default Bar Position | `top` | `src-tauri/src/config.rs` |
| Dev Server Port | 3020 | `tauri.conf.json` |
| Clock Update Interval | 1000ms | `src/modules/Clock.tsx` |
| System Info Interval | 2000ms | `src/modules/CpuUsage.tsx` |

---

## Platform Detection

```rust
// src-tauri/src/platform.rs
pub enum DisplayServer {
    X11,
    Wayland,
    Unknown,
}

pub fn detect_display_server() -> DisplayServer {
    if std::env::var("WAYLAND_DISPLAY").is_ok() {
        DisplayServer::Wayland
    } else if std::env::var("DISPLAY").is_ok() {
        DisplayServer::X11
    } else {
        DisplayServer::Unknown
    }
}
```

---

## Error Handling Strategy

### Rust Backend
- Use `thiserror` for custom error types with proper error chains
- Use `anyhow` for application-level error handling
- Use `tracing` for structured logging with levels (trace, debug, info, warn, error)
- Return typed errors to frontend via Tauri invokes
- Never panic on recoverable errors

### React Frontend
- `ErrorBoundary` wraps each module independently
- Failed modules show placeholder icon (not crash whole bar)
- Errors logged to console and optionally to Tauri backend
- User-friendly error messages for config validation

### Graceful Degradation

| Module | Failure Condition | Detection | Behavior |
|--------|-------------------|-----------|----------|
| i3Workspaces | No i3/Sway running | Socket not found | Hide module, log info |
| i3Workspaces | IPC connection error | Connection refused | Retry 3x with 1s backoff, then hide |
| Tray | No D-Bus available | zbus connection fails | Hide module, log info |
| Tray | SNW already registered | Name already owned | Register as StatusNotifierItem instead |
| Battery | No battery device | `/sys/class/power_supply/` empty | Hide component entirely |
| Battery | Multiple batteries | Multiple BAT* entries | Use BAT0 (primary), show aggregate option |
| CpuUsage | /proc/stat unreadable | Permission denied | Show "N/A", continue polling |
| MemoryUsage | /proc/meminfo unreadable | Permission denied | Show "N/A", continue polling |
| Dock | Unknown display server | Neither WAYLAND_DISPLAY nor DISPLAY | Run as regular window, log warning |
| Monitor | Hot-unplug during runtime | Output removed event | Close window, save config |

### Error Types

```rust
// src-tauri/src/error.rs
#[derive(Debug, thiserror::Error)]
pub enum MyBarError {
    #[error("Platform not supported: {0}")]
    PlatformUnsupported(String),
    
    #[error("IPC socket not found: {0}")]
    IpcSocketNotFound(String),
    
    #[error("D-Bus error: {0}")]
    DbusError(#[from] zbus::Error),
    
    #[error("Config validation failed: {0}")]
    ConfigInvalid(String),
    
    #[error("Module initialization failed: {module} - {reason}")]
    ModuleInitFailed { module: String, reason: String },
    
    #[error("System resource unavailable: {resource}")]
    ResourceUnavailable { resource: String },
}
```

---

## State Management (Zustand)

### Store Structure

```typescript
// src/store/index.ts
interface AppState {
  // Config state (persisted)
  config: {
    position: 'top' | 'bottom' | 'left' | 'right';
    height: number;
    monitor: number | 'all';
    modules: ModuleConfig[];
    theme: ThemeConfig;
  };
  
  // Module states (ephemeral, rebuilt on restart)
  modules: {
    clock: ClockState;
    system: SystemState;
    workspaces: WorkspacesState;
    tray: TrayState;
  };
  
  // UI state
  ui: {
    platform: 'x11' | 'wayland' | 'unknown';
    error: string | null;
    isLoading: boolean;
  };
  
  // Actions
  setConfig: (config: Partial<ConfigState>) => void;
  updateModule: <T>(module: string, state: T) => void;
  setError: (error: string | null) => void;
}
```

### Persistence
- Config persisted to `~/.config/mybar/config.json` via Tauri invoke
- Module state is ephemeral (rebuilt from events on restart)
- Use localStorage for UI preferences (theme, collapsed modules)

### Performance
- Use selectors to subscribe to specific state slices
- Memoize expensive computations
- Debounce high-frequency updates (CPU, memory)

---

## Edge Cases Matrix

| Module | Edge Case | Detection Method | Fallback/Resolution |
|--------|-----------|------------------|---------------------|
| Clock | Invalid timezone string | `chrono_tz::Tz::from_str()` error | Fall back to local timezone, log warning |
| Clock | System time changed | Detect via drift > 5s | Re-sync, continue |
| Battery | No battery (desktop) | Empty `/sys/class/power_supply/` | Hide module entirely |
| Battery | Multiple batteries | Multiple BAT* directories | Show primary (BAT0), config for aggregate |
| Battery | charging status unknown | `/sys/.../status` empty | Show "Unknown" state |
| CpuUsage | Permission denied on /proc/stat | Read returns EACCES | Show "N/A", retry every 30s |
| CpuUsage | Core count varies | Parse /proc/cpuinfo | Dynamically adjust |
| MemoryUsage | /proc/meminfo unavailable | File not found | Show "N/A", hide graph |
| i3Workspaces | Not running under i3/Sway | Socket path not found | Hide module, log info |
| i3Workspaces | Hybrid environment (i3 on Wayland) | Check both sockets | Use i3 socket, may not work |
| i3Workspaces | Workspace rename mid-session | IPC event | Update display immediately |
| Tray | D-Bus daemon not running | zbus connection fails | Hide module, retry every 30s |
| Tray | SNW already registered by another bar | Name request denied | Don't show tray, log warning |
| Tray | Icon theme not found | Icon path resolution empty | Show placeholder icon |
| Tray | Menu not provided by SNI item | Menu property is None | Show empty menu on click |
| Monitor | Hot-unplug while running | XRANDR_OUTPUT_REMOVED event | Close bar window, update config |
| Monitor | Different DPI per monitor | Scale factor varies | Position windows in physical pixels |
| Monitor | Primary monitor change | XRANDR_PRIMARY_REMOVED | Re-detect, update all windows |
| Config | Invalid JSON syntax | Parse error | Show error notification, use defaults |
| Config | Missing required fields | Validation fails | Use defaults for missing fields |
| Config | Config file locked (another process) | File lock error | Retry with backoff, use in-memory |
| Platform | Unknown display server | Neither env var set | Run as floating window, log warning |

---

## Default Configuration

```json
{
  "position": "top",
  "height": 28,
  "monitor": "all",
  "theme": {
    "background": "#1e1e2e",
    "foreground": "#cdd6f4",
    "accent": "#89b4fa",
    "warning": "#f9e2af",
    "error": "#f38ba8"
  },
  "modules": [
    {
      "type": "i3workspaces",
      "enabled": true,
      "position": "left",
      "config": {}
    },
    {
      "type": "clock",
      "enabled": true,
      "position": "center",
      "config": {
        "format": "HH:mm",
        "showSeconds": false,
        "timezone": "local"
      }
    },
    {
      "type": "tray",
      "enabled": true,
      "position": "right",
      "config": {
        "iconSize": 16,
        "maxIcons": 10
      }
    }
  ]
}
```

---

## Development Phases & Tasks

### Phase 1: Infrastructure (Tasks 1, 13-15)

#### Task 1: Project Setup and Build Pipeline
**Objective:** Initialize Tauri project with build infrastructure

**Deliverables:**
- Tauri 2.0+ project structure with Rust workspace
- React 18+ frontend with Vite build system
- Tailwind CSS integration
- Development hot-reload configured
- Zustand state management setup
- TypeScript strict mode configuration

**Validation Criteria:**
```bash
npm install && npm run dev  # Builds without errors
cargo tauri dev             # Launches app window
npm run build               # Production build succeeds
npm run test                # Vitest runs successfully
```

**Dependencies:** None

**Edge Cases:**
- Node version < 18: Show error, require upgrade
- Rust version < 1.70: Show error, require upgrade
- Tauri CLI not installed: Auto-install prompt

---

#### Task 13: Error Handling & Logging Infrastructure
**Objective:** Implement comprehensive error handling and logging

**Deliverables:**
- Rust: `error.rs` with `thiserror` error types
- Rust: `logging.rs` with `tracing` setup (file + console)
- React: `ErrorBoundary.tsx` for module-level error catching
- React: `useErrorHandler.ts` hook for unified error reporting
- Platform detection utility (`platform.rs`)
- Error recovery strategies per module

**Error Types:**
```rust
#[derive(Debug, thiserror::Error)]
pub enum MyBarError {
    #[error("Platform not supported: {0}")]
    PlatformUnsupported(String),
    
    #[error("IPC socket not found at {path}")]
    IpcSocketNotFound { path: String },
    
    #[error("D-Bus connection failed: {source}")]
    DbusError { source: zbus::Error },
    
    #[error("Config validation error: {0}")]
    ConfigInvalid(String),
    
    #[error("Module {module} failed: {reason}")]
    ModuleFailed { module: String, reason: String },
}
```

**Validation Criteria:**
```bash
cargo test error_handling  # Error types compile and work
# Logs written to ~/.local/share/mybar/logs/
# ErrorBoundary catches and displays errors gracefully
```

**Dependencies:** Task 1

---

#### Task 14: State Management Setup
**Objective:** Implement Zustand state management with persistence

**Deliverables:**
- Zustand store: `src/store/index.ts`
- Module state slices: `src/store/modules/*.ts`
- Persistence middleware for config
- Selector hooks for performance
- TypeScript types for all state

**Store Structure:**
```typescript
// src/store/index.ts
import { create } from 'zustand';
import { persist } from 'zustand/middleware';

interface AppState {
  config: ConfigState;
  modules: ModulesState;
  ui: UIState;
  actions: AppActions;
}

export const useAppStore = create<AppState>()(
  persist(
    (set) => ({
      config: defaultConfig,
      modules: {},
      ui: { platform: 'unknown', error: null },
      actions: {
        setConfig: (config) => set((s) => ({ config: { ...s.config, ...config } })),
        updateModule: (module, state) => set((s) => ({ 
          modules: { ...s.modules, [module]: state }
        })),
      },
    }),
    { name: 'mybar-config' }
  )
);
```

**Validation Criteria:**
```bash
npm run test:store  # Store tests pass
# Config persists across restarts
# Module state updates correctly
```

**Dependencies:** Task 1

---

#### Task 15: Testing Infrastructure
**Objective:** Set up testing frameworks for frontend and backend

**Deliverables:**
- Vitest configuration for React components
- `@testing-library/react` setup
- Rust native tests with `cargo test`
- Mock Tauri APIs (`src/__mocks__/tauri.ts`)
- Test utilities (`src/test-utils.tsx`)
- CI test commands

**Test Structure:**
```
tests/
├── unit/
│   ├── rust/
│   │   ├── error_tests.rs
│   │   ├── config_tests.rs
│   │   └── platform_tests.rs
│   └── ts/
│       ├── store.test.ts
│       ├── hooks.test.ts
│       └── utils.test.ts
└── integration/
    ├── clock_integration.rs
    └── workspace_integration.rs
```

**Mock Tauri:**
```typescript
// src/__mocks__/tauri.ts
export const invoke = vi.fn();
export const listen = vi.fn(() => vi.fn());
```

**Validation Criteria:**
```bash
npm run test           # Vitest runs, all pass
cargo test             # Rust tests pass
npm run test:coverage  # >80% coverage
```

**Dependencies:** Task 1

---

### Phase 2: Foundation (Tasks 2-4, 16)

#### Task 2: Window Dock Management (X11 & Wayland)
**Objective:** Implement window as dock/panel with space reservation

**Deliverables:**
- Rust module: `src-tauri/src/window/dock.rs`
- Platform detection: `src-tauri/src/platform.rs`
- X11 support via `x11rb` (set struts, _NET_WM_WINDOW_TYPE_DOCK)
- Wayland support via `gtk-layer-shell` (exclusive zone)
- Configuration: position (top/bottom/left/right), height/width, monitor
- API: `set_dock_mode(window, position, size, monitor_id)`

**Platform Detection:**
```rust
pub fn detect_display_server() -> DisplayServer {
    if std::env::var("WAYLAND_DISPLAY").is_ok() {
        return DisplayServer::Wayland;
    }
    if std::env::var("DISPLAY").is_ok() {
        return DisplayServer::X11;
    }
    DisplayServer::Unknown
}
```

**Validation Criteria:**
```bash
# Test X11
startx /path/to/mybar  # Window appears as dock, other windows avoid it

# Test Wayland (Sway)
swaymsg bar mode invisible  # mybar reserves space at configured position

# Verify struts (X11)
xprop | grep _NET_WM_STRUT  # Shows strut values
```

**Edge Cases:**
- Unknown display server: Run as regular window, log warning
- Wayland without layer-shell support: Show warning, use regular window
- X11 without EWMH support: Fall back to basic docking
- Multi-DPI monitors: Position in physical pixels

**Dependencies:** Task 1, Task 13

---

#### Task 3: Core UI Component Library
**Objective:** Create base React components for bar construction

**Deliverables:**
- `Bar` component: Container with flex/grid layout, monitor prop
- `Section` component: Alignment (left/center/right), flex container
- `Module` base component: Props interface, data context consumer
- `ErrorBoundary` component: Per-module error catching
- Tailwind configuration with bar-specific theme
- TypeScript type definitions

**Component API:**
```tsx
interface BarProps {
  monitor?: number | 'all';
  position?: 'top' | 'bottom' | 'left' | 'right';
  height?: number;
  className?: string;
  children: React.ReactNode;
}

interface SectionProps {
  align: 'left' | 'center' | 'right';
  className?: string;
  children: React.ReactNode;
}

interface ModuleProps<T> {
  data?: T;
  className?: string;
  refreshInterval?: number;
  fallback?: React.ReactNode;
  onError?: (error: Error) => void;
}
```

**Error Boundary:**
```tsx
// src/components/ErrorBoundary.tsx
class ModuleErrorBoundary extends React.Component<Props, State> {
  static getDerivedStateFromError(error: Error) {
    return { hasError: true, error };
  }
  
  render() {
    if (this.state.hasError) {
      return this.props.fallback || <div className="module-error">!</div>;
    }
    return this.props.children;
  }
}
```

**Validation Criteria:**
```bash
npm run test:ui  # Component tests pass
# Manual: Create test layout renders correctly
# Error boundary catches errors, shows fallback
```

**Dependencies:** Task 1, Task 14

---

#### Task 4: Event Bridge System
**Objective:** Implement Rust-to-React real-time communication

**Deliverables:**
- Rust: `EventEmitter` struct with typed events
- Rust: Channel-based event system using `tokio::sync::broadcast`
- TypeScript: `useTauriEvent<T>(eventName, handler)` hook
- Event types: SystemData, WorkspaceUpdate, TrayUpdate, TimeUpdate
- Error recovery for dropped events
- Debouncing for high-frequency updates

**Event Structure:**
```rust
// src-tauri/src/events/types.rs
#[derive(Clone, Serialize)]
pub struct SystemEvent<T> {
    pub timestamp: u64,
    pub module: String,
    pub data: T,
}

#[derive(Clone, Serialize)]
#[serde(tag = "type")]
pub enum EventType {
    WorkspaceUpdate(WorkspaceData),
    TimeUpdate(TimeData),
    SystemInfo(SystemInfoData),
    TrayUpdate(TrayData),
    BatteryUpdate(BatteryData),
    Error { module: String, message: String },
}
```

**Event Constants:**
```typescript
// src/constants/events.ts
export const EVENTS = {
  CLOCK_UPDATE: 'clock:update',
  WORKSPACE_UPDATE: 'workspace:update',
  SYSTEM_INFO: 'system:info',
  TRAY_UPDATE: 'tray:update',
  BATTERY_UPDATE: 'battery:update',
  ERROR: 'module:error',
} as const;
```

**Validation Criteria:**
```bash
cargo test event_bridge  # Unit tests pass
# Integration: React receives events within 50ms of Rust emission
# High-frequency events (CPU) properly debounced
```

**Dependencies:** Task 1, Task 13

---

#### Task 16: Graceful Shutdown & Lifecycle
**Objective:** Handle application lifecycle and cleanup

**Deliverables:**
- Signal handling for SIGTERM, SIGINT, SIGHUP
- Config save on exit (if modified)
- D-Bus name release on shutdown
- IPC socket cleanup
- Window cleanup for all monitors
- Shutdown event for frontend

**Implementation:**
```rust
// src-tauri/src/shutdown.rs
use tokio::signal;

pub async fn setup_shutdown_handler(app: &AppHandle) {
    let app = app.clone();
    
    tokio::spawn(async move {
        let ctrl_c = signal::ctrl_c();
        let mut term = signal::unix::signal(SignalKind::terminate()).unwrap();
        let mut int = signal::unix::signal(SignalKind::interrupt()).unwrap();
        
        tokio::select! {
            _ = ctrl_c => {},
            _ = term.recv() => {},
            _ = int.recv() => {},
        }
        
        // Cleanup
        app.emit("shutdown", ()).ok();
        app.exit(0);
    });
}
```

**Validation Criteria:**
```bash
kill -TERM <pid>   # Gracefully saves config and exits
kill -INT <pid>    # Gracefully exits
Ctrl+C            # Gracefully exits
# D-Bus name released
# All windows closed cleanly
```

**Dependencies:** Task 4

---

### Phase 3: Core Modules (Tasks 5-8)

#### Task 5: Clock Module
**Objective:** Real-time clock with customizable format

**Deliverables:**
- Rust: `clock.rs` module emitting time events
- React: `<Clock format="HH:mm:ss" showSeconds={true} />` component
- Timezone support using `chrono-tz`
- 12/24h format support
- Configurable update interval (default: 1s)
- Error boundary with fallback display

**Module Interface:**
```tsx
interface ClockProps {
  format?: string;           // "HH:mm", "h:mm A", etc.
  timezone?: string;         // "UTC", "America/New_York"
  showSeconds?: boolean;
  className?: string;
  onUpdate?: (time: string) => void;
}
```

**Edge Cases:**
- Invalid timezone: Fall back to local, log warning
- System clock changed: Detect drift > 5s, re-sync
- Leap seconds: Handled by chrono library
- DST transition: Handled automatically by chrono-tz

**Validation Criteria:**
```bash
cargo test clock
# Clock displays correct time
# Updates every second (or configured interval)
# Invalid timezone falls back gracefully
# Format changes reflect immediately
```

**Dependencies:** Task 4

---

#### Task 6: System Info Module (CPU, Memory, Battery)
**Objective:** Display system resource usage

**Deliverables:**
- Rust: `system_info.rs` reading from `/proc/stat`, `/proc/meminfo`, `sysfs`
- React components:
  - `<CpuUsage />` - Percentage with optional graph
  - `<MemoryUsage />` - Used/total RAM
  - `<Battery level={20} />` - Icon with percentage, low battery warning
- Update interval: 2s default
- Efficient polling (only when visible)
- Error handling for missing resources

**Module Interface:**
```tsx
interface CpuUsageProps {
  showGraph?: boolean;
  graphHistory?: number;      // Data points to show (default: 60)
  warningThreshold?: number;   // 80% default
  refreshInterval?: number;    // ms, default 2000
}

interface MemoryUsageProps {
  showPercentage?: boolean;
  showSwap?: boolean;
  refreshInterval?: number;
}

interface BatteryProps {
  lowThreshold?: number;       // Default: 20
  criticalThreshold?: number;  // Default: 10
  showTimeRemaining?: boolean;
  icons?: { full: string; charging: string; low: string };
}
```

**Edge Cases:**
- No battery device: Component returns null, hidden entirely
- Multiple batteries: Display primary (BAT0), config option for aggregate
- Permission denied on /proc: Show "N/A", retry every 30s
- CPU core count varies: Dynamically detect core count
- Temperature sensors unavailable: Hide temperature display
- Battery status unknown: Show "Unknown" state

**Implementation Notes:**
```rust
// Battery detection
fn get_batteries() -> Vec<BatteryInfo> {
    let power_supply = std::fs::read_dir("/sys/class/power_supply")?;
    power_supply
        .filter_map(|entry| {
            let path = entry.ok()?.path();
            if path.join("type").read_to_string().ok()?.trim() == "Battery" {
                Some(read_battery_info(&path))
            } else {
                None
            }
        })
        .collect()
}
```

**Validation Criteria:**
```bash
cargo test system_info
# CPU values match `top` within 5%
# Battery percentage matches `acpi` or sysfs
# No battery: module hidden entirely
# Permission errors: show "N/A"
```

**Dependencies:** Task 4

---

#### Task 7: i3/Sway Workspace Module
**Objective:** Display and control i3/Sway workspaces

**Deliverables:**
- Rust: `i3_ipc.rs` subscribing to i3/Sway IPC socket
- React: `<i3Workspaces />` component
- React: `<CurrentWindow />` component for focused window title
- Features:
  - Show all workspaces with labels
  - Highlight active workspace
  - Indicate urgent workspaces
  - Click to switch workspace
  - Support named workspaces and icons
  - Graceful fallback when not in i3/Sway

**Data Structure:**
```rust
#[derive(Clone, Serialize)]
pub struct WorkspaceData {
    pub id: i32,
    pub name: String,
    pub num: Option<i32>,
    pub is_active: bool,
    pub is_urgent: bool,
    pub is_focused: bool,
    pub output: String,          // Monitor name
    pub window_count: i32,
}

#[derive(Clone, Serialize)]
pub struct WindowData {
    pub id: u64,
    pub name: String,
    pub workspace: i32,
    pub is_focused: bool,
}
```

**Socket Detection:**
```rust
// src-tauri/src/modules/i3_ipc.rs
pub fn find_ipc_socket() -> Option<PathBuf> {
    let uid = unsafe { libc::getuid() };
    
    // Try i3 socket first
    let i3_pattern = format!("/run/user/{}/i3/ipc-socket.*", uid);
    if let Some(socket) = glob(&i3_pattern).ok()?.next() {
        return Some(socket);
    }
    
    // Try sway socket
    let sway_pattern = format!("/run/user/{}/sway-ipc.*", uid);
    if let Some(socket) = glob(&sway_pattern).ok()?.next() {
        return Some(socket);
    }
    
    // Check SWAYSOCK env var
    std::env::var("SWAYSOCK").ok().map(PathBuf::from)
}
```

**Edge Cases:**
- Not running under i3/Sway: Hide module, log info
- IPC socket not found: Check SWAYSOCK env var, then hide
- IPC connection lost: Retry 3x with 1s backoff, then hide
- Workspace name is number: Display as-is or with icon
- Empty workspace: Show workspace number, dimmed style
- Hybrid (i3 on Wayland): Expected to work, may have issues
- UTF-8 workspace names: Handle properly with Rust strings

**Module Interface:**
```tsx
interface i3WorkspacesProps {
  showNames?: boolean;        // Show workspace names vs numbers
  showEmpty?: boolean;        // Show empty workspaces
  icons?: Record<string, string>;  // workspace name -> icon
  onClick?: (workspace: Workspace) => void;
  className?: string;
}

interface CurrentWindowProps {
  maxLength?: number;         // Truncate title
  showAppName?: boolean;
  className?: string;
}
```

**Validation Criteria:**
```bash
cargo test i3_ipc
# Running under i3/Sway: Shows correct workspaces
# Not under i3/Sway: Module hidden
# Clicking switches workspace
# Urgent workspaces highlighted
# Connection lost: retries, then hides
```

**Dependencies:** Task 4

---

#### Task 8: System Tray Module (SNI/D-Bus)
**Objective:** Display system tray icons from applications

**Deliverables:**
- Rust: `tray.rs` implementing StatusNotifierWatcher
- D-Bus service registration with `zbus`
- Icon extraction from SNI items (PNG, SVG, XPM)
- React: `<Tray />` component rendering icons
- Click handlers for tray menu (context menu via D-Bus)
- Support for both AppIndicator and SNI protocols
- Overflow handling for limited space

**D-Bus Service:**
```rust
// src-tauri/src/modules/tray.rs
const SNW_SERVICE: &str = "org.kde.StatusNotifierWatcher";
const SNW_PATH: &str = "/StatusNotifierWatcher";

pub async fn register_watcher() -> Result<Watcher> {
    let connection = zbus::Connection::session().await?;
    
    // Try to register as watcher
    match connection.request_name(SNW_SERVICE).await {
        Ok(_) => {
            // We own the name, register as watcher
            Watcher::new(&connection).await
        }
        Err(_) => {
            // Another watcher exists, register as item instead
            log::info!("StatusNotifierWatcher already registered, using as client");
            Watcher::as_client(&connection).await
        }
    }
}
```

**TrayItem Structure:**
```rust
#[derive(Clone, Serialize)]
pub struct TrayItem {
    pub id: String,
    pub service: String,         // D-Bus service name
    pub object_path: String,      // D-Bus object path
    pub icon_name: String,
    pub icon_pixmap: Option<Vec<u8>>,
    pub tooltip: Option<String>,
    pub status: String,           // Passive, Active, NeedsAttention
    pub menu_path: Option<String>,
}
```

**Edge Cases:**
- D-Bus unavailable: Hide module, log info
- SNW already registered: Register as StatusNotifierItem (client mode)
- Icon theme not found: Show placeholder icon
- Icon format unsupported (XPM): Convert or show placeholder
- Menu not provided: Show empty menu on click
- Application exits: Remove icon from tray
- Application crashes: Remove icon after timeout
- High DPI icons: Scale appropriately
- Too many icons: Show overflow dropdown

**Module Interface:**
```tsx
interface TrayProps {
  iconSize?: number;           // Default: 16
  maxIcons?: number;           // Show "+N" overflow
  onIconClick?: (item: TrayItem) => void;
  overflowStrategy?: 'dropdown' | 'scroll' | 'hide';
  className?: string;
}

interface TrayIconProps {
  item: TrayItem;
  size: number;
  onClick?: () => void;
  onRightClick?: () => void;
}
```

**Validation Criteria:**
```bash
cargo test tray
# Discord/Slack/nm-applet icons appear when apps run
# Clicking opens context menu (if supported)
# D-Bus unavailable: module hidden
# Icons update on state changes
# Memory stable (<5MB increase over 100 icons)
```

**Dependencies:** Task 4

---

### Phase 4: Advanced Features (Tasks 9-12)

#### Task 9: Multi-Monitor Support
**Objective:** Display bar on multiple monitors with independent content

**Deliverables:**
- Rust: Monitor detection via `xrandr` (X11) or `wlr-output-management` (Wayland)
- Create one WebviewWindow per monitor
- Pass `monitor_id` to each instance via props
- Per-monitor configuration support in config
- Handle monitor hot-plugging (add/remove)

**Monitor Detection:**
```rust
// X11
fn get_x11_monitors(display: &Display) -> Vec<MonitorInfo> {
    // Use x11rb to query screen resources
    // Get primary monitor, positions, sizes
}

// Wayland  
fn get_wayland_monitors() -> Vec<MonitorInfo> {
    // Use wlr-output-management protocol
    // Or parse swaymsg output
}
```

**Edge Cases:**
- Monitor hot-unplug: Close window for that monitor, update config
- Monitor disconnected during session: Detect via event, cleanup
- Primary monitor change: Re-detect all, update positions
- Different DPI per monitor: Scale windows with physical pixels
- Monitor with no output: Skip that monitor
- Virtual monitors: Handle same as physical
- Monitor rotation: Detect and adjust bar orientation

**Configuration:**
```json
{
  "monitors": {
    "all": { "modules": [...] },
    "HDMI-1": { "modules": [...], "position": "bottom" },
    "eDP-1": { "modules": [...] }
  }
}
```

**Validation Criteria:**
```bash
cargo test monitor
# Bar appears on all connected monitors
# Each bar shows configured content
# Monitor hot-plug detected within 2s
# Primary monitor correctly identified
# Different DPI monitors position correctly
```

**Dependencies:** Task 2, Task 3

---

#### Task 10: Custom Module API
**Objective:** Allow users to create custom modules

**Deliverables:**
- `useSystemData()` hook for accessing all system events
- `useModuleData<T>(moduleName)` for specific module data
- `useConfig()` hook for accessing configuration
- `registerModule(name, rustHandler)` API (optional advanced)
- Documentation and example custom module
- TypeScript type exports for module development

**Hook API:**
```tsx
// src/hooks/useSystemData.ts
export function useSystemData<T>(eventType: string): T | null {
  const [data, setData] = useState<T | null>(null);
  
  useTauriEvent<T>(eventType, (event) => {
    setData(event.payload);
  });
  
  return data;
}

// src/hooks/useModuleData.ts
export function useModuleData<T>(moduleName: string): T | null {
  const moduleState = useAppStore((s) => s.modules[moduleName]);
  return moduleState as T | null;
}

// src/hooks/useConfig.ts
export function useConfig(): ConfigState {
  return useAppStore((s) => s.config);
}
```

**Example Custom Module:**
```tsx
// src/modules/custom/WeatherModule.tsx
import { useSystemData } from '../hooks/useSystemData';

export const WeatherModule: React.FC = () => {
  const weather = useSystemData<WeatherData>('weather:update');
  
  if (!weather) return <span>Loading...</span>;
  
  return (
    <span>
      {weather.temp}°C {weather.condition}
    </span>
  );
};
```

**Validation Criteria:**
```bash
npm run test:hooks
# Custom module receives data correctly
# Renders in bar layout
# Types exported correctly
# Example module compiles and runs
```

**Dependencies:** Task 4, Task 3

---

#### Task 11: Configuration System
**Objective:** User configuration without code changes

**Deliverables:**
- Config file: `~/.config/mybar/config.json`
- JSON schema for validation
- Runtime config reload (hot-reload)
- Default configuration for missing fields
- Config migration for version upgrades
- Error messages for invalid config

**Configuration Schema:**
```typescript
interface Config {
  version: string;              // Schema version for migrations
  position: 'top' | 'bottom' | 'left' | 'right';
  height: number;
  monitors: 'all' | number | number[];
  theme: ThemeConfig;
  modules: ModuleConfig[];
}

interface ModuleConfig {
  type: string;
  enabled: boolean;
  position: 'left' | 'center' | 'right';
  order: number;
  config: Record<string, unknown>;
}

interface ThemeConfig {
  background: string;
  foreground: string;
  accent: string;
  warning: string;
  error: string;
  font: string;
  fontSize: number;
}
```

**Hot Reload:**
```rust
// src-tauri/src/config.rs
use notify::{Watcher, RecursiveMode, watcher};

pub fn watch_config(app: AppHandle) {
    let (tx, rx) = std::sync::mpsc::channel();
    let mut watcher = watcher(tx, Duration::from_millis(100)).unwrap();
    
    watcher.watch(
        dirs::config_dir().join("mybar/config.json"),
        RecursiveMode::NonRecursive
    ).unwrap();
    
    std::thread::spawn(move || {
        while rx.recv().is_ok() {
            if let Ok(config) = load_config() {
                app.emit("config:updated", config).ok();
            }
        }
    });
}
```

**Validation:**
```rust
pub fn validate_config(config: &Value) -> Result<Config, ConfigError> {
    // Check required fields
    // Validate types
    // Validate ranges (height > 0, etc.)
    // Validate module configs
    // Return typed Config or error with path
}

pub fn migrate_config(config: Value, from_version: &str) -> Value {
    // Apply migrations for version upgrades
}
```

**Edge Cases:**
- Config file not found: Create default config
- Invalid JSON syntax: Show error notification, use defaults
- Missing required fields: Use defaults for those fields
- Unknown module type: Log warning, skip module
- Config locked by another process: Use in-memory copy, retry save
- Permission denied on config dir: Use XDG fallback, show warning
- Config migration needed: Auto-migrate, backup old config

**Validation Criteria:**
```bash
cargo test config
# Config changes apply within 500ms
# Invalid config: helpful error with path
# Defaults work without config file
# Old configs migrated correctly
```

**Dependencies:** Tasks 5, 6, 7, 8

---

#### Task 12: Performance Optimization
**Objective:** Meet performance goals

**Goals:**
- Cold boot: <200ms to first render
- Idle RAM: <60MB
- CPU usage: <1% average
- Event latency: <50ms

**Deliverables:**
- Preact production build (alternative entry point)
- Event debouncing/throttling at source
- Virtualization for workspace lists
- Lazy module loading (code splitting)
- Memory profiling with `valgrind`/`heaptrack`
- Performance benchmark suite

**Preact Migration:**
```typescript
// vite.config.prod.ts
export default defineConfig({
  resolve: {
    alias: {
      react: 'preact/compat',
      'react-dom': 'preact/compat',
    },
  },
  build: {
    rollupOptions: {
      output: {
        manualChunks: {
          'vendor': ['preact', 'zustand'],
          'tauri': ['@tauri-apps/api'],
        },
      },
    },
  },
});
```

**Debouncing:**
```rust
// High-frequency events debounced at source
pub struct DebouncedEmitter<T> {
    last_emit: Instant,
    min_interval: Duration,
    pending: Option<T>,
}

impl<T: Clone + Send + 'static> DebouncedEmitter<T> {
    pub fn emit(&mut self, event: T, app: &AppHandle) {
        let now = Instant::now();
        if now.duration_since(self.last_emit) >= self.min_interval {
            app.emit("event", &event).ok();
            self.last_emit = now;
        } else {
            self.pending = Some(event);
        }
    }
}
```

**Performance Metrics:**
```bash
# benchmarks/performance.sh
echo "Testing cold boot time..."
hyperfine './target/release/mybar --oneshot' --warmup 0

echo "Testing memory usage..."
/usr/bin/time -v ./target/release/mybar &
PID=$!
sleep 5
cat /proc/$PID/status | grep VmRSS

echo "Testing CPU usage..."
pidstat -p $PID 1 60 | tail -1 | awk '{print $8}'
```

**Validation Criteria:**
```bash
npm run build:prod
cargo build --release
./scripts/benchmark.sh

# Metrics:
# Cold boot: <200ms
# Idle RAM: <60MB RSS
# CPU: <1% average over 60s
# Bundle size: <50KB gzip
```

**Dependencies:** All previous tasks

---

## Module Reference

### Built-in Modules

| Module | Description | Rust Backend | React Component | Optional | Fallback |
|--------|-------------|--------------|------------------|----------|----------|
| Clock | Time display | clock.rs | `<Clock />` | No | Always show |
| CpuUsage | CPU percentage | system_info.rs | `<CpuUsage />` | Yes | Hide on error |
| MemoryUsage | RAM usage | system_info.rs | `<MemoryUsage />` | Yes | Hide on error |
| Battery | Battery status | system_info.rs | `<Battery />` | Yes | Hide if no battery |
| i3Workspaces | Workspace list | i3_ipc.rs | `<i3Workspaces />` | Yes | Hide if not i3/Sway |
| CurrentWindow | Active window | i3_ipc.rs | `<CurrentWindow />` | Yes | Hide if not i3/Sway |
| Tray | System tray | tray.rs | `<Tray />` | Yes | Hide if no D-Bus |

---

## File Structure

```
mybar/
├── src-tauri/
│   ├── src/
│   │   ├── main.rs
│   │   ├── lib.rs
│   │   ├── error.rs           # Task 13
│   │   ├── logging.rs         # Task 13
│   │   ├── platform.rs        # Task 2
│   │   ├── state.rs           # Task 14
│   │   ├── shutdown.rs        # Task 16
│   │   ├── config.rs          # Task 11
│   │   ├── window/
│   │   │   ├── mod.rs
│   │   │   ├── dock.rs        # Task 2
│   │   │   └── monitor.rs     # Task 9
│   │   ├── modules/
│   │   │   ├── mod.rs
│   │   │   ├── clock.rs       # Task 5
│   │   │   ├── system_info.rs # Task 6
│   │   │   ├── i3_ipc.rs      # Task 7
│   │   │   └── tray.rs        # Task 8
│   │   └── events/
│   │       ├── mod.rs
│   │       ├── emitter.rs     # Task 4
│   │       └── types.rs       # Task 4
│   ├── Cargo.toml
│   └── tauri.conf.json
├── src/
│   ├── main.tsx
│   ├── App.tsx
│   ├── components/
│   │   ├── Bar.tsx            # Task 3
│   │   ├── Section.tsx        # Task 3
│   │   ├── Module.tsx         # Task 3
│   │   └── ErrorBoundary.tsx  # Task 13
│   ├── modules/
│   │   ├── Clock.tsx          # Task 5
│   │   ├── CpuUsage.tsx       # Task 6
│   │   ├── MemoryUsage.tsx    # Task 6
│   │   ├── Battery.tsx        # Task 6
│   │   ├── i3Workspaces.tsx   # Task 7
│   │   ├── CurrentWindow.tsx  # Task 7
│   │   └── Tray.tsx           # Task 8
│   ├── store/
│   │   ├── index.ts          # Task 14
│   │   └── modules/           # Task 14
│   ├── hooks/
│   │   ├── useTauriEvent.ts   # Task 4
│   │   ├── useSystemData.ts   # Task 10
│   │   ├── useModuleData.ts   # Task 10
│   │   ├── useConfig.ts       # Task 11
│   │   └── useErrorHandler.ts # Task 13
│   ├── contexts/
│   │   └── ConfigContext.tsx  # Task 11
│   ├── utils/
│   │   ├── platform.ts        # Task 2
│   │   └── constants.ts       # All
│   ├── styles/
│   │   └── tailwind.css
│   └── __mocks__/
│       └── tauri.ts           # Task 15
├── tests/
│   ├── unit/
│   │   ├── rust/
│   │   └── ts/
│   └── integration/
├── docs/
│   └── custom-modules.md
├── scripts/
│   ├── benchmark.sh           # Task 12
│   └── release.sh
├── package.json
├── vite.config.ts
├── vite.config.prod.ts        # Task 12
├── tailwind.config.js
├── tsconfig.json
├── Cargo.toml
├── PRD.md
└── TODO.json
```

---

## Task Execution Order

```
Phase 1: Infrastructure
├── Task 1: Project Setup
├── Task 13: Error Handling & Logging (depends: 1)
├── Task 14: State Management (depends: 1)
└── Task 15: Testing Infrastructure (depends: 1)

Phase 2: Foundation
├── Task 2: Window Dock (depends: 1, 13)
├── Task 3: UI Components (depends: 1, 14)
├── Task 4: Event Bridge (depends: 1, 13)
└── Task 16: Graceful Shutdown (depends: 4)

Phase 3: Core Modules (parallel after Phase 2)
├── Task 5: Clock (depends: 4)
├── Task 6: System Info (depends: 4)
├── Task 7: i3/Sway (depends: 4)
└── Task 8: Tray (depends: 4)

Phase 4: Advanced Features
├── Task 9: Multi-Monitor (depends: 2, 3)
├── Task 10: Custom API (depends: 4, 3)
├── Task 11: Configuration (depends: 5-8)
└── Task 12: Performance (depends: all)
```

---

## Commit Strategy

Each task should be committed separately with clear messages:

```
task-1: Initialize Tauri project with React, Tailwind, and Zustand

task-13: Implement error handling and logging infrastructure

task-14: Add Zustand state management with persistence

task-15: Set up testing infrastructure with Vitest

task-2: Implement window dock management for X11 and Wayland

task-3: Create core UI components (Bar, Section, Module, ErrorBoundary)

task-4: Implement Rust-to-React event bridge system

task-16: Add graceful shutdown and lifecycle management

task-5: Add Clock module with timezone and format support

task-6: Add System Info modules (CPU, Memory, Battery)

task-7: Add i3/Sway workspace integration with graceful fallback

task-8: Add system tray support via D-Bus SNI

task-9: Implement multi-monitor support with hot-plug handling

task-10: Add custom module API with hooks

task-11: Add configuration system with hot-reload

task-12: Optimize performance - Preact build, benchmarks
```

---

## Dependencies

### Rust Dependencies (Cargo.toml)

```toml
[dependencies]
tauri = { version = "2.0", features = ["devtools"] }
serde = { version = "1.0", features = ["derive"] }
serde_json = "1.0"
tokio = { version = "1.35", features = ["full"] }
tracing = "0.1"
tracing-subscriber = { version = "0.3", features = ["env-filter"] }
thiserror = "1.0"
anyhow = "1.0"
chrono = { version = "0.4", features = ["serde"] }
chrono-tz = "0.8"
zbus = { version = "4.0", features = ["tokio"] }
x11rb = { version = "0.13", features = ["allow-1-15"] }
notify = "6.1"
dirs = "5.0"

[build-dependencies]
tauri-build = "2.0"
```

### NPM Dependencies (package.json)

```json
{
  "dependencies": {
    "react": "^18.2.0",
    "react-dom": "^18.2.0",
    "zustand": "^4.5.0",
    "@tauri-apps/api": "^2.0.0"
  },
  "devDependencies": {
    "typescript": "^5.3.0",
    "vite": "^5.0.0",
    "vitest": "^1.2.0",
    "@testing-library/react": "^14.0.0",
    "@testing-library/jest-dom": "^6.0.0",
    "tailwindcss": "^3.4.0",
    "preact": "^10.19.0"
  }
}
```