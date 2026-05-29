# CSS Flexbox Content-Box Compatibility Preview and X11 Pixel Parity Specification

## Purpose

This specification defines the finished behavior for a breaking flex layout upgrade that provides CSS Flexbox content-box compatibility preview, deterministic geometry validation, headless golden validation, and mandatory X11-vs-headless pixel parity for canonical flex scenarios.

This specification supersedes `./spec/2026-05-28-flex-layout-golden-validation-spec.md` for flex compatibility and X11 parity behavior.

## Finished Application Behavior Summary

The finished toolkit exposes a canonical fluent flex API. Flex containers and items are configured with CSS-facing string values. Builder finalization validates all CSS configuration and returns either a render node or aggregated validation errors with stable path context.

The toolkit computes CSS-compatible flex layout for horizontal-tb left-to-right content-box sizing only. It supports declared flexbox properties such as direction, wrap, gap, justify-content, align-items, align-self, align-content, grow, shrink, basis, order, auto margins, intrinsic sizing hooks, and baseline alignment. Unsupported CSS behavior, including `box-sizing: border-box`, is explicitly rejected.

Compatibility is validated with a checked-in JSON manifest of fixtures. Supported fixtures must pass exact integer rectangle assertions, headless PNG golden validation, and X11-vs-headless pixel parity. Known failures are tracked as expected failures with source links and removal criteria. X11 parity is mandatory for full validation and fails when X11/Xvfb is unavailable.

## Boundaries

### In Scope

- CSS Flexbox content-box layout behavior for horizontal-tb, left-to-right writing mode.
- Breaking canonical fluent flex API using `flex.Child(...).WithItem(...)`, `flex.Row(...)`, `flex.Col(...)`, builder `.WithContainer(...)`, and `.Node()` finalization.
- String-based CSS-facing configuration values.
- Validation errors for invalid or unsupported CSS values.
- Content-box sizing with padding, border, and margin participating in layout.
- Auto margins on flex items.
- Flex item `order` for layout and paint order without mutating semantic/source tree order.
- Deterministic intrinsic measurement hooks for preferred size, min-content size, max-content size, and baseline.
- Baseline alignment for supported writing mode.
- Machine-readable compatibility manifest under `testdata/flex_compat/manifest.json`.
- Exact integer rectangle assertions from manifest fixtures.
- Headless PNG golden validation.
- Mandatory X11-vs-headless pixel parity for every canonical flex compatibility scenario.
- Failure artifacts under a gitignored temporary/artifacts directory.
- Deterministic bitmap-font text scenarios.

### Out of Scope

- Full CSS Flexbox parity across all CSS features.
- `box-sizing: border-box` behavior.
- Vertical writing modes.
- RTL direction.
- Native system font parity.
- Browser execution during normal Go tests.
- Runtime generation of expected rectangles by launching a browser.
- CSS `flex` shorthand parsing.
- CSS units beyond the v1 accepted grammar unless explicitly listed.
- Tolerance-based X11 parity.
- Manual visual approval as a validation substitute.

### System Responsibilities

- Provide one canonical flex compatibility API.
- Reject invalid or unsupported CSS configuration at builder finalization.
- Preserve source tree ownership and semantic child order.
- Compute order-modified layout and paint order for flex items.
- Produce deterministic integer pixel rectangles from deterministic layout inputs.
- Produce deterministic headless rendered pixels for supported primitives.
- Capture X11 pixels after present/sync through toolkit-controlled snapshot APIs.
- Compare X11 pixels exactly against headless pixels for the same scenario.
- Fail validation when required fixtures, baselines, or X11 parity fail.

### External Responsibilities

- Test authors provide fixture manifest entries with reviewed expected rectangles.
- Test authors commit headless PNG baselines under `testdata/golden`.
- CI provides X11 or Xvfb for full validation.
- Browser reference tooling may be used offline to generate expected fixture rectangles.

### Assumptions

- The headless renderer is the canonical pixel reference for renderer parity.
- X11 parity compares toolkit X11 output to toolkit headless output, not to browser screenshots.
- Browser/WPT-derived fixtures are translated offline into explicit expected integer rectangles.
- Deterministic bitmap font metrics are used for all text-based compatibility scenarios.

### Constraints

- Full validation MUST fail on machines without X11/Xvfb.
- `go test ./...` as full validation is expected to fail when X11 parity cannot run.
- Normal validation MUST NOT create or update golden baselines.
- Pixel comparison is exact RGBA comparison.
- Layout uses float64 internally but fixture parity asserts canonical integer pixel rectangles.
- Canonical pixel rect rounding is floor for X, Y, Width, and Height after non-negative clamping.
- First-party apps and tests MUST migrate to the canonical fluent flex API.

## Data Contracts

## Data Contract: CSS Flex Container Config

**Purpose:**  
Represents CSS-facing configuration for a flex container.

| Field | Type | Required | Constraints | Description |
|---|---|---|---|---|
| display | string | implicit | must be flex for flex builders | Container participates in flex layout. |
| flex-direction | string | no | `row`, `column`, `row-reverse`, `column-reverse` | Main-axis direction. |
| flex-wrap | string | no | `nowrap`, `wrap`, `wrap-reverse` | Wrapping behavior. |
| gap | CSS length | no | `0` or px length | Row and column gap when single gap is provided. |
| row-gap | CSS length | no | `0` or px length | Cross-axis line gap for row-direction containers. |
| column-gap | CSS length | no | `0` or px length | Main-axis item gap for row-direction containers. |
| justify-content | string | no | supported CSS justify token | Main-axis free-space distribution. |
| align-items | string | no | supported CSS align token | Cross-axis item alignment. |
| align-content | string | no | supported CSS align-content token | Cross-axis line distribution. |
| width | CSS length/percentage/auto | no | v1 accepted grammar | Content-box width. |
| height | CSS length/percentage/auto | no | v1 accepted grammar | Content-box height. |
| padding | box lengths | no | px lengths only in v1 | Content-box padding. |
| border | box lengths | no | px widths only in v1 | Border widths. |
| margin | box lengths | no | px lengths or auto where CSS permits | Outer margin. |
| box-sizing | string | no | only absent or `content-box` | `border-box` is unsupported. |

**Invariants:**
- Default box sizing is content-box.
- Unsupported CSS values MUST be rejected before layout.
- Container config MUST NOT mutate child source order.

**Lifecycle:**
- Created when: a flex row or column builder is created.
- Updated when: `.WithContainer(...)` receives options.
- Deleted/expired when: builder or finalized render node is discarded.

## Data Contract: CSS Flex Item Config

**Purpose:**  
Represents CSS-facing configuration for one flex item.

