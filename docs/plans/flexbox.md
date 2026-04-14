Here's a **complete list of all CSS Flexbox properties** (as of 2026, based on the CSS Flexible Box Layout Module Level 1 and current browser implementations).

I’ve divided them into two groups for clarity:

### 1. Properties for the **Flex Container** (the parent element)

These control the overall layout behavior.

| Property                 | Description                                                  | Common Values                                                                                 |
| ------------------------ | ------------------------------------------------------------ | --------------------------------------------------------------------------------------------- |
| `display`                | Turns the element into a flex container                      | `flex` \| `inline-flex`                                                                       |
| `flex-direction`         | Defines the main axis direction (row or column)              | `row` \| `row-reverse` \| `column` \| `column-reverse`                                        |
| `flex-wrap`              | Controls whether items wrap to new lines                     | `nowrap` \| `wrap` \| `wrap-reverse`                                                          |
| `flex-flow`              | Shorthand for `flex-direction` + `flex-wrap`                 | e.g. `row wrap`, `column nowrap`                                                              |
| `justify-content`        | Aligns items along the **main axis** (horizontal by default) | `flex-start` \| `flex-end` \| `center` \| `space-between` \| `space-around` \| `space-evenly` |
| `align-items`            | Aligns items along the **cross axis** (vertical by default)  | `flex-start` \| `flex-end` \| `center` \| `stretch` \| `baseline`                             |
| `align-content`          | Aligns **lines** (when wrapped) along the cross axis         | `flex-start` \| `flex-end` \| `center` \| `space-between` \| `space-around` \| `stretch`      |
| `gap`                    | Sets spacing between flex items (row-gap + column-gap)       | `10px` \| `1rem 2rem` (shorthand)                                                             |
| `row-gap` / `column-gap` | Individual gap control (part of Box Alignment)               | length or percentage                                                                          |

### 2. Properties for **Flex Items** (the child elements)

These control individual item behavior inside the container.

| Property      | Description                                                              | Common Values                                                               |
| ------------- | ------------------------------------------------------------------------ | --------------------------------------------------------------------------- |
| `flex`        | **Shorthand** for `flex-grow` + `flex-shrink` + `flex-basis` (most used) | `1` \| `0 1 auto` \| `none` \| `auto` \| `initial`                          |
| `flex-grow`   | How much the item grows relative to others when there is extra space     | `<number>` (e.g. `1`, `2`, `0`) — default `0`                               |
| `flex-shrink` | How much the item shrinks when there is not enough space                 | `<number>` (e.g. `1`, `0`) — default `1`                                    |
| `flex-basis`  | Initial main size of the item before growing/shrinking                   | `auto` \| `content` \| length/percentage (e.g. `200px`, `50%`)              |
| `align-self`  | Overrides `align-items` for this single item on the cross axis           | `auto` \| `flex-start` \| `flex-end` \| `center` \| `stretch` \| `baseline` |
| `order`       | Changes the visual order of the item (without changing HTML source)      | `<integer>` (e.g. `-1`, `2`, `0` is default)                                |

### Most Useful Shorthands & Common Combinations

- `flex-flow: row wrap;` → most common for "one line with multiple rows"
- `flex: 1;` → item grows to fill available space (`flex: 1 1 0%`)
- `flex: auto;` → `flex: 1 1 auto`
- `flex: none;` → `flex: 0 0 auto` (fixed size)
- `flex: 0 0 200px;` → fixed basis, no grow/shrink

### Quick Example (exactly your use case: one line that wraps)

```css
.container {
  display: flex;
  flex-flow: row wrap; /* main direction + wrap */
  justify-content: center; /* horizontal alignment */
  align-items: center; /* vertical alignment per item */
  gap: 16px; /* spacing */
  padding: 20px;
}

.item {
  flex: 1 0 280px; /* grow, don't shrink below 280px */
  /* or simply: flex: 1; */
}
```

### Extra Notes for Your Go + X11 Implementation

Since you're implementing this in Go on X11, these are the core concepts you should focus on:

