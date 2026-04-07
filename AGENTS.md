# my_bar - Status Bar for i3

## Overview

Lightweight status bar written in Go, similar to polybar. Displays module outputs rendered from HTML with CSS styling support.

## Architecture

```
┌─────────────────────────────────────────┐
│              my_bar (main)              │
│  ┌───────────────────────────────────┐  │
│  │   Bar (renderer + layout)         │  │
│  │   ┌─────────┬─────┬───────────┐   │  │
│  │   │ Module1 │ ... │  ModuleN  │   │  │
│  │   └─────────┴─────┴───────────┘   │  │
│  └───────────────────────────────────┘  │
│           ↑ Module Interface            │
│  ┌─────────┬─────────┬─────────────┐    │
│  │ Workspace│ Space  │ Date/Time   │    │
│  │ Module   │ Module │ Module      │    │
│  └─────────┴─────────┴─────────────┘    │
└─────────────────────────────────────────┘
```

## Module Interface

Each module must implement:

```go
type Module interface {
    // Name returns module identifier
    Name() string

    // Output returns HTML/CSS content
    // Must return valid HTML with inline CSS
    Output() string

    // Events returns channel for click events (optional)
    Events() <-chan Event

    // Start initializes the module
    Start() error

    // Stop cleans up resources
    Stop() error
}
```

## Module Output Format

Each module outputs HTML with CSS:

- Supported CSS: `color`, `background`, `font-size`, `font-weight`, `border`, `margin`, `padding`, `border`
- Support for emoji characters
- Flexbox layout classes
- Support image

Example output:

```html
<div style="color: #ffffff; font-weight: bold;">
  <span> Workspace 1</span>
</div>
```

## Configuration File: `my_bar.config`

Format: TOML
Location: `~/.config/my_bar/config.toml`

```toml
[bar]
color = "#1e1e2e"
opacity = 0.95
position = "top"  # top | bottom
height = 30

[modules]
# Order determines left-to-right display
order = ["workspace", "space", "datetime"]

[modules.workspace]
enabled = true

[modules.datetime]
enabled = true
format = "2006-01-02 15:04:05"
```

## Built-in Modules

### 1. Workspace Module (i3)

- Connects to i3 IPC
- Shows all workspaces with current workspace highlighted
- Click events to switch workspaces

### 2. Space Module

- Flexible spacer that expands to fill available width
- Output: `<div class="spacer" style="flex: 1;"></div>`

### 3. Date/Time Module

- Shows current date/time
- Configurable format string
- Updates every second

## Error Handling

1. Module failures: Isolate failures, show error indicator, don't crash bar
2. Rendering errors: Fall back to plain text
3. Config errors: Use defaults, log warnings

## Implementation Phases

### Phase 1: Core Infrastructure

- [ ] Project structure
- [ ] Module interface definition
- [ ] Bar rendering with HTML/CSS support
- [ ] Basic event loop

### Phase 2: Configuration

- [ ] Config file parsing (TOML)
- [ ] Default config handling
- [ ] Config validation

### Phase 3: Workspace Module

- [ ] i3 IPC connection
- [ ] Workspace state monitoring
- [ ] HTML output generation
- [ ] Click event handling

### Phase 4: Date/Time Module

- [ ] Timer-based updates
- [ ] Format string support
- [ ] HTML output generation

### Phase 5: Space Module

- [ ] Flex spacer implementation

## Technical Requirements

- **Language**: Go 1.21+
- **GUI**: Use GTK3 or pure X11 (recommend: gioui.org or lorca)
- **HTML/CSS Rendering**: Use gohtml or custom lightweight renderer
- **Dependencies**:
  - `github.com/LinuxBeGo/goi3` for i3 integration
  - `github.com/BurntSushi/toml` for config

## File Structure

```
my_bar/
├── main.go
├── internal/
│   ├── bar/
│   │   └── bar.go          # Bar renderer
│   ├── config/
│   │   └── config.go       # Config parsing
│   └── module/
│       ├── module.go       # Interface definition
│       ├── workspace/
│       │   └── workspace.go # i3 workspace module
│       ├── datetime/
│       │   └── datetime.go  # Date/time module
│       └── space/
│           └── space.go     # Spacer module
├── config/
│   └── default.toml        # Default configuration
└── go.mod
```

## Key Design Decisions

1. **Fail-isolation**: Each module runs in its own goroutine; panic recovery prevents cascade failures
2. **Lightweight**: No heavy browser engine; custom HTML/CSS parser with minimal CSS support
3. **Hot-reload**: Config changes apply without restart (SIGHUP or file watcher)

## Success Criteria

- [ ] Bar displays with all configured modules
- [ ] Workspace clicks switch i3 workspaces
- [ ] Time updates every second
- [ ] Failed modules show error but don't crash
- [ ] Config changes apply dynamically
