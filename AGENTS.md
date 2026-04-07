# my_bar - Status Bar for X11/Wayland

## Overview

Lightweight status bar written in Go for X11 and Wayland. Secure-by-design architecture with capability-based module permissions, structured rendering, and cross-platform support.

## Architecture

```
┌───────────────────────────────────────────────────────────────────┐
│                         my_bar (main)                            │
│  ┌─────────────────────────────────────────────────────────────┐  │
│  │                    Bar (orchestrator)                      │  │
│  │  ┌──────────────────────────────────────────────────────┐  │  │
│  │  │              Module Host (sandbox)                   │  │  │
│  │  │  ┌──────────┬──────────┬──────────┬──────────┐      │  │  │
│  │  │  │ Module 1 │ Module 2 │  ...     │ Module N │      │  │  │
│  │  │  └──────────┴──────────┴──────────┴──────────┘      │  │  │
│  │  │       ↑ Capability-checked resource access          │  │  │
│  │  └──────────────────────────────────────────────────────┘  │  │
│  │                        ↓ Structured RenderTree              │  │
│  │              ┌──────────────────────┐                       │  │
│  │              │    Renderer (Gio)    │                       │  │
│  │              └──────────────────────┘                       │  │
│  └─────────────────────────────────────────────────────────────┘  │
│  ┌──────────────────┐  ┌──────────────────┐                     │
│  │ Display Backend  │  │  WM Integration   │                     │
│  │  ┌─────┬───────┐ │  │ ┌────┬───────────┐│                     │
│  │  │ X11 │Wayland│ │  │ │ i3 │ Sway      ││                     │
│  │  │     │       │ │  │ │    │ Hyprland  ││                     │
│  │  └─────┴───────┘ │  │ └────┴───────────┘│                     │
│  └──────────────────┘  └──────────────────┘                     │
└───────────────────────────────────────────────────────────────────┘
```

## Security Architecture

### Capability Model

Each module declares required capabilities. Runtime enforces strict boundaries.

```go
type Capability string

const (
    CapFilesystem Capability = "filesystem"  // Read config files
    CapNetwork    Capability = "network"     // HTTP requests
    CapIPC        Capability = "ipc"         // Window manager protocols
    CapExec       Capability = "exec"        // Execute commands (requires user opt-in)
)
```

### Module Security

```go
type Module interface {
    Name() string
    Capabilities() []Capability           // Declare what's needed
    Output(ctx context.Context) (*RenderTree, error)  // Structured, not raw HTML
    Start(ctx context.Context, host ModuleHost) error
    Stop() error
}

type ModuleHost interface {
    // Permission-checked resource access
    OpenConfig(path string) (io.ReadCloser, error)
    Subscribe(events ...EventType) <-chan Event
    Schedule(d time.Duration, fn func())
}
```

### Security Checklist

- [ ] **Capability Enforcement**: Modules can only access declared capabilities
- [ ] **Resource Limits**: Per-module goroutine limits, memory quotas, update frequency
- [ ] **Input Sanitization**: No raw HTML, RenderTree validation, script tag prevention
- [ ] **Panic Recovery**: Per-module goroutines with recover() to prevent cascade failures
- [ ] **Config Permissions**: Config file should be `chmod 0600`
- [ ] **No Arbitrary Execution**: `CapExec` requires explicit user enable in config

## Module Interface

### Capability Declaration

```go
type DateTimeModule struct {
    format string
}

func (m *DateTimeModule) Capabilities() []Capability {
    return nil  // No special capabilities needed
}
```

### Structured Output (RenderTree)

**No raw HTML strings.** Modules output structured data that the renderer validates.

```go
type RenderTree struct {
    Root *Node
}

type Node struct {
    Type     NodeType     // Container, Text, Icon, Progress
    Children []*Node
    Text     string       // Automatically escaped
    Style    Style
    Action   *Action      // Click handlers
}

type Style struct {
    Color       *Color
    Background  *Color
    FontSize    int
    FontWeight  int
    Padding     [4]int
    Margin      [4]int
}
```

### Example Output

