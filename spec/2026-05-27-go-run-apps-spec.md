# Go Run Apps Runtime Specification

## Purpose

This specification defines the finished behavior for running the bar and sample applications as Go command packages with shared runtime, renderer, and platform contracts.

The finished system enables:

- `go test ./...`
- `go run ./apps/bar`
- `go run ./apps/sample`
- deterministic headless execution for tests
- runnable X11 execution by default for interactive app commands

## Finished Application Behavior Summary

The repository exposes two runnable Go commands: `./apps/bar` and `./apps/sample`. Each command starts its corresponding app through the shared runtime. By default, each command uses the X11 platform path in normal runnable builds. The X11 implementation uses an `xgb`/XCB-style pure Go backend. Tests can run both apps through a deterministic headless path without requiring a display server. X11 integration tests use a harness-managed Xvfb server when no `DISPLAY` is present.

The `apps/*` command directories contain command wiring only. Reusable app behavior lives outside `apps/*`. Rendering behavior is provided by renderer packages. Platform behavior is provided by adapter packages. Runtime lifecycle, event, frame loop, diagnostics, scheduler, clock, driver, and renderer-facing contracts are owned by `core`.

Each command provides an explicit launch configuration near `main()`, including width and height size expressions. The framework refuses to start when width or height is absent. CLI size flags may override command wiring values but are not required.

The runtime avoids avoidable frame work when no state is dirty. When frame diagnostics are measured, the runtime targets 60 FPS, a 16.67 ms total frame budget, and 1-2 ms UI work per frame.

## Boundaries

### In Scope

- Go command behavior for `go run ./apps/bar`.
- Go command behavior for `go run ./apps/sample`.
- Command-package layout rules for `apps/bar` and `apps/sample`.
- Reusable app package boundaries outside `apps/*`.
- Shared runtime lifecycle behavior.
- Shared app runner contract.
- Shared render pipeline contract.
- Shared platform adapter contract.
- Headless driver and renderer behavior for deterministic tests.
- X11 driver and renderer behavior for normal runnable builds.
- Smoke-test behavior for bar and sample apps in headless and X11 modes.
- Frame loop dirty-state and frame-budget behavior.

### Out of Scope

- Final visual design of the bar app beyond rendering a frame through the runtime.
- Final visual design of the sample app beyond rendering a frame through the runtime.
- Non-X11 interactive platforms unless they implement the same core contracts.
- Packaging, installation, release, and distribution behavior.
- Production accessibility conformance beyond existing contract boundaries.
- Non-X11 backend dependency selection.
- Advanced CLI behavior beyond the specified flags.

### System Responsibilities

- Own command startup for `apps/bar` and `apps/sample`.
- Own core contracts for lifecycle, events, frame loop, diagnostics, driver interactions, renderer interactions, clock, and scheduler.
- Own deterministic headless execution for tests.
- Own X11 interactive execution for normal runnable builds.
- Preserve separation between app logic, rendering logic, platform logic, and command wiring.
- Emit or expose enough diagnostics to verify frame-budget behavior when diagnostics are measured.

### External Responsibilities

- Go toolchain provides `go test` and `go run` behavior.
- X11 environment provides a display server for default interactive runs.
- Xvfb binary availability is external to the test harness; when it is missing and no display exists, X11 integration tests cannot create a virtual display.
- The caller provides process control for terminating long-running interactive commands when no close source is triggered.
- CI infrastructure provides either a real X11 display or an installed Xvfb binary for X11 integration tests.

### Assumptions

- The Go module can use `internal/apps/...` or an equivalent non-command location for reusable app packages.
- A normal runnable X11 build uses an `xgb`/XCB-style pure Go backend.
- Headless tests can create deterministic clocks, schedulers, drivers, renderers, virtual display sizes, and app services.

### Constraints

- `apps/bar` and `apps/sample` MUST be command directories using `package main` only.
- `go run ./apps/bar` and `go run ./apps/sample` MUST use X11 by default in normal runnable builds.
- Headless app execution MUST NOT require an X11 display.
- X11 adapter behavior in the normal runnable build path MUST NOT be a final stub that always reports X11 unavailable.
- Width and height MUST be explicitly present in launch configuration before runtime startup.
- Size expressions MUST support positive pixels and percentages in the range `(0%, 100%]`.
- Supported command flags are `--headless`, `--snapshot`, `--diagnostics`, `--width`, `--height`, and `--fps`.
- `--duration` MUST NOT be part of the command contract.
- Frame processing SHOULD target 60 FPS and 16.67 ms total frame time.
- UI work SHOULD remain under 1-2 ms per frame where measured.

## Data Contracts

## Data Contract: App Command

**Purpose:**  
Represents a runnable Go command entry point for an application.

| Field | Type | Required | Constraints | Description |
|---|---|---:|---|---|
| package_path | string | Yes | MUST be `./apps/bar` or `./apps/sample` for the specified commands | Go package path used by `go run`. |
| package_name | string | Yes | MUST be `main` | Go package name in the command directory. |
| app_identity | enum | Yes | `bar` or `sample` | App selected by the command. |
| default_platform | enum | Yes | MUST be `x11` in normal runnable builds | Platform used when no alternate launch mode is supplied. |

**Invariants:**

- `package_name` is always `main` for command directories.
- A command maps to exactly one app identity.
- Command files do not contain reusable app logic, renderer logic, or platform logic.

**Lifecycle:**

- Created when: the Go command package is loaded by `go run` or `go test`.
- Updated when: command wiring changes.
- Deleted/expired when: the command package is removed or renamed.

## Data Contract: App Definition

**Purpose:**  
Represents reusable app behavior outside command directories.

| Field | Type | Required | Constraints | Description |
|---|---|---:|---|---|
| app_identity | enum | Yes | `bar` or `sample` | App represented by the reusable package. |
| init | function | Yes | MUST be callable without importing `apps/*` command packages | Creates app state or root component. |
| update | function/interface | Yes | MUST accept runtime events through core-facing contracts | Applies input, time, or system changes. |
| render | function/interface | Yes | MUST produce renderable app output for the render pipeline | Produces the app render tree or equivalent output. |

**Invariants:**

- Reusable app packages MUST NOT import command packages.
- Reusable app packages MUST NOT own platform adapter lifecycle.
- Reusable app packages MUST NOT own renderer presentation.

**Lifecycle:**

- Created when: app command or test harness constructs an app instance.
- Updated when: app state changes from events, service data, or time.
- Deleted/expired when: runtime shuts down the app instance.

## Data Contract: Runtime Configuration

**Purpose:**  
Defines inputs needed to launch an app through the shared runtime.

| Field | Type | Required | Constraints | Description |
|---|---|---:|---|---|
| app | App Definition | Yes | MUST be non-nil | App to run. |
| launch_config | Launch Configuration | Yes | MUST include resolvable width and height size expressions | Explicit app launch settings supplied by command wiring near `main()` and optional CLI overrides. |
| driver | Platform Driver | Yes | MUST satisfy the core driver contract | Platform lifecycle and event source. |
| renderer | Renderer | Yes | MUST satisfy the core renderer-facing contract | Converts render output into presented output. |
| scheduler | Scheduler | Yes | MUST be deterministic when used by headless tests | Schedules frame and timer work. |
| clock | Clock | Yes | MUST be deterministic when used by headless tests | Supplies time to runtime and app. |
| target_fps | number | Yes | SHOULD default to 60 unless configured otherwise | Frame cadence target. |
| diagnostics_enabled | boolean | No | Defaults are implementation-defined | Controls frame metrics exposure. |

**Invariants:**

- `app`, `launch_config`, `driver`, `renderer`, `scheduler`, and `clock` are present before runtime startup.
- `launch_config.width` and `launch_config.height` resolve to positive pixel values before driver initialization.
- Headless test configurations use deterministic scheduler, clock, and virtual display size inputs.

**Lifecycle:**

- Created when: a command or test harness launches an app.
- Updated when: configuration is explicitly rebuilt for a new run.
- Deleted/expired when: runtime exits.

## Data Contract: Launch Configuration

**Purpose:**  
Represents explicit startup configuration supplied by command wiring near `main()` and optionally overridden by CLI flags.

| Field | Type | Required | Constraints | Description |
|---|---|---:|---|---|
| width | Size Expression | Yes | MUST resolve to an integer pixel value >= 1 | Desired window or framebuffer width. |
| height | Size Expression | Yes | MUST resolve to an integer pixel value >= 1 | Desired window or framebuffer height. |
| target_fps | number | No | MUST be > 0 when supplied; SHOULD default to 60 when omitted | Frame cadence target. |
| mode | enum | No | `x11` or `headless`; defaults to `x11` in normal runnable builds | Runtime mode. |
| snapshot | boolean | No | Valid only when output capture is supported; command-level snapshot implies finite headless execution | Requests deterministic snapshot output. |
| diagnostics_enabled | boolean | No | Defaults to false unless command wiring enables it | Enables diagnostics sink output. |

**Invariants:**

