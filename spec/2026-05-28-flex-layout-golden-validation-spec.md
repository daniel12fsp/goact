# Flex Layout and Golden Image Validation Specification

## Purpose

This specification defines the observable behavior required for the UI toolkit to place flex-layout render nodes correctly and to validate layout regressions with deterministic unit tests and headless image golden integration tests.

## Finished Application Behavior Summary

The finished toolkit computes deterministic rectangles for flex containers and their children, converts render trees into absolute positioned nodes, renders those nodes through the headless renderer, and validates generated images against committed PNG baselines. Layout regressions are detected by exact rectangle assertions and by image comparison failures. Golden baselines are not silently created or updated during normal validation.

## Boundaries

### In Scope

- Flex rectangle computation for supported container and item properties.
- Absolute layout of render trees containing flex row and flex column nodes.
- Unit-level validation of computed flex rectangles.
- Integration-level validation by rendering headless images and comparing them against PNG baselines.
- Deterministic error reporting for layout and image mismatches.
- Baseline update behavior controlled by explicit configuration.

### Out of Scope

- Full CSS Flexbox conformance unless explicitly stated by this specification.
- Browser, web, terminal, or X11 pixel parity.
- Manual visual inspection as an acceptance mechanism.
- Non-deterministic font rasterization.
- Animation layout interpolation.

### System Responsibilities

- Produce stable layout rectangles from stable inputs.
- Preserve flex layout metadata across render-tree composition boundaries that are part of the public toolkit API.
- Produce deterministic headless image output for a fixed render tree, style registry, font provider, viewport, and image provider.
- Fail validation when computed layout or rendered pixels differ from expected values.

### External Responsibilities

- Test authors provide expected rectangles for unit tests.
- Test authors commit golden PNG baselines for integration tests.
- CI provides a deterministic runtime environment and does not enable golden update mode.

### Assumptions

- The headless renderer is the canonical renderer for image golden validation.
- Existing public Go package interfaces remain the target integration surface.
- Exact pixel matching is acceptable for headless renderer output.

### Constraints

- Layout and rendering behavior must be deterministic.
- UI layout work must remain suitable for 60 FPS targets and must avoid unnecessary per-frame work.
- Tests must be type-safe Go tests.
- Normal validation must not mutate committed baselines.

## Data Contracts

## Data Contract: Flex Container

**Purpose:**  
Represents the layout configuration of a flex container.

| Field | Type | Required | Constraints | Description |
|---|---|---|---|---|
| Direction | enum | yes | row, column, row-reverse, column-reverse | Main-axis direction. |
| JustifyContent | enum | yes | supported justify values only | Main-axis distribution. |
| AlignItems | enum | yes | supported align values only | Cross-axis alignment for items. |
| AlignContent | enum | yes | supported align-content values only | Cross-axis distribution for lines. |
| Wrap | enum | yes | nowrap, wrap, wrap-reverse | Line wrapping behavior. |
| Gap | float64 | yes | finite, >= 0 | Main-axis gap between adjacent items. |
| CrossGap | float64 | yes | finite, >= 0 | Cross-axis gap between adjacent flex lines. |
| Width | float64 | yes | finite, >= 0 | Container width in layout units. |
| Height | float64 | yes | finite, >= 0 | Container height in layout units. |
| Padding | [4]float64 | no | finite, >= 0 | Stored padding values; behavior is subject to open question OQ-003. |
| Margin | [4]float64 | no | finite, >= 0 | Stored margin values; behavior is subject to open question OQ-003. |

**Invariants:**
- Width and height MUST NOT be negative.
- Gap and CrossGap MUST NOT be negative.
- Enum values outside the supported set MUST NOT alter layout silently.

**Lifecycle:**
- Created when: a flex container node is configured or defaults are applied.
- Updated when: explicit container options are applied.
- Deleted/expired when: the associated render node is no longer used.

## Data Contract: Flex Item

**Purpose:**  
Represents the preferred size and flex behavior of a child inside a flex container.