| Field | Type | Required | Constraints | Description |
|---|---|---|---|---|
| flex-grow | string | no | non-negative CSS number string | Grow factor. |
| flex-shrink | string | no | non-negative CSS number string | Shrink factor. |
| flex-basis | string | no | `auto`, `content`, `0`, px length, or percentage | Initial main size. |
| order | string | no | integer string | Order-modified layout and paint order. |
| align-self | string | no | `auto`, `flex-start`, `flex-end`, `center`, `stretch`, `baseline` | Per-item cross-axis alignment. |
| width | CSS length/percentage/auto | no | v1 accepted grammar | Content-box preferred width. |
| height | CSS length/percentage/auto | no | v1 accepted grammar | Content-box preferred height. |
| min-width | CSS length/percentage/auto/content keyword | no | v1 accepted grammar | Minimum content-box width. |
| max-width | CSS length/percentage/none | no | v1 accepted grammar | Maximum content-box width. |
| min-height | CSS length/percentage/auto/content keyword | no | v1 accepted grammar | Minimum content-box height. |
| max-height | CSS length/percentage/none | no | v1 accepted grammar | Maximum content-box height. |
| margin | box lengths | no | px lengths or `auto` | Outer item margins. |
| padding | box lengths | no | px lengths only in v1 | Item padding. |
| border | box lengths | no | px widths only in v1 | Item border widths. |
| box-sizing | string | no | only absent or `content-box` | `border-box` is unsupported. |

**Invariants:**
- Item config belongs to one child wrapper.
- `order` changes layout and paint order but MUST NOT reorder the source child list.
- `flex-basis` percentages resolve against the flex container inner main size when definite.

**Lifecycle:**
- Created when: `flex.Child(node)` is called.
- Updated when: `.WithItem(...)` receives options.
- Deleted/expired when: builder or finalized render node is discarded.

## Data Contract: CSS Length Value

**Purpose:**  
Represents a parsed CSS size token accepted by v1 flex compatibility.

| Field | Type | Required | Constraints | Description |
|---|---|---|---|---|
| Kind | enum | yes | `auto`, `content`, `zero`, `px`, `percent`, `none` where applicable | Parsed value kind. |
| Value | float64 | conditional | finite; non-negative where CSS requires | Numeric value for px, percent, or number. |
| Raw | string | yes | non-empty original token | Source token used in diagnostics. |

**Invariants:**
- Invalid strings MUST NOT produce a resolved value.
- Percentage values are sizes, not grow ratios.
- `0` is valid without a unit.

**Lifecycle:**
- Created when: builder finalization parses CSS-facing string options.
- Updated when: never; parsed values are immutable.
- Deleted/expired when: finalized layout metadata is discarded.

## Data Contract: Intrinsic Measurement

**Purpose:**  
Represents deterministic content measurements required by CSS flex sizing.

| Field | Type | Required | Constraints | Description |
|---|---|---|---|---|
| PreferredWidth | float64 | yes | finite, >= 0 | Preferred content width. |
| PreferredHeight | float64 | yes | finite, >= 0 | Preferred content height. |
| MinContentWidth | float64 | yes | finite, >= 0 | Minimum content width. |
| MinContentHeight | float64 | yes | finite, >= 0 | Minimum content height. |
| MaxContentWidth | float64 | yes | finite, >= 0 | Maximum content width. |
| MaxContentHeight | float64 | yes | finite, >= 0 | Maximum content height. |
| FirstBaseline | float64 | yes | finite, >= 0 | First baseline offset from content box top. |
| HasBaseline | bool | yes | boolean | Whether content exposes a real baseline. |

**Invariants:**
- Measurements MUST be deterministic for identical node, font, and style inputs.
- Nodes without a real baseline MUST synthesize one from their border box during baseline alignment.

**Lifecycle:**
- Created when: layout requests measurement for a measurable node.
- Updated when: node content, style, font, or measurement adapter changes.
- Deleted/expired when: measurement cache entry expires.

## Data Contract: Compatibility Fixture Manifest

**Purpose:**  
Defines CSS compatibility scenarios and their expected validation behavior.

| Field | Type | Required | Constraints | Description |
|---|---|---|---|---|
| version | int | yes | > 0 | Manifest schema version. |
| fixtures | array | yes | non-empty | Fixture entries. |

**Invariants:**
- Manifest MUST be valid JSON.
- Every fixture ID MUST be unique.
- Supported fixtures MUST include expected rectangles and golden baseline references.

**Lifecycle:**
- Created when: compatibility fixture suite is introduced.
- Updated when: fixtures are added, rebaselined, or status changes.
- Deleted/expired when: fixture suite is retired.

## Data Contract: Compatibility Fixture Entry

**Purpose:**  
Defines one compatibility scenario.

| Field | Type | Required | Constraints | Description |
|---|---|---|---|---|
| id | string | yes | unique, filename-safe | Fixture identifier. |
| source | string | yes | URL/path or `local:<name>` | WPT/browser/local scenario source. |
| status | string | yes | `supported` or `known-failure` | CI status behavior. |
| viewport | object | yes | positive integer width/height | Scenario viewport. |
| tree | object/string | yes | valid fixture DSL | Flex tree definition. |
| expectedRects | array | conditional | required for supported fixtures | Expected integer pixel rectangles. |
| goldenPath | string | conditional | required for supported fixtures | Headless PNG baseline path. |
| x11Parity | bool | yes | true for canonical fixtures | Whether X11 parity is required. |
| knownFailure | object | conditional | required when status is known-failure | Expected failure metadata. |

**Invariants:**
- Canonical fixtures MUST set `x11Parity` to true.
- Known-failure fixtures MUST include reason, expected browser behavior, current toolkit behavior, affected behavior, and removal condition.

**Lifecycle:**
- Created when: a scenario is added to compatibility validation.
- Updated when: expected behavior, status, or baseline changes.
- Deleted/expired when: scenario no longer applies.

## Data Contract: Golden Baseline

**Purpose:**  
Represents expected headless rendered output for a fixture.

| Field | Type | Required | Constraints | Description |
|---|---|---|---|---|
| Path | string | yes | under `testdata/golden`; `.png` extension | Committed PNG baseline path. |
| Width | int | yes | > 0 | Expected width. |
| Height | int | yes | > 0 | Expected height. |
| Pixels | []byte | yes | RGBA length = width * height * 4 | Expected pixel values. |

**Invariants:**
- Normal validation MUST NOT modify golden baselines.
- Baseline size MUST match fixture viewport unless explicitly documented.

**Lifecycle:**
- Created when: `UPDATE_GOLDEN=1` is intentionally used for a fixture.
- Updated when: `UPDATE_GOLDEN=1` intentionally rebaselines a fixture.
- Deleted/expired when: fixture is removed.

## Interface Contracts

## Interface Contract: Fluent Flex Builder API

**Type:** API

**Purpose:**  
Provides the canonical, breaking API for CSS-compatible flex containers and items.

**Inputs:**

| Name | Type | Required | Validation | Description |
|---|---|---|---|---|
| child | `flex.ChildBuilder` | yes | wraps non-nil render node | A configured flex item child. |
| item options | CSS item option strings | no | parsed at `.Node()` | Item CSS config. |
| container options | CSS container option strings | no | parsed at `.Node()` | Container CSS config. |

**Outputs:**

| Name | Type | Description |
|---|---|---|
| node | `*render.RenderNode` | Final render node when valid. |
| error | `error` | Aggregated validation error when invalid. |

**Behavior Rules:**
- `flex.Row(...)` and `flex.Col(...)` accept only `flex.Child(...)` wrappers.
- `.WithItem(...)` applies only to the wrapped child.
- `.WithContainer(...)` applies only to the row or column container builder.
- `.Node()` finalizes the builder and returns `(*render.RenderNode, error)`.
- `flex.Must(node, err)` MAY be used for static first-party layouts and tests.
- Old raw-node `Row/Col(children ...*render.RenderNode)` usage is invalid for the canonical API.
- Old mutation APIs are deprecated/invalid for CSS compatibility behavior.