- Width and height are explicit; the framework never infers them from hidden defaults.
- CLI `--width` and `--height` may override command wiring values but are not required when command wiring supplies values.
- `--headless --snapshot` command runs exit after the requested snapshot is captured.

**Lifecycle:**

- Created when: command wiring constructs startup configuration near `main()` or a test harness constructs runtime inputs.
- Updated when: supported CLI overrides are applied before runtime startup.
- Deleted/expired when: runtime exits.

## Data Contract: Size Expression

**Purpose:**  
Represents explicit width or height configuration before runtime startup.

| Field | Type | Required | Constraints | Description |
|---|---|---:|---|---|
| raw | string/integer | Yes | MUST be a positive integer pixel value, a positive integer with `px`, or a percentage in `(0%, 100%]` | Author-provided size expression. |
| axis | enum | Yes | `width` or `height` | Axis the expression applies to. |
| base_size | integer | Required for percentages | MUST be >= 1 | Display, work-area, or virtual display dimension used to resolve percentages. |
| resolved_pixels | integer | Yes before runtime startup | MUST be >= 1 | Final integer pixel size. |

**Invariants:**

- Pixel expressions such as `32` and `32px` resolve to `32`.
- Percentage expressions resolve against the current X11 display/work-area size or the configured headless virtual display size.
- Percentages greater than `100%`, zero, negative values, fractional values, and unknown units are invalid.

**Lifecycle:**

- Created when: launch configuration is constructed.
- Updated when: percentages are resolved before driver initialization.
- Deleted/expired when: runtime configuration expires.

## Data Contract: Platform Event

**Purpose:**  
Represents input and lifecycle events delivered from a platform driver to the runtime.

| Field | Type | Required | Constraints | Description |
|---|---|---:|---|---|
| kind | enum | Yes | MUST be one supported core event kind | Event category. |
| timestamp | time | Yes | MUST come from the runtime clock or platform event source | Event time. |
| payload | object | No | MUST match `kind` | Event-specific data. |

**Invariants:**

- Event payload shape matches event kind.
- Unknown event kinds are rejected or ignored according to the event contract without panicking.

**Lifecycle:**

- Created when: the platform driver polls or synthesizes input/lifecycle events.
- Updated when: events are normalized before dispatch.
- Deleted/expired when: runtime finishes dispatching the event.

## Data Contract: Render Frame

**Purpose:**  
Represents one app render output passed through the render pipeline.

| Field | Type | Required | Constraints | Description |
|---|---|---:|---|---|
| app_identity | enum | Yes | `bar` or `sample` | App that produced the frame. |
| logical_size | Size | Yes | Width and height MUST be positive | Logical output size. |
| draw_ops | sequence | Yes | MAY be empty only for an intentionally blank frame | Ordered drawing operations or equivalent render data. |
| dirty | boolean | Yes | MUST reflect whether app/runtime state requires presentation | Dirty flag used by frame loop. |

**Invariants:**

- A frame presented to a renderer has a valid positive size.
- Draw operation order is stable for deterministic headless tests.

**Lifecycle:**

- Created when: the runtime requests app render output.
- Updated when: layout or draw transformation occurs.
- Deleted/expired when: renderer presentation or snapshot capture completes.

## Data Contract: Frame Diagnostics

**Purpose:**  
Represents observable timing and work metrics for a runtime frame.

| Field | Type | Required | Constraints | Description |
|---|---|---:|---|---|
| frame_index | integer | Yes | MUST be non-negative and monotonic per run | Frame sequence number. |
| total_frame_duration | duration | Yes | SHOULD be <= 16.67 ms for 60 FPS target | Total frame processing duration. |
| ui_work_duration | duration | No | SHOULD be <= 1-2 ms where measured | App/update/layout/render-tree work duration. |
| rendered | boolean | Yes | True when a render/present occurred | Indicates whether frame work was performed. |
| skipped_reason | enum/string | No | Required when rendered is false | Reason no render work occurred. |

**Invariants:**

- Frame indexes are monotonic within one runtime execution.
- A skipped frame records a reason when diagnostics are enabled.

**Lifecycle:**

- Created when: diagnostics are enabled for a frame loop iteration.
- Updated when: measured work completes.
- Deleted/expired when: diagnostics sink releases it.

## Data Contract: Headless Snapshot

**Purpose:**  
Represents deterministic render output produced by headless execution.

| Field | Type | Required | Constraints | Description |
|---|---|---:|---|---|
| app_identity | enum | Yes | `bar` or `sample` | App rendered. |
| size | Size | Yes | Width and height MUST be positive | Pixel buffer dimensions. |
| pixels_or_digest | bytes/string | Yes | MUST be deterministic for the same inputs | Snapshot pixels or stable digest. |
| frame_index | integer | Yes | MUST identify the rendered frame | Frame captured. |

**Invariants:**

- Same app, same deterministic inputs, same size, and same time produce the same snapshot output.

**Lifecycle:**

- Created when: a headless smoke test or snapshot capture requests output.
- Updated when: not applicable; snapshots are immutable.
- Deleted/expired when: test artifacts are discarded.

## Interface Contracts

## Interface Contract: Bar Go Command

**Type:** Command

**Purpose:**  
Runs the bar application from `./apps/bar`.

**Inputs:**

| Name | Type | Required | Validation | Description |
|---|---|---:|---|---|
| process_environment | environment | Yes | MUST contain normal Go runtime environment; X11 display requirements are defined by the X11 adapter | Environment inherited by the process. |
| launch_configuration | Launch Configuration | Yes | MUST be supplied by command wiring near `main()` before runtime startup | Explicit command startup configuration. |
| cli_arguments | string list | No | Supported flags are `--headless`, `--snapshot`, `--diagnostics`, `--width`, `--height`, and `--fps`; unsupported flags MUST fail | Optional command overrides and mode controls. |

**Outputs:**

| Name | Type | Description |
|---|---|---|
| process_exit_status | integer | Exit status after the app terminates or startup fails. |
| x11_window_frame | visual output | Visible X11 window/frame when launched successfully in default mode. |
| diagnostics | optional stream/object | Runtime diagnostics when enabled. |

**Behavior Rules:**

- `go run ./apps/bar` MUST compile and start `package main` in `apps/bar`.
- The command MUST start the reusable bar app through the shared runner.
- The command MUST use the X11 platform path by default in normal runnable builds.
- The command MUST supply explicit width and height size expressions in launch configuration near `main()`.
- The command MAY allow `--width`, `--height`, and `--fps` to override launch configuration values.
- The command MAY allow `--headless --snapshot` to run deterministic command-level smoke checks that exit after snapshot capture.
- The command MUST NOT support `--duration`.
- The command MUST NOT contain rendering logic.
- The command MUST NOT contain platform driver logic.
- The command MUST NOT contain reusable bar app logic.

**Errors:**

| Error | Cause | Expected Behavior |
|---|---|---|
| command compile failure | `apps/bar` is not a valid command package or dependencies do not compile | `go run ./apps/bar` fails. |
| unsupported argument | Caller supplies an unsupported flag or argument | Command rejects the input and exits non-zero. |
| invalid launch size | Width or height is missing or invalid after CLI overrides | Command exits non-zero before driver initialization. |
| x11 startup failure | X11 display or dependency is unavailable | Command exits non-zero with a clear actionable error; it MUST NOT silently fall back to headless. |

**Acceptance Criteria:**

- Running `go run ./apps/bar` starts the bar app through X11 in a normal runnable build with an available display.
- Running `go run ./apps/bar --headless --snapshot` produces deterministic headless snapshot output and exits.
- `apps/bar` contains only `package main` files.
- Command code wires config, services, runtime, adapter, renderer, launch configuration, and runner only.

## Interface Contract: Sample Go Command

**Type:** Command

**Purpose:**  
Runs the sample application from `./apps/sample`.

**Inputs:**

| Name | Type | Required | Validation | Description |
|---|---|---:|---|---|
| process_environment | environment | Yes | MUST contain normal Go runtime environment; X11 display requirements are defined by the X11 adapter | Environment inherited by the process. |
| launch_configuration | Launch Configuration | Yes | MUST be supplied by command wiring near `main()` before runtime startup | Explicit command startup configuration. |
| cli_arguments | string list | No | Supported flags are `--headless`, `--snapshot`, `--diagnostics`, `--width`, `--height`, and `--fps`; unsupported flags MUST fail | Optional command overrides and mode controls. |

**Outputs:**

| Name | Type | Description |
|---|---|---|
| process_exit_status | integer | Exit status after the app terminates or startup fails. |
| x11_window_frame | visual output | Visible X11 window/frame when launched successfully in default mode. |
| diagnostics | optional stream/object | Runtime diagnostics when enabled. |

**Behavior Rules:**

- `go run ./apps/sample` MUST compile and start `package main` in `apps/sample`.
- The command MUST start the reusable sample app through the shared runner.
- The command MUST use the X11 platform path by default in normal runnable builds.
- The command MUST supply explicit width and height size expressions in launch configuration near `main()`.
- The command MAY allow `--width`, `--height`, and `--fps` to override launch configuration values.
- The command MAY allow `--headless --snapshot` to run deterministic command-level smoke checks that exit after snapshot capture.
- The command MUST NOT support `--duration`.
- The command MUST NOT contain rendering logic.
- The command MUST NOT contain platform driver logic.
- The command MUST NOT contain reusable sample app logic.