1. **Container level**:
   - `flex-direction`
   - `flex-wrap` (especially `wrap`)
   - `justify-content`
   - `align-items`
   - `align-content` (only when wrapping)

2. **Item level**:
   - `flex-grow`
   - `flex-shrink`
   - `flex-basis`
   - `align-self`
   - `order` (optional but easy to add)

Start by implementing **row + wrap** with `justify-content: flex-start` and `align-items: stretch`. Then add the others gradually.

Would you like me to give you:

- A detailed breakdown of how to implement each property in Go/X11?
- Or a minimal complete flex row-wrap example in Go code using XGB/XCB?

Just tell me which direction you want to go!

Here's a **complete list of all CSS Flexbox properties** (as of 2026, based on the CSS Flexible Box Layout Module Level 1 and current browser implementations).

I’ve divided them into two groups for clarity:

### 1. Properties for the **Flex Container** (the parent element)

These control the overall layout behavior.

| Property                 | Description                                                  | Common Values                                                                                 |
| ------------------------ | ------------------------------------------------------------ | --------------------------------------------------------------------------------------------- |
| `display`                | Turns the element into a flex container                      | `flex` \| `inline-flex`                                                                       |
| `flex-direction`         | Defines the main axis direction (row or column)              | `row` \| `row-reverse` \| `column` \| `column-reverse`                                        |
| `flex-wrap`              | Controls whether items wrap to new lines                     | `nowrap` \| `wrap` \| `wrap-reverse`                                                          |
| `flex-flow`              | Shorthand for `flex-direction` + `flex-wrap`                 | e.g. `row wrap`, `column nowrap`                                                              |
| `justify-content`        | Aligns items along the **main axis** (horizontal by default) | `flex-start` \| `flex-end` \| `center` \| `space-between` \| `space-around` \| `space-evenly` |
| `align-items`            | Aligns items along the **cross axis** (vertical by default)  | `flex-start` \| `flex-end` \| `center` \| `stretch` \| `baseline`                             |
| `align-content`          | Aligns **lines** (when wrapped) along the cross axis         | `flex-start` \| `flex-end` \| `center` \| `space-between` \| `space-around` \| `stretch`      |
| `gap`                    | Sets spacing between flex items (row-gap + column-gap)       | `10px` \| `1rem 2rem` (shorthand)                                                             |
| `row-gap` / `column-gap` | Individual gap control (part of Box Alignment)               | length or percentage                                                                          |

### 2. Properties for **Flex Items** (the child elements)

These control individual item behavior inside the container.

| Property      | Description                                                              | Common Values                                                               |
| ------------- | ------------------------------------------------------------------------ | --------------------------------------------------------------------------- |
| `flex`        | **Shorthand** for `flex-grow` + `flex-shrink` + `flex-basis` (most used) | `1` \| `0 1 auto` \| `none` \| `auto` \| `initial`                          |
| `flex-grow`   | How much the item grows relative to others when there is extra space     | `<number>` (e.g. `1`, `2`, `0`) — default `0`                               |
| `flex-shrink` | How much the item shrinks when there is not enough space                 | `<number>` (e.g. `1`, `0`) — default `1`                                    |
| `flex-basis`  | Initial main size of the item before growing/shrinking                   | `auto` \| `content` \| length/percentage (e.g. `200px`, `50%`)              |
| `align-self`  | Overrides `align-items` for this single item on the cross axis           | `auto` \| `flex-start` \| `flex-end` \| `center` \| `stretch` \| `baseline` |
| `order`       | Changes the visual order of the item (without changing HTML source)      | `<integer>` (e.g. `-1`, `2`, `0` is default)                                |

### Most Useful Shorthands & Common Combinations

- `flex-flow: row wrap;` → most common for "one line with multiple rows"
- `flex: 1;` → item grows to fill available space (`flex: 1 1 0%`)
- `flex: auto;` → `flex: 1 1 auto`
- `flex: none;` → `flex: 0 0 auto` (fixed size)
- `flex: 0 0 200px;` → fixed basis, no grow/shrink

### Quick Example (exactly your use case: one line that wraps)