**Errors:**

| Error | Cause | Expected Behavior |
|---|---|---|
| Nil child | `flex.Child(nil)` | `.Node()` returns validation error with path context. |
| Invalid CSS value | Unsupported token or malformed string | `.Node()` returns aggregated validation error. |
| Unsupported CSS feature | e.g. `box-sizing: border-box` | `.Node()` returns validation error. |

**Acceptance Criteria:**
- First-party apps compile with the canonical builder API.
- Invalid nested option errors include `root/child[index]` path context.

## Interface Contract: CSS Option Functions

**Type:** API

**Purpose:**  
Accepts CSS-facing string configuration for flex layout.

**Inputs:**

| Name | Type | Required | Validation | Description |
|---|---|---|---|---|
| property value | string | yes | property-specific CSS grammar | CSS token or length string. |

**Outputs:**

| Name | Type | Description |
|---|---|---|
| option | config option | Deferred option parsed at `.Node()`. |

**Behavior Rules:**
- Item longhands use string values: `Grow("1")`, `Shrink("0")`, `Basis("25%")`, `Order("2")`.
- Container options use string values where CSS uses tokens or lengths: `Direction("row")`, `Wrap("wrap")`, `Gap("8px")`, `JustifyContent("center")`, `AlignItems("center")`.
- CSS shorthand `flex` is not supported in v1.
- Invalid strings are collected during `.Node()` validation.

**Errors:**

| Error | Cause | Expected Behavior |
|---|---|---|
| Malformed number | e.g. `Grow("one")` | Aggregated validation error. |
| Invalid token | e.g. `Direction("sideways")` | Aggregated validation error. |
| Unsupported shorthand | e.g. `Flex("1 0 25%")` if exposed | Explicit unsupported error. |

**Acceptance Criteria:**
- Multiple invalid options produce one aggregated error listing all invalid properties.

## Interface Contract: Measurement Adapter

**Type:** Integration

**Purpose:**  
Provides deterministic intrinsic sizes and baselines for flex layout.

**Inputs:**

| Name | Type | Required | Validation | Description |
|---|---|---|---|---|
| node | render node | yes | non-nil | Node to measure. |
| style | style descriptor | no | deterministic | Style affecting measurement. |
| font provider | bitmap font provider | yes for text | deterministic | Font metrics source. |

**Outputs:**

| Name | Type | Description |
|---|---|---|
| measurement | Intrinsic Measurement | Preferred, min-content, max-content, and baseline metrics. |
| error | error | Measurement failure. |

**Behavior Rules:**
- Text measurement uses deterministic toolkit bitmap font metrics.
- Image measurement uses deterministic image provider dimensions.
- Custom nodes MAY provide custom deterministic measurements.
- Nodes without a real baseline report `HasBaseline=false` and layout synthesizes a baseline.

**Errors:**

| Error | Cause | Expected Behavior |
|---|---|---|
| Missing image provider | Image node cannot be measured | Fixture validation fails with node path. |
| Missing font provider | Text node cannot be measured | Fixture validation fails with node path. |
| Non-finite metric | Adapter returns NaN/infinite | Layout validation fails. |

**Acceptance Criteria:**
- Content-sized text row fixtures use measurement output to compute expected rectangles.

## Interface Contract: Compatibility Manifest Validation

**Type:** Storage

**Purpose:**  
Loads and validates compatibility fixture metadata from JSON.

**Inputs:**

| Name | Type | Required | Validation | Description |
|---|---|---|---|---|
| manifest path | string | yes | `testdata/flex_compat/manifest.json` | Fixture manifest path. |
| manifest JSON | bytes | yes | valid schema | Fixture metadata. |

**Outputs:**

| Name | Type | Description |
|---|---|---|
| fixtures | []Fixture | Validated fixture entries. |
| error | error | Schema or validation failure. |

**Behavior Rules:**
- Duplicate fixture IDs are invalid.
- Supported fixtures require expected rectangles and golden paths.
- Known-failure fixtures require known-failure metadata.
- Canonical fixtures require X11 parity.

**Errors:**

| Error | Cause | Expected Behavior |
|---|---|---|
| Invalid JSON | Manifest cannot parse | CI fails. |
| Duplicate ID | Two fixtures share ID | CI fails. |
| Missing expected rects | Supported fixture lacks expected geometry | CI fails. |
| Missing known-failure metadata | Known failure lacks reason/removal condition | CI fails. |

**Acceptance Criteria:**
- CI can produce a compatibility status summary from the manifest.

## Interface Contract: Headless Golden Validation

**Type:** Integration

**Purpose:**  
Validates canonical headless output against committed PNG baselines.

**Inputs:**

| Name | Type | Required | Validation | Description |
|---|---|---|---|---|
| fixture ID | string | yes | exists in manifest | Scenario identifier. |
| actual pixels | []byte | yes | RGBA size matches viewport | Headless output. |
| golden path | string | yes | under `testdata/golden` | Expected baseline. |
| update mode | bool | yes | true only when `UPDATE_GOLDEN=1` | Allows baseline writes. |

**Outputs:**

| Name | Type | Description |
|---|---|---|
| result | pass/fail | Golden validation result. |
| diagnostic | string | Failure details. |

**Behavior Rules:**
- Normal validation fails if baseline is missing.
- Normal validation fails on size or pixel mismatch.
- Update mode MAY create or replace baselines only when `UPDATE_GOLDEN=1`.
- Failure artifacts are written outside tracked baseline directories.

**Errors:**

| Error | Cause | Expected Behavior |
|---|---|---|
| Missing baseline | PNG absent and update mode false | Fail with path. |
| Pixel mismatch | Any RGBA channel differs | Fail with first mismatch and artifact paths. |
| Size mismatch | Dimensions differ | Fail with actual and expected dimensions. |

**Acceptance Criteria:**
- `go test ./...` without `UPDATE_GOLDEN=1` does not mutate baselines.

## Interface Contract: X11 Pixel Parity Validation

**Type:** Integration

**Purpose:**  
Validates that X11 renderer output exactly matches headless renderer output for the same scenario.

**Inputs:**

| Name | Type | Required | Validation | Description |
|---|---|---|---|---|
| fixture ID | string | yes | canonical fixture | Scenario identifier. |
| draw ops | []DrawOp | yes | deterministic | Operations sent to both renderers. |
| viewport | width/height | yes | positive integers | Output size. |
| headless pixels | []byte | yes | RGBA size matches viewport | Canonical reference pixels. |
| x11 pixels | []byte | yes | captured after present/sync | X11 output pixels. |

**Outputs:**

| Name | Type | Description |
|---|---|---|
| result | pass/fail | Parity result. |
| diagnostic | string | Failure details and artifact paths. |

**Behavior Rules:**
- X11 parity compares final composited RGBA pixels exactly.
- If transparent/offscreen-style capture is unavailable, both renderers use a fixed opaque background.
- X11 parity MUST run for every canonical flex compatibility scenario.
- X11/Xvfb unavailability is a validation failure, not a skip.
- External screenshot tools are not the canonical capture path.

**Errors:**