**Errors:**

| Error | Cause | Expected Behavior |
|---|---|---|
| command compile failure | `apps/sample` is not a valid command package or dependencies do not compile | `go run ./apps/sample` fails. |
| unsupported argument | Caller supplies an unsupported flag or argument | Command rejects the input and exits non-zero. |
| invalid launch size | Width or height is missing or invalid after CLI overrides | Command exits non-zero before driver initialization. |
| x11 startup failure | X11 display or dependency is unavailable | Command exits non-zero with a clear actionable error; it MUST NOT silently fall back to headless. |

**Acceptance Criteria:**

- Running `go run ./apps/sample` starts the sample app through X11 in a normal runnable build with an available display.
- Running `go run ./apps/sample --headless --snapshot` produces deterministic headless snapshot output and exits.
- `apps/sample` contains only `package main` files.
- Command code wires config, services, runtime, adapter, renderer, launch configuration, and runner only.

## Interface Contract: App Runner

**Type:** API

**Purpose:**  
Launches an app with injected app definition, platform driver, renderer, scheduler, and clock.

**Inputs:**

| Name | Type | Required | Validation | Description |
|---|---|---:|---|---|
| runtime_configuration | Runtime Configuration | Yes | MUST include non-nil app, launch configuration, driver, renderer, scheduler, and clock | Launch configuration. |

**Outputs:**

| Name | Type | Description |
|---|---|---|
| run_result | result | Success, shutdown reason, or startup/runtime error. |
| diagnostics | optional | Frame and lifecycle diagnostics when enabled. |

**Behavior Rules:**

- The runner MUST be able to launch bar and sample apps using the same contract.
- The runner MUST be able to run with a headless driver and renderer.
- The runner MUST be able to run with an X11 driver and renderer in normal runnable builds.
- The runner MUST dispatch lifecycle and platform events through core event contracts.
- The runner MUST terminate according to the configured lifecycle exit behavior.

**Errors:**

| Error | Cause | Expected Behavior |
|---|---|---|
| invalid configuration | Required dependency is missing | Startup fails before driver initialization. |
| driver init failure | Platform driver cannot initialize | Startup fails and returns a driver error. |
| renderer failure | Renderer cannot render or present required output | Runtime returns or records renderer error according to lifecycle policy. |
| invalid lifecycle transition | Runtime receives an event invalid for current state | Runtime applies invalid-transition behavior from the lifecycle state machine. |

**Acceptance Criteria:**

- One runner contract can launch both apps.
- The same runner contract supports headless and X11 execution.

## Interface Contract: Platform Driver

**Type:** API

**Purpose:**  
Provides platform lifecycle, event polling, size, presentation target, close, cursor, clipboard, image, and diagnostic capabilities through the core driver surface.

**Inputs:**

| Name | Type | Required | Validation | Description |
|---|---|---:|---|---|
| driver_config | object | Yes | MUST include valid platform configuration | Platform-specific configuration. |
| lifecycle_calls | method calls | Yes | MUST follow lifecycle state machine | Init, poll, present coordination, close. |

**Outputs:**

| Name | Type | Description |
|---|---|---|
| platform_events | Platform Event list | Events collected during polling. |
| platform_state | object | Current window/display state exposed through core contracts. |
| driver_error | error | Driver initialization, polling, or shutdown failure. |

**Behavior Rules:**

- Headless and X11 drivers MUST satisfy the same core driver/lifecycle surface.
- A driver MUST support init, poll, present coordination, size, close, cursor, clipboard, images, and diagnostics when those capabilities are declared as supported.
- A driver MUST report unsupported optional capabilities through the declared capability mechanism rather than panicking.
- The X11 driver MUST initialize a display/window, poll events, coordinate presentation, and close in normal runnable builds with an available display.
- The headless driver MUST perform the same lifecycle without requiring a display.

**Errors:**

| Error | Cause | Expected Behavior |
|---|---|---|
| unsupported capability | Caller requests a capability not supported by the driver | Driver returns a capability error or documented unsupported result. |
| poll failure | Driver cannot poll platform events | Runtime receives a driver error. |
| close failure | Driver cannot release resources cleanly | Runtime records or returns shutdown error without leaking lifecycle state. |

**Acceptance Criteria:**

- Headless driver supports lifecycle parity for deterministic tests.
- X11 driver does not return `ErrX11Unavailable` in the normal runnable build path when a usable X11 display is available.

## Interface Contract: Renderer

**Type:** API

**Purpose:**  
Transforms app render output into headless pixel output or X11-presented output.

**Inputs:**

| Name | Type | Required | Validation | Description |
|---|---|---:|---|---|
| render_frame | Render Frame | Yes | MUST have valid positive size and ordered draw operations | Frame to render. |
| render_target | object | Yes | MUST match renderer type | Headless buffer or X11 presentation target. |

**Outputs:**

| Name | Type | Description |
|---|---|---|
| presentation_result | result | Success or renderer error. |
| headless_snapshot | Headless Snapshot | Snapshot output for headless renderer when requested. |
| x11_visible_frame | visual output | Presented visible frame for X11 renderer. |

**Behavior Rules:**

- The renderer contract MUST allow the same app render tree or equivalent render output to be rendered by headless and X11 paths.
- The headless renderer MUST produce deterministic pixel buffer or snapshot output for deterministic inputs.
- The X11 renderer MUST present a visible frame in normal runnable builds.
- A placeholder visible frame MAY satisfy the first X11 smoke-test milestone if the render scope has not been expanded.

**Errors:**

| Error | Cause | Expected Behavior |
|---|---|---|
| invalid frame size | Width or height is zero or negative | Renderer rejects the frame. |
| invalid render target | Target does not match renderer | Renderer rejects the frame. |
| present failure | Platform cannot present output | Renderer returns an error to the runtime. |

**Acceptance Criteria:**

- Bar renders one deterministic frame through the headless renderer.
- Sample renders one deterministic frame through the headless renderer.
- Bar presents a visible X11 frame through the X11 renderer.
- Sample presents a visible X11 frame through the X11 renderer.

## Interface Contract: Headless Test Harness

**Type:** API

**Purpose:**  
Runs apps without a display for deterministic smoke tests and snapshot validation.

**Inputs:**

| Name | Type | Required | Validation | Description |
|---|---|---:|---|---|
| app_identity | enum | Yes | `bar` or `sample` | App under test. |
| deterministic_clock | Clock | Yes | MUST produce controlled time | Test time source. |
| deterministic_scheduler | Scheduler | Yes | MUST execute deterministically | Test scheduler. |
| virtual_display_size | Size | Yes when size expressions use percentages | Width and height MUST be positive | Deterministic base size for percentage resolution in headless mode. |
| resolved_size | Size | Yes | Width and height MUST be positive after launch size resolution | Output size. |
| snapshot_request | boolean/config | No | If supplied, snapshot output must be deterministic; command-level `--headless --snapshot` exits after capture | Snapshot capture control. |

**Outputs:**

| Name | Type | Description |
|---|---|---|
| smoke_result | result | Success or failure of the headless run. |
| snapshot | Headless Snapshot | Captured deterministic frame when requested. |
| diagnostics | optional | Runtime diagnostics. |

**Behavior Rules:**

- The harness MUST run without X11.
- The harness MUST resolve percentage size expressions against an explicit virtual display size.
- The harness MUST be able to render one deterministic real app-tree frame for bar.
- The harness MUST be able to render one deterministic real app-tree frame for sample.
- The harness MUST expose enough output for automated tests to assert success.

**Errors:**

| Error | Cause | Expected Behavior |
|---|---|---|
| nondeterministic output | Same inputs produce different snapshots | Test fails. |
| invalid size | Width or height is non-positive after resolution | Harness rejects the run. |
| missing virtual display size | A percentage size expression is used without a virtual display size | Harness rejects the run before startup. |
| missing deterministic dependency | Clock or scheduler is absent | Harness rejects the run before startup. |

**Acceptance Criteria:**

- Headless bar smoke test renders one deterministic frame.
- Headless sample smoke test renders one deterministic frame.

## Interface Contract: X11 Runtime Path

**Type:** Integration

**Purpose:**  
Runs apps interactively through X11 driver and X11 renderer.

**Inputs:**

| Name | Type | Required | Validation | Description |
|---|---|---:|---|---|
| x11_display_environment | environment | Yes | MUST identify an available display for successful default launch | X11 display context. |
| launch_configuration | Launch Configuration | Yes | MUST include resolvable width and height expressions | Window setup and runtime mode. |
| app_identity | enum | Yes | `bar` or `sample` | App to run. |

**Outputs:**

| Name | Type | Description |
|---|---|---|
| x11_window | native resource | Window created for the app. |
| visible_frame | visual output | Presented app frame. |
| lifecycle_result | result | Startup, running, shutdown, or error result. |

**Behavior Rules:**

