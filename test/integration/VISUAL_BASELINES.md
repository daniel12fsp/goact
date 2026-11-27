# Visual baseline contracts

## Bar

`bar.png` renders the normal Bar layout and real workspace, CPU, RAM, disk,
battery, Pebble Bluetooth, volume, microphone, and datetime components. `visualBarComponents` injects
fresh component instances with constructor-supplied live-source interfaces; it
never substitutes a render tree. Its immutable inputs are:

- CPU: 25%; RAM: 8/32 GiB; disk: 48/128 GiB.
- Battery: 75%, discharging; speaker: 42%, unmuted; microphone: 23%, unmuted.
- Pebble: M350 mouse and K380 keyboard both disconnected (red icons), no system bus access.
- Clock: 2026-05-05 10:06:54 UTC.
- Workspaces: 1 focused/visible, 2 inactive, 3 urgent, on output `visual`.
- Font: `DejaVuSansMono-Bold.ttf` from Debian `fonts-dejavu-core`, explicitly
  selected rather than relying on the missing FiraCode Nerd Font fallback.
- Geometry: 1920 by 30; no tray (the default non-primary Bar layout).

Values avoid time-dependent warning blink phases. The comparison permits **zero
changed pixels**. Source-level tests separately exercise injected-source failures.
Missing font files and image geometry mismatches fail rather than silently
falling back or skipping comparison. Failure images are retained at the path
printed by the test.

The deterministic baseline replaces the old host-dependent snapshot (live
/proc, filesystem, audio, window manager, and local wall-clock inputs). This is a
baseline-contract migration, not acceptance of an unexplained visual difference.
When intentional rendering changes require migration, inspect both images before
updating only Bar:

```sh
UPDATE_GOLDEN=1 xvfb-run -a go test -race -count=1 -timeout 1m -tags integration -run '^TestVisualRegression_Bar$' ./test/integration/...
```

Demo retains its existing inputs, fonts, tolerance, and golden.

## SearchTower

`search_tower.png` follows `screenshot-20261122-060136.png`: a 455×422 dark
launcher, rounded mode/query header, eleven visible result rows, blue selection
indicator, scrollbar and fixed Apps/Run footer. The fixture contains fourteen
fixed desktop entries, beginning with `1Password — Password Manager`, and uses
the backend-independent fallback icons. It never reads installed applications,
icon themes, history, or PATH. Typography uses DejaVu Sans (the unsuffixed regular
face); the comparison retains its existing 1% tolerance. The frame content box
is 437×407; padding and a 1px border bring its outer bounds to exactly 455×422.
Border rasterization uses an inside 1px stroke with pixel-aligned straight
edges and symmetric 32×32 coverage sampling on rounded corners. Fully covered
or empty pixels bypass sampling; boundary samples use a monotonic scanline
search to keep the finer coverage inexpensive. Fill and stroke
are composited together so antialiasing cannot blur flat edges or create corner
seams. Higher-contrast frame/query outlines and 10px horizontal query padding
keep controls defined and content clear of the stroke. Integration checks assert all four frame
edges meet the window bounds; renderer tests check symmetry and connectivity.
The PNG retains transparent outer corners, including antialiased alpha edges,
while the interior is opaque. X11 integration checks actual SHAPE bounding/input
regions, desktop pixels through corners, resize/remap, and ARGB32 upload. The
ARGB transport test uses an isolated selection owner, not a real X11 compositor.
Native Wayland compares compositor screencopy against source-over composition
on a contrasting colored desktop (not raw RGB from the transparent frame).

This intentionally replaces the old 640×480 debug-label UI baseline. Inspect the
new image before updating only SearchTower:

```sh
UPDATE_GOLDEN=1 xvfb-run -a go test -race -count=1 -timeout 1m -tags integration -run '^TestVisualRegression_SearchTower$' ./test/integration/...
```
