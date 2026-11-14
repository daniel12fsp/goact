# Bar Application — Behavioral Specification

Toolkit-agnostic functional specification for reimplementing the Bar status bar.

---

## Meta

```yaml
meta:
  bar_height: 30                    # px
  font: "FiraCode Nerd Font"
  max_update_hz: 30
  position: bottom                  # bar docks to bottom of screen edge
  monitor_per_bar: true             # one bar instance per physical monitor
```

## Layout Zones

```
| Workspace | CPU RAM Disk Battery Volume Mic Datetime [Traybar] |
|  (left)   |                   (center)                         |
```

- **Left zone**: Workspace buttons. Fixed at left edge via `space-between` flex on the outer container.
- **Center zone**: Metrics in fixed order, left-to-right with no gap. Uses `flex-start` so components pack together.
- **Traybar**: Appended to end of center zone. Rendered **only on the primary monitor**. On secondary monitors the center zone ends at Datetime.
- Component ordering: `workspace, cpu, ram, disk, battery, volume, microphone, datetime, traybar`

---

## Shared States

### `error` — Transient poll failure
```yaml
error:
  label: "ERR"
  text_color: "#ff6464ff"        # opaque red
  icon_color: "#ff6464ff"
```

### `unavailable` — Resource does not exist on this system
```yaml
unavailable:
  label: "N/A"
  text_color: "#ffffffff"        # white
```

### `not_detected` — Backend/WM not running
```yaml
not_detected:
  label: "No WM"
  text_color: "#ff6464ff"
```

---

## Volume

```yaml
volume:
  poll: 2s
  interactive: true                    # click + scroll

  icons:                               # nerd font glyphs
    muted:  "\uf6a9"
    low:    "\uf026"
    medium: "\uf027"
    high:   "\uf028"
  icon_svg:
    muted:  "volume-muted.svg"
    low:    "volume-low.svg"
    medium: "volume-medium.svg"
    high:   "volume-high.svg"

  segment:
    background: "#6495edff"            # blue
    foreground: "#ffffffff"            # white for text
    border_radius: 0

  text_format: "%d%%"                  # e.g. "45%"

  state_machine:
    states:
      - id: Error
        enter: poll fails or !hasInfo
        render: error_row with muted icon
        exit: next successful poll

      - id: MutedDisplay
        enter: (muted == true || volume == 0) && hasInfo
        render:
          type: interactive_metric_row
          icon: muted icon + muted svg
          text: "%d%%"
          colors:
            text: "#ff6464ff"          # red
            icon: "#ff6464ff"
        exit: muted == false && volume > 0

      - id: LowVolume
        enter: !muted && volume > 0 && volume < 30
        render:
          type: interactive_metric_row
          icon: low icon + low svg
          text: "%d%%"
          colors:
            text: segment.foreground   # white
            icon: segment.foreground
        exit: volume >= 30 || muted

      - id: MediumVolume
        enter: !muted && volume >= 30 && volume < 70
        render:
          type: interactive_metric_row
          icon: medium icon + medium svg
          text: "%d%%"
          colors:
            text: segment.foreground
            icon: segment.foreground
        exit: volume >= 70 || volume < 30 || muted

      - id: HighVolume
        enter: !muted && volume >= 70
        render:
          type: interactive_metric_row
          icon: high icon + high svg
          text: "%d%%"
          colors:
            text: segment.foreground
            icon: segment.foreground
        exit: volume < 70 || muted

  interactions:
    - event: click
      payload: "toggle"                # empty string also treated as toggle
      action: toggle_mute(on_sink)
      refresh: immediate volume poll after action

    - event: scroll_up
      payload: "up"
      action: adjust_volume(sink, +5%)
      refresh: immediate volume poll after action

    - event: scroll_down
      payload: "down"
      action: adjust_volume(sink, -5%)
      refresh: immediate volume poll after action
```

---

## Microphone

