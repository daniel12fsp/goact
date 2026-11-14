# Flex Layout — Behavior & Implementation Specification

Specification for the `toolkit/flex` layout algorithm, the DSL bridge (`toolkit/dsl`, `toolkit/ui/layout`), and the rendering pipeline that consumes it.

---

## 1. Architecture Overview

```
┌─────────────────────────┐
│  apps/bar/render.go     │  DSL: dsl.Window → dsl.Flex → dsl.Component(...)
│  (consumer)             │
└───────────┬─────────────┘
            │ dsl.Element tree
            ▼
┌─────────────────────────┐
│  toolkit/ui/layout.go   │  Bridge: Element → flex.Container + flex.Item[]
│  (layout bridge)        │  Calls flex.Compute, handles nested flex recursively
└───────────┬─────────────┘
            │
            ▼
┌─────────────────────────┐
│  toolkit/flex/types.go  │  Pure algorithm: Container + Item[] → Rect[]
│  (core algorithm)       │  No I/O, no rendering, no DSL knowledge
└───────────┬─────────────┘
            │ []flex.Rect
            ▼
┌─────────────────────────┐
│  toolkit/ui/renderer.go │  Creates X11 sub-windows at computed rect positions
│  (X11 renderer)         │  Renders module content into each sub-window
└─────────────────────────┘
```

**Boundary rules:**
- `toolkit/flex` has zero dependencies outside its own package. It knows nothing about DSL, X11, or modules.
- `toolkit/ui/layout` owns the DSL→flex conversion. It calls `flex.Compute` and handles nested flex containers.
- `toolkit/ui/renderer` creates native sub-windows from the computed rects. It does its own second-pass `flex.Compute` for top-level direct children (not through `ComputeLayout`).

---

## 2. Core Algorithm (`toolkit/flex`)

### 2.1 Container (input)

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `Direction` | enum | `Row` | Main axis direction: `Row` (horizontal) or `Column` (vertical) |
| `Wrap` | bool | `false` | Whether items wrap to next line when overflowing |
| `WrapDirection` | enum | `WrapNormal` | `WrapNormal` or `WrapReverse` (reverses cross-axis line order) |
| `JustifyContent` | enum | `JustifyFlexStart` | Main-axis spacing: FlexStart, Center, FlexEnd, SpaceBetween, SpaceAround, SpaceEvenly |
| `AlignItems` | enum | `AlignStretch` | Cross-axis alignment per item: Stretch, FlexStart, Center, FlexEnd, Baseline |
| `AlignContent` | enum | `AlignContentNormal` | Cross-axis line spacing (multi-line only). **Not implemented in current algorithm** |
| `Gap` | int | `0` | Spacing between items on the main axis |
| `RowGap` | int | `0` | Override for `Gap` when Direction=Row |
| `ColumnGap` | int | `0` | Override for `Gap` when Direction=Column |

### 2.2 Item (input)

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `FlexGrow` | float64 | `0` | Growth factor when extra space available |
| `FlexShrink` | float64 | `0` | Shrink factor when space is constrained |
| `FlexBasis` | int | `0` | Starting main-axis size. When `0`, falls back to `IntrinsicW` (Row) or `IntrinsicH` (Column) |
| `MinW` / `MinH` | int | `0` | Minimum width/height constraint (0 = no constraint) |
| `MaxW` / `MaxH` | int | `0` | Maximum width/height constraint (0 = no constraint) |
| `IntrinsicW` / `IntrinsicH` | int | `0` | Natural content size (estimated text width, module render width, etc.) |
| `AlignSelf` | enum | `0` (inherit) | Per-item cross-axis override. When `0`, uses container's `AlignItems` |
| `Margin` | `[4]int` | `[0,0,0,0]` | Top, right, bottom, left margin. **Currently unused in algorithm** |
| `Padding` | `[4]int` | `[0,0,0,0]` | Top, right, bottom, left padding. **Currently unused in algorithm** |

### 2.3 Rect (output)

| Field | Type | Description |
|-------|------|-------------|
| `X` | int | Left position relative to container origin |
| `Y` | int | Top position relative to container origin |
| `W` | int | Computed width |
| `H` | int | Computed height |

