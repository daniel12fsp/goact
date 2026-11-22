# Traybar Testing

## Wayland: StatusNotifierItem

The declarative `Traybar` component uses StatusNotifierItem on builds with
`-tags wayland` (without `x11`), and XEmbed otherwise. Wayland requires a session
D-Bus; it does not require Xwayland or `DISPLAY`. The Wayland tray is shown on
all monitor bars; the X11 tray remains primary-only because XEmbed icons have a
single native parent.

The SNI host registers with an existing `org.kde.StatusNotifierWatcher`, or owns
that name without stealing it when no watcher exists. It discovers existing
items, tracks registrations, status/icon changes and disappearing clients, and
can take over a disappeared watcher. Passive items are hidden. ARGB pixmaps and
PNG icon names/paths are supported; SVG-only themes need a custom `IconResolver`.
Clicks call `Activate`, or `ContextMenu` for menu-only items. Rendering a
`com.canonical.dbusmenu` menu inside the bar is not implemented.

`toolkit/tray.Host` is the transport-independent lifecycle/snapshot/activation
interface. Inject an SNI host or `toolkit/tray/xembed.New(nativeHost)` using
`traybar.NewWithBackend(host)`. A wrapped XEmbed host needs its native X11 event
routing installed before `Start`; `PositionedHost` forwards spacing and offsets.
The existing `traybar.New()` / `NewWithBackend(nil)` constructors retain the
legacy XEmbed path for callers managing their own X11 window.

Protocol tests run against a private `dbus-daemon`, never the desktop's watcher:

```bash
go -C toolkit test -race -count=1 -timeout 1m ./tray/...
```

## X11: Single-Instance Rule

Multiple bar instances cause `failed to acquire selection: system tray selection already owned` — each instance competes for `_NET_SYSTEM_TRAY_S0`. `go run` spawns two processes (wrapper + compiled binary), so leftover `go-build` processes are common.

## Kill All Processes

```bash
pkill -f "/go-build/.*/bar|go run -C .*./cmd/bar|/go-build/.*/tray_icon|go run -C .*./test/tray_icon" || true
```

## Verify Clean Slate

```bash
pgrep -af "ui_toolkit|cmd/bar|go run .*cmd/bar|go-build.*bar"   # only mcp-gopls expected
ls -l /run/user/1000/ui_toolkit.lock                            # should not exist
```

## Test Workflow

```bash
# 1. Kill leftovers
pkill -f "/go-build/.*/bar|go run -C .*./cmd/bar|/go-build/.*/tray_icon|go run -C .*./test/tray_icon" || true

# 2. Start bar
go run ./cmd/bar --log-level debug >/tmp/bar.log 2>&1 &

# 3. Wait ~2s, start tray client
go run ./test/tray_icon --debug >/tmp/tray_icon.log 2>&1 &

# 4. Check logs
grep -E "acquired system tray|icon docked|dock request|failed to acquire|selection already owned" /tmp/bar.log
grep -E "acquired system tray|socket dial|X11 dock|icon window|system tray already" /tmp/tray_icon.log
```

## Expected Healthy Logs

**Bar side:**
```
traybar: starting module
traybar: started successfully
x11: created bar window window=NUM
traybar: received window
traybar: tray host created
traybar: acquired system tray selection owner_window=NUM bar_window=NUM
traybar: dock request received icon_window=NUM
traybar: icon docked icon_window=NUM icon_count=1
traybar: rendering output icon_count=1
```

**Tray client side:**
```
connecting to display: :0
icon window created: NUM
acquired system tray selection: NUM
sending dock request via X11 to: NUM
X11 dock request sent
event: xproto.ExposeEvent
```

## Debug Tray Owner

```bash
bash scripts/debug_tray_owner.sh 0
# Shows _NET_SYSTEM_TRAY_S0 owner, WM_CLASS/WM_NAME/_NET_WM_PID
```

## X11 Window Inspection

```bash
xwininfo -id <bar_window>   # bar: 1920x30 at y=1050
xwininfo -id <icon_window>  # icon: 24x24
```