```yaml
microphone:
  poll: 2s
  interactive: true

  icons:
    muted:  "\uf131"
    active: "\uf130"
  icon_svg:
    muted:  "microphone-muted.svg"
    active: "microphone-active.svg"

  segment:
    background: "#b48cdcff"            # purple
    foreground: "#ffffffff"
    border_radius: 0

  text_format: "%d%%"

  state_machine:
    states:
      - id: Error
        enter: poll fails or !hasInfo
        render: error_row with muted icon
        exit: next successful poll

      - id: MutedDisplay
        enter: (muted == true || volume == 0) && hasInfo
        render:
          type: interactive_metric_row
          icon: muted icon + muted svg
          text: "%d%%"
          colors:
            text: "#ff6464ff"
            icon: "#ff6464ff"
        exit: muted == false && volume > 0

      - id: ActiveDisplay
        enter: !muted && volume > 0
        render:
          type: interactive_metric_row
          icon: active icon + active svg
          text: "%d%%"
          colors:
            text: segment.foreground    # white
            icon: segment.foreground
        exit: muted || volume == 0

  interactions:
    - event: click
      payload: "toggle"
      action: toggle_mute(on_source)
      refresh: immediate

    - event: scroll_up
      payload: "up"
      action: adjust_volume(source, +5%)
      refresh: immediate

    - event: scroll_down
      payload: "down"
      action: adjust_volume(source, -5%)
      refresh: immediate
```

---

## CPU

```yaml
cpu:
  poll: 60s                            # overridden from config default 2s
  interactive: false

  icon: "\uf4bc"                       # nerd font
  icon_svg: "cpu.svg"

  segment:
    background: "#64c864ff"            # green
    foreground: "#1e1e1eff"            # near-black
    border_radius: 0

  text_format: "%.0f%%"                # e.g. "42%"

  state_machine:
    states:
      - id: Error
        enter: !hasUsage (poll failed or first poll not yet complete)
        render: error_row with cpu icon
        exit: hasUsage == true
        note: first poll returns 0% to seed delta; hasUsage becomes true on second successful poll

      - id: Normal
        enter: hasUsage == true && usage is any valid percentage
        render:
          type: metric_row
          icon: cpu icon + cpu svg
          text: "%.0f%%"
          colors:
            text: segment.foreground    # near-black on green bg
            icon: segment.foreground
        exit: hasUsage == false

  interactions: none
```

---

## RAM

```yaml
ram:
  poll: 2s
  interactive: false

  icon: "\uf439"
  icon_svg: "ram.svg"

  segment:
    background: "#dcc864ff"            # gold/yellow
    foreground: "#1e1e1eff"
    border_radius: 0

  text_format: "%.1fG/%.1fG %d%%"      # e.g. "7.2G/15.6G 46%"

  state_machine:
    states:
      - id: Error
        enter: !hasMetrics
        render: error_row with ram icon
        exit: hasMetrics == true

      - id: ZeroTotal
        enter: hasMetrics && total == 0
        render:
          type: text_node
          text: "0%"
          style: default (no special coloring)
        exit: total > 0

      - id: Normal
        enter: hasMetrics && total > 0 && percentage < 80
        render:
          type: metric_row
          icon: ram icon + ram svg
          text: "{used_gb}/{total_gb} {percentage}%"
          colors:
            text: segment.foreground
            icon: segment.foreground
        exit: percentage >= 80 || !hasMetrics

      - id: BlinkOn
        enter: percentage >= 80 && blinkState == true
        blink_interval: 500ms
        render:
          type: metric_row
          icon: ram icon + ram svg
          text: "{used_gb}/{total_gb} {percentage}%"
          colors:
            text: "#ff646480"           # dim red (50% alpha)
            icon: "#ff646480"
            background: none            # empty segment = transparent bg
        exit: blinkState toggles to false (after 500ms since last toggle)
        note: blinkState is evaluated at render time, not on a separate timer

      - id: BlinkOff
        enter: percentage >= 80 && blinkState == false
        blink_interval: 500ms
        render:
          type: metric_row
          icon: ram icon + ram svg
          text: "{used_gb}/{total_gb} {percentage}%"
          colors:
            text: "#ff6464ff"           # opaque red
            icon: "#ff6464ff"
        exit: blinkState toggles to true (after 500ms since last toggle)

    transitions:
      - from: Normal|BlinkOn|BlinkOff
        to: Normal
        guard: percentage < 80
        side_effect: blinkState reset to false, lastBlink cleared

      - from: Normal
        to: BlinkOn
        guard: percentage >= 80 && lastBlink elapsed >= 500ms
        side_effect: blinkState = true, lastBlink = now

      - from: BlinkOn
        to: BlinkOff
        guard: render called && lastBlink elapsed >= 500ms
        side_effect: blinkState = false, lastBlink = now

      - from: BlinkOff
        to: BlinkOn
        guard: render called && lastBlink elapsed >= 500ms
        side_effect: blinkState = true, lastBlink = now

  interactions: none
```