- The X11 path MUST use an `xgb`/XCB-style pure Go backend.
- The X11 path MUST execute init -> poll -> render -> present -> close lifecycle successfully when environment and dependencies are available.
- The X11 path MUST resolve percentage size expressions against the current X11 display/work-area size before runtime startup.
- The X11 path MUST open a minimal visible window/frame for bar.
- The X11 path MUST open a minimal visible window/frame for sample.
- The X11 path MAY present a visible placeholder frame for first X11 lifecycle smoke tests while headless tests validate real app-tree rendering.
- The X11 path MUST NOT be a permanent stub that always returns unavailable in normal runnable builds.

**Errors:**

| Error | Cause | Expected Behavior |
|---|---|---|
| missing display | No usable X11 display is available | Default command exits non-zero with a clear actionable error and MUST NOT silently fall back to headless. X11 tests attempt harness-managed Xvfb first when no `DISPLAY` is present. |
| dependency unavailable | `xgb` backend or required runtime support is missing | Build or startup fails with a clear error. |
| invalid launch size | Width or height is missing, invalid, or cannot resolve against the display/work area | Startup fails before window creation. |
| event loop failure | X11 polling or presentation fails after startup | Runtime exits or reports error according to lifecycle policy. |

**Acceptance Criteria:**

- X11 lifecycle smoke test performs init, poll, render, present, and close.
- X11 tests can run under harness-managed Xvfb when no real display is present and Xvfb is installed.
- `go run ./apps/bar` uses this path by default.
- `go run ./apps/sample` uses this path by default.

## Interface Contract: Xvfb Test Harness

**Type:** Integration

**Purpose:**  
Provides a virtual X11 display for X11 integration tests when no real `DISPLAY` is available.

**Inputs:**

| Name | Type | Required | Validation | Description |
|---|---|---:|---|---|
| requested_display_size | Size | Yes | Width and height MUST be positive | Virtual display dimensions. |
| existing_display | environment | No | If present and usable, MAY be reused instead of starting Xvfb | Existing X11 display context. |
| xvfb_binary | executable | Required when no usable display exists | MUST be executable when used | Xvfb process. |

**Outputs:**

| Name | Type | Description |
|---|---|---|
| display_environment | environment | `DISPLAY` value for X11 tests. |
| lifecycle_result | result | Xvfb startup and cleanup result. |

**Behavior Rules:**

- The harness MUST start and stop Xvfb automatically for X11 tests when no usable `DISPLAY` is present and Xvfb is installed.
- The harness MAY reuse an existing usable `DISPLAY`.
- The harness MUST clean up a started Xvfb process after tests complete.
- The harness MUST NOT be required for headless tests.

**Errors:**

| Error | Cause | Expected Behavior |
|---|---|---|
| xvfb unavailable | No usable `DISPLAY` exists and Xvfb binary is missing | X11 integration test is skipped or fails according to test policy; headless tests still run. |
| xvfb startup failure | Xvfb process cannot start or display is unusable | X11 integration test reports setup failure. |
| xvfb cleanup failure | Started Xvfb process cannot be stopped cleanly | Test reports cleanup failure or logs diagnostics. |

**Acceptance Criteria:**

- `go test ./...` can execute X11 integration tests under harness-managed Xvfb when Xvfb is installed.
- Headless tests do not depend on Xvfb.

## State Machines

## State Machine: Runtime Lifecycle

### States

| State | Meaning | Entry Conditions | Exit Conditions |
|---|---|---|---|
| NotStarted | Runtime has not initialized dependencies | Runner exists but `Run` has not begun | Valid startup requested |
| Initializing | Runtime is initializing driver, renderer, app, scheduler, and clock | Valid runtime configuration supplied | All required dependencies initialize successfully or a startup error occurs |
| Running | Runtime is polling events and processing frames | Initialization succeeded | Normalized close event, fatal error, interrupt, snapshot completion, or shutdown request |
| Closing | Runtime is releasing platform and renderer resources | Shutdown has been requested or fatal error occurred | Cleanup completes |
| Exited | Runtime is complete | Cleanup completes or startup fails before resources are acquired | None |
| Failed | Runtime cannot continue | Startup, driver, renderer, or invalid configuration failure | Error is returned or reported |

### Events

| Event | Source | Meaning |
|---|---|---|
| StartRequested | Runner caller | Begin runtime launch. |
| InitSucceeded | Runtime | Dependencies initialized. |
| InitFailed | Runtime/driver/renderer | Startup failed. |
| PlatformEventsPolled | Driver | Events available for dispatch. |
| FrameRequested | Scheduler/runtime | Frame loop iteration requested. |
| CloseRequested | Driver/user/app/CLI/test harness | Runtime should shut down. Sources include window close icon, Alt+F4/WM_DELETE_WINDOW, Esc, Ctrl+C, app `RequestClose()`, and headless snapshot completion. |
| FatalError | Runtime/driver/renderer | Runtime cannot continue safely. |
| CleanupSucceeded | Runtime | Resources released. |
| CleanupFailed | Runtime/driver/renderer | Cleanup failed. |

### Transitions

| Current State | Event | Guard / Validation | Next State | Actions |
|---|---|---|---|---|
| NotStarted | StartRequested | Runtime configuration is valid | Initializing | Begin dependency initialization. |
| NotStarted | StartRequested | Runtime configuration is invalid | Failed | Return invalid configuration error. |
| Initializing | InitSucceeded | Driver, renderer, scheduler, clock, and app are ready | Running | Enter event/frame loop. |
| Initializing | InitFailed | Any required dependency fails | Failed | Return startup error; release initialized resources if any. |
| Running | PlatformEventsPolled | Events are valid or ignorable | Running | Dispatch events to runtime/app. |
| Running | FrameRequested | Runtime is dirty or presentation is required | Running | Update/render/present according to frame loop. |
| Running | FrameRequested | Runtime is not dirty and no presentation is required | Running | Skip unnecessary UI/render work. |
| Running | CloseRequested | Close source is normalized and close behavior is supported | Closing | Stop accepting new frame work; notify app if applicable; begin cleanup. |
| Running | FatalError | Error is fatal | Closing | Record error and begin cleanup. |
| Closing | CleanupSucceeded | Resources released | Exited | Return successful or recorded result. |
| Closing | CleanupFailed | Cleanup reports failure | Failed | Return or report cleanup error. |

### Invalid Transitions

| Current State | Event | Expected Behavior |
|---|---|---|
| NotStarted | FrameRequested | Reject or ignore; no frame work occurs. |
| NotStarted | PlatformEventsPolled | Reject or ignore; no event dispatch occurs. |
| Initializing | FrameRequested | Reject or defer until Running. |
| Closing | FrameRequested | Ignore; no new frame work starts. |
| Exited | StartRequested | Starting a completed runtime instance is rejected unless a new runtime instance is created. |
| Failed | FrameRequested | Ignore; no frame work occurs. |

## State Machine: Frame Loop Dirty-State

### States

| State | Meaning | Entry Conditions | Exit Conditions |
|---|---|---|---|
| CleanIdle | No app/runtime state requires render work | Runtime has presented current state or no dirty work exists | Dirty event, scheduled animation, resize, external invalidation, forced present |
| DirtyPending | State changed and render work is required | Event/update/resize/invalidation marks runtime dirty | Frame processing begins |
| Rendering | Runtime is producing render output | Frame requested while dirty or forced | Render succeeds or fails |
| Presenting | Renderer/platform is presenting output | Render output is valid | Present succeeds or fails |
| FrameSkipped | Frame iteration skipped avoidable work | Frame requested while clean and no forced present exists | Next loop iteration |
| FrameFailed | Frame cannot complete | Render or present failure | Runtime handles error according to lifecycle policy |

### Events

| Event | Source | Meaning |
|---|---|---|
| DirtyMarked | App/runtime/driver | State changed and requires frame work. |
| FrameTick | Scheduler | Frame-loop iteration occurs. |
| RenderSucceeded | Renderer | Render output was produced. |
| RenderFailed | Renderer | Render output failed. |
| PresentSucceeded | Driver/renderer | Output presented. |
| PresentFailed | Driver/renderer | Presentation failed. |
| ForcePresent | Runtime/driver | Presentation required even if app state is clean. |

### Transitions

| Current State | Event | Guard / Validation | Next State | Actions |
|---|---|---|---|---|
| CleanIdle | DirtyMarked | Dirty source is valid | DirtyPending | Mark runtime dirty. |
| CleanIdle | FrameTick | No dirty state and no forced present | FrameSkipped | Avoid UI/render work; optionally emit skipped diagnostics. |
| CleanIdle | ForcePresent | Presentation required | DirtyPending | Mark frame work required. |
| DirtyPending | FrameTick | Runtime is running | Rendering | Update/layout/render app output. |
| Rendering | RenderSucceeded | Render frame is valid | Presenting | Submit frame to renderer/presentation path. |
| Rendering | RenderFailed | Error is returned | FrameFailed | Report renderer error. |
| Presenting | PresentSucceeded | Presentation completed | CleanIdle | Clear dirty flag; emit diagnostics if enabled. |
| Presenting | PresentFailed | Error is returned | FrameFailed | Report present error. |
| FrameSkipped | FrameTick | Still clean | FrameSkipped | Continue skipping avoidable work. |
| FrameSkipped | DirtyMarked | Dirty source is valid | DirtyPending | Mark runtime dirty. |
| FrameFailed | FatalError | Error is fatal | FrameFailed | Escalate to lifecycle failure/closing. |