### 2.4 Entry Point

```go
func Compute(container Container, parentW, parentH int, items []Item) []Rect
```

- `parentW`, `parentH`: the available space for the flex container.
- Returns `nil` for empty items.
- Every rect has `W >= 1` and `H >= 1` (minimum 1px, clamped).

### 2.5 Algorithm Steps

1. **Determine effective gap:** `RowGap` for Row, `ColumnGap` for Column, else `Gap`.

2. **Line breaking (if Wrap):**
   - Items are placed on the current line as long as they fit within `parentW` (Row) or `parentH` (Column).
   - An item starts a new line if it would overflow, unless it's the first item on the line (then it stays).
   - Each line's cross-axis size = max intrinsic cross-size of its items.
   - **Without Wrap:** all items go on a single line. Line height = max intrinsic cross-size across all items.

3. **Item sizing (per item, per line):**
   - **Main axis (Row → W, Column → H):**
     - Base = `FlexBasis` (if non-zero) else `IntrinsicW`/`IntrinsicH`.
     - If total line basis < available main space AND item has `FlexGrow > 0`: grow proportionally to `FlexGrow`.
     - If total line basis > available main space AND item has `FlexShrink > 0`: shrink proportionally to `FlexShrink * basis`.
     - Final size clamped to `[MinW, MaxW]` (or `[MinH, MaxH]` for Column).
     - Minimum: 1px if no `MinW`/`MinH` set.
   - **Cross axis (Row → H, Column → W):**
     - `AlignStretch` (default): stretches to fill the line's cross-size (line height for Row, line width for Column).
     - `AlignFlexStart`/`AlignBaseline`: uses intrinsic size, positioned at start of cross axis (Y=0 for Row).
     - `AlignCenter`: uses intrinsic size, centered on cross axis.
     - `AlignFlexEnd`: uses intrinsic size, positioned at end of cross axis.
     - `AlignSelf` overrides container `AlignItems` per-item.
     - If intrinsic cross-size is 0, falls back to stretch.

4. **Positioning:**
   - Items placed sequentially along the main axis with gap spacing.
   - Cross-axis position determined by alignment.
   - Lines stacked sequentially (Row: Y accumulates, Column: X accumulates).

5. **Justify content:** Extra main-axis space distributed per `JustifyContent` mode, applied as X (Row) or Y (Column) offset to each item:
   - `FlexStart`: no offset (items at start).
   - `Center`: offset = `remaining / 2`.
   - `FlexEnd`: offset = `remaining`.
   - `SpaceBetween`: distributed in gaps between items (if > 1 item).
   - `SpaceAround`: half-space before first, full spaces between.
   - `SpaceEvenly`: equal space before, between, and after.

6. **Wrap reverse:** If `WrapReverse`, inverts cross-axis line order so the last line is at the top (Row) or leftmost (Column).

### 2.6 Edge Cases

| Case | Behavior |
|------|----------|
| Empty items | Returns `nil` |
| Single item | Positions correctly per justify/align, no gap applied |
| Zero intrinsic, no flex-grow | Item gets W=1 (minimum clamp) |
| FlexBasis=0 with flex-grow | Uses intrinsic as basis, then grows |
| All items MinW sum > parentW | Items overflow parent; no shrink below MinW |
| Parent size insufficient | Items clamp to minimum 1px regardless |
| Wrap with gap | Gap applied between items on same line AND between lines |

### 2.7 CSS Flexbox Deviations

- **AlignContent is parsed but unused.** Multi-line cross-axis line distribution is not computed.
- **Margin and Padding on items are parsed but unused in layout.** They exist in the `Item` struct for future use.
- **FlexBasis auto** (`FlexBasis == 0`) falls back to `IntrinsicW`/`IntrinsicH`, not `content` size. There is no `auto` keyword.
- **No `order` property.** Items always in input order.
- **No `flex-flow` shorthand.** Direction and Wrap are separate.

---

## 3. DSL Bridge (`toolkit/dsl` + `toolkit/ui/layout`)

### 3.1 DSL Element Types