| Error | Cause | Expected Behavior |
|---|---|---|
| X11 unavailable | No X11/Xvfb/capture path | Full validation fails. |
| Capture failed | Toolkit snapshot API fails | Validation fails with error. |
| Pixel mismatch | X11 differs from headless | Validation fails with first mismatch and artifacts. |

**Acceptance Criteria:**
- Full validation fails when X11 parity cannot run.
- A one-pixel X11 difference fails the fixture.

## State Machines

## State Machine: Flex Builder Finalization

### States

| State | Meaning | Entry Conditions | Exit Conditions |
|---|---|---|---|
| Configuring | Builder is accepting child/item/container options. | Row/Col or Child builder created. | `.Node()` called. |
| Validating | CSS options and structure are being checked. | `.Node()` called. | Valid or invalid result found. |
| Invalid | One or more validation errors exist. | Validation detects errors. | Terminal. |
| Finalized | Render node and layout metadata are produced. | Validation succeeds. | Terminal. |

### Events

| Event | Source | Meaning |
|---|---|---|
| AddChild | Caller | Child wrapper added to row/col builder. |
| AddItemOption | Caller | Item option added to child wrapper. |
| AddContainerOption | Caller | Container option added to container builder. |
| Finalize | Caller | `.Node()` requested. |
| ValidationError | Parser/validator | Invalid config detected. |
| ValidationSuccess | Parser/validator | No invalid config detected. |

### Transitions

| Current State | Event | Guard / Validation | Next State | Actions |
|---|---|---|---|---|
| Configuring | AddChild | child wrapper valid shape | Configuring | Store child in source order. |
| Configuring | AddItemOption | any value string | Configuring | Store deferred option. |
| Configuring | AddContainerOption | any value string | Configuring | Store deferred option. |
| Configuring | Finalize | always | Validating | Parse and validate all options. |
| Validating | ValidationError | one or more errors | Invalid | Return aggregated error. |
| Validating | ValidationSuccess | no errors | Finalized | Return render node. |

### Invalid Transitions

| Current State | Event | Expected Behavior |
|---|---|---|
| Finalized | AddChild | No mutation; caller must create a new builder. |
| Invalid | AddContainerOption | No mutation; caller must create or reuse builder before finalization according to API docs. |
| Validating | AddItemOption | Not allowed; validation uses a stable snapshot. |

## State Machine: Compatibility Fixture CI Status

### States

| State | Meaning | Entry Conditions | Exit Conditions |
|---|---|---|---|
| Loaded | Fixture is parsed from manifest. | Manifest validation succeeds. | Fixture execution starts. |
| SupportedRunning | Supported fixture is running. | status=`supported`. | Pass or fail. |
| KnownFailureRunning | Known-failure fixture is running. | status=`known-failure`. | Expected failure, unexpected pass, or changed failure. |
| Passed | Supported fixture passed all required validations. | All validations pass. | Terminal. |
| Failed | Supported fixture failed or manifest invalid. | Any required validation fails. | Terminal. |
| ExpectedFailed | Known-failure fixture failed as declared. | Failure matches known-failure metadata. | Terminal. |
| UnexpectedPassed | Known-failure fixture passed. | No failure observed. | Terminal failure for CI. |
| ChangedFailure | Known-failure fixture failed differently than declared. | Failure reason/behavior differs. | Terminal failure for CI. |

### Events

| Event | Source | Meaning |
|---|---|---|
| RunFixture | Test runner | Execute fixture. |
| GeometryPass | Geometry validator | Rectangles match. |
| GeometryFail | Geometry validator | Rectangles differ. |
| GoldenPass | Headless golden validator | Pixels match baseline. |
| GoldenFail | Headless golden validator | Pixels differ or baseline invalid. |
| X11Pass | X11 parity validator | X11 matches headless. |
| X11Fail | X11 parity validator | X11 differs or unavailable. |

### Transitions

| Current State | Event | Guard / Validation | Next State | Actions |
|---|---|---|---|---|
| Loaded | RunFixture | status=`supported` | SupportedRunning | Execute required validations. |
| Loaded | RunFixture | status=`known-failure` | KnownFailureRunning | Execute expected-fail validation. |
| SupportedRunning | GeometryPass+GoldenPass+X11Pass | all required pass | Passed | Record pass. |
| SupportedRunning | Any fail event | any required validation fails | Failed | Report diagnostic. |
| KnownFailureRunning | Expected failure observed | matches metadata | ExpectedFailed | Record expected failure. |
| KnownFailureRunning | GeometryPass+GoldenPass+X11Pass | no failure | UnexpectedPassed | Fail CI; fixture should be promoted or metadata removed. |
| KnownFailureRunning | Failure differs | mismatch with metadata | ChangedFailure | Fail CI; update or fix fixture. |

### Invalid Transitions

| Current State | Event | Expected Behavior |
|---|---|---|
| Passed | X11Fail | No state change; fixture already terminal. |
| Failed | GoldenPass | No state change; full fixture remains failed. |
| ExpectedFailed | RunFixture | No state change without a new test invocation. |

## State Machine: X11 Pixel Parity

### States

| State | Meaning | Entry Conditions | Exit Conditions |
|---|---|---|---|
| Ready | Headless pixels and draw ops are available. | Scenario rendered headlessly. | X11 setup starts. |
| EnvironmentMissing | X11/Xvfb unavailable. | Setup fails. | Terminal failure. |
| RenderingX11 | X11 renderer is drawing scenario. | Environment available. | Capture starts. |
| Capturing | Snapshot API captures pixels after present/sync. | X11 present succeeds. | Compare or fail. |
| Comparing | X11 and headless pixels are available. | Capture succeeds. | Pass or fail. |
| Passed | Pixels match exactly. | Comparison succeeds. | Terminal. |
| Failed | Setup, capture, size, or pixel comparison failed. | Any failure. | Terminal. |

### Events

| Event | Source | Meaning |
|---|---|---|
| SetupX11 | Test harness | Prepare X11/Xvfb renderer. |
| Present | X11 renderer | Draw and present frame. |
| Sync | X11 renderer | Ensure presented pixels are ready. |
| Capture | Snapshot API | Read X11 pixels. |
| Compare | Comparator | Compare X11 and headless pixels. |

### Transitions

| Current State | Event | Guard / Validation | Next State | Actions |
|---|---|---|---|---|
| Ready | SetupX11 | environment available | RenderingX11 | Initialize X11 renderer. |
| Ready | SetupX11 | environment unavailable | EnvironmentMissing | Return validation failure. |
| RenderingX11 | Present+Sync | success | Capturing | Capture frame. |
| RenderingX11 | Present+Sync | failure | Failed | Report renderer error. |
| Capturing | Capture | success | Comparing | Compare pixels. |
| Capturing | Capture | failure | Failed | Report capture error. |
| Comparing | Compare | exact match | Passed | Return success. |
| Comparing | Compare | mismatch | Failed | Write artifacts and report first mismatch. |

### Invalid Transitions

| Current State | Event | Expected Behavior |
|---|---|---|
| EnvironmentMissing | Capture | Not attempted; full validation already failed. |
| Passed | Compare | No state change. |
| Failed | Present | No retry unless fixture is run again. |

## Algorithms

## Algorithm: CSS Option Validation

