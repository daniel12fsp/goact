# SearchTower

SearchTower uses the toolkit's `apputil.AppRuntime` / `display.Backend`
interfaces. Searching, history, selection and launching stay in the application;
window creation, keyboard focus, input translation and placement belong to the
backend. The application requests a normal launcher window, not a panel.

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
and reserves no panel space. Escape clears the search query. This is native
Wayland, not XWayland. Compositors without layer-shell are unsupported.

`-backend auto` (the default) uses the backend available in the build. The
Wayland build excludes X11; do not combine `wayland` and `x11` build tags.
See `toolkit/displayer/wayland/README.md` for backend limitations and tests.
