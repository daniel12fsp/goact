# Traybar Module

System tray support for X11 displays using the XEmbed protocol.

## Overview

The traybar module integrates system tray icons into the status bar using the XEmbed protocol. It acquires the `_NET_SYSTEM_TRAY_Sn` selection and embeds application icons directly into the bar.

## Requirements

- **Capability**: `CapIPC` - Required for X11 selection management
- **Display**: X11 only (Wayland not currently supported)
- **Integration**: Works with XEmbed-compliant applications

## Configuration

### Basic Configuration

```toml
[modules.traybar]
enabled = true
icon_size = 24
spacing = 4
```

### Configuration Options

| Option | Type | Default | Description |
|--------|------|---------|-------------|
| `enabled` | bool | `true` | Enable or disable the module |
| `icon_size` | int | `24` | Size of tray icons in pixels |
| `spacing` | int | `4` | Spacing between icons in pixels |

### Example Configurations

#### Standard Configuration

```toml
[modules]
order = ["workspace", "space", "datetime", "traybar"]

[modules.traybar]
enabled = true
icon_size = 24
spacing = 4
```

#### High DPI Configuration

```toml
[modules.traybar]
enabled = true
icon_size = 32
spacing = 8
```

#### Compact Configuration

```toml
[modules.traybar]
enabled = true
icon_size = 16
spacing = 2
```

#### Disabled Configuration

```toml
[modules.traybar]
enabled = false
```

## Behavior

### Graceful Degradation

The module gracefully handles errors without crashing the bar:

- **No X11 Display**: Returns `"No Tray"` error indicator
- **Selection Already Owned**: Returns `"Tray Busy"` error indicator
- **Connection Lost**: Automatically handles X11 disconnections

### Error Indicators

| State | Indicator | Meaning |
|-------|-----------|---------|
| No display | `! No Tray` | X11 display not available (e.g., Wayland) |
| Selection owned | `! Tray Busy` | Another application owns system tray |
| Icons available | Icons | Normal operation with embedded icons |

### Icon Management

- Applications request docking via `_NET_SYSTEM_TRAY_OPCODE`
- Icons are embedded using XEmbed protocol
- Icon state: `Docking` → `Embedded` → `Removed`
- Visibility: Only `Docking` and `Embedded` icons are shown

### Selection Acquisition

1. Create invisible container window
2. Acquire `_NET_SYSTEM_TRAY_Sn` selection (n = screen number)
3. Send `MANAGER` client message to root window
4. Listen for `SYSTEM_TRAY_REQUEST_DOCK` messages

## Architecture

```
┌─────────────────────────────────────────────┐
│           TraybarModule                     │
│  ┌────────────────────────────────────────┐ │
│  │         Module Interface               │ │
│  │  - Name(): string                       │ │
│  │  - Capabilities(): []Capability         │ │
│  │  - Output(ctx): (*RenderTree, error)    │ │
│  │  - Start(ctx, host): error              │ │
│  │  - Stop(): error                        │ │
│  └────────────────────────────────────────┘ │
│  ┌────────────────────────────────────────┐ │
│  │         TrayHost (X11)                  │ │
│  │  - X11 connection                      │ │
│  │  - Selection ownership                 │ │
│  │  - XEmbed message handling             │ │
│  │  - Icon window management              │ │
│  └────────────────────────────────────────┘ │
└─────────────────────────────────────────────┘
```

### XEmbed Protocol Flow

```
Application           TrayHost            BarRender
     │                    │                    │
     │ REQUEST_DOCK       │                    │
     ├───────────────────>│                    │
     │                    │                    │
     │                    │ EMBEDDED_NOTIFY    │
     │<───────────────────┤                    │
     │                    │                    │
     │                    │ GetIcons()         │
     │                    ├───────────────────>│
     │                    │                    │
     │                    │ RenderTree         │
     │                    │<───────────────────┤
     │                    │                    │
```

### State Machine

```
┌──────────┐
│ Docking  │ (initial)
└────┬─────┘
     │ XEMBED_EMBEDDED_NOTIFY
     ▼
┌──────────┐
│ Embedded │ (visible)
└────┬─────┘
     │ Window destroy / error
     ▼
┌──────────┐
│ Removed  │ (not visible)
└──────────┘
```

## Implementation Details

### Files

- `internal/module/traybar/traybar.go`: Module implementation
- `internal/display/tray/x11_tray.go`: X11 tray host
- `internal/display/tray/protocol.go`: XEmbed protocol constants
- `internal/display/tray/icon.go`: Icon data structures

### Key Types

```go
type TraybarModule struct {
    host     module.ModuleHost
    trayHost tray.Host
    iconSize int
    spacing  int
    mu       sync.RWMutex
    stopChan chan struct{}
}

type TrayHost struct {
    conn   *xgb.Conn
    screen *xproto.ScreenInfo
    window xproto.Window
    icons    IconList
    owning   bool
}
```

## Limitations

### Current Limitations

1. **X11 Only**: No Wayland support (requires layer-shell protocol)
2. **Single Display**: Only one system tray per X11 display
3. **Limited Metadata**: Cannot extract application name from icons
4. **No Icon Scaling**: Icons must match configured `icon_size`
5. **No Click Handling**: Icon interactions not yet implemented

### Known Issues

- **Selection Race**: If another tray acquires selection during startup, shows "Tray Busy"
- **Icon Loss**: Icons may disappear if X11 connection is lost
- **Memory**: Icon windows not properly garbage collected (low impact)

## Security Considerations

### Capabilities Required

- `CapIPC`: Required for X11 selection management and window property access

### Sandbox Restrictions

- No filesystem access required
- No exec permissions needed
- No network access needed
- Limited to X11 IPC

### Attack Surface

- XEmbed protocol message parsing
- X11 client message handling
- Window property reads

Mitigations:
- Input validation on all X11 messages
- Panic recovery in event loop
- Graceful error handling

## Testing

### Unit Tests

```bash
go test ./internal/module/traybar
go test ./internal/display/tray
```

### Integration Tests

```bash
go test ./internal/module/traybar -run Integration
```

### Race Detection

```bash
go test -race ./internal/module/traybar
go test -race ./internal/display/tray
```

### Concurrent Tests

```bash
go test ./internal/module/traybar -run TestConcurrent
```

## Troubleshooting

See `docs/troubleshooting/traybar.md` for common issues and solutions.

## Future Enhancements

1. Wayland support via layer-shell and status_notifier protocol
2. Icon click/scroll event handling
3. Icon tooltips and status text
4. Icon ordering and priority
5. Per-icon configuration (size, visibility)
6. Icon theme support
7. Animated icon handling