| Field | Type | Required | Constraints | Description |
|---|---|---|---|---|
| Width | float64 | yes | finite, >= 0 | Preferred width. |
| Height | float64 | yes | finite, >= 0 | Preferred height. |
| MinWidth | float64 | no | finite, >= 0 | Minimum width clamp. |
| MaxWidth | float64 | no | finite, >= 0; 0 means unset | Maximum width clamp. |
| MinHeight | float64 | no | finite, >= 0 | Minimum height clamp. |
| MaxHeight | float64 | no | finite, >= 0; 0 means unset | Maximum height clamp. |
| Grow | float64 | no | finite, >= 0 | Grow factor. |
| Shrink | float64 | no | finite, >= 0 | Shrink factor. |
| AlignSelf | enum pointer | no | nil or supported align-self value | Per-item cross-axis alignment override. |

**Invariants:**
- Max size of 0 means no maximum constraint.
- Negative grow or shrink factors are invalid input.
- Final item size MUST be finite and MUST NOT be negative.

**Lifecycle:**
- Created when: a render node is configured as a flex item or defaults are used.
- Updated when: explicit item options are applied.
- Deleted/expired when: the associated render node is no longer used.

## Data Contract: Layout Rect

**Purpose:**  
Represents a computed rectangle in layout coordinates.

| Field | Type | Required | Constraints | Description |
|---|---|---|---|---|
| X | float64 | yes | finite | Left coordinate. |
| Y | float64 | yes | finite | Top coordinate. |
| Width | float64 | yes | finite, >= 0 | Rectangle width. |
| Height | float64 | yes | finite, >= 0 | Rectangle height. |

**Invariants:**
- Width and height MUST NOT be negative.
- All values MUST be deterministic for identical input.

**Lifecycle:**
- Created when: flex layout or render-tree layout is computed.
- Updated when: layout is recomputed from changed inputs.
- Deleted/expired when: the layout result is discarded.

## Data Contract: Golden Baseline

**Purpose:**  
Represents an expected deterministic rendered image for an integration scenario.

| Field | Type | Required | Constraints | Description |
|---|---|---|---|---|
| Path | string | yes | under package testdata/golden; .png extension | Baseline PNG location. |
| Width | int | yes | > 0 | Expected image width. |
| Height | int | yes | > 0 | Expected image height. |
| Pixels | RGBA bytes | yes | length = width * height * 4 | Expected pixel data. |

**Invariants:**
- Baseline dimensions MUST match the rendered output dimensions.
- Baseline content MUST NOT be modified during normal validation.

**Lifecycle:**
- Created when: explicit golden update mode is enabled for a named scenario.
- Updated when: explicit golden update mode is enabled and the scenario is intentionally rebaselined.
- Deleted/expired when: the scenario is removed.

## Interface Contracts

## Interface Contract: Flex Rectangle Computation

**Type:** API

**Purpose:**  
Computes child rectangles for a flex container from container configuration and ordered item inputs.

**Inputs:**

| Name | Type | Required | Validation | Description |
|---|---|---|---|---|
| container | Flex Container | yes | finite non-negative dimensions and gaps; supported enum values | Layout container. |
| items | []Flex Item | yes | each item finite and non-negative | Ordered children. |

**Outputs:**

| Name | Type | Description |
|---|---|---|
| rects | []Layout Rect | One rectangle per input item, in the same order. |

**Behavior Rules:**
- Empty item input returns no rectangles.
- Non-empty item input returns exactly one rectangle per item.
- Returned rectangle order matches item order.
- Identical input returns identical rectangles.

**Errors:**

| Error | Cause | Expected Behavior |
|---|---|---|
| Invalid numeric input | Negative, NaN, or infinite sizes/gaps/factors | Validation fails in tests; production behavior MUST NOT return negative or non-finite rectangles. |
| Invalid enum input | Unsupported enum value | Validation fails in tests; behavior MUST be documented before use. |

**Acceptance Criteria:**
- Unit tests can assert exact rectangles for supported flex cases.
- Repeated calls with identical inputs produce equal outputs.

## Interface Contract: Render Tree Layout

**Type:** API

**Purpose:**  
Converts a render tree and viewport rectangle into absolute positioned nodes and hit regions.

**Inputs:**