---

## Disk

```yaml
disk:
  poll: 30s
  interactive: false

  icon: "\uf0e4"
  icon_svg: "disk.svg"
  mount_point: "/"

  segment:
    background: "#64c8c8ff"            # teal/cyan
    foreground: "#1e1e1eff"
    border_radius: 0

  text_format: "%.1fG/%.1fG %d%%"      # e.g. "120.5G/500.0G 24%"

  state_machine:
    states:
      - id: Error
        enter: !hasMetrics
        render: error_row with disk icon
        exit: hasMetrics == true

      - id: ZeroTotal
        enter: hasMetrics && total == 0
        render:
          type: text_node
          text: "0%"
          style: default
        exit: total > 0

      - id: Normal
        enter: hasMetrics && total > 0
        render:
          type: metric_row
          icon: disk icon + disk svg
          text: "{used_gb}/{total_gb} {percentage}%"
          colors:
            text: segment.foreground
            icon: segment.foreground
        exit: !hasMetrics

  interactions: none
```

---

## Battery

```yaml
battery:
  poll: 30s                            # overridden from config default 5s
  interactive: false

  icons:
    charging:    "\uf582"
    discharging: "\uf581"
    full:        "\uf578"
    low:         "\uf583"
  icon_svg:
    charging:    "battery-charging.svg"
    discharging: "battery-discharging.svg"
    full:        "battery-full.svg"
    low:         "battery-low.svg"

  segment:
    background: "#64c864ff"            # green
    foreground: "#1e1e1eff"
    border_radius: 0

  text_format: "%d%%"

  state_machine:
    states:
      - id: Unavailable
        enter: !hasInfo || status == ""
        render:
          type: container
          style: segment background + border_radius
          children:
            - type: image_node (empty icon, empty svg)
              color: segment.foreground (or white fallback)
            - type: text_node
              text: "N/A"
              color: segment.foreground (or white fallback)
        exit: hasInfo && status != ""

      - id: Full
        enter: (capacity >= 100 || status == "Full") && hasInfo
        render:
          type: container
          style: segment background + border_radius
          children:
            - type: image_node
              icon: full icon + full svg
              color: "#1e1e1eff"
              font_size: 14
              padding: {left: 5}
            - type: text_node
              text: "{capacity}%"
              color: "#1e1e1eff"
              font_size: 12
        exit: capacity < 100 && status != "Full"

      - id: Charging
        enter: status == "Charging" && capacity < 100
        render:
          type: container
          style: segment background + border_radius
          children:
            - type: image_node
              icon: charging icon + charging svg
              color: "#1e1e1eff"
              font_size: 14
              padding: {left: 5}
            - type: text_node
              text: "{capacity}%"
              color: "#1e1e1eff"
              font_size: 12
        exit: status != "Charging" || capacity >= 100

      - id: LowBlinkOn
        enter: capacity < 15 && status != "Charging" && blinkState == true
        blink_interval: 600ms
        render:
          type: container
          style: segment background + border_radius
          children:
            - type: image_node
              icon: low icon
              icon_svg: "battery-low.svg"
              color: "#ffffff80"       # dim white (50% alpha)
              font_size: 14
              padding: {left: 5}
            # no text — blink hides the percentage
        exit: blinkState toggles to false (after 600ms since last toggle)

      - id: LowBlinkOff
        enter: capacity < 15 && status != "Charging" && blinkState == false
        blink_interval: 600ms
        render:
          type: container
          style: segment background + border_radius
          children:
            - type: image_node
              icon: low icon
              icon_svg: "battery-low.svg"
              color: "#ff6464ff"       # opaque red — but actually uses getBatteryColor()
            # note: LowBlinkOff still doesn't show text; the icon alone conveys urgency
        exit: blinkState toggles to true (after 600ms since last toggle)

      - id: Low
        enter: capacity < 15 && status != "Charging"
        render:
          type: container
          style: segment background + border_radius
          children:
            - type: image_node
              icon: low icon + low svg
              color: "#7a1111ff"       # dark red (#7a1111)
              font_size: 14
              padding: {left: 5}
            - type: text_node
              text: "{capacity}%"
              color: "#7a1111ff"
              font_size: 12
        exit: capacity >= 15 || status == "Charging"

      - id: Warning
        enter: capacity >= 15 && capacity < 30 && status != "Charging"
        render:
          type: container
          style: segment background + border_radius
          children:
            - type: image_node
              icon: discharging icon + discharging svg
              color: "#5f3a00ff"       # dark amber (#5f3a00)
              font_size: 14
              padding: {left: 5}
            - type: text_node
              text: "{capacity}%"
              color: "#5f3a00ff"
              font_size: 12
        exit: capacity >= 30 || capacity < 15 || status == "Charging"

      - id: Normal
        enter: capacity >= 30 && capacity < 100 && status != "Charging" && status != "Full"
        render:
          type: container
          style: segment background + border_radius
          children:
            - type: image_node
              icon: discharging icon + discharging svg
              color: "#1e1e1eff"       # near-black on green bg
              font_size: 14
              padding: {left: 5}
            - type: text_node
              text: "{capacity}%"
              color: "#1e1e1eff"
              font_size: 12
        exit: capacity < 30 || capacity >= 100 || status == "Charging" || status == "Full"

    transitions:
      - guard: capacity < 15 && status != "Charging" && blink timer >= 600ms
        action: toggle blinkState
      - guard: capacity >= 15 || status == "Charging"
        action: reset blinkState to false

    color_thresholds:
      full:     "#1e1e1eff"             # near-black (on green bg)
      charging: "#1e1e1eff"
      normal:   "#1e1e1eff"
      warning:  "#5f3a00ff"             # dark amber (<30%)
      critical: "#7a1111ff"             # dark red (<15%)

  interactions: none
```

