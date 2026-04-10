# my_bar - Developer Guidelines

Lightweight status bar in Go with capability-based module security.

## Prerequisites & Assumptions

- Project has (or can initialize) a git repository
- A testing framework is present and runnable
- Language/stack is detectable from the project

> **Suggestion:**  
> If stack cannot be detected → explicitly request clarification before proceeding.

## Build Commands

```bash
# Install dependencies
go mod download

# Build binary
go build -o my_bar main.go

# Build optimized binary
go build -ldflags="-s -w" -o my_bar

# Run with debug logging
./my_bar -debug-module=traybar

# Build test tray icons
cd test/tray_icon && go build -o tray_icon main.go
```

## Test Commands

```bash
# Run all tests
go test ./...

# Run tests with race detector
go test -race ./...

# Run specific test
go test ./internal/module/traybar -run TestTraybarModuleRegistration

# Run single test with verbose output
go test -v ./internal/module/traybar -run TestTraybarCapabilities

# Run tests in package
go test ./internal/display/...

# Fuzz tests
go test -fuzz=FuzzSanitize ./internal/render

# Run security audit tests
go test ./test/security/...
```

## Debug Flags

```bash
./my_bar -debug-module=traybar    # Debug specific module
./my_bar -debug-layout            # Layout visualization
```

## Code Style

### General Rules
- **No comments** - code should be self-explanatory
- **No emojis** unless explicitly requested
- Use `gofmt` for formatting
- Maximum line length: 120 characters (soft limit)

### Naming Conventions

```go
// Types: PascalCase
type TrayHost struct { ... }
type Capability string

// Interfaces: PascalCase with -er suffix
type Module interface { ... }
type Host interface { ... }

// Methods: PascalCase for exported, camelCase for unexported
func (h *TrayHost) GetIcons() IconList
func (h *TrayHost) calculateIconPosition(index int) (int16, int16)

// Constants: UPPER_SNAKE_CASE for exported, camelCase for unexported
const DefaultIconSize = 24
const atomManager = "MANAGER"

// Variables: camelCase
conn, err := xgb.NewConnDisplay("")
mu sync.RWMutex

// Error variables: Err prefix
var ErrNoX11Connection = errors.New("no X11 display available")
```

### Imports

```go
// Group imports: stdlib, external, internal
import (
    "context"
    "errors"
    "fmt"
    "sync"

    "github.com/jezek/xgb"
    "github.com/jezek/xgb/xproto"

    "my_bar/internal/display/tray"
    "my_bar/internal/log"
    "my_bar/internal/module"
)
```

### Error Handling

```go
// Always check errors explicitly
if err != nil {
    return fmt.Errorf("failed to init atoms: %w", err)
}

// Use sentinel errors for common cases
var ErrNoX11Connection = errors.New("no X11 display available")

// Wrap errors with context
return nil, fmt.Errorf("failed to create tray window: %w", err)

// Log errors with structured logging
log.Error("traybar: failed to acquire selection", "error", err)
log.Debug("traybar: rendering output", "icon_count", len(icons))
```

### Struct Tags

```go
// No spaces around tags
type Config struct {
    Display  string `toml:"display"`
    Position string `toml:"position"`
    Height   int    `toml:"height"`
}
```

### Testing

```go
// Test files: same package with _test.go suffix
// Test functions: Test prefix with descriptive name
func TestTraybarModuleRegistration(t *testing.T) {
    mod, ok := registry.Get("traybar")
    if !ok {
        t.Fatal("traybar module not registered")
    }
    // table-driven tests preferred
}

// Mock implementations in test files
type mockTrayHost struct {
    mu     sync.RWMutex
    icons  []*tray.TrayIcon
    owning bool
}
```

### Concurrency

```go
// Always protect shared state
mu       sync.RWMutex
stopChan chan struct{}

// Use defer for unlocks
func (h *TrayHost) GetIcons() IconList {
    h.mu.RLock()
    defer h.mu.RUnlock()
    // ...
}

// Panic recovery in goroutines
go func() {
    defer func() {
        if r := recover(); r != nil {
            log.Error("traybar: panic in event loop", "panic", r)
        }
    }()
    // ...
}()
```