| Name | Type | Required | Validation | Description |
|---|---|---|---|---|
| root | *RenderNode | yes | nil allowed | Root render node. |
| viewport | Layout Rect | yes | finite, non-negative size | Available layout area. |

**Outputs:**

| Name | Type | Description |
|---|---|---|
| positionedNodes | []PositionedNode | Flat tree walk of nodes with absolute rects. |
| hitRegions | []HitRegion | Action regions with absolute rects and z values. |

**Behavior Rules:**
- Nil root returns no positioned nodes and no hit regions.
- The root node occupies the viewport rectangle.
- Flex row and column nodes lay out children with flex rules.
- Non-flex containers place children in the parent rectangle unless another public contract defines otherwise.
- Child rectangles are absolute, not local to the parent.

**Errors:**

| Error | Cause | Expected Behavior |
|---|---|---|
| Missing flex item metadata | Child has no explicit item data | Layout uses documented default item values and returns finite rectangles. |
| Lost flex metadata | Public tree composition copies nodes | Public flex constructors and layout APIs MUST preserve observable layout behavior. |

**Acceptance Criteria:**
- Nested flex trees produce expected absolute rectangles.
- Wrapper nodes do not cause accidental placement loss when used through public constructors.

## Interface Contract: Headless Golden Image Validation

**Type:** Integration

**Purpose:**  
Validates a rendered headless image against a committed PNG baseline.

**Inputs:**

| Name | Type | Required | Validation | Description |
|---|---|---|---|---|
| scenarioName | string | yes | non-empty; stable filename-safe value | Golden scenario identifier. |
| pixels | []byte | yes | length = width * height * 4 | Actual RGBA output. |
| width | int | yes | > 0 | Actual image width. |
| height | int | yes | > 0 | Actual image height. |
| goldenPath | string | yes | under testdata/golden; .png | Expected baseline path. |
| updateMode | bool | yes | explicit only | Whether baseline writes are allowed. |

**Outputs:**

| Name | Type | Description |
|---|---|---|
| result | pass/fail | Validation outcome. |
| diagnostic | string | Mismatch, missing baseline, or write failure detail. |

**Behavior Rules:**
- Normal validation MUST compare against an existing committed PNG baseline.
- Normal validation MUST fail when the baseline is missing.
- Normal validation MUST fail on size mismatch.
- Normal validation MUST fail on pixel mismatch.
- Update mode MAY create or replace a baseline for the named scenario.
- Update mode MUST be explicit and disabled by default.

**Errors:**

| Error | Cause | Expected Behavior |
|---|---|---|
| Missing baseline | Golden PNG does not exist and update mode is false | Return failure naming the missing path. |
| Size mismatch | Actual and baseline dimensions differ | Return failure with both dimensions. |
| Pixel mismatch | Any RGBA channel differs | Return failure with at least the first differing coordinate and values. |
| Baseline write failure | Update mode cannot write file | Return failure with path and underlying error. |

**Acceptance Criteria:**
- CI runs cannot create golden files implicitly.
- A one-pixel difference causes a failing integration test.

## Interface Contract: Golden Update Configuration

**Type:** Configuration

**Purpose:**  
Controls whether golden baselines may be written.

**Inputs:**

| Name | Type | Required | Validation | Description |
|---|---|---|---|---|
| UPDATE_GOLDEN | environment variable | no | accepted value: `1` | Enables baseline creation or replacement. |

**Outputs:**

| Name | Type | Description |
|---|---|---|
| updateMode | bool | True only when UPDATE_GOLDEN is exactly `1`. |

**Behavior Rules:**
- Missing UPDATE_GOLDEN means update mode is false.
- Any value other than `1` means update mode is false.

**Errors:**

| Error | Cause | Expected Behavior |
|---|---|---|
| Unsafe implicit update | Baseline write attempted without update mode | Validation fails and does not write the baseline. |

**Acceptance Criteria:**
- `go test ./...` does not mutate PNG baseline files by default.

## State Machines

## State Machine: Golden Image Validation

### States