---

## Datetime

```yaml
datetime:
  poll: 1s
  interactive: false

  segment:
    background: "#3c3c3cff"            # dark gray
    foreground: "#dcdcdcff"            # light gray
    border_radius: 0
    padding: [0, 5, 0, 5]              # top right bottom left

  format: "2006-01-02 15:04:05"        # Go time layout; e.g. "2026-06-05 14:30:00"

  state_machine:
    states:
      - id: Normal
        enter: always (no failure mode)
        render:
          type: container
          style: segment background + border_radius + padding + separator_bg
          children:
            - type: text_node
              text: formatted_current_time
              color: segment.foreground

  interactions: none
  note: Only component with zero error states. Always renders the current time.
```

---

## Workspace

```yaml
workspace:
  poll: 1s                             # driven by WM event subscription, not timer
  interactive: true                    # click to switch workspace

  button_lifecycle: persistent         # buttons cached by workspace ID, reused across renders

  # Default style config — overridable per instance
  style:
    padding:        [4, 7, 4, 7]       # top right bottom left
    margin:         [0, 2, 0, 2]
    border_width:   1
    font_size:      12

    focused:
      background:   "#007BFFFF"        # blue
      foreground:   "#FFFFFFFF"        # white
      border:       "#3395FFFF"        # lighter blue

    active:                             # on same monitor as focused workspace
      background:   "#343A40FF"        # dark gray
      foreground:   "#ADB5BDFF"        # light gray
      border:       "#495057FF"        # mid gray

    inactive:                           # on a different monitor
      background:   "#212529FF"        # very dark
      foreground:   "#495057FF"        # mid gray
      border:       "#343A40FF"        # dark gray

    urgent:                             # WM signals urgency
      background:   "#FF4757FF"        # bright red
      foreground:   "#FFFFFFFF"        # white
      border:       "#FF6B78FF"        # lighter red

  segment:
    background: "#212529ff"            # very dark
    foreground: "#FFFFFFFF"            # white
    separator_bg: "#212529ff"
    border_radius: 0

  state_machine:
    states:

      # Top-level module states
      - id: NotDetected
        enter: no WM detected at startup
        render:
          type: container
          children:
            - type: text_node
              text: "No WM"
              color: "#ff6464ff"       # red
        exit: WM becomes available

      - id: WMError
        enter: WM available but GetWorkspaces() fails with non-transient error
              (not "socket not found", "not running", "broken pipe", "connection failed")
        render:
          type: container
          children:
            - type: image_node
              icon: "✗"
              svg: "error.svg"
              color: "#ff6464ff"
            - type: text_node
              text: "workspace"
              color: "#ff6464ff"
              padding: [0, 4, 0, 4]
        exit: next successful GetWorkspaces()

      - id: TransientError
        enter: GetWorkspaces() fails with transient error
              ("socket not found", "i3 not running", "broken pipe",
               "connection failed after", "not connected")
        render: null_tree (hide component, no output)
        exit: next successful GetWorkspaces()

      - id: Active
        enter: WM available and GetWorkspaces() succeeds
        render: container with segment bg + children = list of workspace button nodes
        exit: WM error

    # Per-button states
    button_states:
      - id: ButtonFocused
        enter: workspace.focused == true
        priority: 1 (highest, overrides urgent/active)
        style: style.focused

      - id: ButtonUrgent
        enter: workspace.urgent == true && workspace.focused == false
        priority: 2
        style: style.urgent

      - id: ButtonActive
        enter: workspace output matches active monitor output
              (active output = output of focused workspace)
              && workspace.focused == false && workspace.urgent == false
        priority: 3
        style: style.active
        match_logic: normalize output names (lowercase, strip non-alnum,
                    "DisplayPort"→"dp", "HDMI-A"→"hdmi")

      - id: ButtonInactive
        enter: default (none of the above)
        priority: 4
        style: style.inactive

    button_render:
      type: container
      children:
        - type: text_node
          text: workspace ID (or name, or leading digits of name)
          interactive: true
          event_payload: workspace ID (for click-to-switch)

    monitor_filter:
      description: >
        Workspaces are filtered to show only those whose output matches the
        current monitor. Output names are normalized (DisplayPort→dp, HDMI-A→hdmi,
        lowercase, non-alnum stripped) before comparison. If no monitor filter
        is configured, all workspaces are shown.

    button_reuse:
      key: workspace_action_payload (workspace ID or name)
      lifecycle:
        - On render: check if button exists for this payload key
        - If exists: call SetState(new_label, new_payload, new_style) — reuses node
        - If new: create ButtonComponent with key/label/payload/style
        - Stale buttons (key no longer in workspace list): delete from map

  interactions:
    - event: click
      payload: workspace ID (number or name)
      action: SwitchWorkspace(payload)

  wm_event_subscription:
    description: >
      Subscribes to WM events (workspace change, window focus).
      On any event, schedules a render update with zero delay.
      The render function then calls GetWorkspaces() to get fresh state.
```