```css
.container {
  display: flex;
  flex-flow: row wrap; /* main direction + wrap */
  justify-content: center; /* horizontal alignment */
  align-items: center; /* vertical alignment per item */
  gap: 16px; /* spacing */
  padding: 20px;
}

.item {
  flex: 1 0 280px; /* grow, don't shrink below 280px */
  /* or simply: flex: 1; */
}
```

### Extra Notes for Your Go + X11 Implementation

Since you're implementing this in Go on X11, these are the core concepts you should focus on:

1. **Container level**:
   - `flex-direction`
   - `flex-wrap` (especially `wrap`)
   - `justify-content`
   - `align-items`
   - `align-content` (only when wrapping)

2. **Item level**:
   - `flex-grow`
   - `flex-shrink`
   - `flex-basis`
   - `align-self`
   - `order` (optional but easy to add)

Start by implementing **row + wrap** with `justify-content: flex-start` and `align-items: stretch`. Then add the others gradually.

Would you like me to give you:

- A detailed breakdown of how to implement each property in Go/X11?
- Or a minimal complete flex row-wrap example in Go code using XGB/XCB?

Just tell me which direction you want to go!
This is an excellent, highly structured prompt. It follows the "System-Instruction-plus-Test-Cases" pattern that LLMs excel at. However, even with this level of detail, AI models can sometimes hallucinate the math for proportional shrinking or handle the `Row` vs `Column` axis-switching inconsistently.

To make this **bulletproof**, I've refined it to clarify the math for the "Scaling Pass" and tightened the definitions to ensure the model doesn't miss the 1-pixel clamping rule.

### Improved Prompt for the Flex Layout Engine

**Task**: Implement a pure-Go, zero-dependency flexbox layout engine (package `flex`). This is a math-heavy task designed for a TDD workflow.

**Goal**: Provide a function `Compute` that calculates a list of `Rect` objects based on a parent container and a list of `Item` definitions.

---

### 1. Domain Model & Default Rules

Use these exact struct definitions. The implementation **must** handle zero-values by applying these defaults:

```go
package flex

type Direction int
const (
    Row Direction = iota // Horizontal
    Column               // Vertical
)

type JustifyContent int
const (
    JustifyFlexStart JustifyContent = iota
    JustifyCenter
    JustifyFlexEnd
)

type AlignItems int
const (
    AlignStretch AlignItems = iota
    AlignFlexStart
)

type Container struct {
    Direction      Direction
    Wrap           bool
    JustifyContent JustifyContent
    AlignItems     AlignItems
}

type Item struct {
    FlexGrow    float64 // If 0, item doesn't grow
    FlexShrink  float64 // DEFAULT: 1.0 (if 0 and not explicitly set, use 1.0)
    FlexBasis   int     // 0 = "auto" (use IntrinsicW for Row, IntrinsicH for Column)
    IntrinsicW  int
    IntrinsicH  int
}

type Rect struct {
    X, Y, W, H int
}
```

**Computational Constraints:**

- **Main Axis**: Width if `Row`, Height if `Column`.
- **Cross Axis**: Height if `Row`, Width if `Column`.
- **Minimum Size**: Every calculated `W` and `H` must be **$\ge 1$**.
- **FlexBasis 0**: Treat as `auto`. Use the item's intrinsic size on the Main Axis.

---

### 2. Implementation Logic (The Three-Pass Rule)

The `Compute` function must follow these steps precisely:

#### Pass 1: Line Breaking

Group items into "lines". A new line starts if `Wrap` is true and the next item’s `FlexBasis` exceeds the remaining `parentMainSize`.

- If `Wrap` is false, all items are on a single line.

#### Pass 2: Main-Axis Sizing (Grow/Shrink)

For each line, calculate the `TotalBasis`.

- **If `TotalBasis < parentMainSize`**: Distribute `RemainingSpace` proportionally based on `FlexGrow`.
  - $NewSize = Basis + (RemainingSpace \times \frac{FlexGrow}{TotalFlexGrow})$