**Purpose:**  
Defines how string-based flex options become validated layout metadata.

**Inputs:**
- builder tree: flex row/column builder with child wrappers.
- container options: deferred CSS string options.
- item options: deferred CSS string options per child.

**Outputs:**
- render node and parsed metadata, or aggregated validation error.

**Steps:**
1. Walk the builder tree in source order and assign stable paths such as `root/child[0]/child[2]`.
2. Validate that every row/column child is a `flex.Child` wrapper.
3. Parse all container option strings according to property-specific accepted grammar.
4. Parse all item option strings according to property-specific accepted grammar.
5. Reject unsupported CSS features, including `box-sizing: border-box`.
6. Reject malformed tokens, negative values where not permitted, NaN, and infinity.
7. Aggregate every validation error with property name, raw value, and path context.
8. If any error exists, return no node and return the aggregated error.
9. If no error exists, produce render node metadata preserving source child order.

**Failure Cases:**
- Invalid option string: aggregated validation error.
- Unsupported CSS feature: aggregated validation error.
- Nil child: aggregated validation error.

**Acceptance Criteria:**
- A builder with three invalid options returns one error containing all three invalid properties.

## Algorithm: CSS Flex Content-Box Layout

**Purpose:**  
Defines supported flex layout behavior for content-box compatibility preview.

**Inputs:**
- container: parsed CSS Flex Container Config.
- items: source-ordered parsed CSS Flex Item Config list.
- measurements: deterministic Intrinsic Measurement values.
- viewport: definite layout rectangle.

**Outputs:**
- source-ordered positioned rectangles.
- order-modified paint order metadata.

**Steps:**
1. Resolve container content-box size from viewport and container width/height.
2. Compute inner main and cross sizes by subtracting content-box padding from available space.
3. Resolve each item flex base size from `flex-basis`; use width/height or intrinsic content size for `auto` and `content` as CSS requires for supported cases.
4. Resolve percentage bases against the definite inner main size; if main size is indefinite, use content sizing behavior for supported fixtures.
5. Resolve item hypothetical main size by clamping flex base size by min/max constraints.
6. Sort flex items into order-modified order using `order`, preserving source order for equal order values.
7. Form flex lines according to wrap mode, item outer sizes, and main-axis gaps.
8. For each line, compute free space from inner main size minus item outer sizes and gaps.
9. Resolve auto margins on the main axis before applying `justify-content`.
10. Distribute positive free space by `flex-grow` when grow factors are present.
11. Distribute negative free space by `flex-shrink` according to shrink factors and base sizes for supported cases.
12. Re-clamp sizes by min/max constraints.
13. Apply `justify-content` to remaining free space after auto margins.
14. Resolve cross sizes, stretch behavior, align-items, align-self, baseline alignment, row-gap, and align-content.
15. Apply reverse direction or wrap-reverse transformations where configured.
16. Convert final float rectangles to canonical integer pixel rectangles by flooring X, Y, Width, and Height after non-negative clamping for fixture parity.
17. Return rectangles associated with original source nodes and paint order metadata in order-modified visual order.

**Failure Cases:**
- Missing measurement for content-sized item: layout validation fails with path context.
- Non-finite resolved size: layout validation fails.
- Unsupported CSS case in supported fixture: fixture fails unless tracked as known failure.

**Acceptance Criteria:**
- 2-column, 4x4 wrapped grid, horizontal center, vertical center, both-axis center, ordered items, auto-margin push, content-sized text row, and baseline alignment fixtures produce expected manifest rectangles.

## Algorithm: Pixel Comparison

**Purpose:**  
Defines exact RGBA comparison for headless golden and X11 parity validation.

**Inputs:**
- actual pixels: RGBA byte slice.
- expected pixels: RGBA byte slice.
- width and height for each image.

**Outputs:**
- pass result or mismatch diagnostic.

**Steps:**
1. Validate that both pixel buffers have length `width * height * 4`.
2. Compare dimensions.
3. If dimensions differ, fail with actual and expected sizes.
4. Iterate pixels in row-major order.
5. Compare R, G, B, and A channels exactly.
6. On the first mismatch, fail with coordinate, actual RGBA, expected RGBA, and artifact paths when artifacts are written.
7. If all pixels match, pass.

**Failure Cases:**
- Invalid pixel buffer length: fail before comparison.
- Size mismatch: fail before channel comparison.
- Any channel mismatch: fail with first mismatch.

**Acceptance Criteria:**
- A one-channel difference in one pixel fails validation.

## Requirements

### REQ-SCOPE-001 Content-Box Compatibility Claim

**Level:** MUST

**Statement:**  
The toolkit MUST describe the flex compatibility status as “CSS Flexbox content-box compatibility preview” until all supported fixtures and imported content-box fixtures pass without known failures.

**Rationale:**  
Known failures and excluded border-box behavior make a full parity claim inaccurate.

**Acceptance Criteria:**
- Documentation and compatibility reports use “preview” while known failures exist.
- The phrase “full CSS Flexbox parity” is not used for this scope.

**Dependencies:**
- Compatibility Fixture CI Status

### REQ-API-001 Canonical Fluent API

**Level:** MUST

**Statement:**  
The canonical flex API MUST use `flex.Child(...).WithItem(...)` for item configuration and `flex.Row(...)` or `flex.Col(...).WithContainer(...).Node()` for container configuration and finalization.

**Rationale:**  
This separates item and container semantics and removes ambiguous pointer-mutation behavior.

**Acceptance Criteria:**
- First-party apps use the canonical API.
- Item-only properties cannot be applied as container properties without validation failure.

**Dependencies:**
- Fluent Flex Builder API

### REQ-API-002 Breaking Raw Node Row/Col Usage

**Level:** MUST NOT

**Statement:**  
Canonical `flex.Row` and `flex.Col` MUST NOT accept raw `*render.RenderNode` children as valid CSS compatibility inputs.

**Rationale:**  
Raw-node usage preserves ambiguous metadata ownership and conflicts with the chosen breaking API.

**Acceptance Criteria:**
- First-party code has no raw-node `Row/Col` calls.
- Compatibility fixtures use child wrappers only.

**Dependencies:**
- REQ-API-001

### REQ-API-003 Builder Finalization Errors

**Level:** MUST

**Statement:**  
Builder `.Node()` MUST return `(*render.RenderNode, error)` and MUST aggregate all validation errors with property name, raw value, and stable path context.

**Rationale:**  
String-based CSS configuration requires recoverable and actionable validation.

**Acceptance Criteria:**
- Multiple invalid options produce one aggregated error.
- Nested child errors include paths like `root/child[0]`.

**Dependencies:**
- CSS Option Validation

### REQ-API-004 Must Helper

**Level:** MAY

**Statement:**  
The API MAY provide `flex.Must(...)` for static first-party layouts and tests that intentionally panic on invalid builder output.

**Rationale:**  
Static fixtures and app layouts can stay readable while production paths can handle errors.

**Acceptance Criteria:**
- First-party static render methods may use `flex.Must`.
- Dynamic user-provided config paths can avoid panic by handling `.Node()` errors.

**Dependencies:**
- REQ-API-003

### REQ-CSS-001 String CSS Longhands

**Level:** MUST