---

## Traybar

```yaml
traybar:
  poll: 1s                             # render polling; icon updates are event-driven
  interactive: false                   # tray icons handle their own events via X11
  monitor: primary_only                # only rendered on primary monitor

  icon_size: 24                        # px
  spacing: 4                           # px between icons

  segment:
    background: "#3c3c3cff"            # dark gray (same as datetime)
    foreground: "#dcdcdcff"            # light gray
    border_radius: 0
    padding: [0, 10, 0, 10]

  force_take: true                     # forcibly take tray selection from other bars

  # Width calculation
  width_formula: "count * (icon_size + spacing) - spacing"
  # 0 icons → width 0 (hidden)
  # 1 icon  → width 24
  # 2 icons → width 52
  # N icons → N*28 - 4

  state_machine:
    states:
      - id: NotVisible
        enter: monitor is not the configured target (not primary, or not matching show_on)
        render: null_tree (component hidden)
        exit: monitor becomes target

      - id: NoTray
        enter: cannot create tray host (no X11 connection, no bar window, or initialization failed)
        render:
          type: container
          style: segment background + border_radius + padding
          width: icon_size + 60
          children:
            - type: image_node
              icon: "!"
              svg: "error.svg"
              color: segment.foreground (or "#dcdcdcff" fallback)
              width: icon_size
            - type: text_node
              text: "No Tray"
              color: segment.foreground
              padding: [0, 4, 0, 4]
        retry: after 2s backoff (configurable)
        exit: tray host successfully created and acquired selection

      - id: TrayBusy
        enter: tray host exists but another process owns the system tray selection
        render:
          type: container
          style: segment background + border_radius + padding
          width: icon_size + 60
          children:
            - type: image_node
              icon: "!"
              svg: "error.svg"
              color: segment.foreground
              width: icon_size
            - type: text_node
              text: "Tray Busy"
              color: segment.foreground
              padding: [0, 4, 0, 4]
        exit: selection acquired (force_take=true will attempt to steal it)

      - id: NoIcons
        enter: tray host owns selection but zero tray icons are docked
        render:
          type: container
          style: width: 0  (hidden, no visible output)
        exit: one or more icons dock

      - id: HasIcons
        enter: tray host owns selection and at least one icon is docked
        render:
          type: container
          style: segment background + border_radius + padding + calculated width
          children: list of image_nodes (one per tray icon)
            - type: image_node
              alt: icon_name
              width: icon_size
        exit: icons count drops to 0 or selection lost

    transitions:
      - from: NoTray
        to: [HasIcons, NoIcons]
        guard: acquire_selection succeeds
      - from: TrayBusy
        to: [HasIcons, NoIcons]
        guard: acquire_selection succeeds (or force_take steals it)
      - from: HasIcons
        to: NoIcons
        guard: icon count drops to 0
      - from: HasIcons|NoIcons
        to: TrayBusy
        guard: selection lost (SelectionClear event)
      - from: HasIcons|NoIcons
        to: NoTray
        guard: window destroyed or connection lost

    init_sequence:
      description: >
        Tray host creation is deferred until a bar window is available
        (SetRuntimeWindow is called after Start). If window is nil at init
        attempt, skip backoff and retry on next render. Once window is
        available: resolve X11 connection → create tray host with
        icon_size/spacing/bar_height → AcquireSelection (force_take if
        enabled) → install tray host. Failure at any step triggers backoff
        before retry.

    show_on_monitor:
      values: [primary, all, none, "<monitor_id>"]
      default: primary
      description: Controls which monitor renders the traybar to avoid duplication.

  interactions: none (tray icons self-manage events)
```

