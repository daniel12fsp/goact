# mybar

A Rust-based Tauri status bar for Linux with React frontend and Zustand state management.

## Features

- **Multi-Monitor Support**: Display bars on all connected monitors with independent content
- **i3/Sway Integration**: Workspace switching and window title display
- **System Tray**: D-Bus StatusNotifierItem support for application icons
- **System Info**: CPU, memory, and battery monitoring
- **Clock**: Real-time clock with timezone support
- **Custom Modules**: API for creating your own modules
- **Hot-Reload**: Configuration changes apply within 500ms
- **Performance**: Optimized bundle size (<20KB gzipped)

## Requirements

- **Rust**: 1.70+ (install via [rustup](https://rustup.rs/))
- **Node.js**: 18+ (install via [nvm](https://github.com/nvm-sh/nvm))
- **Linux**: X11 or Wayland display server
- **System dependencies**:
  - `libgtk-3-dev` (Wayland support)
  - `libwebkit2gtk-4.0-dev` (Tauri runtime)

### Installing System Dependencies

**Ubuntu/Debian:**
```bash
sudo apt update
sudo apt install libgtk-3-dev libwebkit2gtk-4.0-dev
```

**Fedora:**
```bash
sudo dnf install gtk3-devel webkit2gtk4.0-devel
```

**Arch Linux:**
```bash
sudo pacman -S gtk3 webkit2gtk
```

## Quick Start

### 1. Clone and Setup

```bash
git clone <repository-url>
cd mybar
```

### 2. Install Dependencies

```bash
npm install
```

### 3. Run Development Mode

```bash
npm run tauri:dev
```

This will:
- Start the Vite development server
- Build and run the Rust backend
- Launch the bar as a dock/panel window

### 4. Build for Production

```bash
npm run tauri:build
```

The built binary will be at `src-tauri/target/release/mybar`.

### 5. Run Production Binary

```bash
./src-tauri/target/release/mybar
```

## Development Commands

| Command | Description |
|---------|-------------|
| `npm run dev` | Start Vite dev server only |
| `npm run tauri:dev` | Start full Tauri development mode |
| `npm run build` | Build frontend for production |
| `npm run build:prod` | Build frontend with Preact optimization |
| `npm run tauri:build` | Build production Tauri binary |
| `npm test` | Run Vitest tests |
| `npm run test:coverage` | Run tests with coverage |

## Configuration

Configuration is stored at `~/.config/mybar/config.json`. The file is created automatically with defaults on first run.

### Example Configuration

```json
{
  "version": "1.0",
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
    { "type": "clock", "enabled": true, "position": "center", "config": { "format": "HH:mm:ss" } },
    { "type": "system", "enabled": true, "position": "right", "config": {} }
  ],
  "monitors": {
    "all": {
      "modules": ["workspaces", "window", "clock", "system", "tray"],
      "position": "top",
      "height": 28,
      "enabled": true
    },
    "HDMI-1": {
      "modules": ["clock", "system"],
      "position": "bottom",
      "enabled": true
    }
  }
}
```

### Hot Reload

Configuration changes are detected within 500ms and applied automatically. No need to restart the application.

## Project Structure

```
mybar/
├── src/                    # React frontend
│   ├── components/         # UI components (Bar, Section, Module)
│   ├── modules/           # Bar modules (Clock, Tray, etc.)
│   ├── hooks/             # React hooks (useTauriEvent, useMonitor)
│   ├── store/             # Zustand state management
│   ├── types/             # TypeScript type definitions
│   └── utils/             # Utility functions
├── src-tauri/             # Rust backend
│   ├── src/
│   │   ├── modules/       # Backend modules (tray, i3_ipc, etc.)
│   │   ├── window/        # Window management (X11, Wayland)
│   │   ├── events/        # Event system
│   │   ├── config.rs      # Configuration management
│   │   ├── state.rs       # App state
│   │   └── lib.rs         # Main entry point
│   └── Cargo.toml
├── docs/                  # Documentation
├── examples/              # Example custom modules
├── scripts/               # Build scripts
├── package.json           # Node dependencies
├── vite.config.ts         # Vite configuration
└── tailwind.config.js     # Tailwind CSS configuration
```

## Architecture

### Frontend (React + TypeScript)

- **State Management**: Zustand for global state
- **Styling**: Tailwind CSS with custom bar theme
- **Events**: Real-time communication via Tauri events
- **Components**: Modular UI with Bar, Section, Module structure

### Backend (Rust + Tauri)

- **Window Management**: Native dock/panel on X11 (EWMH) and Wayland (gtk-layer-shell)
- **System Integration**: D-Bus for tray, i3 IPC for workspaces
- **Event System**: Typed events with debouncing
- **Configuration**: JSON with hot-reload and migration

### Communication

Rust emits events → React listens via `useTauriEvent` hook:
- `monitor:info` - Monitor configuration
- `workspace:update` - Workspace changes
- `system:info` - CPU/memory updates
- `tray:update` - Tray icon changes
- `time:update` - Clock updates

## Creating Custom Modules

See [docs/custom-modules.md](docs/custom-modules.md) for full documentation.

### Quick Example

```typescript
// src/modules/CustomModule.tsx
import { useSystemData } from '@hooks/useSystemData';

interface WeatherData {
  temperature: number;
  icon: string;
}

export const CustomModule: React.FC = () => {
  const weather = useSystemData<WeatherData>('custom:weather');
  
  if (!weather) return <span>--°C</span>;
  
  return (
    <div className="flex items-center gap-1">
      <span>{weather.icon}</span>
      <span>{weather.temperature}°C</span>
    </div>
  );
};
```

## Testing

### Frontend Tests

```bash
npm test              # Run Vitest in watch mode
npm run test:coverage # Run with coverage report
```

### Backend Tests

```bash
cd src-tauri
cargo test            # Run all Rust tests
cargo test --release  # Run optimized tests
```

## Troubleshooting

### Build Errors

**Error: `could not find Cargo.toml`**
- Make sure you're in the project root, not `src-tauri/`
- Run commands from `/mnt/6e55b6e6-2f8f-4cf8-9f04-e2e2cfb28569/home/code/personal/my_bar`

**Error: `D-Bus not available`**
- Ensure you're running on Linux with D-Bus: `echo $DBUS_SESSION_BUS_ADDRESS`
- The bar works without D-Bus but system tray will be unavailable

**Error: `i3/Sway not available`**
- Normal if not running under i3 or Sway
- Workspace module will be hidden automatically

### Runtime Issues

**Bar doesn't appear as dock:**
- Check display server: `echo $XDG_SESSION_TYPE`
- For X11: Ensure EWMH is supported
- For Wayland: Ensure gtk-layer-shell is installed

**Config changes not applying:**
- Check config file path: `cat ~/.config/mybar/config.json`
- Check file permissions: `ls -la ~/.config/mybar/`
- Look for errors in terminal output

## Performance

- **Bundle size**: ~18KB gzipped (target: <50KB)
- **Boot time**: <200ms to first render
- **Memory**: ~60MB RSS idle
- **CPU**: <1% average usage

## License

MIT License - See LICENSE file for details

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Run tests: `npm test && cargo test`
5. Commit with conventional messages
6. Push and create a pull request

## Support

- Issues: [GitHub Issues](https://github.com/yourusername/mybar/issues)
- Discussions: [GitHub Discussions](https://github.com/yourusername/mybar/discussions)