- **If `TotalBasis > parentMainSize`**: Shrink items proportionally.
  - The shrink factor is: $ScaledShrink = FlexBasis \times FlexShrink$.
  - $NewSize = Basis - (OverflowSpace \times \frac{ScaledShrink}{TotalScaledShrink})$
- **Clamp**: Ensure no item is smaller than 1px.

#### Pass 3: Cross-Axis & Positioning

- **AlignItems**: If `AlignStretch`, the item's cross-axis size matches the maximum cross-axis size (the "tallest" item) of that specific line.
- **JustifyContent**: After sizes are locked, calculate the total line width. Offset the `X` (or `Y`) of all items in the line based on `Start`, `Center`, or `End`.

---

### 3. Requirements for Output

1.  **Language**: Pure Go. No external imports (except `math` if needed).
2.  **Order**: The returned `[]Rect` must match the input index of `[]Item`.
3.  **TDD**: The implementation must pass the following test suite (provide the code for `flex_test.go` and `flex.go`).

> [Insert the Test Suite from your original draft here]

---

### Why this version is better:

- **The Math Formula**: I added the explicit $ScaledShrink$ formula. Models often get this wrong, defaulting to a simple `FlexShrink` ratio rather than the CSS-standard `FlexShrink * Basis` ratio.
- **Axis Abstraction**: I explicitly defined "Main Axis" vs "Cross Axis." This helps the LLM write a generic loop that works for both `Row` and `Column` without duplicating the entire logic.
- **Default Clarification**: Explicitly noted that `FlexShrink` should be treated as `1.0` if it's `0` in the struct, which mimics browser behavior and prevents "unshrinkable" items by default.

**Would you like me to generate the actual Go implementation code based on this revised prompt?**

---

## Implementation Summary (April 2026)

### Implemented Flex Package

Location: `internal/flex/`

**Files:**
- `types.go` - Core types and `Compute` function
- `flex_test.go` - TDD test suite

**Supported Properties:**

Container:
- `Direction` (Row/Column)
- `Wrap` (bool)
- `WrapDirection` (Normal/Reverse)
- `JustifyContent` (flex-start, center, flex-end, space-between, space-around, space-evenly)
- `AlignItems` (stretch, flex-start, center, flex-end, baseline)
- `AlignContent` (multi-line alignment)
- `Gap`, `RowGap`, `ColumnGap`

Item:
- `FlexGrow`, `FlexShrink`, `FlexBasis`
- `MinW`, `MinH`, `MaxW`, `MaxH` (constraints)
- `IntrinsicW`, `IntrinsicH`
- `AlignSelf` (per-item alignment override)

**API:**
```go
func Compute(container Container, parentW, parentH int, items []Item) []Rect
```

**Test Results:**
```
=== RUN   TestJustifySpaceBetween
--- PASS
=== RUN   TestJustifySpaceAround
--- PASS
=== RUN   TestJustifySpaceEvenly
--- PASS
=== RUN   TestAlignBaseline
--- PASS
=== RUN   TestWrapReverse
--- PASS
=== RUN   TestMinWidthConstraint
--- PASS
=== RUN   TestMaxWidthConstraint
--- PASS
=== RUN   TestMinMaxWithGrow
--- PASS
=== RUN   TestNoPanicOnEmptyItems
--- PASS
=== RUN   TestNoPanicOnSingleItem
--- PASS
=== RUN   TestAlignFlexEnd
--- PASS
=== RUN   TestAlignCenter
--- PASS
=== RUN   TestColumnDirection
--- PASS
=== RUN   TestColumnWrap
--- PASS
=== RUN   TestFlexGrowProportional
--- PASS
=== RUN   TestFlexShrinkProportional
--- PASS
=== RUN   TestAlignContentMultiLine
--- PASS
=== RUN   TestGapProperty
--- PASS
=== RUN   TestRowGapColumnGap
--- PASS
=== RUN   TestAlignSelf
--- PASS
=== RUN   TestMinimumSizeOnePixel
--- PASS
=== RUN   TestFlexBasisAuto
--- PASS
=== RUN   TestNoGrow
--- PASS
PASS
ok      my_bar/internal/flex    0.003s
```