| State | Meaning | Entry Conditions | Exit Conditions |
|---|---|---|---|
| Ready | Scenario has actual pixels and configuration. | Renderer output is available. | Validation starts. |
| MissingBaseline | Baseline file is absent. | Ready and file lookup misses. | Fails or update mode writes baseline. |
| Comparing | Baseline exists and dimensions are loaded. | Ready and baseline file exists. | Passes or fails. |
| Passed | Actual image equals baseline. | Comparing and all pixels match. | Terminal. |
| Failed | Validation cannot accept output. | Missing baseline without update mode, load error, size mismatch, or pixel mismatch. | Terminal. |
| Updated | Baseline was written in explicit update mode. | MissingBaseline or mismatch with update mode enabled. | Terminal. |

### Events

| Event | Source | Meaning |
|---|---|---|
| Validate | Test runner | Begin golden validation. |
| BaselineFound | Filesystem | Baseline PNG exists and is readable. |
| BaselineMissing | Filesystem | Baseline PNG does not exist. |
| Match | Comparator | Actual pixels equal baseline pixels. |
| Mismatch | Comparator | Actual pixels differ from baseline. |
| UpdateAllowed | Configuration | UPDATE_GOLDEN is exactly `1`. |
| UpdateDenied | Configuration | Update mode is false. |
| IOError | Filesystem | Read or write fails. |

### Transitions

| Current State | Event | Guard / Validation | Next State | Actions |
|---|---|---|---|---|
| Ready | Validate | Baseline exists | Comparing | Load baseline. |
| Ready | Validate | Baseline missing and update mode false | Failed | Report missing baseline path. |
| Ready | Validate | Baseline missing and update mode true | Updated | Write baseline PNG. |
| Comparing | Match | Dimensions and pixels equal | Passed | Return success. |
| Comparing | Mismatch | Update mode false | Failed | Report mismatch detail. |
| Comparing | Mismatch | Update mode true | Updated | Replace baseline PNG. |
| Comparing | IOError | Any read failure | Failed | Report I/O error. |
| Updated | IOError | Any write failure | Failed | Report I/O error. |

### Invalid Transitions

| Current State | Event | Expected Behavior |
|---|---|---|
| Passed | Validate | No state change; completed validation result remains pass. |
| Failed | UpdateAllowed | No retry occurs unless validation is invoked again. |
| Updated | Validate | No state change; completed update result remains terminal. |

## Algorithms

## Algorithm: Supported Flex Placement

**Purpose:**  
Defines the expected ordering and transformation from flex container and item inputs to child rectangles for the supported flex subset.

**Inputs:**
- container: Flex Container.
- items: ordered list of Flex Item.

**Outputs:**
- rects: ordered list of Layout Rect.

**Steps:**
1. Determine the main axis and cross axis from container Direction.
2. Resolve each item preferred main and cross size from width and height for the selected axes.
3. Clamp preferred item sizes by min and max constraints.
4. Split items into lines when Wrap permits wrapping and the next item plus gap would exceed available main-axis size.
5. For each line, distribute positive remaining main-axis space by Grow factors when total Grow is greater than zero.
6. For each line, distribute negative remaining main-axis space by Shrink factors when total Shrink is greater than zero.
7. Re-apply min and max clamps after grow or shrink.
8. Resolve main-axis start offset and item gap from JustifyContent.
9. Place each item on the main axis in input order within its line.
10. Resolve each line cross size from item cross sizes, container cross size, wrapping mode, and AlignContent.
11. Place items on the cross axis from AlignItems or AlignSelf.
12. Apply main-axis reversal for reverse directions.
13. Apply cross-axis reversal for wrap-reverse.

**Failure Cases:**
- Empty item list: return no rectangles.
- Invalid finite-number input: output MUST NOT contain NaN, infinity, or negative sizes.
- Unsupported enum value: validation MUST fail in tests covering public input validation.

**Acceptance Criteria:**
- Unit tests cover row, column, reverse direction, wrapping, gaps, grow, shrink, min/max clamps, justify content, align items, align self, and align content.

## Algorithm: Pixel Golden Comparison

**Purpose:**  
Defines deterministic comparison between an actual headless image and a PNG baseline.