**Statement:**  
CSS-facing flex item and container options MUST accept string values and validate them at builder finalization.

**Rationale:**  
String values map directly to CSS/WPT fixtures and the selected API direction.

**Acceptance Criteria:**
- `flex.Basis("25%")`, `flex.Grow("1")`, `flex.Shrink("0")`, `flex.Direction("row")`, and `flex.Gap("8px")` are valid examples.
- `flex.Direction("sideways")` fails validation.

**Dependencies:**
- CSS Option Functions

### REQ-CSS-002 No Flex Shorthand V1

**Level:** MUST NOT

**Statement:**  
The v1 CSS compatibility API MUST NOT require support for the CSS `flex` shorthand.

**Rationale:**  
The selected scope uses longhand properties only.

**Acceptance Criteria:**
- Fixtures express grow, shrink, and basis as separate longhands.
- Any exposed shorthand reports unsupported behavior.

**Dependencies:**
- CSS Option Functions

### REQ-CSS-003 Accepted Flex-Basis Grammar

**Level:** MUST

**Statement:**  
`flex-basis` MUST accept `auto`, `content`, `0`, px lengths, and percentages, and MUST reject all other values in v1.

**Rationale:**  
This covers required scenarios while keeping value parsing bounded.

**Acceptance Criteria:**
- `Basis("1px")`, `Basis("25%")`, `Basis("0")`, `Basis("auto")`, and `Basis("content")` validate.
- `Basis("1em")`, `Basis("calc(50% - 1px)")`, and malformed strings fail validation.

**Dependencies:**
- CSS Length Value

### REQ-CSS-004 Percentage Basis Resolution

**Level:** MUST

**Statement:**  
Percentage `flex-basis` values MUST resolve against the flex container’s definite inner main size after content-box padding is accounted for.

**Rationale:**  
This matches CSS behavior and is required for 2-column and 4x4 grid fixtures.

**Acceptance Criteria:**
- In a 400px-wide row container, `Basis("25%")` resolves to 100px before gaps/free-space effects.
- In a 400px-high column container, `Basis("25%")` resolves to 100px before gaps/free-space effects.

**Dependencies:**
- CSS Flex Content-Box Layout

### REQ-CSS-005 Content-Box Default

**Level:** MUST

**Statement:**  
Flex layout MUST use CSS-compatible content-box sizing by default.

**Rationale:**  
Default HTML/CSS box sizing is content-box.

**Acceptance Criteria:**
- Width, height, and flex-basis define content-box size.
- Padding and border expand outer size for layout participation.
- Margin contributes outside size.

**Dependencies:**
- CSS Flex Container Config
- CSS Flex Item Config

### REQ-CSS-006 Border-Box Rejection

**Level:** MUST

**Statement:**  
`box-sizing: border-box` MUST be rejected as unsupported in this compatibility preview.

**Rationale:**  
The chosen scope excludes border-box and must not silently misrepresent behavior.

**Acceptance Criteria:**
- A fixture or builder using `box-sizing: border-box` fails validation with an unsupported feature error.
- `content-box` or absent `box-sizing` remains valid.

**Dependencies:**
- CSS Option Validation

### REQ-CSS-007 Order Layout and Paint Semantics

**Level:** MUST

**Statement:**  
Item `order` MUST affect flex layout order and flex item paint order while preserving source tree order and node identity.

**Rationale:**  
This matches CSS behavior without corrupting component ownership.

**Acceptance Criteria:**
- Items with lower order are visually placed before higher order items.
- Equal order values preserve source order.
- Render tree child order remains source order.
- Draw-op emission for flex items follows order-modified visual order unless explicit z rules override.

**Dependencies:**
- CSS Flex Content-Box Layout

### REQ-CSS-008 Auto Margins

**Level:** MUST

**Statement:**  
Auto margins on flex items MUST absorb free space on their axis before `justify-content` is applied.

**Rationale:**  
Auto margins are core CSS flexbox behavior.

**Acceptance Criteria:**
- An item with main-start auto margin is pushed by available free space.
- `justify-content` only sees remaining free space after auto margins resolve.

**Dependencies:**
- CSS Flex Content-Box Layout

### REQ-CSS-009 Intrinsic Measurement Hooks

**Level:** MUST

**Statement:**  
Flex layout MUST use deterministic measurement hooks for preferred size, min-content size, max-content size, and baseline when resolving content-sized items.

**Rationale:**  
CSS flex sizing depends on intrinsic content metrics.

**Acceptance Criteria:**
- Text row fixtures use bitmap font metrics.
- Image content-sized fixtures use image provider dimensions.
- Missing measurement fails validation for affected fixtures.

**Dependencies:**
- Measurement Adapter

### REQ-CSS-010 Baseline Alignment

**Level:** MUST

**Statement:**  
Baseline alignment MUST align supported items by first text baseline, and items without a real baseline MUST synthesize one from their border box.

**Rationale:**  
Baseline alignment is required for CSS flexbox compatibility.

**Acceptance Criteria:**
- Baseline fixture rectangles match manifest expected values.
- Non-text item baseline alignment is deterministic.

**Dependencies:**
- Intrinsic Measurement

### REQ-CSS-011 Writing Mode Scope

**Level:** MUST

**Statement:**  
The compatibility preview MUST support horizontal-tb left-to-right writing mode only.

**Rationale:**  
Vertical writing modes and RTL add separate axis and baseline complexity outside the chosen scope.

**Acceptance Criteria:**
- Fixtures declare or assume horizontal-tb LTR.
- RTL or vertical writing mode input is rejected or marked unsupported.

**Dependencies:**
- Boundaries

### REQ-FIXTURE-001 Manifest Location

**Level:** MUST

**Statement:**  
Compatibility fixtures MUST be declared in JSON at `testdata/flex_compat/manifest.json`.

**Rationale:**  
Machine-readable metadata enables CI validation and traceability.

**Acceptance Criteria:**
- Manifest loads with the Go standard JSON parser.
- Duplicate fixture IDs fail validation.

**Dependencies:**
- Compatibility Manifest Validation

### REQ-FIXTURE-002 Explicit Expected Rectangles

**Level:** MUST

**Statement:**  
Supported fixtures MUST include explicit expected integer pixel rectangles generated from a reviewed browser/WPT reference or local scenario authority.

**Rationale:**  
Runtime tests must be deterministic and must not launch browsers.

**Acceptance Criteria:**
- Geometry validation does not require browser execution.
- Expected rectangles are visible in fixture data.

**Dependencies:**
- Compatibility Fixture Entry

### REQ-FIXTURE-003 Canonical Scenario Set

**Level:** MUST

**Statement:**  
The required canonical fixture suite MUST include 2-column row, 4x4 wrapped grid, horizontal center, vertical center, both-axis center, ordered items, auto-margin push, content-sized text row, baseline alignment, and X11 primitive parity scenarios.

**Rationale:**  
These scenarios cover the named layout concerns and selected CSS features.

**Acceptance Criteria:**
- Manifest contains fixture IDs for every canonical scenario.
- Each canonical fixture requires geometry, headless golden, and X11 parity validation unless it is a declared known failure.

**Dependencies:**
- Compatibility Fixture Entry

### REQ-FIXTURE-004 Known Failure Metadata

**Level:** MUST

