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
`~/.icons`, and pixmaps directories; missing or SVG-only icons use a consistent
fallback. Icon resolution is injected and cached, independent of the backend.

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