### Invalid Transitions

| Current State | Event | Expected Behavior |
|---|---|---|
| CleanIdle | RenderSucceeded | Ignore or reject; render was not in progress. |
| DirtyPending | PresentSucceeded | Reject; presentation cannot succeed before render. |
| Rendering | PresentSucceeded | Reject; presentation cannot complete before presentation starts. |
| Presenting | RenderSucceeded | Reject; renderer already completed current render step. |
| FrameFailed | FrameTick | No further frame work unless lifecycle recovery is explicitly supported. |

## Algorithms

## Algorithm: Default App Launch Selection

**Purpose:**  
Defines how a command selects the default runtime path.

**Inputs:**

- command_path: Go package path used by `go run`.
- command_launch_configuration: Launch Configuration supplied near `main()`.
- cli_arguments: command arguments, if any.
- build_context: build tags and available platform code.
- environment: process environment.

**Outputs:**

- selected_app: `bar` or `sample`.
- selected_driver: platform driver.
- selected_renderer: renderer.
- resolved_launch_configuration: Launch Configuration with resolved pixel size.
- launch_error: error when selection fails.

**Steps:**

1. If `command_path` is `./apps/bar`, select the reusable bar app.
2. If `command_path` is `./apps/sample`, select the reusable sample app.
3. Reject any other command path for this specification.
4. Validate CLI arguments against the supported set: `--headless`, `--snapshot`, `--diagnostics`, `--width`, `--height`, and `--fps`.
5. Reject `--duration` and all unknown flags.
6. Apply supported CLI overrides to the command launch configuration.
7. If `--headless` is supplied, select the headless driver and headless renderer.
8. If `--headless` is not supplied, select the X11 driver and X11 renderer in normal runnable builds.
9. Resolve launch size expressions before driver initialization.
10. Validate that selected app, launch configuration, driver, renderer, scheduler, and clock are present.
11. If `--headless --snapshot` is supplied, configure the run to capture one deterministic snapshot and then emit `CloseRequested`.
12. Return the runtime configuration or a launch error.

**Failure Cases:**

- Unknown command path: launch selection fails.
- Unsupported CLI argument or `--duration`: launch selection fails.
- Missing launch width or height: launch selection fails before driver initialization.
- Invalid or unresolvable size expression: launch selection fails before driver initialization.
- Missing selected driver or renderer: launch selection fails.
- X11 unavailable in default mode: command exits non-zero with a clear actionable error; no silent headless fallback occurs.

**Acceptance Criteria:**

- `go run ./apps/bar` selects bar + X11 by default.
- `go run ./apps/sample` selects sample + X11 by default.
- `go run ./apps/bar --headless --snapshot` selects bar + headless, captures a deterministic snapshot, and exits.
- `go run ./apps/sample --headless --snapshot` selects sample + headless, captures a deterministic snapshot, and exits.
- Headless tests can select bar/sample + headless driver/renderer without display access.

## Algorithm: Size Expression Resolution

**Purpose:**  
Defines how explicit width and height size expressions become concrete pixel sizes before runtime startup.

**Inputs:**

- width_expression: Size Expression for width.
- height_expression: Size Expression for height.
- mode: `x11` or `headless`.
- x11_display_work_area: display/work-area size for X11 percentage resolution.
- headless_virtual_display_size: virtual display size for headless percentage resolution.

**Outputs:**

- resolved_width: integer pixels.
- resolved_height: integer pixels.
- validation_error: error when resolution fails.

**Steps:**

1. Reject missing width or height expressions.
2. For each expression, accept a positive integer pixel value such as `32` or `32px`.
3. For each percentage expression, accept only positive integer percentages greater than `0%` and less than or equal to `100%`.
4. In X11 mode, resolve width percentages against X11 display/work-area width and height percentages against X11 display/work-area height.
5. In headless mode, resolve width percentages against explicit virtual display width and height percentages against explicit virtual display height.
6. Reject percentage expressions when the required base size is missing or non-positive.
7. Convert each expression to integer pixels.
8. Reject any resolved value less than `1`.
9. Return resolved width and height.

**Failure Cases:**

- Missing size expression: startup fails before driver initialization.
- Unknown unit: startup fails before driver initialization.
- Zero, negative, fractional, or greater-than-100 percentage: startup fails before driver initialization.
- Percentage without display/work-area or virtual display base size: startup fails before driver initialization.
- Resolved size less than `1x1`: startup fails before driver initialization.

**Acceptance Criteria:**

- `100%` resolves to the full base dimension for its axis.
- `50%` resolves to half the base dimension for its axis using deterministic integer conversion.
- `32` and `32px` resolve to 32 pixels.
- Runtime startup does not begin driver initialization until size resolution succeeds.

## Algorithm: Close Request Normalization

**Purpose:**  
Defines how different close sources enter one runtime shutdown path.

**Inputs:**

- close_source: window close icon, Alt+F4/WM_DELETE_WINDOW, Esc, Ctrl+C, app `RequestClose()`, or headless snapshot completion.
- runtime_state: current lifecycle state.

**Outputs:**

- close_event: normalized `CloseRequested` event.
- close_error: error when close cannot be processed.

**Steps:**

1. Detect a supported close source.
2. Convert the close source into one `CloseRequested` event.
3. If runtime state is Running, transition to Closing through the runtime lifecycle state machine.
4. If runtime state is NotStarted, Initializing, Closing, Exited, or Failed, apply invalid-transition behavior from the lifecycle state machine.
5. Perform normal cleanup; do not call `os.Exit` from the close source path.

**Failure Cases:**

- Unsupported close source: no shutdown occurs unless another valid source is received.
- Cleanup failure: runtime returns or reports shutdown failure.

**Acceptance Criteria:**

- Window close icon, Alt+F4/WM_DELETE_WINDOW, Esc, Ctrl+C, app `RequestClose()`, and headless snapshot completion all use the same runtime close transition.
- Close processing releases runtime/platform resources before exit.

## Algorithm: Dirty-Aware Frame Processing

**Purpose:**  
Defines how the runtime avoids unnecessary frame work while preserving required presentation.

**Inputs:**

- runtime_state: current lifecycle and dirty-state.
- frame_tick: scheduler frame event.
- pending_events: platform/runtime/app events.
- force_present: boolean indicating whether presentation is required.
- target_frame_budget: duration, normally 16.67 ms at 60 FPS.

**Outputs:**

- frame_result: rendered, skipped, or failed.
- diagnostics: optional frame timing and skip data.

**Steps:**

1. Confirm runtime lifecycle is Running.
2. Poll and dispatch pending events according to the platform event contract.
3. Mark runtime dirty when dispatched events, app updates, size changes, animations, or explicit invalidation require visual output changes.
4. On frame tick, if runtime is clean and `force_present` is false, skip UI, layout, render, and present work that is not required.
5. If runtime is dirty or `force_present` is true, perform required app update/layout/render work.
6. Validate the produced render frame.
7. Submit the frame to the selected renderer and presentation path.
8. On successful presentation, clear dirty state.
9. When diagnostics are enabled, record total frame duration, UI work duration when measured, rendered/skipped status, and skipped reason when applicable.
10. If render or present fails, return a frame failure to the lifecycle state machine.

**Failure Cases:**

- Runtime is not Running: no frame work occurs.
- Invalid render frame: frame fails and renderer is not called.
- Renderer failure: runtime receives a frame failure.
- Present failure: runtime receives a frame failure.

**Acceptance Criteria:**

- Clean idle frame ticks do not perform app render or platform present work unless forced.
- Dirty frame ticks produce render output and present it.
- Diagnostics can show skipped clean frames when enabled.

## Requirements

### REQ-001 Command Directories Are Main Packages

**Level:** MUST

**Statement:**  
`apps/bar` and `apps/sample` MUST be valid Go command directories containing only files that belong to `package main` or files excluded by build constraints.

**Rationale:**  
`go run ./apps/bar` and `go run ./apps/sample` require command packages without mixed package conflicts.

**Acceptance Criteria:**

- `go list ./apps/bar` identifies a command package.
- `go list ./apps/sample` identifies a command package.
- No included Go file in `apps/bar` declares `package bar`.
- No included Go file in `apps/sample` declares `package sample`.

**Dependencies:**

- App Command data contract.
- Bar Go Command interface.
- Sample Go Command interface.

### REQ-002 Reusable App Code Is Outside Command Directories

**Level:** MUST

**Statement:**  
Reusable bar and sample app logic MUST live outside `apps/bar` and `apps/sample` command directories.

**Rationale:**  
Command packages must remain runnable entry points and cannot also be reusable non-main packages.

**Acceptance Criteria:**

