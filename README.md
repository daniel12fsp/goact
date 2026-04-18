# my_bar

Lightweight status bar for X11 with capability-based module security.

## Features

- **Display support:** X11
- **Window manager integration:** i3 and generic fallback
- **Secure module sandbox** with capability-based security system
- **Graceful degradation:** Failed modules show error, bar continues
- **Plugin system** with signature verification
- **Configurable via TOML** with flexible module grouping
- **System tray support** using XEmbed protocol
- **Modules:** workspace, datetime, CPU, RAM, disk, battery, volume, microphone, traybar

## Requirements

- Go 1.25.0+ (see go.mod)
- X11 server
- Supported window manager (optional): i3
- **Dependencies:**
  - github.com/BurntSushi/toml v1.4.0 - Configuration parsing
  - github.com/jezek/xgb v1.3.0 - X11 bindings
  - golang.org/x/image v0.38.0 - Image processing
  - golang.org/x/sys v0.42.0 - System calls

## Installation

### Build from Source

```bash
git clone <repository-url>
cd my_bar
go mod download
go build -o my_bar
```

### Build Optimized Binary

```bash
go build -ldflags="-s -w" -o my_bar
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
display = "auto"        # "auto" or "x11"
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
backend = "auto"        # "auto", "i3", "generic"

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

- Detect your display server (X11)
- Detect your window manager (i3 when available)
- Load configuration from `config/default.toml`

### Custom Config Path

Use `-config` to load a custom config file:

```bash
./my_bar -config ~/.config/my_bar/config.toml
```

### Theme Config Path

Use `-theme` with a path to a TOML theme config file:

```bash
./my_bar -theme config/themes/modern.toml
./my_bar -theme config/themes/minimalist.toml
./my_bar -theme config/themes/random.toml
./my_bar -theme config/themes/obsidian.toml
./my_bar -theme config/themes/steel.toml
./my_bar -theme config/themes/ember.toml
```

Available theme config files:

- `config/themes/modern.toml`
- `config/themes/minimalist.toml`
- `config/themes/random.toml`
- `config/themes/obsidian.toml`
- `config/themes/steel.toml`
- `config/themes/ember.toml`

Flag precedence:

- `-config` overrides `-theme` when both are provided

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
- `generic` - generic backend with no workspace switching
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

- `DISPLAY` - X11 display

### Window Manager Detection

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
│   ├── bar/                   # Bar orchestrator, module host
│   ├── config/                # Configuration loading, TOML validation
│   ├── display/               # X11 backend
│   │   └── tray/              # System tray (XEmbed protocol)
│   ├── module/                # Built-in modules
│   │   ├── battery/           # Battery status
│   │   ├── cpu/               # CPU monitor
│   │   ├── datetime/          # Date/time display
│   │   ├── disk/              # Disk usage
│   │   ├── microphone/        # Microphone control
│   │   ├── ram/               # RAM monitor
│   │   ├── space/             # Spacer module
│   │   ├── traybar/           # System tray
│   │   ├── volume/            # Volume control
│   │   └── workspace/          # Window manager workspace
│   ├── plugin/                # Plugin loading, signatures
│   ├── registry/              # Module registration
│   ├── render/                # RenderTree, canvas
│   └── wm/                    # Window manager adapters (i3/generic)
├── config/
│   └── default.toml           # Default configuration
├── docs/                      # Documentation
│   ├── modules/               # Module documentation
│   ├── troubleshooting/       # Troubleshooting guides
│   └── PLUGINS.md             # Plugin development
├── examples/plugins/          # Plugin examples
└── test/                      # Integration & security tests
```

## Architecture

my_bar follows a modular architecture with these key components:

- **Bar Orchestrator** (`internal/bar/`) - Manages module lifecycle and rendering
- **Module Host** - Provides sandboxed access to resources via capability system
- **Render Engine** (`internal/render/`) - Converts RenderTree to display output
- **Display Backends** (`internal/display/`) - Platform-specific rendering (X11)
- **Plugin System** (`internal/plugin/`) - Loads external modules with sandboxing

### Module Flow

1. Modules register via `registry.Register()` in `init()`
2. Bar loads modules from config in specified order
3. Each module implements `Module` interface
4. Modules return `RenderTree` output
5. Render engine processes tree and displays output

### Capability Security

Modules must declare required capabilities before accessing resources. The `ModuleHost` validates capabilities before granting access to filesystem, network, IPC, or exec.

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

## Documentation

- **AGENTS.md** - Developer guidelines for contributors and AI agents
- **docs/PLUGINS.md** - Plugin development guide
- **docs/modules/** - Individual module documentation
- **docs/troubleshooting/** - Troubleshooting guides

## Debugging

Enable debug logging for specific modules:

```bash
./my_bar -debug-module=traybar    # Debug traybar module
./my_bar -debug-module=workspace  # Debug workspace module
./my_bar -debug-layout            # Layout visualization
```

## License

MIT