```go
func (m *DateTimeModule) Output(ctx context.Context) (*RenderTree, error) {
    return &RenderTree{
        Root: &Node{
            Type: NodeContainer,
            Children: []*Node{{
                Type: NodeText,
                Text: time.Now().Format(m.format),  // Auto-escaped
                Style: Style{Color: &Color{255, 255, 255, 255}},
            }},
        },
    }, nil
}
```

## Display Backend Abstraction

### Backend Interface

```go
type DisplayBackend interface {
    Init(cfg *Config) error
    CreateBar(opts BarOptions) (BarSurface, error)
    ProcessEvents() error
    Close() error
}
```

### Implementations

1. **X11Backend**: Uses gioui (X11) or xgb
2. **WaylandBackend**: Uses `go.wayland.org/client` with wlr-layer-shell protocol

### Auto-Detection

```
if $WAYLAND_DISPLAY != "":
    use WaylandBackend
else if $DISPLAY != "":
    use X11Backend
else:
    error("No display server detected")
```

### Wayland Specifics

- Protocol: `zwlr-layer-shell-unstable-v1`
- Layer: `ZWLR_LAYER_SHELL_OVERLAY`
- Anchor: Top/bottom + left/right for bar placement
- Exclusive zone: Bar height for reserved screen area

## Window Manager Integration

### WM Interface

```go
type WindowManager interface {
    Name() string
    GetWorkspaces() ([]Workspace, error)
    SwitchWorkspace(id string) error
    Subscribe() <-chan WMEvent
    Close() error
}

type Workspace struct {
    ID      string
    Name    string
    Visible bool
    Urgent  bool
}
```

### Adapters

1. **I3Adapter**: i3 IPC socket (X11/i3)
2. **SwayAdapter**: i3-compatible IPC (Wayland/Sway)
3. **HyprlandAdapter**: `hyprctl` socket (Wayland/Hyprland)
4. **GenericWaylandAdapter**: Minimal support, no workspaces

### Detection

```
if $HYPRLAND_INSTANCE_SIGNATURE != "":
    use HyprlandAdapter
else if $SWAYSOCK != "":
    use SwayAdapter
else if $I3SOCK exists or /run/user/$UID/i3/ipc-socket*:
    use I3Adapter
else:
    use GenericWaylandAdapter (limited functionality)
```

## Module Registry

### Registration Pattern

Built-in modules register at init time:

```go
func init() {
    registry.Register("datetime", datetime.New)
    registry.Register("workspace", workspace.New)
    registry.Register("space", space.New)
}
```

### External Plugins

```toml
[modules.weather]
enabled = true
plugin = "weather-plugin.so"  # Loaded from ~/.local/share/my_bar/plugins/
capabilities = ["network"]
update_interval = "5m"
```

### Security

- Plugins sandboxed with seccomp (if available)
- Runtime validation of plugin signatures (optional)
- Capability verification before execution

## Configuration

### Secure Defaults

```toml
[bar]
display = "auto"      # auto | x11 | wayland
position = "top"
height = 30

[security]
allow_exec = false    # Must explicitly enable for CapExec modules
allow_network = false # Must explicitly enable for CapNetwork modules
max_update_hz = 30    # Prevent CPU spinning
config_permissions = "strict"  # Require 0600 on config file

[modules]
order = ["workspace", "space", "datetime"]

[modules.workspace]
enabled = true
backend = "auto"      # auto | i3 | sway | hyprland

[modules.datetime]
enabled = true
format = "2006-01-02 15:04:05"
```

### Validation

Config validation enforces:

- File permissions check (0700 on directory, 0600 on config)
- Module capability conflicts detection
- Plugin path validation (no relative paths outside plugin dir)
- Resource limit sanity checks

## Built-in Modules

### 1. Workspace Module

**Capabilities:** `CapIPC`

Shows workspaces from the active window manager. Supports:

- i3/Sway (via IPC socket)
- Hyprland (via hyprctl)
- Click to switch workspace

**Configuration:**

```toml
[modules.workspace]
enabled = true
backend = "auto"  # Detect i3/sway/hyprland automatically
```

### 2. Date/Time Module

**Capabilities:** None

Shows current date/time with configurable format.

**Configuration:**

```toml
[modules.datetime]
enabled = true
format = "2006-01-02 15:04:05"
```

### 3. Space Module

**Capabilities:** None

