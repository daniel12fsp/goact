# SearchTower

SearchTower uses the toolkit's `apputil.AppRuntime` / `display.Backend`
interfaces. Searching, history, selection and launching stay in the application;
window creation, keyboard focus, input translation and placement belong to the
backend. The application requests a normal launcher window, not a panel.

## Launcher design

The launcher uses a shared 455×422 canvas on X11 and native Wayland: rounded
search field with a mode badge, eleven 30px result rows, blue selection marker,
scrollbar, and a fixed footer with available modes and selection count. Desktop
entries expose their generic name as an inline description. The default modes
are **Apps** (desktop entries) and **Run** (PATH executables); no placeholder Calc
mode is shown.

Typing filters results, Up/Down navigates and scrolls, Enter launches, Tab and
Shift+Tab cycle modes, and Escape closes the launcher. Desktop fuzzy search checks
names, generic names, comments, individual categories and keywords independently;
characters cannot be pooled across unrelated fields. Punctuation and symbols in
launcher queries are literal requirements (`%` does not match every application).
Case-insensitive and diacritic-insensitive matching are retained, with matched
name characters highlighted. Long queries tail-clip
with the caret kept visible. Desktop PNG icons resolve from XDG icon roots,
`~/.icons`, and pixmaps directories, with SVG fallback support. Missing icons use
a consistent fallback. Icon resolution is injected and cached, independent of the
backend; theme traversal/decode runs on a bounded background worker, never during
first-frame rendering.

The frame and rounded controls are drawn by the shared renderer, not window
manager decorations. The outer 12px window radius is a real transparent cut-out,
not a rounded drawing over an opaque rectangle. Corner pixels and input regions
exclude the desktop outside that outline; the launcher interior remains opaque.
Wayland presents premultiplied ARGB buffers. X11 selects an ARGB32 visual when a
compositor is present, otherwise it uses the SHAPE bounding/input fallback
(requires SHAPE 1.1; smooth alpha edges require a compositor). Compositor shadows
are not required for the design.

Validation: `./scripts/verify.sh` includes X11/shared-renderer design comparisons
and native Wayland keyboard, scrolling, and screencopy parity tests in an isolated
headless Sway compositor (see `test/wayland/README.md` from the repository root).

## Startup and entry cache

The executable reads a SQLite snapshot from
`$XDG_CACHE_HOME/.config/search_tower/index.sqlite3` (or
`$HOME/.cache/.config/search_tower/index.sqlite3` when `XDG_CACHE_HOME` is empty).
It does not scan desktop/PATH directories before opening the window. Configured
sources refresh in the background after initial component registration. The
footer uses icons only: a blue open ring while entry discovery/cache saving run,
a green checkmark on completion, or an amber warning triangle on failure.
Status artwork is drawn inline, independent of fonts and icon themes; status
words are retained only as image alternative text. A cache miss leaves the result
area blank until discovery finishes, rather than reporting “No results” while
still loading. Cached/fresh results remain usable. These indicators describe the
entry index job; application icons continue resolving independently. Query,
active mode, history ranking, and selected item identity survive refresh. Unreadable discovery roots retain the
last usable generation rather than overwriting it with empty results.

Snapshots are replaced atomically and invalidated when discovery environment or
configured modes change. Database reads/lock waits are bounded; corrupt,
unavailable, or unwritable caches are logged and do not prevent in-memory use.
A corrupt database can be removed while the launcher is closed to rebuild it.
History remains in its existing history file. SQLite uses a pure-Go driver and
does not add a system SQLite/cgo requirement.

Info logs now distinguish cache read, startup preparation, initial frame
submission (provider/drawing/surface-update timings), showing the surface, and
starting backend event processing. Submission/show logs do **not** assert that
the compositor has presented a frame or that an input event has been received.
Use `-log-level debug` for individual icon timings. To isolate theme lookup cost:

```sh
./build/search_tower-wayland -fallback-icons -log-level debug
```

Compare normal and fallback-icon launches with the same environment. Entry-cache
speedups concern pre-window discovery; they are separate from any post-surface
rendering/backend stall.

## X11

From the repository root:

```sh
go build -o build/search_tower ./apps/search_tower/cmd
./build/search_tower -backend x11
```

## Native Wayland

Requires cgo, libwayland-client and xkbcommon development libraries, and a
compositor supporting wlr-layer-shell (for example Sway or Hyprland).

```sh
go build -tags wayland -o build/search_tower-wayland ./apps/search_tower/cmd
./build/search_tower-wayland -backend wayland
```

The Wayland backend centers the launcher as an overlay, requests keyboard focus
and reserves no panel space. Escape closes the launcher. This is native
Wayland, not XWayland. Compositors without layer-shell are unsupported.

`-backend auto` (the default) uses the backend available in the build. The
Wayland build excludes X11; do not combine `wayland` and `x11` build tags.
See `toolkit/displayer/wayland/README.md` for backend limitations and tests.
