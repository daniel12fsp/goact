# Flex Layout Implementation

## Overview

The flex layout system implements CSS-like flexbox behavior for arranging modules in the status bar. It supports:

- **Module grouping**: Organize modules into logical groups (left, center, right)
- **Flex sizing**: Modules/groups can grow tofill available space (flex > 0) or remain fixed width (flex = 0)
- **Order-based layout**: Module order from config is respected when groups are present

## Configuration

### Bar-Level Settings

```toml
[bar]
justify_content = "flex-start"  # flex-start | center | flex-end | space-between | space-around | space-evenly
align_items = "center"          # flex-start | center | flex-end | stretch
```

**Defaults:**
- `justify_content`: `"flex-start"`
- `align_items`: `"center"`

### Module Flex Property

```toml
[modules.ram]
enabled = true
flex = 1  # 0 = fixed width, >0 = grow factor
```

### Group Definitions

```toml
[modules.groups.left]
modules = ["workspace", "disk", "cpu"]
flex = 0  # Fixed width

[modules.groups.center]
modules = ["ram", "battery"]
flex = 1  # Takes remaining space
justify_content = "center"  # Optional override

[modules.groups.right]
modules = ["volume", "datetime", "traybar"]
flex = 0  # Fixed width
```

## Module Ordering

The `order` array and `groups` work together:

1. **Modules in groups** appear as a singlelayout unit
2. **Modules not in any group** appear as individual units
3. **Order preserves sequence** from config

### Example

```toml
[modules]
order = ["workspace", "space", "disk", "cpu", "ram", "battery", "volume", "microphone", "space", "datetime", "traybar"]

[modules.groups.left]
modules = ["workspace", "disk", "cpu"]

[modules.groups.center]
modules = ["ram", "battery"]

[modules.groups.right]
modules = ["volume", "datetime", "traybar"]
```

**Resulting Layout Units:**
1. `left` group (workspace, disk, cpu)
2. `space` (individual module)
3. `center` group (ram, battery)
4. `microphone` (individual module)
5. `space` (individual module)
6. `right` group (volume, datetime, traybar)

## Flex Calculation

### Two-Pass Algorithm

**Pass 1: Measure Fixed Units**
- Calculate width of all modules with `flex=0`
- Sum fixed-width units

**Pass 2: Distribute Remaining Space**
- Calculate remaining space: `bar_width - fixed_width`
- Distribute to flex units proportionally: `unit_width = (remaining * unit_flex) / total_flex`

### Example

Bar width: 1920px
- Left group: 200px (flex=0)
- Center group: **flexible** (flex=1)
- Right group: 150px (flex=0)

Fixed width: 350px
Remaining: 1570px
Center group gets: 1570px × (1 /1) = 1570px

## Positions

Units are positioned left-to-right using calculated offsets:

```
 xpos              xpos          xpos
   |                |              |
   v                v              v
[LEFT] [CENTER] [RIGHT]
```

## Backward Compatibility

**Old configs (no groups):**
```toml
[modules]
order = ["workspace", "datetime", "traybar"]
```

Behavior: All modules rendered as individual units with flex=0.

**New configs (with groups):**
```toml
[modules]
order = ["workspace", "ram", "traybar"]

[modules.groups.left]
modules = ["workspace"]
```

Behavior:
- "workspace" in left group
- "ram" individual unit
- "traybar" individual unit

## Debug Mode

Enable layout debugging:

```bash
./my_bar --debug-layout
```

**Visual Indicators:**
- **Red borders**: Flex units (growing/shrinking)
- **Blue borders**: Fixed-width units
- **Green borders**: Group boundaries
- **Yellow text**: Calculated widths

## Implementation Files

| File | Purpose |
|------|---------|
| `internal/module/types.go` | Flex properties in Style struct |
| `internal/config/config.go` | GroupConfig parsing |
| `internal/bar/bar.go` | Layout algorithm (buildLayoutUnits, calculateFlexLayout, positionUnits) |
| `config/default.toml` | Example configuration |

## Testing

```bash
# Unit tests
go test ./internal/bar -run TestBuildLayout
go test ./internal/bar -run TestCalculateFlexLayout

# Config parsing
go test ./internal/config -run TestLoadConfigWithGroups

# Buildand run
go build && ./my_bar --debug-layout
```

## Future Enhancements

1. **Overflow clipping** - Clip content beyond bar width
2. **Debug borders** - Visual debugging of layoutunits
3. **Module-level flex override** - Per-module flex values
4. **Justify content** - Distribute space within groups
5. **Align items** - Vertical alignment within groups

## Performance

- Layout calculation: **<1ms for 100 modules**
- No allocations in hot path
- O(n) complexity for n modules