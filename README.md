# my_bar

Lightweight status bar for X11 and Wayland with capability-based module security.

## Features

- Cross-platform: X11 and Wayland support
- Window manager integration: i3, Sway, Hyprland
- Secure module sandbox with capability system
- Graceful module failure handling
- Configurable via TOML

## Requirements

- Go 1.21+
- X11 or Wayland compositor
- Supported window manager (optional): i3, Sway, or Hyprland

## Installation

### Build from Source

```bash
git clone <repository-url>
cd my_bar
go build -o my_bar
```

### Install Dependencies

```bash
go mod download
```

## Configuration

Configuration is loaded from `config/default.toml` by default. Copy the example configuration:

```bash
mkdir -p ~/.config/my_bar
cp config/default.toml ~/.config/my_bar/config.toml
```

### Configuration Options

```toml
[bar]
display = "auto"        # "auto", "x11", or "wayland"
position = "top"        # "top" or "bottom"
height = 30             # Bar height in pixels

[security]
allow_exec = false      # Allow modules to execute commands
allow_network = false   # Allow modules network access
max_update_hz = 30      # Maximum refresh rate
config_permissions = "strict"  # "strict" or "relaxed"

[modules]
order = ["workspace", "space", "datetime"]

[modules.workspace]
enabled = true
backend = "auto"        # "auto", "i3", "sway", "hyprland"

[modules.datetime]
enabled = true
format = "2006-01-02 15:04:05"  # Go time format

[modules.space]
enabled = true
```

## Usage

Run the bar:

```bash
./my_bar
```

The bar will automatically:
- Detect your display server (X11 or Wayland)
- Detect your window manager (i3, Sway, Hyprland)
- Load configuration from `config/default.toml`

### Custom Config Path

Modify `main.go` to use a different configuration path, or set via environment:

```bash
# Currently hardcoded in main.go:
cfg, err := config.LoadConfig("config/default.toml")
```

## Available Modules

### workspace

Window manager workspace switcher. Requires IPC capability.

```toml
[modules.workspace]
enabled = true
backend = "auto"
```

Supported backends:
- `i3` - i3 window manager
- `sway` - Sway compositor  
- `hyprland` - Hyprland compositor
- `auto` - Auto-detect (default)

### datetime

Configurable date and time display. No capabilities required.

```toml
[modules.datetime]
enabled = true
format = "2006-01-02 15:04:05"
```

Format uses Go's reference time: `Mon Jan 2 15:04:05 MST 2006`

### space

Flexible spacer module. No capabilities required.

```toml
[modules.space]
enabled = true
```

## Environment Variables

### Display Detection

- `WAYLAND_DISPLAY` - Wayland display socket
- `DISPLAY` - X11 display

### Window Manager Detection

- `HYPRLAND_INSTANCE_SIGNATURE` - Hyprland instance
- `SWAYSOCK` - Sway IPC socket
- `I3SOCK` - i3 IPC socket

## Development

### Run Tests

```bash
go test ./...
go test -race ./...
go test -fuzz=FuzzSanitize ./internal/render
```

### Build Optimized Binary

```bash
go build -ldflags="-s -w" -o my_bar
```

### Project Structure

```
my_bar/
├── main.go                    # Entry point
├── internal/
│   ├── bar/                   # Bar orchestrator
│   ├── config/                # Configuration loading
│   ├── display/               # X11/Wayland backends
│   ├── module/                # Built-in modules
│   ├── plugin/                # Plugin system
│   ├── registry/              # Module registration
│   ├── render/                # Rendering engine
│   └── wm/                    # Window manager adapters
├── config/
│   └── default.toml           # Default configuration
└── examples/plugins/          # Plugin examples
```

## Security Model

### Capability System

Modules declare required capabilities:
- `filesystem` - File system access
- `network` - Network access
- `ipc` - Window manager IPC
- `exec` - Execute commands

The `ModuleHost` validates capabilities before granting resource access.

### Input Sanitization

All module output is sanitized through the `RenderTree` structure, preventing injection attacks.

### Module Isolation

Each module runs in its own goroutine with panic recovery. Failed modules show an error indicator without crashing the entire bar.

## License

MIT