**Inputs:**
- actualPixels: RGBA bytes.
- actualWidth: int.
- actualHeight: int.
- baselinePixels: RGBA bytes.
- baselineWidth: int.
- baselineHeight: int.

**Outputs:**
- comparisonResult: pass or fail with diagnostic.

**Steps:**
1. Compare actual dimensions with baseline dimensions.
2. If dimensions differ, fail with both sizes.
3. Iterate pixels in row-major order from top-left to bottom-right.
4. Compare RGBA channels exactly.
5. If a channel differs, fail with coordinate, actual RGBA, and expected RGBA.
6. If all pixels match, pass.

**Failure Cases:**
- Pixel buffer length does not match dimensions: fail before pixel comparison.
- Baseline decode failure: fail with path and decode error.

**Acceptance Criteria:**
- The first mismatch is reported with coordinate and RGBA values.
- Equal images always pass.

## Requirements

### REQ-FLEX-001 Deterministic Flex Output

**Level:** MUST

**Statement:**  
Flex rectangle computation MUST return deterministic rectangles for identical container and item inputs.

**Rationale:**  
Regression tests and rendering depend on stable layout output.

**Acceptance Criteria:**
- Repeated computation with identical inputs returns equal rectangles.
- Test order does not affect the returned rectangles.

**Dependencies:**
- Flex Rectangle Computation
- Layout Rect

### REQ-FLEX-002 One Rectangle Per Item

**Level:** MUST

**Statement:**  
For every non-empty item list, flex rectangle computation MUST return exactly one rectangle for each input item in the same order.

**Rationale:**  
Render-tree layout maps each child to the corresponding computed rectangle.

**Acceptance Criteria:**
- A three-item input returns three rectangles.
- Rectangle index 1 corresponds to item index 1.

**Dependencies:**
- Flex Rectangle Computation

### REQ-FLEX-003 Supported Flex Placement Rules

**Level:** MUST

**Statement:**  
Flex rectangle computation MUST follow the Supported Flex Placement algorithm for supported container and item properties.

**Rationale:**  
Incorrect placement is the reported defect and must have testable rules.

**Acceptance Criteria:**
- Unit tests pass for row and column placement.
- Unit tests pass for gap, wrap, grow, shrink, justify, align, and reverse direction cases.

**Dependencies:**
- Supported Flex Placement

### REQ-FLEX-004 Non-negative Finite Rectangles

**Level:** MUST

**Statement:**  
Computed rectangles MUST have finite coordinate values and non-negative finite width and height.

**Rationale:**  
Renderers cannot safely rasterize invalid geometry.

**Acceptance Criteria:**
- Tests reject NaN or infinite rectangle values.
- Tests reject negative width or height.

**Dependencies:**
- Layout Rect

### REQ-LAYOUT-001 Absolute Render Tree Rectangles

**Level:** MUST

**Statement:**  
Render tree layout MUST return absolute screen-space rectangles for all positioned nodes.

**Rationale:**  
Hit testing and draw-op generation require absolute coordinates.

**Acceptance Criteria:**
- Nested child coordinates include parent offsets.
- Unit tests assert absolute rectangles for nested flex trees.

**Dependencies:**
- Render Tree Layout

### REQ-LAYOUT-002 Public Flex Constructors Preserve Layout Behavior

**Level:** MUST

**Statement:**  
Render nodes composed through public flex row and column constructors MUST preserve observable container and item layout behavior during layout.

**Rationale:**  
Layout metadata loss across node copies causes incorrect placement.

**Acceptance Criteria:**
- A child with item sizing before composition keeps that sizing after composition.
- Nested flex containers created through public constructors produce expected child rectangles.

**Dependencies:**
- Render Tree Layout

### REQ-LAYOUT-003 Default Column Direction

**Level:** MUST

**Statement:**  
A flex column node without explicit container metadata MUST lay out children along the vertical main axis.

**Rationale:**  
Column constructor behavior must be observable even without explicit options.

**Acceptance Criteria:**
- Two fixed-height children in a default column are stacked by Y coordinate.
- Child X coordinates remain aligned to the column start unless cross-axis rules specify otherwise.

**Dependencies:**
- Render Tree Layout

### REQ-TEST-001 Rectangle Regression Tests

