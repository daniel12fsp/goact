# my_bar - Status Bar for X11/Wayland

Lightweight status bar in Go with capability-based module security and cross-platform support.

## Architecture

```
┌───────────────────────────────────────────────────────────────────┐
│                         my_bar (main)                            │
│  ┌─────────────────────────────────────────────────────────────┐  │
│  │                    Bar (orchestrator)                      │  │
│  │  ┌────────────────────────────────────────────────────────┐ │  │
│  │  │              Module Host (sandbox)                    │ │  │
│  │  │  ┌──────────┬──────────┬──────────┬──────────┐        │ │  │
│  │  │  │ Module 1 │ Module 2 │  ...     │ Module N │        │ │  │
│  │  │  └──────────┴──────────┴──────────┴──────────┘        │ │  │
│  │  │       ↑ Capability-checked resource access            │ │  │
│  │  └────────────────────────────────────────────────────────┘ │  │
│  │                        ↓ RenderTree                         │  │
│  │                   ┌───────────────┐                         │  │
│  │                   │  Renderer      │                         │  │
│  │                   └───────────────┘                         │  │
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

## Key Interfaces

### Module Interface

```go
type Capability string
const (
    CapFilesystem Capability = "filesystem"
    CapNetwork    Capability = "network"
    CapIPC        Capability = "ipc"
    CapExec       Capability = "exec"
)

type Module interface {
    Name() string
    Capabilities() []Capability
    Output(ctx context.Context) (*RenderTree, error)
    Start(ctx context.Context, host ModuleHost) error
    Stop() error
}

type ModuleHost interface {
    OpenConfig(path string) (io.ReadCloser, error)
    Subscribe(events ...EventType) <-chan Event
    Schedule(d time.Duration, fn func())
}
```

### RenderTree (Structured Output)

```go
type RenderTree struct {
    Root *Node
}

type Node struct {
    Type     NodeType     // Container, Text, Icon, Progress
    Children []*Node
    Text     string       // Auto-escaped
    Style    Style
    Action   *Action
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

### Display Backend

```go
type DisplayBackend interface {
    Init(cfg *Config) error
    CreateBar(opts BarOptions) (BarSurface, error)
    ProcessEvents() error
    Close() error
}
```

### Window Manager

```go
type WindowManager interface {
    Name() string
    GetWorkspaces() ([]Workspace, error)
    SwitchWorkspace(id string) error
    Subscribe() <-chan WMEvent
    Close() error
}
```

## File Structure

```
my_bar/
├── main.go
├── internal/
│   ├── bar/              # Bar orchestrator, module host
│   ├── config/           # Config loading, validation
│   ├── display/          # DisplayBackend, X11, Wayland
│   ├── module/           # Module types, sandbox, RenderTree
│   │   ├── datetime/     
│   │   ├── space/        
│   │   └── workspace/    
│   ├── plugin/           # Plugin loading, sandbox, signatures
│   ├── registry/         # Module registration
│   ├── render/           # RenderTree validation, sanitization
│   └── wm/               # WindowManager adapters (i3, sway, hyprland)
├── config/
│   └── default.toml
├── examples/plugins/     
└── test/                 # Security audit tests, memory tests
```

## Built-in Modules

1. **Workspace** (`CapIPC`): i3/Sway/Hyprland workspace switcher
2. **Datetime** (no caps): Configurable date/time display
3. **Space** (no caps): Flexible spacer
4. **Traybar** (`CapIPC`): X11 system tray via XEmbed protocol

## Technical Stack

- Go 1.21+
- Config: `github.com/BurntSushi/toml`
- Wayland: `go.wayland.org/client` with wlr-layer-shell
- i3 IPC: `github.com/LinuxBeGo/goi3`
- GUI: gioui.org (planned)

## Key Design Principles

1. **Security**: Capability system, structured RenderTree (no raw HTML), input sanitization
2. **Isolation**: Per-module goroutines with panic recovery
3. **Structured Output**: Modules return RenderTree, not raw strings
4. **Graceful Degradation**: Failed modules show error indicator, bar continues

## Testing

```bash
go test ./...
go test -race ./...
go test -fuzz=FuzzSanitize ./internal/render
```

## Security Details

- Modules declare capabilities via `Capabilities()` method
- ModuleHost checks capabilities before granting resource access
- RenderTree nodes auto-escape text content
- Config validation enforces file permissions (0600 in strict mode)
- Plugin sandbox with seccomp on Linux
- Panic recovery per module prevents cascade failures

## WM Detection

- `$HYPRLAND_INSTANCE_SIGNATURE` → HyprlandAdapter
- `$SWAYSOCK` → SwayAdapter  
- `$I3SOCK` or `/run/user/$UID/i3/ipc-socket*` → I3Adapter
- Fallback → GenericWaylandAdapter

## Display Detection

- `$WAYLAND_DISPLAY` → WaylandBackend
- `$DISPLAY` → X11Backend
- Error if neither found

## Code Style

- No comments in code (code should be self-explanatory)
- No emojis unless explicitly requested
- Follow Go conventions
- Use explicit error handling
- Tests in same package with `_test.go` suffix