Flexible spacer that expands to fill available width.

**Configuration:**

```toml
[modules.space]
enabled = true
```

## File Structure

```
my_bar/
├── main.go
├── internal/
│   ├── bar/
│   │   ├── bar.go              # Bar orchestrator
│   │   └── host.go              # Module host with sandbox
│   ├── config/
│   │   ├── config.go            # Config struct
│   │   └── validate.go          # Security validation
│   ├── display/
│   │   ├── backend.go           # DisplayBackend interface
│   │   ├── x11.go               # X11 implementation
│   │   └── wayland.go           # Wayland implementation
│   ├── module/
│   │   ├── types.go             # Module interface, RenderTree
│   │   ├── sandbox.go           # Resource limits, panic recovery
│   │   ├── datetime/
│   │   │   └── datetime.go
│   │   ├── space/
│   │   │   └── space.go
│   │   └── workspace/
│   │       └── workspace.go
│   ├── registry/
│   │   └── registry.go          # Module registration
│   ├── render/
│   │   ├── renderer.go          # RenderTree → Gio
│   │   └── sanitize.go          # Input validation
│   └── wm/
│       ├── manager.go           # WindowManager interface
│       ├── i3.go
│       ├── sway.go
│       ├── hyprland.go
│       └── generic.go
├── config/
│   └── default.toml
├── go.mod
└── go.sum
```

## Error Handling

1. **Module Failures**: Panic recovery per module, error indicator shown, bar continues
2. **Capability Violations**: Module terminated, logged, error shown
3. **Resource Exhaustion**: Module throttled or terminated, logged
4. **Display Errors**: Fallback X11→Wayland→error
5. **Config Errors**: Use defaults, strict mode exits with error

## Implementation Phases

### Phase 1: Core Security (P0)

**Deliverables:**

- [ ] Module interface with capabilities
- [ ] RenderTree types (structured output)
- [ ] Module registry pattern
- [ ] Input sanitization layer
- [ ] Resource limit framework

**Validation Gate 1:**

- [ ] Unit tests: `go test ./internal/module/...` passes
- [ ] Unit tests: `go test ./internal/render/...` passes
- [ ] Unit tests: Capability enforcement tests (mock modules)
- [ ] Build: `go build ./...` succeeds
- [ ] Build: Static analysis (`go vet ./...`) clean
- [ ] Manual: Create mock module, verify capability checks work

---

### Phase 2: Display Backend (P0)

**Deliverables:**

- [ ] DisplayBackend interface
- [ ] X11Backend refactor
- [ ] WaylandBackend with layer-shell
- [ ] Auto-detection logic
- [ ] Bar surface abstraction

**Validation Gate 2:**

- [ ] Unit tests: `go test ./internal/display/...` passes
- [ ] Unit tests: Backend auto-detection tests
- [ ] Integration tests: X11 backend displays test window
- [ ] Integration tests: Wayland backend displays test window
- [ ] Build: `go build ./...` succeeds (both X11 and Wayland tags)
- [ ] Manual: Run on X11, verify bar appears
- [ ] Manual: Run on Wayland, verify bar appears

---

### Phase 3: WM Abstraction (P1)

**Deliverables:**

- [ ] WindowManager interface
- [ ] I3Adapter (X11)
- [ ] SwayAdapter (Wayland)
- [ ] HyprlandAdapter
- [ ] GenericWaylandAdapter
- [ ] Detection logic

**Validation Gate 3:**

- [ ] Unit tests: `go test ./internal/wm/...` passes
- [ ] Unit tests: WM detection logic (mock environment variables)
- [ ] Integration tests: i3 workspace switching works
- [ ] Integration tests: Sway workspace switching works
- [ ] Integration tests: Hyprland workspace switching works
- [ ] Build: `go build ./...` succeeds
- [ ] Manual: Run on i3, verify workspace events work
- [ ] Manual: Run on Sway, verify workspace events work

---

### Phase 4: Module Migration (P1)

**Deliverables:**

- [ ] DateTime module (no capabilities)
- [ ] Space module
- [ ] Workspace module (CapIPC)
- [ ] Config security validation

**Validation Gate 4:**

