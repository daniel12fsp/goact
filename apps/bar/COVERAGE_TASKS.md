# apps/bar — UI behavior coverage tasks (target 80%)

Coverage is gated **per package** for logic/UI packages. Platform entry-point
packages (`cmd/trayitemX11`, the X11/D-Bus wiring in `apps/bar` main) need a
live display/D-Bus and are excluded from the unit-test gate.

Baseline (statement-weighted):

| package | baseline | final | target |
|---|---|---|---|
| `apps/bar/app` (UI behavior) | 79.3% | **86.0%** | ≥80% |
| `apps/bar/calendar` (logic) | 78.0% | **81.3%** | ≥80% |
| `apps/bar/services` (system) | 26.5% | **80.7%** | ≥80% |
| `apps/bar/config` | 91.9% | 91.9% | done |
| aggregate | 60.8% | **73.1%** | — |

## Behavior verification tasks

- [x] Test: datetime status dot color reflects sync health
  - Action: call `statusDotColor` per status + render DateTime with status
  - Locator: rendered dot child (bar:datetime:dot)
  - Expect: green for Syncing/OK, yellow for Degraded, red for Failed, gray for Idle
  - Negative: no dot when calendar status disabled (Status signal nil)
  - Level: unit

- [x] Test: imminent event drives marquee + blink
  - Action: SetImminent + Tick; render datetime
  - Locator: text child of bar:datetime segment
  - Expect: shows nearest event summary, scrolled when longer than window
  - Negative: short name renders unchanged; empty imminent shows plain time
  - Level: unit

- [x] Test: blink toggles with animation counter
  - Action: Tick past one blink half-cycle
  - Locator: dot size (pulse vs normal)
  - Expect: blinkOn flips true/false at calBlinkPeriod boundary
  - Negative: no imminent → never blinks
  - Level: unit

- [x] Test: workspace button click switches workspace then refreshes
  - Action: render Workspace; click a workspace button (role button, label)
  - Locator: KindButton child of bar:workspace
  - Expect: SwitchWorkspace called with id; workspaces re-fetched; Dirty bumps
  - Negative: nil service → click no-op
  - Level: unit

- [x] Test: workspace refresh surfaces fetch error as Err/ErrTransient
  - Action: click button when GetWorkspaces returns transient error
  - Expect: Err=true, ErrTransient=true (transient msg), cached workspaces kept
  - Negative: non-transient error → ErrTransient=false
  - Level: unit

- [x] Test: traybar shows error state when tray unavailable/busy
  - Action: set State=Unavailable/Busy; render TrayBar
  - Locator: error.svg + text ("No Tray"/"Tray Busy")
  - Expect: error node rendered with message
  - Negative: nil service → Render returns nil
  - Level: unit

- [x] Test: app lifecycle wiring (launch/driver/asset/placement)
  - Action: ConfigureLaunch(diagnostics), OnDriverReady(windowID), AssetDir, WindowPlacement
  - Expect: diagnostic writer attached; tray started with windowID; placement = PlaceBarBottomLeft
  - Negative: zero windowID or nil trayHost → no start
  - Level: unit

- [x] Test: calendar sync log includes sanitized source bodies
  - Action: calendarSyncSourceBodies with long + email-bearing RawBody
  - Expect: truncated at cap, emails redacted, empty bodies skipped
  - Level: unit

- [x] Test: full calendars export round-trips
  - Action: BuildFullCalendarsJSON then ParseFullCalendarsExport
  - Expect: metadata + events preserved; invalid JSON errors
  - Negative: zero-time events filtered out
  - Level: unit

- [x] Test: calendar recurrence helpers (daysIn, sameInstantOrDate)
  - Action: call with all-day vs timed, month boundaries
  - Expect: correct day counts; date match for all-day, minute match for timed
  - Level: unit

- [x] Test: engine window/status/lastOK accessors
  - Action: Engine.SetWindow, Status, LastOK after Sync
  - Expect: status reflects sync; LastOK set on success
  - Level: unit

- [x] Test: file storage RawExists
  - Action: write raw calendar then RawExists
  - Expect: true after write, false for unknown id
  - Level: unit

## Service reader injection (refactor + tests)

- [x] Refactor: `SysRAM`/`SysDisk`/`SysBattery` memos accept an injectable reader
  - Pattern: mirror `SysCPU.read` / `pulseService.run` (inject a function field)
  - Behavior-preserving: production still wires `/proc`/`df`/`/sys`
- [x] Test: RAM reads via injected reader; reader errors propagate
- [x] Test: Disk reads via injected `df` runner; runner errors propagate
- [x] Test: Battery file-read method parses capacity/status; missing file errors
- [x] Test: Battery reads via injected reader through the memo
- [x] Test: parser error paths (wpctl/pactl/pactl-mute/disk) + constructors