**Level:** MUST

**Statement:**  
The toolkit validation suite MUST include unit tests that assert exact expected rectangles for known flex layout scenarios.

**Rationale:**  
Layout defects should fail before image rendering is needed.

**Acceptance Criteria:**
- Unit tests fail when a child is placed at an unexpected X, Y, width, or height.
- Tests include at least one nested render-tree layout scenario.

**Dependencies:**
- REQ-FLEX-003
- REQ-LAYOUT-001

### REQ-GOLDEN-001 Headless Image Baseline Comparison

**Level:** MUST

**Statement:**  
Integration tests for visual layout MUST render through the headless renderer and compare the generated image against a PNG baseline.

**Rationale:**  
Visual regressions may not be visible from rectangle assertions alone.

**Acceptance Criteria:**
- A committed baseline PNG exists for each visual integration scenario.
- A changed rendered pixel causes the integration test to fail.

**Dependencies:**
- Headless Golden Image Validation

### REQ-GOLDEN-002 No Implicit Baseline Creation

**Level:** MUST NOT

**Statement:**  
Normal test execution MUST NOT create or update golden PNG baselines.

**Rationale:**  
Silent baseline creation can hide broken output in CI.

**Acceptance Criteria:**
- Missing baseline causes normal validation to fail.
- Running `go test ./...` without update configuration does not modify golden files.

**Dependencies:**
- Golden Image Validation
- Golden Update Configuration

### REQ-GOLDEN-003 Explicit Baseline Update Mode

**Level:** MAY

**Statement:**  
Golden validation MAY create or replace baselines only when explicit update mode is enabled.

**Rationale:**  
Intentional visual changes need a controlled rebaseline path.

**Acceptance Criteria:**
- UPDATE_GOLDEN unset does not write files.
- UPDATE_GOLDEN set to `1` permits baseline writes.

**Dependencies:**
- Golden Update Configuration

### REQ-GOLDEN-004 Diagnostic Mismatch Reporting

**Level:** MUST

**Statement:**  
Golden image comparison failures MUST report enough information to locate the failing baseline and the first detected mismatch.

**Rationale:**  
Developers need actionable failure output.

**Acceptance Criteria:**
- Missing-baseline errors include the baseline path.
- Size mismatch errors include actual and expected dimensions.
- Pixel mismatch errors include coordinate and RGBA values.

**Dependencies:**
- Pixel Golden Comparison

### REQ-PERF-001 Layout Validation Performance

**Level:** SHOULD

**Statement:**  
Flex layout and headless validation SHOULD avoid unnecessary per-frame work and preserve the toolkit's 60 FPS design constraint.

**Rationale:**  
The toolkit requires fast layout suitable for frame rendering.

**Acceptance Criteria:**
- Existing performance budget tests continue to pass.
- Regression tests do not require non-deterministic sleeps or timing tolerances.

**Dependencies:**
- Boundaries

## Validation and Error Behavior

| Input or Condition | Valid Behavior | Invalid Behavior | Error Behavior |
|---|---|---|---|
| Empty flex items | Return no rectangles. | N/A | No error. |
| Negative item size | Rejected by validation tests. | Returning negative rectangle size is forbidden. | Test failure. |
| NaN or infinite numeric input | Rejected by validation tests. | Returning NaN or infinite rectangles is forbidden. | Test failure. |
| Missing render root | Return no positioned nodes and no hit regions. | Panic is forbidden. | No error. |
| Missing item metadata | Use documented default item values. | Non-finite output is forbidden. | Test failure if placement is undocumented. |
| Missing golden baseline in normal mode | Fail validation. | Auto-create baseline is forbidden. | Error names missing path. |
| Missing golden baseline in update mode | Write baseline. | Silent pass without file write is forbidden. | Write error fails validation. |
| Golden dimension mismatch | Fail validation. | Cropping or scaling for comparison is forbidden. | Error includes both dimensions. |
| Golden pixel mismatch | Fail validation. | Tolerance-based pass is forbidden unless later specified. | Error includes first differing pixel. |
| UPDATE_GOLDEN unset | Update mode false. | Any implicit update is forbidden. | Attempted write fails validation. |

