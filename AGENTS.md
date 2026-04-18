# my_bar - Developer Guidelines

Lightweight status bar in Go with capability-based module security.

## Architecture Layers

```
my_bar/
├── main.go                    # Entry point
├── internal/
│   ├── flex/                  # Layer 1: Flexbox engine
│   │   └── types.go           # Container, Item, Rect, Compute()
│   │
│   ├── ui/                    # Layer 2: Component framework + DSL
│   │   ├── dsl.go             # Element constructors
│   │   ├── layout.go          # DSL props → flex types
│   │   ├── render.go          # Render pipeline
│   │   ├── renderer.go        # Layout + render execution
│   │   ├── bar.go            # UI entry point
│   │   ├── events.go
│   │   └── components/        # Component runtime
│   │
│   ├── display/               # Display backends (X11, headless)
│   ├── render/               # Canvas/image rendering
│   ├── log/
│   ├── wm/
│   ├── tray/
│   ├── config/
│   │
│   └── bar/                  # Layer 3: Bar application
│       ├── bar.go             # Orchestration, module host
│       ├── host.go           # ModuleHost interface
│       ├── flex_adapter.go  # Bar config → flex types
│       ├── click.go         # Click handling
│       └── bar_components/  # Module implementations
│           ├── types.go     # Module, ModuleHost interfaces
│           ├── sandbox.go  # Capability security
│           ├── cpu/
│           ├── ram/
│           ├── disk/
│           ├── battery/
│           ├── volume/
│           ├── microphone/
│           ├── datetime/
│           ├── traybar/
│           ├── workspace/
│           └── space/
├── config/default.toml
└── test/
```

## Layer Rules

### Layer 1: Flexbox Engine (`internal/flex/`)

**Purpose:** Pure layout computation - calculates position and coordinates.

**Dependencies:** NONE (no imports allowed)

**Public API:**
```go
type Direction int
const (
    Row Direction = iota
    Column
)

type JustifyContent int
const (
    JustifyFlexStart JustifyContent = iota
    JustifyCenter
    JustifyFlexEnd
    JustifySpaceBetween
    JustifySpaceAround
    JustifySpaceEvenly
)

type AlignItems int
const (
    AlignStretch AlignItems = iota
    AlignFlexStart
    AlignCenter
    AlignFlexEnd
    AlignBaseline
)

type Container struct {
    Direction      Direction
    Wrap           bool
    JustifyContent JustifyContent
    AlignItems     AlignItems
    Gap            int
}

type Item struct {
    FlexGrow    float64
    FlexShrink float64
    FlexBasis  int
    IntrinsicW int
    IntrinsicH int
    MinW       int
    MinH       int
    MaxW       int
    MaxH       int
    AlignSelf  AlignItems
    Margin     [4]int
    Padding    [4]int
}

type Rect struct {
    X, Y, W, H int
}

// Compute returns computed positions for all items
func Compute(container Container, parentW, parentH int, items []Item) []Rect
```

### Layer 2: UI Component Framework (`internal/ui/`)

**Purpose:** DSL-like syntax, React patterns, layout execution, render conversion.

**Dependencies:** flex, render, bar_components (types only)

**Public API:**
```go
// DSL constructors
func Window(props map[string]any, children ...Element) Element
func Flex(props map[string]any, children ...Element) Element
func Button(text string, props map[string]any) Element
func Text(content string) Element

// Module wrappers
func Workspace(props map[string]any) Element
func CPU(props map[string]any) Element
func RAM(props map[string]any) Element
func Disk(props map[string]any) Element
func Battery(props map[string]any) Element
func Volume(props map[string]any) Element
func Microphone(props map[string]any) Element
func Datetime(props map[string]any) Element
func Traybar(props map[string]any) Element
func Space(props map[string]any) Element

// Rendering
func RenderBar(ctx context.Context) (*bar_components.RenderTree, error)
func RenderBarWithModules(ctx context.Context, outputs map[string]*bar_components.RenderTree) (*bar_components.RenderTree, error)
```

**Internal Structure:**
```
ui/
├── dsl.go              # Element, constructors
├── layout.go            # props → flex.Container/Item conversion
├── render.go           # RenderTree → canvas
├── renderer.go        # Layout computation (calls flex.Compute)
├── bar.go            # UI entry point
├── events.go
└── components/
    ├── types.go       # Node, Box, RenderTree
    ├── node.go       # ComponentNode
    ├── render_tree.go
    ├── reconcile.go  # Diff algorithm
    ├── lifecycle.go # Mount/update/unmount
    ├── events.go    # Event system
    ├── handlers.go  # Click handlers
    └── module_*.go # Module adapters
```

### Layer 3: Bar Application (`internal/bar/`)

**Purpose:** Orchestration, module hosting, display integration.

**Dependencies:** flex, ui, render, display, config, log, tray, wm

## Build Commands

```bash
go mod download
go build -o my_bar main.go
go build -ldflags="-s -w" -o my_bar
./my_bar -debug-module=traybar
cd test/tray_icon && go build -o tray_icon main.go
```

## Test Commands

```bash
go test ./...
go test -race ./...
go test ./internal/flex/...
go test ./internal/ui/... -run TestFoo
go test -fuzz=FuzzSanitize ./internal/render
go test ./test/security/...
```

## Debug Flags

```bash
./my_bar -debug-module=traybar
./my_bar -debug-layout
./my_bar -debug-render
./my_bar -debug-image=/tmp/debug.png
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
if err != nil {
    return fmt.Errorf("failed to init atoms: %w", err)
}

var ErrNoX11Connection = errors.New("no X11 display available")

return nil, fmt.Errorf("failed to create tray window: %w", err)

log.Error("traybar: failed to acquire selection", "error", err)
log.Debug("traybar: rendering output", "icon_count", len(icons))
```

### Struct Tags

```go
type Config struct {
    Display  string `toml:"display"`
    Position string `toml:"position"`
    Height   int    `toml:"height"`
}
```

### Testing

```go
func TestTraybarModuleRegistration(t *testing.T) {
    mod, ok := registry.Get("traybar")
    if !ok {
        t.Fatal("traybar module not registered")
    }
}

type mockTrayHost struct {
    mu     sync.RWMutex
    icons  []*tray.TrayIcon
    owning bool
}
```

### Concurrency

```go
mu       sync.RWMutex
stopChan chan struct{}

func (h *TrayHost) GetIcons() IconList {
    h.mu.RLock()
    defer h.mu.RUnlock()
}

go func() {
    defer func() {
        if r := recover(); r != nil {
            log.Error("traybar: panic in event loop", "panic", r)
        }
    }()
}()
```

### Interfaces

```go
type Host interface {
    GetIcons() IconList
    IsOwning() bool
    ProcessEvents() error
    Close() error
    SetXOffset(offset int)
    SetTrayWindowSize(width, height int)
}
```

### Module Registration

```go
func init() {
    registry.Register("mymodule", func() module.Module {
        return &MyModule{}
    })
}
```

## Key Principles

1. **Layer Isolation**: Each layer only depends on layers below it
2. **Capability Security**: Modules declare capabilities, host validates access
3. **Structured Output**: Modules return RenderTree, not raw strings
4. **Panic Recovery**: Every module goroutine must recover from panics
5. **Graceful Degradation**: Failed modules show error, bar continues
6. **No Raw HTML**: RenderTree nodes auto-escape content

## Environment Detection

- `$I3SOCK` → i3
- `$DISPLAY` → X11