---

## Color Palette Summary

```yaml
palette:
  danger:           "#ff6464ff"      # opaque red — errors, muted audio, RAM≥80%
  danger_dim:       "#ff646480"      # 50% alpha red — RAM blink-off state
  danger_dark:      "#7a1111ff"      # very dark red — battery <15%
  warning:          "#5f3a00ff"      # dark amber — battery 15-29%
  white:            "#ffffffff"      # default fg fallback, N/A labels
  white_dim:        "#ffffff80"      # 50% white — battery blink-off
  near_black:       "#1e1e1eff"      # fg for green/teal/gold segments
  light_gray:       "#dcdcdcff"      # datetime/traybar fg
  mid_gray:         "#adbdbdff"      # workspace active fg
  dark_gray_text:   "#495057ff"      # workspace inactive fg, active border

  segments:
    cpu_bg:         "#64c864ff"      # green
    ram_bg:         "#dcc864ff"      # gold
    disk_bg:        "#64c8c8ff"      # teal
    battery_bg:     "#64c864ff"      # green
    volume_bg:      "#6495edff"      # blue
    mic_bg:         "#b48cdcff"      # purple
    datetime_bg:    "#3c3c3cff"      # dark gray
    traybar_bg:     "#3c3c3cff"      # dark gray

  workspace:
    focused_bg:     "#007BFFFF"      # blue
    focused_fg:     "#FFFFFFFF"      # white
    focused_border: "#3395FFFF"      # lighter blue
    active_bg:      "#343A40FF"      # dark gray
    active_fg:      "#ADB5BDFF"      # light gray
    active_border:  "#495057FF"      # mid gray
    inactive_bg:    "#212529FF"      # very dark
    inactive_fg:    "#495057FF"      # mid gray
    inactive_border:"#343A40FF"      # dark gray
    urgent_bg:      "#FF4757FF"      # bright red
    urgent_fg:      "#FFFFFFFF"      # white
    urgent_border:  "#FF6B78FF"      # lighter red
```

