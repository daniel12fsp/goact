# Native Wayland displayer

`NewBackend() display.Backend` constructs a disconnected, unregistered backend.
All Go files require `wayland && !x11`; production native code additionally
requires cgo, libwayland-client (tested with 1.21.0), and xkbcommon (1.5.0).
There are no Go dependencies beyond the existing toolkit dependencies, and no
package initialization or mutable runtime globals. Build composition and backend
registration belong to the caller.

## Lifecycle and behavior

- `Init` discovers globals; `CreateBar` makes the empty initial layer-shell
  commit and acknowledges configure before returning. Each handshake is bounded
  to three seconds. This supports callers that render and show before entering
  `ProcessEvents`.
- `WindowRoleBar` creates a top-layer, top/bottom anchored panel with a positive
  exclusive zone and no keyboard focus. Width zero stretches across the output.
  Other roles create an unanchored, centered overlay with exclusive keyboard
  interactivity and no reserved space.
- `MonitorID` selects a `wl_output` by its v4 connector name (for example,
  `DP-1`). Initialization waits for output names before accepting surfaces.
  An unknown explicit name fails rather than silently selecting another monitor;
  an empty name lets the compositor choose. Removed outputs close their local
  surfaces logically; automatic recreation on hotplug is not implemented.
  Monitor coordinates and X11 window-class properties are not interpreted.
  This package does not import a WM/output provider.
- `Update` copies and premultiplies image pixels to native-endian ARGB8888,
  preserving nonzero image origins. Updates coalesce until dispatch. `Show`
  queues presentation; it does not require the event loop to be running yet.
  `BarOptions.Transparent` also derives a `wl_surface` input region from pixels
  with alpha ≥128, so cut-out corners do not intercept desktop pointer input.
  This is committed with the next frame; ordinary opaque surfaces keep their
  default rectangular input region.
- All native calls are serialized by a per-backend mutex. Polling is bounded to
  10ms so context cancellation, rendering, and shutdown do not wait on an
  indefinitely blocking Wayland dispatch. Application input callbacks execute
  outside that mutex and can update or close surfaces.
- At most three buffers per live surface can be in flight. Each uses a distinct
  `memfd`/`wl_shm` mapping; buffers are never overwritten while compositor-owned.
  Release destroys the buffer and mapping. Busy mappings remain valid after
  surface destruction until release or connection teardown.
- Configure changes trigger repaint even if size getters already observed them.
  Old frames are clipped/zero-padded until the application supplies new layout.
  Hide attaches a null buffer; show restores role state and waits for configure
  before remapping with a buffer.
- Pointer buttons use toolkit/X11 button numbering (1/2/3, scrolling 4–7).
  xkb handles keymaps, modifier masks and compositor repeat rate/delay. Keysyms
  match current consumers, including Ctrl+A/C/V control values, Shift+arrows,
  Shift+Tab, navigation keys and printable symbols. Repeat stops on release,
  keyboard leave, capability removal and teardown. No clipboard, IME or touch
  protocol is implemented.
- Absolute positioning and XEmbed tray creation return contextual
  `display.ErrUnimplemented` errors. `GetWindow` is an opaque local ID, not an
  XID. `ProcessTrayEvents` is a no-op.

## Protocol provenance and regeneration

`upstream.json` records pinned sources and SHA-256 hashes. Upstream license
notices remain in both XML snapshots and generated files. The xdg-shell
interface definitions are linked only because layer-shell's popup request
references `xdg_popup_interface`; this backend does not create xdg toplevels.

Using **wayland-scanner 1.21.0**, from this directory:

```sh
wayland-scanner client-header layer-shell.xml layer-shell.h
wayland-scanner private-code layer-shell.xml layer-shell.c
wayland-scanner private-code xdg-shell.xml xdg-shell.c
wayland-scanner server-header layer-shell.xml tests/layer-shell-server.h
```

After regenerating each production `.c` file, restore its first line:
`//go:build wayland && !x11 && cgo` followed by a blank line.
The server header is a test fixture only.

## Tests

From `toolkit/`:

```sh
go test -race -count=1 -timeout 1m -tags wayland ./displayer/wayland
go vet -tags wayland ./displayer/wayland
```

The cgo tests compile fixtures with `cc`; the real socket transport fixture also
uses installed libwayland-server development files. This is a **test-only**
dependency, not a backend dependency. Tests require neither a running compositor
nor an installed Sway binary:

- Fake connection tests cover queuing, concurrent lifecycle, reentrant callbacks,
  resize/remap, validation and error cleanup.
- `tests/native.c` tests actual bridge callbacks, xkb modifier/repeat translation,
  SHM bounds/backpressure, release ownership and disconnect handling.
- `tests/server.c` is a minimal real Wayland protocol server over a socketpair.
  It checks initial empty commit/configure/ack/buffer ordering, panel versus
  launcher role requests, SHM presentation, release, resize and hide/remap through
  the actual Go/cgo transport.

These fixtures are not an end-to-end Sway visual/input test. A live Sway smoke
run remains necessary when composing the backend with the application runtime.