| Type string | DSL constructor | Description |
|-------------|-----------------|-------------|
| `"window"` | `dsl.Window(props, children...)` | Root container. Props include `width`, `height`, `monitorID`, `style` (position, font, maxUpdateHz) |
| `"flex"` | `dsl.Flex(props, children...)` | Flex container. Children are laid out by the flex algorithm |
| `"module"` | `dsl.Component(def, props)` | A runtime module (CPU, volume, etc.). Its size is estimated by rendering and measuring content |
| `"button"` | `dsl.Button(text, props)` | Clickable button |
| `"text"` | `dsl.Text(content)` | Plain text element |
| `"input"` | `dsl.Input(props)` | Text input field |
| `"dropdown"` | `dsl.Dropdown(props, items)` | Dropdown selector |
| `"scrollable"` | `dsl.Scrollable(props, children...)` | Scrollable container |
| `"searchtower"` | `dsl.SearchTower(props)` | Search tower widget |
| `"tab"` | `dsl.Tab(name, props)` | Tab element |

### 3.2 Props → Flex Conversion

Props can be at the top level of `Element.Props` or nested under `Element.Props["style"]`. The bridge looks in both places.

| Prop key | Type | Flex mapping |
|----------|------|--------------|
| `direction` | `"row"` or `"column"` | `flex.Direction` |
| `wrap` | `bool` or `"wrap"` string | `flex.Wrap` |
| `justify` | `"flex-start"`, `"center"`, `"flex-end"`, `"space-between"`, `"space-around"`, `"space-evenly"` | `flex.JustifyContent` |
| `align` | `"stretch"`, `"flex-start"`, `"center"`, `"flex-end"`, `"baseline"` | `flex.AlignItems` |
| `gap` | `int`, `float64`, or numeric string | `flex.Gap` |
| `flexGrow` | `float64` or `int` | `flex.FlexGrow` |
| `flexShrink` | `float64` or `int` | `flex.FlexShrink` |
| `flexBasis` | `int` or `float64` | `flex.FlexBasis` |
| `minW` / `minH` | `int` or `float64` | `flex.MinW` / `flex.MinH` |
| `maxW` / `maxH` | `int` or `float64` | `flex.MaxW` / `flex.MaxH` |
| `intrinsicW` / `intrinsicH` | `int` or `float64` | `flex.IntrinsicW` / `flex.IntrinsicH` |
| `alignSelf` | same values as `align` | `flex.AlignSelf` |

### 3.3 Layout Resolution (`ComputeLayout`)

`ComputeLayout(root, parentW, parentH, getModule)`:

1. **Window element** just recurses into its first child.
2. **Flex element** performs a two-phase approach:
   - **Phase 1 (estimation):** For each child, compute intrinsic size:
     - `text`: `len(text) * 8` width, 20 height
     - `button`: text width + 20 padding, 24 height
     - `module`: Renders the module (via `getModule`) and measures render tree width. Height = 20.
     - `flex` (nested): Recursively estimates by summing children along the main axis.
   - **Phase 2 (compute):** Call `flex.Compute(container, availableW, availableH, items)` with the estimated sizes.
   - **Phase 3 (recurse):** For each child at its computed rect, recurses into it with the assigned size (`useAssignedSize=true`). Nested flex containers get their own `computeFlexLayout` call; non-flex elements use `computeLayoutRecursive` with assigned size.
3. **Non-flex elements** use their intrinsic or assigned size directly.
4. **Elements without a recognized type** default to 50×20.

Returns a flat list of `flex.Rect` + corresponding `Element` (only leaf non-container elements are collected).

### 3.4 Size Estimation for Modules

Module size is estimated by calling `mod.Render()` and measuring the resulting `RenderTree` width using `len(text) * 8` per text node. This means:
- Module width estimation depends on the rendered text content at estimation time.
- If the module returns nil or errors, defaults to 50.
- If `getModule` is nil, defaults to 50×20.
- When `useAssignedSize=true` (post-flex assignment), the assigned size is used directly rather than re-estimating.

### 3.5 Nested Flex

Nested flex containers are fully supported:
- An inner `dsl.Flex` inside an outer `dsl.Flex` gets its own `flex.Compute` call with the assigned rect as available space.
- The outer flex estimates the inner flex's size by walking all children of the inner flex and summing along its main axis.
- Recursion depth is unlimited in principle (limited only by call stack).