- Reusable bar app code is importable from a non-command package such as `internal/apps/bar` or equivalent.
- Reusable sample app code is importable from a non-command package such as `internal/apps/sample` or equivalent.
- Command packages do not expose reusable app APIs.

**Dependencies:**

- App Definition data contract.
- REQ-001.

### REQ-003 Command Main Files Contain Wiring Only

**Level:** MUST

**Statement:**  
`apps/bar/main.go` and `apps/sample/main.go` MUST contain command wiring only: configuration, service construction, runtime construction, adapter selection, renderer selection, and runner invocation.

**Rationale:**  
App, platform, and rendering responsibilities must remain testable and reusable outside command entry points.

**Acceptance Criteria:**

- No drawing operations are implemented in command main files.
- No platform event polling or X11 calls are implemented in command main files.
- No reusable bar or sample domain behavior is implemented in command main files.

**Dependencies:**

- Bar Go Command interface.
- Sample Go Command interface.
- REQ-002.

### REQ-004 Core Owns Runtime Contracts

**Level:** MUST

**Statement:**  
Core contracts MUST define lifecycle, driver-facing behavior, renderer-facing behavior, event model, scheduler seam, clock seam, frame loop behavior, and diagnostics surface used by both apps and both platform modes.

**Rationale:**  
Shared contracts prevent app-specific and platform-specific runtime forks.

**Acceptance Criteria:**

- Bar and sample use the same core lifecycle contract.
- Headless and X11 drivers satisfy the same core driver contract.
- Headless and X11 renderers satisfy the same renderer-facing contract.
- Tests can inject fake or deterministic clock and scheduler implementations.

**Dependencies:**

- Runtime Configuration data contract.
- App Runner interface.
- Platform Driver interface.
- Renderer interface.

### REQ-005 One Runner Launches Both Apps

**Level:** MUST

**Statement:**  
A single app runner contract MUST launch both bar and sample apps using injected app, driver, renderer, scheduler, and clock dependencies.

**Rationale:**  
The runtime should be app-agnostic and platform-agnostic.

**Acceptance Criteria:**

- The bar app can launch through the runner.
- The sample app can launch through the runner.
- The runner does not require app-specific branching outside app selection.

**Dependencies:**

- App Runner interface.
- Runtime Configuration data contract.

### REQ-006 Headless Mode Is Deterministic

**Level:** MUST

**Statement:**  
Headless execution for bar and sample MUST be deterministic when supplied the same app inputs, size, clock, scheduler, and services.

**Rationale:**  
Headless execution is the test path for smoke tests and snapshots.

**Acceptance Criteria:**

- Repeated headless bar runs with identical inputs produce identical snapshot output or digest.
- Repeated headless sample runs with identical inputs produce identical snapshot output or digest.
- Headless runs do not require X11 environment variables or a display server.

**Dependencies:**

- Headless Test Harness interface.
- Headless Snapshot data contract.

### REQ-007 Headless Driver Provides Lifecycle Parity

**Level:** MUST

**Statement:**  
The headless driver MUST support the same lifecycle surface as the X11 driver for init, poll, present coordination, size, close, cursor, clipboard, image, and diagnostics capabilities where those capabilities are declared supported.

**Rationale:**  
Headless tests must validate the same runtime assumptions used by interactive execution.

**Acceptance Criteria:**

- Headless driver can initialize, poll, coordinate presentation, report size, and close.
- Headless driver capability queries are available for cursor, clipboard, images, and diagnostics.
- Unsupported optional capabilities return documented unsupported behavior instead of panicking.

**Dependencies:**

- Platform Driver interface.

### REQ-008 Headless Renderer Produces Testable Output

**Level:** MUST

**Statement:**  
The headless renderer MUST transform app render output into a deterministic pixel buffer, snapshot, or digest that tests can compare.

**Rationale:**  
Smoke and golden tests need stable observable output.

**Acceptance Criteria:**

- Bar can render one deterministic headless frame.
- Sample can render one deterministic headless frame.
- Invalid frame sizes are rejected.

**Dependencies:**

- Renderer interface.
- Headless Snapshot data contract.

### REQ-009 X11 Is The Default Interactive Path

**Level:** MUST

**Statement:**  
In normal runnable builds, `go run ./apps/bar` and `go run ./apps/sample` MUST select the X11 driver and X11 renderer by default when no supported alternate mode is supplied.

**Rationale:**  
The final commands are intended to start interactive X11 apps by default.

**Acceptance Criteria:**

- `go run ./apps/bar` attempts X11 startup by default.
- `go run ./apps/sample` attempts X11 startup by default.
- Headless mode is not the default for those commands in normal runnable builds.

**Dependencies:**

- Default App Launch Selection algorithm.
- X11 Runtime Path interface.

### REQ-010 X11 Driver Is Runnable In Normal Build Path

**Level:** MUST NOT

**Statement:**  
The X11 driver MUST NOT return `ErrX11Unavailable` as its normal behavior in the normal runnable build path when a usable X11 display and required dependencies are available.

**Rationale:**  
A permanent unavailable stub cannot satisfy interactive run commands.

**Acceptance Criteria:**

- With a usable X11 display, X11 initialization does not fail solely because the driver is a stub.
- X11 smoke tests can reach window creation or equivalent init success.

**Dependencies:**

- X11 Runtime Path interface.
- Platform Driver interface.

### REQ-011 X11 Lifecycle Works End-To-End

**Level:** MUST

**Statement:**  
The X11 runtime path MUST support init, event polling, render, present, and close lifecycle for both bar and sample apps.

**Rationale:**  
Interactive commands must exercise a complete platform lifecycle, not only compile.

**Acceptance Criteria:**

- X11 bar smoke test opens a minimal visible window or frame and closes cleanly.
- X11 sample smoke test opens a minimal visible window or frame and closes cleanly.
- Lifecycle order follows init -> poll -> render -> present -> close for a successful run.

**Dependencies:**

- Runtime Lifecycle state machine.
- X11 Runtime Path interface.

### REQ-012 Render Pipeline Supports Headless And X11

**Level:** MUST

**Statement:**  
The render pipeline MUST allow app render output to become layout/draw operations or equivalent render data that can be consumed by both headless and X11 renderers.

**Rationale:**  
Apps should not have separate render logic per platform.

**Acceptance Criteria:**

- Bar render output can be consumed by the headless renderer.
- Bar render output can be consumed by the X11 renderer.
- Sample render output can be consumed by the headless renderer.
- Sample render output can be consumed by the X11 renderer.

**Dependencies:**

- Renderer interface.
- Render Frame data contract.

### REQ-013 Frame Loop Skips Unnecessary Work

**Level:** MUST

**Statement:**  
When runtime state is clean and no forced presentation is required, the frame loop MUST avoid unnecessary app render, layout, rasterization, and present work.

**Rationale:**  
Avoiding unnecessary per-frame work is required for efficient 60 FPS operation.

**Acceptance Criteria:**

- A clean idle frame tick does not call app render when no forced presentation exists.
- A clean idle frame tick does not call renderer present when no forced presentation exists.
- Diagnostics, when enabled, can identify the skipped frame reason.

**Dependencies:**

- Frame Loop Dirty-State state machine.
- Dirty-Aware Frame Processing algorithm.

### REQ-014 Dirty State Triggers Rendering

**Level:** MUST

**Statement:**  
When app, runtime, platform, size, animation, or explicit invalidation marks state dirty, the next eligible frame tick MUST process update/render/present work unless lifecycle shutdown or fatal error prevents it.

**Rationale:**  
Skipping work must not prevent visible changes from being presented.

**Acceptance Criteria:**

- A dirty mark before a frame tick causes rendering on that tick or the next eligible tick.
- After successful presentation, the dirty flag is cleared.
- Dirty state is not cleared after failed render or failed present unless recovery policy explicitly permits it.

**Dependencies:**

- Frame Loop Dirty-State state machine.
- Dirty-Aware Frame Processing algorithm.

### REQ-015 Frame Budget Is Observable Where Measured

**Level:** SHOULD

**Statement:**  
When diagnostics are enabled, the runtime SHOULD expose total frame duration and UI work duration sufficient to evaluate a 60 FPS target, 16.67 ms total frame budget, and 1-2 ms UI work target.

**Rationale:**  
Performance gates must be measurable to be enforceable.

**Acceptance Criteria:**

- Diagnostics include total frame duration per measured frame.
- Diagnostics include UI work duration where measured.
- Diagnostics identify whether a frame rendered or was skipped.

**Dependencies:**

- Frame Diagnostics data contract.

### REQ-016 Go Test Passes Repository-Wide

**Level:** MUST

**Statement:**  
`go test ./...` MUST pass for the repository after the finished behavior is implemented.

**Rationale:**  
All packages and contracts must compile and pass automated verification together.

**Acceptance Criteria:**

- `go test ./...` exits with status 0.
- Headless deterministic tests pass without external display dependencies.
- X11 integration tests use an existing display or harness-managed Xvfb when Xvfb is installed.
- Absence of both `DISPLAY` and Xvfb does not prevent headless tests from passing.

**Dependencies:**

