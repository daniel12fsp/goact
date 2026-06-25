# Notification

Desktop notification system: daemon (D-Bus + Unix socket) + native GUI built on the toolkit framework.

Two binaries:

- **notification-daemon** (`apps/notification/cmd/notification-daemon/`) — headless, no framework dependency
- **notification-gui** (`apps/notification/main.go`) — framework app, `PlaceFloatingCentered` popup

## Architecture

```
notify-send → D-Bus (org.freedesktop.Notifications) → Daemon
                                                         │
                                              ┌──────────┴──────────┐
                                              │ NotificationQueue    │
                                              │ JSON persist to disk │
                                              └──────────┬──────────┘
                                                         │
                              Unix socket ←──────────────┘
                              /tmp/rofi_notification_daemon
                                                         │
                                              ┌──────────┴──────────┐
                                              │ GUI (framework app)  │
                                              │ Polls every 2s       │
                                              │ Shows list + icons   │
                                              └─────────────────────┘
```

## Keyboard Bindings

| Key          | Action                          |
| ------------ | ------------------------------- |
| Escape        | Close window                     |
| Outside click | Close window                     |
| ArrowUp/Down  | Move selection (wraps)           |
| Enter         | See/activate notification, close |
| Delete        | Dismiss selected notification    |
| r             | Refresh from daemon              |

## Daemon (notification-daemon)

Implements `org.freedesktop.Notifications` on the session bus (`godbus/dbus/v5`).
Serves commands over Unix socket at `/tmp/rofi_notification_daemon`.

Socket protocol (matches existing Python daemon):

| Command           | Format           | Response         |
| ----------------- | ---------------- | ---------------- |
| `num`             | `num\n`          | `total,critical` |
| `list`            | `list\n`         | JSON array       |
| `del`             | `del:<id>\n`     | (none)           |
| `delm`            | `delm:<csv>\n`   | (none)           |
| `dela`            | `dela:<app>\n`   | (none)           |
| `see`             | `see:<id>\n`     | (none)           |
| `clear`           | `clear\n`        | (none)           |

Queue persisted to `~/.cache/rofication/notifications.json`.
Cleanup runs on every socket request + every 10s ticker.

### Build

```bash
go build -o notification-daemon ./apps/notification/cmd/notification-daemon/
```

### Run

```bash
./notification-daemon [-socket /tmp/rofi_notification_daemon] [-queue-dir ~/.cache/rofication] [-v]
```

Flags:
- `-socket` — Unix socket path (default: `/tmp/rofi_notification_daemon`)
- `-queue-dir` — queue persistence directory (default: `~/.cache/rofication`)
- `-v` — enable debug logging

## GUI (notification-gui)

Framework app. 480×600 floating popup. Dark theme.
Shows notification list with: app icon (async loaded, 24×24), urgency dot, timestamp, summary, body.
Polls daemon every 2 seconds via Unix socket. Closing the GUI clears the daemon queue and persisted JSON.

### Build

```bash
go build -o notification-gui ./apps/notification/
```

### Run

```bash
./notification-gui
```

No CLI flags — socket path is compiled constant.

## Testing

```bash
go test ./apps/notification/...
```

### Integration test flow

1. Start daemon with temp socket + temp queue dir
2. `notify-send "test" "body"`
3. Launch GUI → notification visible after poll
4. Arrow keys navigate, Enter activates (calls `see`)
5. Delete dismisses
6. `Ctrl+C` daemon → queue persisted → restart → notifications survive