**Statement:**  
Every known-failure fixture MUST include fixture ID, source, reason, affected behavior, expected browser behavior, current toolkit behavior, and removal condition.

**Rationale:**  
Known failures must be auditable and temporary.

**Acceptance Criteria:**
- Known-failure fixtures lacking metadata fail manifest validation.
- Compatibility report can list all known failures and removal conditions.

**Dependencies:**
- Compatibility Fixture CI Status

### REQ-FIXTURE-005 Expected-Fail CI Semantics

**Level:** MUST

**Statement:**  
Known-failure fixtures MUST run as expected failures and MUST fail CI if they unexpectedly pass or fail differently than declared.

**Rationale:**  
This prevents stale skips and detects behavior drift.

**Acceptance Criteria:**
- A fixed known failure causes CI to fail until status is updated.
- A different failure mode causes CI to fail with changed-failure diagnostics.

**Dependencies:**
- Compatibility Fixture CI Status

### REQ-GEOM-001 Integer Pixel Rect Parity

**Level:** MUST

**Statement:**  
Fixture geometry parity MUST compare canonical integer pixel rectangles produced by flooring X, Y, Width, and Height after non-negative clamping.

**Rationale:**  
Pixel parity requires deterministic integer geometry.

**Acceptance Criteria:**
- Fractional layout outputs use the documented rounding rule.
- Geometry mismatch reports fixture ID, node path, actual rect, and expected rect.

**Dependencies:**
- CSS Flex Content-Box Layout

### REQ-GOLDEN-001 Headless Golden Baselines

**Level:** MUST

**Statement:**  
Every supported canonical fixture MUST compare headless rendered output against a committed PNG baseline under `testdata/golden`.

**Rationale:**  
Headless golden validation detects visual regressions in canonical output.

**Acceptance Criteria:**
- Missing baseline fails normal validation.
- A one-pixel headless change fails validation.

**Dependencies:**
- Headless Golden Validation

### REQ-GOLDEN-002 Explicit Golden Update Mode

**Level:** MUST

**Statement:**  
Golden baselines MUST be created or replaced only when `UPDATE_GOLDEN=1` is set.

**Rationale:**  
Normal tests must not silently bless broken output.

**Acceptance Criteria:**
- `go test ./...` without `UPDATE_GOLDEN=1` does not modify baselines.
- Any value other than `1` leaves update mode disabled.

**Dependencies:**
- Headless Golden Validation

### REQ-X11-001 Mandatory X11 Parity

**Level:** MUST

**Statement:**  
Every canonical flex compatibility scenario MUST pass X11-vs-headless exact pixel parity.

**Rationale:**  
The X11 renderer must visually match canonical headless output for flex-driven draw ops.

**Acceptance Criteria:**
- X11 parity runs for all canonical supported fixtures.
- A one-pixel difference fails validation.

**Dependencies:**
- X11 Pixel Parity Validation

### REQ-X11-002 X11 Unavailable Is Failure

**Level:** MUST

**Statement:**  
Full validation MUST fail when X11/Xvfb or the toolkit X11 snapshot path is unavailable.

**Rationale:**  
X11 parity is a hard validation requirement, not an optional skip.

**Acceptance Criteria:**
- A machine without X11/Xvfb fails the full validation suite.
- Failure output explains that X11 parity could not run.

**Dependencies:**
- X11 Pixel Parity

### REQ-X11-003 Toolkit Snapshot Capture

**Level:** MUST

**Statement:**  
X11 parity MUST capture pixels through the toolkit snapshot API after present/sync, not through external screenshot tools.

**Rationale:**  
External tools can include window manager, compositor, or timing artifacts.

**Acceptance Criteria:**
- X11 parity test code uses toolkit capture APIs.
- External screenshot tools are not required for validation.

**Dependencies:**
- X11 Pixel Parity Validation

### REQ-X11-004 Alpha and Background Handling

**Level:** MUST

**Statement:**  
X11 parity MUST compare final composited RGBA pixels using transparent/offscreen-style capture when available, or a fixed opaque background for both headless and X11 when transparency is unavailable.

**Rationale:**  
Parity must avoid undefined compositor/window-background differences.

**Acceptance Criteria:**
- Headless and X11 scenarios use the same background policy.
- Alpha differences fail comparison when RGBA capture is available.

**Dependencies:**
- Pixel Comparison

### REQ-ARTIFACT-001 Failure Artifact Location

**Level:** MUST

**Statement:**  
Actual and diff images from golden or X11 failures MUST be written under a gitignored temporary/artifacts directory with fixture ID and renderer name.

**Rationale:**  
Failure inspection should not dirty tracked baseline directories.

**Acceptance Criteria:**
- Failure output includes artifact paths.
- Artifacts are not written next to committed baselines.

**Dependencies:**
- Headless Golden Validation
- X11 Pixel Parity Validation

### REQ-FONT-001 Deterministic Bitmap Font

**Level:** MUST

**Statement:**  
Text fixtures for CSS compatibility and X11 parity MUST use the deterministic toolkit bitmap font.

**Rationale:**  
Native font metrics and antialiasing are not stable enough for exact pixel parity.

**Acceptance Criteria:**
- Text fixture metrics are independent of system font installation.
- X11 and headless text pixels match for supported bitmap text scenarios.

**Dependencies:**
- Measurement Adapter

### REQ-FIRSTPARTY-001 First-Party Migration

**Level:** MUST

**Statement:**  
First-party apps and tests MUST use the new canonical fluent flex API for flex layout.

**Rationale:**  
The repository must validate the API users are expected to use.

**Acceptance Criteria:**
- Sample and bar apps no longer rely on old raw-node Row/Col usage.
- First-party tests validate canonical API behavior.

**Dependencies:**
- REQ-API-001

## Validation and Error Behavior

| Input or Condition | Valid Behavior | Invalid Behavior | Error Behavior |
|---|---|---|---|
| `flex.Basis("25%")` | Resolves against definite inner main size. | Treating as grow ratio is forbidden. | Geometry fixture failure if wrong. |
| `flex.Basis("1px")` | Parses as one CSS px. | Treating as unitless number is forbidden. | Validation or geometry failure. |
| `flex.Basis("1em")` | Unsupported in v1. | Silent fallback is forbidden. | `.Node()` aggregated validation error. |
| `flex.Direction("sideways")` | N/A. | Silent fallback is forbidden. | `.Node()` aggregated validation error. |
| `box-sizing: border-box` | Unsupported in this preview. | Content-box fallback is forbidden. | `.Node()` unsupported feature error. |
| Multiple invalid options | All errors are reported together. | First-error-only diagnostics are discouraged. | Aggregated error with paths. |
| Nil child wrapper | Invalid. | Panic during layout is forbidden. | `.Node()` validation error. |
| Known-failure fixture passes | Indicates stale failure metadata. | Treating as normal pass is forbidden. | CI fails as unexpected pass. |
| Known-failure fixture fails differently | Indicates behavior drift. | Ignoring drift is forbidden. | CI fails as changed failure. |
| Missing golden baseline normal mode | Invalid for supported fixture. | Auto-create baseline is forbidden. | Validation fails with path. |
| `UPDATE_GOLDEN=1` | May create/replace baseline. | Updating unrelated files is forbidden. | Write errors fail validation. |
| X11 unavailable | Invalid for full validation. | Skip is forbidden. | Full validation fails. |
| X11 pixel mismatch | Invalid. | Tolerance-based pass is forbidden. | Failure reports first mismatch and artifacts. |
| Native system font in text fixture | Invalid for canonical fixture. | Environment-dependent metrics are forbidden. | Fixture validation fails. |