- [ ] Unit tests: `go test ./internal/module/datetime/...` passes
- [ ] Unit tests: `go test ./internal/module/space/...` passes
- [ ] Unit tests: `go test ./internal/module/workspace/...` passes
- [ ] Unit tests: Config validation tests (permissions, capabilities)
- [ ] Integration tests: End-to-end with datetime module
- [ ] Integration tests: End-to-end with workspace module
- [ ] Build: `go build ./...` succeeds
- [ ] Build: Binary runs with default config
- [ ] Manual: Full bar with all 3 modules on X11
- [ ] Manual: Full bar with all 3 modules on Wayland

---

### Phase 5: Testing & Security Hardening (P2)

**Deliverables:**

- [ ] Fuzz tests for input sanitization
- [ ] Security audit: injection tests
- [ ] Resource limit stress tests
- [ ] Panic recovery tests
- [ ] Memory leak detection

**Validation Gate 5:**

- [ ] Unit tests: `go test -race ./...` passes (no race conditions)
- [ ] Unit tests: Fuzz tests run (`go test -fuzz`)
- [ ] Integration tests: X11 full functionality test
- [ ] Integration tests: Wayland/Sway full functionality test
- [ ] Integration tests: Resource exhaustion handling
- [ ] Build: `go build ./...` succeeds with `-race` flag
- [ ] Build: Release binary builds
- [ ] Security: Fuzzing passes (no crashes in 10min run)
- [ ] Security: Manual injection attempts fail

---

### Phase 6: External Plugins (P2)

**Deliverables:**

- [ ] Plugin loading mechanism
- [ ] Sandbox (seccomp) support
- [ ] Plugin signature verification
- [ ] Documentation

**Validation Gate 6:**

- [ ] Unit tests: Plugin loader tests
- [ ] Unit tests: Seccomp sandbox tests
- [ ] Integration tests: Load external plugin
- [ ] Integration tests: Plugin capability enforcement
- [ ] Build: `go build ./...` succeeds (with plugin support)
- [ ] Build: Example plugin compiles
- [ ] Build: Documentation generates

## Technical Requirements

- **Language**: Go 1.21+
- **GUI Toolkit**: gioui.org (X11 + Wayland support)
- **Wayland**: `go.wayland.org/client` with wlr-layer-shell
- **Config**: `github.com/BurntSushi/toml`
- **Testing**: Standard Go testing + integration test scripts

## Key Design Decisions

1. **Security First**: Capability system, structured output, no raw HTML
2. **Sandboxing**: Per-module goroutines with resource limits
3. **Portability**: X11/Wayland backends with auto-detection
4. **Graceful Degradation**: Failed modules show error, bar continues
5. **Minimal Dependencies**: Pure Go where possible, gioui for rendering
6. **Type Safety**: RenderTree prevents injection, typed throughout

## Success Criteria

- [ ] Bar displays on X11 and Wayland
- [ ] Module capabilities enforced at runtime
- [ ] No raw HTML in module output
- [ ] Failed modules isolated, error shown
- [ ] Workspace module works on i3, Sway, Hyprland
- [ ] Config file permissions validated
- [ ] Resource limits enforced (goroutines, memory, update rate)
- [ ] Security audit passes (no injection, proper escaping)

## Security Considerations

### Threat Model

1. Malicious external plugins
2. Config file injection
3. Module resource exhaustion
4. Filesystem access breaches
5. Command execution without consent

### Mitigations

1. **Capability System**: Modules declare needs, runtime enforces
2. **Resource Limits**: Memory, goroutines, update frequency per module
3. **Structured Rendering**: No raw HTML, automatic escaping
4. **Sandboxing**: Seccomp for external plugins (optional)
5. **Secure Defaults**: No exec/network by default, config file permissions enforced
6. **Panic Recovery**: Per-module isolation prevents cascade failures

### Auditing

- Review all filesystem access
- Review all network access
- Fuzz module input
- Test injection vectors
- Verify capability enforcement

## Dependencies

```toml
[dependencies]
go = "1.21+"
gioui = "gioui.org v0.5.0"  # UI toolkit
wayland = "go.wayland.org/client"  # Wayland protocol
i3 = "github.com/LinuxBeGo/goi3"  # i3 IPC
toml = "github.com/BurntSushi/toml"  # Config parsing
```