- Headless Test Harness interface.
- REQ-006.
- REQ-007.
- REQ-008.

### REQ-017 Unsupported Optional Capabilities Are Explicit

**Level:** MUST

**Statement:**  
Drivers and renderers MUST return explicit unsupported-capability behavior for optional features they do not support rather than panicking or silently succeeding.

**Rationale:**  
Capability differences must be testable and safe across platform modes.

**Acceptance Criteria:**

- Requesting an unsupported cursor, clipboard, image, diagnostic, or renderer feature returns a documented unsupported result.
- Unsupported optional capability behavior does not crash the runtime.

**Dependencies:**

- Platform Driver interface.
- Renderer interface.

### REQ-018 Invalid Runtime Configuration Fails Before Startup

**Level:** MUST

**Statement:**  
A runtime launch with missing app, launch configuration, driver, renderer, scheduler, or clock dependency MUST fail before platform initialization begins.

**Rationale:**  
Invalid dependency injection should be caught deterministically and without partial platform side effects.

**Acceptance Criteria:**

- Missing app returns an invalid configuration error.
- Missing launch configuration returns an invalid configuration error.
- Missing driver returns an invalid configuration error.
- Missing renderer returns an invalid configuration error.
- Missing scheduler or clock returns an invalid configuration error.
- Driver initialization is not called after invalid configuration is detected.

**Dependencies:**

- Runtime Configuration data contract.
- App Runner interface.

### REQ-019 Launch Size Is Required Before Runtime Startup

**Level:** MUST

**Statement:**  
Every app launch MUST include explicit width and height size expressions in launch configuration before runtime startup.

**Rationale:**  
The framework must not rely on hidden app or platform defaults for viewport size.

**Acceptance Criteria:**

- Launch without width fails before driver initialization.
- Launch without height fails before driver initialization.
- Width and height supplied by command wiring near `main()` satisfy the requirement.
- CLI `--width` and `--height` may override command wiring values but are not required when command wiring supplies values.

**Dependencies:**

- Launch Configuration data contract.
- Size Expression Resolution algorithm.

### REQ-020 Size Expressions Support Pixels And Percentages

**Level:** MUST

**Statement:**  
Launch size expressions MUST support positive integer pixels and percentages greater than `0%` and less than or equal to `100%`.

**Rationale:**  
Apps need deterministic fixed sizes such as `32px` and proportional sizes such as `50%` or `100%`.

**Acceptance Criteria:**

- `32` and `32px` resolve to 32 pixels.
- `100%` resolves to the full base dimension for the axis.
- `50%` resolves proportionally against the base dimension for the axis.
- `0%`, negative values, fractional values, values greater than `100%`, and unknown units are rejected.

**Dependencies:**

- Size Expression data contract.
- Size Expression Resolution algorithm.

### REQ-021 Headless Percentage Sizes Use Virtual Display

**Level:** MUST

**Statement:**  
When headless mode uses percentage size expressions, those expressions MUST resolve against an explicit virtual display size.

**Rationale:**  
Headless output must be deterministic and independent of host display state.

**Acceptance Criteria:**

- Headless `100%` width resolves against virtual display width.
- Headless `100%` height resolves against virtual display height.
- A headless percentage size without virtual display size fails before runtime startup.

**Dependencies:**

- Headless Test Harness interface.
- Size Expression Resolution algorithm.

### REQ-022 Commands Expose Fixed Supported CLI Flags

**Level:** MUST

**Statement:**  
Bar and sample commands MUST support only `--headless`, `--snapshot`, `--diagnostics`, `--width`, `--height`, and `--fps` as specified command flags, and MUST reject `--duration`.

**Rationale:**  
The command contract must be explicit and must avoid hidden timeout behavior.

**Acceptance Criteria:**

- `--headless` selects the headless runtime path.
- `--snapshot` requests deterministic snapshot output when used with headless mode.
- `--diagnostics` enables command-visible diagnostics output or sink wiring.
- `--width` and `--height` override launch configuration size expressions.
- `--fps` overrides target FPS.
- `--duration` is rejected as unsupported.

**Dependencies:**

- Bar Go Command interface.
- Sample Go Command interface.
- Default App Launch Selection algorithm.

### REQ-023 Close Sources Are Normalized

**Level:** MUST

**Statement:**  
Window close icon, Alt+F4/WM_DELETE_WINDOW, Esc, Ctrl+C, app `RequestClose()`, and headless snapshot completion MUST enter the runtime as one normalized `CloseRequested` event.

**Rationale:**  
A single shutdown path avoids inconsistent cleanup behavior.

**Acceptance Criteria:**

- Each supported close source transitions Running to Closing through the lifecycle state machine.
- Close handling does not bypass cleanup with direct `os.Exit`.
- Cleanup runs once for a normalized close request.

**Dependencies:**

- Runtime Lifecycle state machine.
- Close Request Normalization algorithm.

### REQ-024 X11 Tests Use Harness-Managed Xvfb When Needed

**Level:** MUST

**Statement:**  
X11 integration tests MUST use a harness-managed Xvfb server when no usable `DISPLAY` is present and Xvfb is installed.

**Rationale:**  
X11 behavior should be testable in CI without manual display setup.

**Acceptance Criteria:**

- With no `DISPLAY` and Xvfb installed, X11 integration tests start Xvfb automatically.
- Xvfb started by the harness is cleaned up after tests.
- Headless tests do not depend on Xvfb.

**Dependencies:**

- Xvfb Test Harness interface.
- X11 Runtime Path interface.

### REQ-025 X11 Backend Uses xgb/XCB-Style Pure Go

**Level:** MUST

**Statement:**  
The X11 adapter MUST use an `xgb`/XCB-style pure Go backend for the normal runnable X11 path.

**Rationale:**  
The backend should expose X11 lifecycle/event behavior without cgo or a full app framework hiding core contracts.

**Acceptance Criteria:**

- Normal X11 build does not require cgo Xlib as the primary backend.
- Normal X11 build does not use GLFW or SDL as the primary backend.
- X11 init, poll, present coordination, and close are implemented through the selected pure Go X11 backend.

**Dependencies:**

- X11 Runtime Path interface.
- Platform Driver interface.

### REQ-026 Headless Smoke Renders Real App Tree

**Level:** MUST

**Statement:**  
Headless smoke and snapshot tests for bar and sample MUST render the real app tree rather than a placeholder frame.

**Rationale:**  
Headless output is the deterministic app correctness path.

**Acceptance Criteria:**

- Headless bar smoke output changes when the bar app render tree changes materially.
- Headless sample smoke output changes when the sample app render tree changes materially.
- Placeholder-only output is not sufficient for headless app smoke tests.

**Dependencies:**

- Renderer interface.
- Headless Test Harness interface.

### REQ-027 X11 First Smoke May Use Placeholder Frame

**Level:** MAY

**Statement:**  
The X11 renderer MAY present a visible placeholder frame for first lifecycle smoke tests before X11 raster parity with headless rendering is complete.

**Rationale:**  
X11 lifecycle verification can be separated from full raster parity while headless tests validate real app rendering.

**Acceptance Criteria:**

- Placeholder X11 smoke still creates a visible frame.
- Placeholder X11 smoke still exercises init, poll, render, present, and close.
- This permission does not apply to headless smoke output.

**Dependencies:**

- X11 Runtime Path interface.
- REQ-026.

## Validation and Error Behavior

| Input / Condition | Valid Behavior | Invalid / Missing / Duplicate / Conflict Behavior | User-Visible Behavior | Internal / Test Behavior |
|---|---|---|---|---|
| `go run ./apps/bar` package layout | Builds as `package main` | Mixed `main` and `bar` packages fail compilation | Go command reports compile/package error | `go test ./...` or `go list` fails |
| `go run ./apps/sample` package layout | Builds as `package main` | Mixed `main` and `sample` packages fail compilation | Go command reports compile/package error | `go test ./...` or `go list` fails |
| Unsupported CLI argument | Supported arguments are accepted | Unsupported arguments, including `--duration`, are rejected | Command exits non-zero with argument error | Tests assert rejection |
| Missing runtime app dependency | App is present | Startup is rejected before driver init | Command/test receives startup error | Runner returns invalid configuration error |
| Missing launch configuration | Launch configuration is present with width and height | Startup is rejected before driver init | Command/test receives startup error | Runner returns invalid configuration error |
| Missing runtime driver dependency | Driver is present | Startup is rejected before driver init | Command/test receives startup error | Runner returns invalid configuration error |
| Missing runtime renderer dependency | Renderer is present | Startup is rejected before driver init | Command/test receives startup error | Runner returns invalid configuration error |
| Missing scheduler or clock | Scheduler and clock are present | Startup is rejected before driver init | Command/test receives startup error | Runner returns invalid configuration error |
| Invalid launch size | Width and height resolve to positive pixels | Missing, zero, negative, fractional, unknown-unit, or >100% percentage sizes are rejected before driver init | Command/test receives validation error | Size-resolution tests fail invalid inputs |
| Invalid render size | Width and height are positive | Renderer rejects zero/negative size | Command/test receives renderer error if fatal | Renderer test fails invalid input |
| Duplicate dirty marks | Dirty state remains dirty | No duplicate frame requirement is created beyond dirty state | No visible duplicate effect required | Diagnostics may record coalesced invalidation |
| Clean frame tick | Work is skipped when no forced present | Rendering while clean is unnecessary and violates efficiency requirement unless justified | No visible change | Diagnostics show skipped reason when enabled |
| X11 display available | X11 init succeeds in normal build path | Stub unavailable result violates spec | Window/frame appears | X11 smoke test passes |
| X11 display unavailable for command | Startup fails clearly | Silent headless fallback is invalid | Command exits non-zero with actionable error | Tests assert no silent fallback |
| X11 display unavailable for tests | Harness starts Xvfb when installed | If Xvfb is missing, X11 integration test is skipped or reports setup failure according to test policy | Not applicable to users | Headless tests still run |
| Headless deterministic run | Same inputs produce same output | Nondeterministic output fails tests | `--headless --snapshot` emits deterministic snapshot output and exits | Smoke/golden test fails |
| Unsupported optional capability | Explicit unsupported result | Panic or silent fake success is invalid | Caller receives unsupported result if surfaced | Capability test asserts behavior |
| Renderer present failure | Presentation succeeds | Runtime receives error and follows lifecycle failure policy | Command may exit or report error depending policy | Error is observable in run result/diagnostics |
| Close source | Close icon, Alt+F4, Esc, Ctrl+C, app request, and snapshot completion normalize to `CloseRequested` | Direct `os.Exit` or duplicate cleanup is invalid | App exits cleanly | Lifecycle tests assert Running -> Closing -> Exited |