### Interfaces

```go
// Define interfaces where they're used (consumer side)
type Host interface {
    GetIcons() IconList
    IsOwning() bool
    ProcessEvents() error
    Close() error
    SetXOffset(offset int)
    SetTrayWindowSize(width, height int)
}

// Keep interfaces small and focused
```

### Module Registration

```go
// In module file (e.g., internal/module/mymodule/mymodule.go)
func init() {
    registry.Register("mymodule", func() module.Module {
        return &MyModule{}
    })
}

// Import in main.go with blank identifier
import _ "my_bar/internal/module/mymodule"
```

### RenderTree Output

```go
// Modules return structured output (internal/module/types.go)
node := &module.Node{
    Type: module.NodeText,
    Text: "content",
    Style: module.Style{
        Color: &module.Color{R: 255, G: 255, B: 255, A: 255},
    },
}
return &module.RenderTree{Root: node}, nil
```

### Module Capabilities

```go
// Constants from internal/module/types.go:12-15
const (
    CapFilesystem Capability = "filesystem"
    CapNetwork    Capability = "network"
    CapIPC        Capability = "ipc"
    CapExec       Capability = "exec"
)
```

## Architecture

```
my_bar/
├── main.go                    # Entry point, module imports
├── internal/
│   ├── bar/                   # Bar orchestrator, module host
│   ├── config/                # Config loading, TOML validation
│   ├── display/               # Display backends (X11, Wayland, Fyne)
│   │   ├── fyne.go            # Fyne UI backend
│   │   ├── fyne_surface.go    # Fyne bar surface implementation
│   │   ├── strut.go           # Strut manager interface
│   │   ├── strut_linux.go     # X11 strut implementation
│   │   └── tray/              # System tray (XEmbed protocol)
│   ├── module/                # Module types, sandbox
│   │   ├── datetime/          # Date/time module
│   │   ├── space/             # Spacer module
│   │   ├── traybar/           # System tray module
│   │   └── workspace/         # WM workspace module
│   ├── plugin/                # Plugin loading, signatures
│   ├── registry/              # Module registration
│   ├── render/                # RenderTree, canvas
│   └── wm/                    # i3/Sway/Hyprland adapters
├── config/default.toml        # Default configuration
└── test/                      # Integration/security tests
```

## Key Principles

1. **Capability Security**: Modules declare capabilities, host validates access
2. **Structured Output**: Modules return RenderTree, not raw strings
3. **Panic Recovery**: Every module goroutine must recover from panics
4. **Graceful Degradation**: Failed modules show error, bar continues
5. **No Raw HTML**: RenderTree nodes auto-escape content

## Environment Detection

- `$HYPRLAND_INSTANCE_SIGNATURE` → Hyprland
- `$SWAYSOCK` → Sway
- `$I3SOCK` → i3
- `$WAYLAND_DISPLAY` → Wayland
- `$DISPLAY` → X11
- Config `display = "fyne"` → Fyne (cross-platform)

## Fyne Backend

Cross-platform display backend using Fyne UI framework.

### Fyne-Specific Commands

```bash
# Run with Fyne backend
./my_bar -display=fyne

# Run Fyne tests (unit tag required for canvas tests)
go test -tags=unit ./internal/display/...
go test -tags=unit ./internal/render/...

# Build with Fyne (no CGO required for basic build)
go build -o my_bar main.go
```

### Fyne Architecture

- **FyneBackend**: Implements DisplayBackend interface
- **FyneBarSurface**: Implements BarSurface with canvas object support
- **CanvasRenderer**: Converts RenderTree to fyne.CanvasObject
- **StrutManager**: Interface for reserving screen space (X11 on Linux)

### Canvas Rendering

```go
// Modules return RenderTree, CanvasRenderer converts to Fyne objects
renderer, _ := render.NewCanvasRenderer(fonts)
output, _ := renderer.Render(trees, width, height, bg, fg)
// output.Objects []fyne.CanvasObject
// output.Regions []render.ClickRegion
```