---

## Interaction Map

```
Component     Click              Scroll Up       Scroll Down     Notes
────────────────────────────────────────────────────────────────────────
Workspace     SwitchWorkspace    —                —              Payload=workspace ID
CPU           —                  —                —              —
RAM           —                  —                —              —
Disk          —                  —                —              —
Battery       —                  —                —              —
Volume        Toggle mute        Volume +5%       Volume -5%    Immediate poll after
Microphone    Toggle mute        Level +5%        Level -5%    Immediate poll after
Datetime      —                  —                —              —
Traybar       —                  —                —              Icons self-manage
```

---

## Output: Render Tree Node Types

Each component's render output is a tree of nodes. Node types used:

```yaml
node_types:
  container:
    fields: [style, children]
    style: [padding, background, border_radius, separator_bg, width, margin]

  text:
    fields: [text, style, event_payload, interactive]
    style: [color, font_size, padding]
    interactive: if true, node emits click/scroll events with given payload

  image:
    fields: [icon_svg, icon_alt, icon_text, style]
    style: [color, font_size, padding, width]
    note: icon_text is the nerd font fallback when SVG is unavailable

  progress:
    fields: [value, max, style]
    note: not used by current bar components but available in the type system
```

---

## Shared Render Patterns

**`metric_row`**: Container → [Image(icon + color), Text(metric + color)]. Non-interactive. Used by CPU, RAM (normal/blink states), Disk.

**`interactive_metric_row`**: Same as metric_row but text node has `interactive: true` and `event_payload`. Used by Volume, Microphone.

**`container_render`**: Custom container without using the shared helpers. Used by Battery (all states), Datetime, Workspace (module-level container), Traybar.

**`error_row`**: Container → [Image(red icon), Text("ERR" in red)]. Used by CPU, RAM, Disk, Volume, Microphone on poll failure.

**`unavailable_render`**: Battery-specific. Container → [empty Image, Text("N/A" in white on segment bg)]. Used when no battery hardware present.

**`null_tree`**: Returns nil tree. Component hidden from bar. Used by Workspace on transient WM errors, Traybar on non-target monitor.