## Edge Cases

| Case | Expected Behavior | Related Requirement |
|---|---|---|
| `apps/bar` contains old reusable `package bar` file | Command package is invalid and must be fixed; spec not satisfied | REQ-001, REQ-002 |
| `apps/sample` contains old reusable `package sample` file | Command package is invalid and must be fixed; spec not satisfied | REQ-001, REQ-002 |
| Headless test runs without `DISPLAY` | Test still runs and can render deterministic frame | REQ-006 |
| Headless percentage size has no virtual display size | Startup fails before driver initialization | REQ-021 |
| Launch config omits width or height | Startup fails before driver initialization | REQ-019 |
| CLI uses `--duration` | Command rejects the flag and exits non-zero | REQ-022 |
| X11 run with available display but driver is still a final unavailable stub | Spec violation; command does not satisfy default X11 behavior | REQ-010 |
| Runtime receives unknown platform event kind | Event is rejected or ignored according to event contract without panic | Platform Event data contract |
| Runtime is clean for many frame ticks | Repeated ticks avoid app/render/present work until dirty or forced | REQ-013 |
| Dirty mark occurs while frame is rendering | Dirty state is preserved for current or next eligible frame; visible changes are not lost | REQ-014 |
| Renderer receives empty draw operations | Allowed only for intentionally blank frame; otherwise test should reject according to app expectations | Render Frame data contract |
| X11 close occurs during initialization | Runtime transitions to Closing or Failed without starting frame loop | Runtime Lifecycle state machine |
| Cleanup fails after fatal renderer error | Runtime reports failure rather than masking cleanup error silently | Runtime Lifecycle state machine |
| Diagnostics disabled | App still runs; frame budget may not be observable for that run | REQ-015 |
| CI has no X11 display but Xvfb is installed | X11 integration tests run under harness-managed Xvfb | REQ-024 |
| CI has no X11 display and no Xvfb | Headless tests still pass; X11 integration tests are skipped or fail setup according to test policy | REQ-016, REQ-024 |
| X11 command starts without display | Command exits non-zero with a clear error and no headless fallback | X11 Runtime Path interface |

## Acceptance Criteria Summary

- [ ] `go test ./...` exits successfully.
- [ ] `apps/bar` is a `package main` command directory.
- [ ] `apps/sample` is a `package main` command directory.
- [ ] Reusable bar app logic lives outside `apps/bar`.
- [ ] Reusable sample app logic lives outside `apps/sample`.
- [ ] `apps/bar/main.go` contains wiring only.
- [ ] `apps/sample/main.go` contains wiring only.
- [ ] A single runner contract launches both bar and sample apps.
- [ ] Core owns lifecycle, driver, renderer-facing, event, scheduler, clock, frame loop, and diagnostics contracts.
- [ ] Headless bar smoke test renders one deterministic frame.
- [ ] Headless sample smoke test renders one deterministic frame.
- [ ] Headless smoke tests render the real app tree, not placeholder-only output.
- [ ] Headless execution does not require X11.
- [ ] Headless percentage sizes resolve against explicit virtual display size.
- [ ] Headless driver supports lifecycle parity with the core driver surface.
- [ ] X11 adapter uses an `xgb`/XCB-style pure Go backend.
- [ ] X11 driver initializes, polls, coordinates presentation, and closes when X11 is available.
- [ ] X11 renderer presents a visible frame when X11 is available.
- [ ] X11 driver does not return `ErrX11Unavailable` in the normal runnable build path with a usable display.
- [ ] X11 integration tests start harness-managed Xvfb when no display is present and Xvfb is installed.
- [ ] X11 bar smoke test opens a minimal visible X11 window/frame.
- [ ] X11 sample smoke test opens a minimal visible X11 window/frame.
- [ ] `go run ./apps/bar` starts the bar app through X11 by default in normal runnable builds.
- [ ] `go run ./apps/sample` starts the sample app through X11 by default in normal runnable builds.
- [ ] `go run ./apps/bar --headless --snapshot` emits deterministic snapshot output and exits.
- [ ] `go run ./apps/sample --headless --snapshot` emits deterministic snapshot output and exits.
- [ ] Commands reject `--duration`.
- [ ] Command launch configuration supplies explicit width and height near `main()`.
- [ ] Size expressions support positive pixels and `(0%, 100%]` percentages.
- [ ] Supported close sources normalize to `CloseRequested`.
- [ ] Clean idle frame ticks avoid unnecessary UI/render/present work.
- [ ] Dirty state causes render/present work on the next eligible frame.
- [ ] Diagnostics can expose frame time, UI work time where measured, rendered/skipped status, and skipped reason.

## Traceability Notes

| Source Plan Item | Spec Coverage |
|---|---|
| Define objective and acceptance gates | Purpose, Finished Behavior Summary, Acceptance Criteria Summary |
| Confirm Go command-package layout | REQ-001, App Command data contract |
| Move reusable app packages out of `apps/*` | REQ-002, App Definition data contract |
| Create `apps/bar/main.go` command | Bar Go Command interface, REQ-003 |
| Create `apps/sample/main.go` command | Sample Go Command interface, REQ-003 |
| Lock core runtime contracts | REQ-004, Runtime Configuration data contract |
| Define app runner contract | App Runner interface, REQ-005 |
| Define render pipeline contract | Renderer interface, REQ-012 |
| Define platform adapter contract | Platform Driver interface, REQ-007 |
| Implement headless app runner | Headless Test Harness interface, REQ-006 |
| Wire headless renderer path | Renderer interface, REQ-008 |
| Verify headless driver parity | Platform Driver interface, REQ-007 |
| Headless bar smoke test | REQ-006, REQ-008, Acceptance Criteria Summary |
| Headless sample smoke test | REQ-006, REQ-008, Acceptance Criteria Summary |
| Replace X11 driver stub | REQ-010, X11 Runtime Path interface |
| Replace X11 renderer stub | Renderer interface, REQ-011 |
| X11 lifecycle integration | Runtime Lifecycle state machine, REQ-011 |
| X11 bar smoke test | REQ-011 |
| X11 sample smoke test | REQ-011 |
| `go run ./apps/bar` | Bar Go Command interface, REQ-009 |
| `go run ./apps/sample` | Sample Go Command interface, REQ-009 |
| Final verification | REQ-016, Acceptance Criteria Summary |
| Frame loop avoids unnecessary work | Frame Loop Dirty-State state machine, REQ-013 |
| Runtime frame budget | REQ-015, Frame Diagnostics data contract |
| X11 dependency choice | REQ-025, X11 Runtime Path interface |
| X11 tests under CI | REQ-024, Xvfb Test Harness interface |
| Command exit behavior | REQ-023, Close Request Normalization algorithm |
| CLI flags | REQ-022, Bar/Sample Go Command interfaces |
| Required app sizes | REQ-019, Launch Configuration data contract |
| Percentage/proportional sizes | REQ-020, REQ-021, Size Expression data contract |
| First milestone render scope | REQ-026, REQ-027 |
| First milestone event scope | REQ-023 |
| Snapshot/golden contract | REQ-008, REQ-026, Headless Snapshot data contract |
| Performance diagnostics sink | REQ-015, Frame Diagnostics data contract |
| X11 unavailable behavior | X11 Runtime Path interface, Validation and Error Behavior |

## Open Questions

| Question | Why It Matters | Recommended Answer |
|---|---|---|
| None. | The previously open questions have been resolved into normative requirements and contracts. | Not applicable. |
