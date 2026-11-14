# Bar Components — Behavior Specification

Specification for three bar components: **CPU**, **Datetime**, **Volume**.
No implementation detail. Pure externally-observable behavior and visual contract.

---

## 1. CPU

### What it needs

| Input | Source | Description |
|-------|--------|-------------|
| CPU usage percentage | OS (`/proc/stat` or equivalent) | Current total CPU utilization, 0.0–100.0 |
| Poll interval | Config | How often to re-read CPU usage, default 2s |

### Behavior

1. **Polling:** Reads current CPU usage at the configured interval.

2. **Normal display:** Renders an icon followed by the usage value as a whole-number percentage.
   - Icon: CPU chip glyph (e.g., `` ``) or an SVG (`cpu.svg`).
   - Text: `{usage}%` — e.g. `23%`, `100%`. Always integer, no decimal.
   - Example: `[icon] 23%`

3. **Error state:** When CPU usage cannot be read (sensor unavailable, permission denied, transient failure):
   - Display: icon + `ERR` in red.
   - Does not crash the bar. Retries on next poll.

4. **Layout presence:** Occupies a self-contained segment. Background filled with its own color; separator between this segment and the next.

5. **Interactivity:** None. Click does nothing; no scroll handler.

### Colors

| Element | Hex | Description |
|---------|-----|-------------|
| Segment background | `#64c864ff` | Green-tinted background for the whole CPU segment |
| Segment foreground (icon + text) | `#1e1e1eff` | Near-black text/icon on green |
| Error text | `#ff6464ff` | Red, only when `ERR` is shown |
| Error background | Transparent/none | Error state has no segment background |

### Visual layout

```
┌─────────────────────┐
│ #64c864  │ #64c864  │
│  (icon) 23%         │
│ #1e1e1e  #1e1e1e    │
└─────────────────────┘
```

Error:
```
┌──────────────┐
│ (icon) ERR   │
│ #ffffff #ff6464ff │
└──────────────┘
```

---

## 2. Datetime

### What it needs

| Input | Source | Description |
|-------|--------|-------------|
| System clock | `time.Now()` or equivalent | Current wall-clock time |
| Format string | Config | Go time layout string, default `2006-01-02 15:04:05` |
| Poll interval | Config | How often to update display, default 1s |

### Behavior

1. **Polling:** Reads system time at the configured interval. Same interval triggers a re-render.

2. **Display:** Renders the current time formatted per the format string.
   - Text-only, no icon.
   - Examples from default format: `2026-05-26 14:32:07`

3. **Format responsiveness:** Changing the format string (at config reload or at runtime) immediately changes the displayed text on next poll/render.

4. **Error state:** Datetime has no error state. If the system clock is readable (it always is), the component always shows the formatted time.

5. **Layout presence:** Occupies a self-contained segment. Background filled with its own color.

6. **Interactivity:** None.

### Colors

| Element | Hex | Description |
|---------|-----|-------------|
| Segment background | `#3c3c3cff` | Dark gray background |
| Segment foreground (text) | `#dcdcdcff` | Light gray text |

### Visual layout

```
┌───────────────────────────┐
│ #3c3c3c                   │
│ 2026-05-26 14:32:07       │
│ #dcdcdc                   │
└───────────────────────────┘
```

---

## 3. Volume

### What it needs

| Input | Source | Description |
|-------|--------|-------------|
| Current volume level | PulseAudio/PipeWire (`pactl`, `wpctl`, or native API) | Integer 0–100 (or higher if over-amplified) |
| Mute state | Same audio backend | Boolean: muted or not |
| Poll interval | Config | How often to re-read audio state, default 1s |

### Behavior

1. **Polling:** Reads volume level and mute state at the configured interval.

2. **Normal display:** Icon + percentage text.
   - Text: `{volume}%` — e.g. `45%`, `100%`. Integer.
   - Icon varies by volume level (see icon table below).

3. **Icon selection by level:**

   | Condition | Icon glyph (Nerd Font) | SVG source | Meaning |
   |-----------|----------------------|------------|---------|
   | Muted OR volume = 0 | `` `` | `volume-muted.svg` | Muted/zero |
   | volume 1–29 | `` `` | `volume-low.svg` | Low |
   | volume 30–69 | `` `` | `volume-medium.svg` | Medium |
   | volume 70+ | `` `` | `volume-high.svg` | High |

4. **Mute color override:** When muted (or volume = 0), the entire segment text and icon turn red (`#ff6464ff`), regardless of the configured foreground color.

5. **Error state:** When audio state cannot be read:
   - Display: icon + `ERR` in red.
   - Icon used: muted icon / `volume-muted.svg`.

6. **Interactivity:**
   - **Click (or tap):** Toggles mute. If muted → unmute. If unmuted → mute.
   - **Scroll up:** Increase volume by 5.
   - **Scroll down:** Decrease volume by 5.
   - After any interaction, display refreshes immediately (re-reads state from audio backend).
   - Interaction actions are best-effort; failure is silent (no error indicator, just no change).

7. **Layout presence:** Occupies a self-contained interactive segment.

### Colors

| Element | Hex | Description |
|---------|-----|-------------|
| Segment background | `#6495edff` | Cornflower blue background |
| Segment foreground (icon + text, normal) | `#ffffffff` | White |
| Segment foreground (muted) | `#ff6464ff` | Red — overrides foreground when muted/volume=0 |
| Error text | `#ff6464ff` | Red, only when `ERR` is shown |
| Error background | Transparent/none | Error state has no segment background |

### Visual layout

Normal (unmuted, volume 45%):
```
┌──────────────────────┐
│ #6495ed              │
│  (medium icon) 45%   │
│ #ffffff              │
└──────────────────────┘
```

Muted:
```
┌──────────────────────┐
│ #6495ed              │
│  (muted icon) 45%    │
│ #ff6464              │
└──────────────────────┘
```

Error:
```
┌───────────────┐
│ (muted icon) ERR │
│ #ffffff #ff6464ff  │
└───────────────┘
```

---

## Global bar layout constraints

These apply to all three components (and the entire bar):

1. **Segments:** Each component is a self-contained visual segment with its own background color. Adjacent segments are visually separated.

2. **Order (left to right):** Workspace → CPU → RAM → Disk → Battery → Volume → Microphone → Datetime → [Traybar on primary monitor only].

3. **Bar dimensions:** Height = 30px. Width = monitor width. Positioned at the bottom edge of the screen.

4. **Font:** `FiraCode Nerd Font` (provides the icon glyphs). Text font size typically 12px; icon font size 14px.

5. **Padding:** Each segment has configurable padding, default `[top:0, right:5, bottom:0, left:5]`.

6. **Error isolation:** Any component's failure (ERR state) does not affect other components or the bar process itself.

7. **Refresh rate cap:** Bar overall caps at 30 Hz (max 30 redraws per second).