---

## 4. Rendering Pipeline (`toolkit/ui/renderer`)

### 4.1 Sub-Window Creation

The renderer creates an X11 sub-window (`InputOutput`) for each **non-container leaf element**:
- `"module"`: one sub-window. Content is rendered by calling `mod.Render()` and drawing into the X11 window.
- `"text"`, `"button"`: one sub-window. Content is the element's text.
- `"flex"`, `"window"`: no sub-window of their own. They are only containers.

The renderer has **two codepaths** for computing flex positions:

1. **Top-level children** (direct children of the root Window/Flex): The renderer does its own `flex.Compute` call via `createFlexChildren`. This collects items + elements, calls `flex.Compute`, then creates sub-windows at the resulting rects.
2. **Nested elements** (indirect): Uses the `ComputeLayout` bridge described in §3.3.

### 4.2 Sub-Window Properties

- Each sub-window has `OverrideRedirect=1` (bypasses window manager).
- Background pixel set to the bar's BG color.
- Positioned at `rect.X + offsetX`, `rect.Y + offsetY` relative to the parent window.

### 4.3 Content Rendering

`RenderContent(getModule)`:
- Creates an RGBA image sized to cover all sub-windows.
- Fills it with the BG color.
- Collects `RenderTree` from each module sub-window by calling `mod.Render()`.
- Passes all trees to the `canvasRenderer.Image()` for layout-aware text rendering.
- Text/button elements get a simple `RenderNodeText` tree.

### 4.4 Hit Testing

`GetWindowAt(x, y)`:
- Iterates sub-windows in reverse order (last = topmost).
- Returns the first element whose rect contains the point `(x, y)`.
- Returns `nil` if no window matches.

---

## 5. Two-Pass Layout for Top-Level Bar

The bar layout in `apps/bar/render.go` uses a specific two-flex pattern:

```
Window (height=30, width=monitorWidth)
└── Flex (direction=row, justify=space-between, gap=0)
    ├── Workspace (flex-start / left)
    └── Flex (direction=row, justify=flex-start, gap=0)
        ├── CPU
        ├── RAM
        ├── Disk
        ├── Battery
        ├── Volume
        ├── Microphone
        ├── Datetime
        └── Traybar (primary monitor only)
```

**Behavior:**
- The outer flex uses `space-between`: Workspace on the left, the inner flex (all center components) on the right.
- The inner flex uses `flex-start`: all center components packed left-to-right with no gap.
- Gap between components is handled by each component's own padding, not by flex gap.

---

## 6. Layout Units (Alternative Path)

`toolkit/ui/layout_units.go` provides a parallel top-level layout path (`ComputeTopLevelLayoutUnits`) that:
- Works with a `[]*components.RenderTree` plus a custom `measureNode` callback.
- Only handles a single level of flex children (Window → Flex → children).
- Returns `[]LayoutUnit` with X offset, width, and module indices for each unit.

This is used when the caller already has rendered trees and wants to position them without going through the full DSL→element→layout pipeline.

---

## 7. Design Constraints & Limitations

| Constraint | Detail |
|------------|--------|
| **AlignContent no-op** | Parsed from props but not computed. Multi-line cross-axis spacing is always start-aligned. |
| **Margin/Padding on flex items** | Struct fields exist but are not applied during layout. No visual effect. |
| **No order property** | Flex children always laid out in DSL tree order. |
| **No reverse direction** | `Direction` is always forward (start→end). No `row-reverse` / `column-reverse`. |
| **WrapReverse** | Only wraps cross-axis line order; does not reverse item order within lines. |
| **Stretch is default** | If no `align` is specified, all items stretch to fill cross-axis. This differs from CSS (where `stretch` is default but `flex-start` is often assumed). |
| **Module width estimation** | Requires a full `Render()` call during layout computation. Rendering must be cheap/fast. |
| **Flat rect collection** | `ComputeLayout` only collects rects for leaf elements. Containers (flex, window) are not in the output rect list. |
| **Minimum size 1px** | Items never collapse to 0×0. Even with extreme shrink, W and H are ≥1. |