## Edge Cases

| Case | Expected Behavior | Related Requirement |
|---|---|---|
| Zero items in flex container | Return no rectangles. | REQ-FLEX-002 |
| One item with `space-between` | Item remains placed without division-by-zero behavior. | REQ-FLEX-003 |
| Container width or height is zero | Returned rectangles remain finite and non-negative. | REQ-FLEX-004 |
| Wrapped item is wider than container | Item is placed on its own line and remains finite. | REQ-FLEX-003 |
| Grow factors all zero with free space | Item sizes do not grow; justify rules position free space. | REQ-FLEX-003 |
| Shrink factors all zero with overflow | Item sizes do not shrink; placement remains deterministic. | REQ-FLEX-003 |
| Max size lower than preferred size | Size is clamped to max before placement. | REQ-FLEX-003 |
| Min size higher than preferred size | Size is clamped to min before placement. | REQ-FLEX-003 |
| Nested flex child composed through public constructor | Child metadata remains observable in final layout. | REQ-LAYOUT-002 |
| Golden PNG exists but cannot be decoded | Validation fails with decode error. | REQ-GOLDEN-004 |
| Actual pixel buffer length is wrong | Validation fails before comparison. | REQ-GOLDEN-004 |
| UPDATE_GOLDEN is `true`, `yes`, or empty | Update mode remains false. | REQ-GOLDEN-003 |

## Acceptance Criteria Summary

- [ ] Flex computation returns stable, finite, non-negative rectangles.
- [ ] Flex computation returns one rectangle per input item in input order.
- [ ] Unit tests cover row, column, nested flex, wrap, gap, grow, shrink, justify, align, and reverse placement.
- [ ] Render tree layout returns absolute rectangles.
- [ ] Public flex composition preserves observable layout behavior.
- [ ] Headless visual integration tests compare generated images against committed PNG baselines.
- [ ] Normal test execution fails on missing baselines instead of creating them.
- [ ] Explicit `UPDATE_GOLDEN=1` is the only accepted baseline update mode.
- [ ] Golden mismatch diagnostics include path, dimensions, or first differing pixel as applicable.
- [ ] `go test ./...` validates all layout and golden behavior without mutating baselines by default.

## Traceability Notes

| Original Plan Concern | Specification Coverage |
|---|---|
| Flex layout is not placing correctly. | REQ-FLEX-001 through REQ-FLEX-004; Supported Flex Placement algorithm. |
| No unit tests validate the issue. | REQ-TEST-001; Rectangle Regression Tests acceptance criteria. |
| Need integration tests comparing generated image against baseline. | REQ-GOLDEN-001 through REQ-GOLDEN-004; Golden Image Validation state machine. |
| Baselines must be safe for CI. | REQ-GOLDEN-002; Golden Update Configuration. |
| Need actionable diagnostics. | REQ-GOLDEN-004; Pixel Golden Comparison algorithm. |

## Open Questions

| Question | Why It Matters | Recommended Answer |
|---|---|---|
| OQ-001: What exact render tree currently demonstrates the incorrect flex placement? | A concrete regression fixture is needed to prevent recurrence of the reported defect. | Capture the smallest failing tree and make it the primary rectangle and golden scenario. |
| OQ-002: Is exact CSS Flexbox conformance required or only the toolkit's documented subset? | Full CSS conformance is much larger than the current toolkit behavior. | Document and test the supported subset first; add conformance later as a separate spec. |
| OQ-003: Should Container Padding and Margin affect layout or remain stored-only metadata? | Existing data exposes padding and margin but behavior is ambiguous. | Either implement observable padding/margin layout or mark them explicitly unsupported in public docs and tests. |
| OQ-004: Should golden comparison support pixel tolerance? | Tolerance can hide deterministic renderer regressions but may be useful for platform renderers. | Use exact matching for headless renderer; define tolerance only for non-headless renderers in a separate spec. |
| OQ-005: Should mismatch output include diff PNG files? | Diff images make visual failures easier to inspect but add generated artifacts. | Optional local diagnostics are useful, but CI pass/fail must not depend on diff image generation. |
