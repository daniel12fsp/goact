# Plugin Development Guide

## Overview

my_bar supports external plugins built as Go shared libraries (.so files). Plugins allow extending the status bar with custom modules that can display any information.

## Requirements

- Go 1.21+ (plugin support required)
- Linux (plugins only work on Linux due to Go plugin limitations)

## Plugin Interface

Every plugin must implement the `module.Module` interface:

```go
type Module interface {
    Name() string
    Capabilities() []Capability
    Output(ctx context.Context) (*RenderTree, error)
    Start(ctx context.Context, host ModuleHost) error
    Stop() error
}
```

## Creating a Plugin

### 1. Define Your Module

```go
package main

import (
    "context"
    "sync"
    "time"

    "my_bar/internal/module"
)

type MyModule struct {
    host     module.ModuleHost
    mu       sync.RWMutex
    stopChan chan struct{}
}

func (m *MyModule) Name() string {
    return "mymodule"
}

func (m *MyModule) Capabilities() []module.Capability {
    return []module.Capability{module.CapNetwork}
}

func (m *MyModule) Output(ctx context.Context) (*module.RenderTree, error) {
    m.mu.RLock()
    defer m.mu.RUnlock()

    return &module.RenderTree{
        Root: &module.Node{
            Type: module.NodeContainer,
            Children: []*module.Node{
                {
                    Type: module.NodeText,
                    Text: "Hello from plugin!",
                    Style: module.Style{
                        Color: &module.Color{R: 255, G: 255, B: 255, A: 255},
                    },
                },
            },
        },
    }, nil
}

func (m *MyModule) Start(ctx context.Context, host module.ModuleHost) error {
    m.mu.Lock()
    m.host = host
    m.stopChan = make(chan struct{})
    m.mu.Unlock()

    return nil
}

func (m *MyModule) Stop() error {
    m.mu.Lock()
    defer m.mu.Unlock()

    close(m.stopChan)
    return nil
}

var Module module.Module = &MyModule{}
```

### 2. Export Required Symbols

Your plugin must export:

```go
var Module module.Module = &MyModule{}
```

Optionally, you can also export:

```go
var Name = func() string { return "mymodule" }
```

### 3. Build the Plugin

Build your plugin as a shared library:

```bash
go build -buildmode=plugin -o mymodule.so mymodule.go
```

### 4. Install the Plugin

Copy the plugin to the plugin directory:

```bash
mkdir -p ~/.local/share/my_bar/plugins/
cp mymodule.so ~/.local/share/my_bar/plugins/
```

## Configuration

Add your plugin to `~/.config/my_bar/config.toml`:

```toml
[modules.mymodule]
enabled = true
plugin = "mymodule.so"
capabilities = ["network"]
update_interval = "5m"
```

### Plugin Configuration Options

| Option | Type | Default | Description |
|--------|------|---------|-------------|
| `enabled` | bool | false | Enable/disable the plugin |
| `plugin` | string | "" | Plugin filename (.so) |
| `capabilities` | []string | [] | Required capabilities |
| `update_interval` | string | "5m" | How often to refresh |

## Capabilities

Plugins must declare required capabilities:

| Capability | Description |
|------------|-------------|
| `filesystem` | Read configuration files |
| `network` | HTTP requests |
| `ipc` | Window manager protocols |
| `exec` | Execute commands (requires user opt-in) |

## Security

### Capability Enforcement

Plugins can only access declared capabilities. The runtime enforces strict boundaries.

### Seccomp Sandboxing (Linux)

Plugins are sandboxed with seccomp filters that restrict system calls:

**Allowed:**
- Basic I/O: read, write, close
- Memory: mmap, munmap, brk
- Process info: getpid, getuid, getgid
- Timing: clock_gettime, nanosleep
- Event handling: epoll_*, eventfd, pipe

**Blocked:**
- Process creation: fork, clone, execve
- Filesystem modification: unlink, rename
- Network creation: socket, bind, listen

### Resource Limits

Per-plugin limits:
- Maximum goroutines: 10 (configurable)
- Memory quota: 50MB (configurable)
- Update frequency: Configurable

### Signature Verification

Plugins can be signed with Ed25519 keys:

```bash
# Generate key pair
openssl genpkey -algorithm ED25519 -out private.pem
openssl pkey -in private.pem -pubout -out public.pem

# Extract raw keys (use Go's crypto/ed25519)
# Sign the plugin
# Copy signature file to plugin.sig
```

## Module Host Interface

Plugins interact with the host system through `ModuleHost`:

```go
type ModuleHost interface {
    OpenConfig(path string) (io.ReadCloser, error)
    Subscribe(events ...EventType) <-chan Event
    Schedule(d time.Duration, fn func())
}
```

### OpenConfig

Open configuration files (requires `filesystem` capability):

```go
reader, err := host.OpenConfig("mymodule/config.json")
```

### Subscribe

Subscribe to bar events (no capability required):

```go
events := host.Subscribe(module.EventTypeWorkspaceChange)
for event := range events {
    // Handle event
}
```

### Schedule

Schedule periodic updates (no capability required):

```go
host.Schedule(5*time.Minute, func() {
    // Update data
})
```

## Example: Weather Plugin

See `examples/plugins/weather/` for a complete example.

## Error Handling

Plugin errors are caught and displayed:

- Panic recovery prevents cascade failures
- Module shows error indicator when failing
- Bar continues running

## Best Practices

1. **Declare minimal capabilities** - Only request what you need
2. **Handle context cancellation** - Respect context deadlines
3. **Use structured logging** - Log errors appropriately
4. **Implement Stop() correctly** - Clean up resources
5. **Don't block Output()** - Keep rendering fast
6. **Cache data** - Don't fetch on every render

## Troubleshooting

### Plugin not loading

```bash
# Check plugin file
file ~/.local/share/my_bar/plugins/mymodule.so

# Check dependencies
ldd ~/.local/share/my_bar/plugins/mymodule.so
```

### Permission denied

Some capabilities require explicit opt-in:

```toml
[security]
allow_network = true
allow_exec = true
```

### Plugin crashes

Check logs for panic traces. Plugins are sandboxed to prevent crashes affecting the bar.

## Development

### Building for Development

```bash
# Build plugin with debug symbols
go build -buildmode=plugin -gcflags="all=-N -l" -o mymodule.so

# Run with debug logging
MY_BAR_DEBUG=1 my_bar
```

### Testing Your Plugin

```go
func TestMyModule(t *testing.T) {
    m := &MyModule{}
    
    // Test interface implementation
    var _ module.Module = m
    
    // Test output
    tree, err := m.Output(context.Background())
    if err != nil {
        t.Fatal(err)
    }
    
    // Validate tree structure
    if tree.Root == nil {
        t.Fatal("root node is nil")
    }
}
```