## Edge Cases

| Case | Expected Behavior | Related Requirement |
|---|---|---|
| Equal `order` values | Preserve source order for layout and paint among equal-order items. | REQ-CSS-007 |
| Negative `order` string | Valid integer if CSS parser accepts it; lower order lays out earlier. | REQ-CSS-007 |
| `Grow("0")` and free space exists | Item does not grow; free space handled by auto margins or justify-content. | REQ-CSS-001 |
| All shrink factors zero with overflow | Items do not shrink; overflow remains deterministic. | REQ-CSS-001 |
| Main-axis auto margins on multiple sides | Free space is distributed among auto margins before justify-content. | REQ-CSS-008 |
| Percentage basis in indefinite main size | Uses supported CSS content-sizing behavior or fixture is known-failure/unsupported. | REQ-CSS-004 |
| 4x4 grid with 400x400 viewport and 25% basis | Produces 16 100x100 cells before gap adjustments. | REQ-FIXTURE-003 |
| 2-column row with 400x200 viewport and 50% basis | Produces two 200px-wide columns before gap adjustments. | REQ-FIXTURE-003 |
| Center alignment in 300x300 viewport | Horizontal, vertical, and both-axis center fixtures match expected rects. | REQ-FIXTURE-003 |
| Item without real baseline | Synthesizes baseline from border box. | REQ-CSS-010 |
| Transparent X11 capture unavailable | Both renderers use fixed opaque background. | REQ-X11-004 |
| Artifact directory missing | Created before writing failure artifacts. | REQ-ARTIFACT-001 |
| Browser reference changes after fixture committed | Fixture remains governed by committed manifest until deliberately reviewed and updated. | REQ-FIXTURE-002 |

## Acceptance Criteria Summary

- [ ] New spec supersedes the previous flex golden validation spec for this scope.
- [ ] Product claim is “CSS Flexbox content-box compatibility preview,” not full parity.
- [ ] Canonical flex API uses child wrappers, fluent builders, and `.Node()` error finalization.
- [ ] First-party apps/tests are migrated to the canonical API.
- [ ] Old raw-node Row/Col usage is invalid for CSS compatibility.
- [ ] CSS-facing longhand values are strings and invalid strings produce aggregated validation errors.
- [ ] `box-sizing: border-box` is explicitly rejected.
- [ ] Content-box sizing, percentage basis resolution, order, auto margins, intrinsic sizing, and baseline alignment are defined and testable.
- [ ] Fixture manifest exists at `testdata/flex_compat/manifest.json`.
- [ ] Canonical fixtures include 2-column, 4x4 grid, horizontal center, vertical center, both-axis center, ordered items, auto-margin push, content-sized text row, baseline alignment, and X11 primitive parity.
- [ ] Supported fixtures validate exact integer rectangles.
- [ ] Supported fixtures validate headless PNG baselines.
- [ ] Supported canonical fixtures validate exact X11-vs-headless pixel parity.
- [ ] Known failures run as expected-fail and fail CI on unexpected pass or changed failure.
- [ ] Full validation fails when X11/Xvfb is unavailable.
- [ ] Failure artifacts are written outside committed baseline directories.

## Traceability Notes

| Decision / Plan Item | Specification Coverage |
|---|---|
| Use CSS spec + selected WPT as authority. | REQ-FIXTURE-001, REQ-FIXTURE-002, Compatibility Manifest Validation. |
| Scope is layout algorithm parity, not browser rendering. | Boundaries, REQ-SCOPE-001. |
| Use curated deterministic geometry fixtures. | REQ-FIXTURE-002, CSS Flex Content-Box Layout. |
| Add local scenarios: 2-column, 4x4, center align. | REQ-FIXTURE-003. |
| X11 parity compares against headless. | REQ-X11-001, X11 Pixel Parity Validation. |
| X11 scope is deterministic primitives and flex-driven positions. | Boundaries, REQ-X11-001. |
| No global pixel tolerance. | Pixel Comparison, REQ-X11-001. |
| Rounding rule is floor fields after clamping. | REQ-GEOM-001. |
| Missing CSS features required before stronger parity claim. | REQ-SCOPE-001, Open Questions. |
| Fluent API with child wrappers. | REQ-API-001. |
| Breaking old Row/Col raw-node API. | REQ-API-002. |
| `.Node()` returns error. | REQ-API-003. |
| String-only CSS values. | REQ-CSS-001. |
| Longhands only; no flex shorthand. | REQ-CSS-002. |
| Percentage basis matches HTML/CSS behavior. | REQ-CSS-004. |
| `order` affects layout and paint, not source tree. | REQ-CSS-007. |
| Auto margins match CSS. | REQ-CSS-008. |
| Content-box only; border-box rejected. | REQ-CSS-005, REQ-CSS-006. |
| Intrinsic sizing and baseline hooks. | REQ-CSS-009, REQ-CSS-010. |
| Horizontal-tb LTR only. | REQ-CSS-011. |
| X11 unavailable fails validation. | REQ-X11-002. |
| Use toolkit X11 snapshot after present/sync. | REQ-X11-003. |
| Compare X11 to fresh headless and headless to golden. | Headless Golden Validation, X11 Pixel Parity Validation. |
| Known failures tracked in manifest and expected-fail. | REQ-FIXTURE-004, REQ-FIXTURE-005. |
| Manifest JSON. | REQ-FIXTURE-001. |
| Deterministic bitmap font. | REQ-FONT-001. |
| Fixed friendly fixture sizes. | REQ-FIXTURE-003, Edge Cases. |

## Open Questions

| Question | Why It Matters | Recommended Answer |
|---|---|---|
| OQ-001: Which selected WPT flexbox cases are included in the first imported fixture batch? | The compatibility percentage and known-failure list depend on fixture selection. | Start with fixtures matching the canonical scenarios, then expand by property group. |
| OQ-002: What exact fixture DSL shape should `manifest.json.tree` use? | Tests need to construct render trees from manifest data. | Use a minimal JSON tree DSL with node kind, style, text/image payload, container options, and item options. |
| OQ-003: How should expected-failure matching determine “failed differently”? | CI behavior depends on stable failure classification. | Match by validator stage, affected fixture path, and declared behavior category rather than exact error text. |
| OQ-004: Where exactly should failure artifacts be written? | Tooling and `.gitignore` need a concrete path. | Use `./testdata/artifacts` only if gitignored, or `/tmp/ui_toolkit_v1/flex_artifacts` for local/CI output. |
| OQ-005: Should border-box support be a follow-up spec or a future requirement in this spec? | Border-box is excluded now but required for stronger CSS parity. | Create a separate future spec for border-box compatibility after content-box preview stabilizes. |
| OQ-006: Should local full validation always be `go test ./...`, or should there be a named command that requires X11? | User selected full validation failure without X11, but developer ergonomics may need a documented narrower command. | Keep `go test ./...` as full validation and document package-specific non-X11 commands separately. |
