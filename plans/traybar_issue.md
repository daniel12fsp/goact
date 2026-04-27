# TDD Implementation Plan (for Go project)
<!-- Converted from high-level plan on: 2026-04-27T17:17:55.552Z -->
<!-- Project context read from: -->
<!-- - `CLAUDE.md`
- `ARCHITECTURE.md` -->

### Phase 1: Traybar Monitor Lifecycle Contract

1.  **Define the traybar monitor lifecycle interface**
    - TEST: Write a failing test at `internal/bar/components/traybar/traybar_monitor_test.go`. Verify that a new `MonitorLifecycle` interface exists with methods `OwnSystemTray() error`, `ReleaseSystemTray() error`, and `IsOwned() bool`.
    - CODE: Add the `MonitorLifecycle` interface at `internal/bar/components/traybar/traybar_monitor.go`. Define only the three method signatures.
    - VERIFY: Run `go test -v -run TestMonitorLifecycleInterface ./internal/bar/components/traybar/`. Expected: 1 test failing (no implementation satisfies the interface).

2.  **Create a mock implementation of MonitorLifecycle for testing**
    - TEST: Write a failing test at `internal/bar/components/traybar/traybar_monitor_test.go`. Add `TestMockMonitorLifecycle` that creates a `mockMonitorLifecycle` struct, calls `OwnSystemTray()`, and verifies `IsOwned()` returns true.
    - CODE: Add `mockMonitorLifecycle` struct at `internal/bar/components/traybar/traybar_monitor_test.go`. Implement `OwnSystemTray()`, `ReleaseSystemTray()`, and `IsOwned()`.
    - VERIFY: Run `go test -v -run TestMockMonitorLifecycle ./internal/bar/components/traybar/`. Expected: test passes.

### Phase 2: Single Monitor Ownership Enforcement

3.  **Test that MonitorLifecycle prevents double ownership**
    - TEST: Write a failing test at `internal/bar/components/traybar/traybar_monitor_test.go`. Add `TestMonitorLifecyclePreventsDoubleOwnership` that calls `OwnSystemTray()` twice on the same mock and verifies the second call returns an error.
    - CODE: Add `OwnSystemTray()` error logic to `mockMonitorLifecycle` in `internal/bar/components/traybar/traybar_monitor_test.go`. Return an error if already owned.
    - VERIFY: Run `go test -v -run TestMonitorLifecyclePreventsDoubleOwnership ./internal/bar/components/traybar/`. Expected: test passes.

4.  **Test that MonitorLifecycle allows release and re-own**
    - TEST: Write a failing test at `internal/bar/components/traybar/traybar_monitor_test.go`. Add `TestMonitorLifecycleReleasesAndReowns` that owns, releases, then re-owns; verify `IsOwned()` returns false after release and true after re-own.
    - CODE: Implement `ReleaseSystemTray()` in `mockMonitorLifecycle` to reset ownership state, and update `OwnSystemTray()` to allow re-ownership if not currently owned.
    - VERIFY: Run `go test -v -run TestMonitorLifecycleReleasesAndReowns ./internal/bar/components/traybar/`. Expected: test passes.

### Phase 3: X11 Tray Ownership Implementation

5.  **Implement the X11 MonitorLifecycle concrete type (stub)**
    - TEST: Write a failing test at `internal/bar/components/traybar/x11_monitor_test.go`. Add `TestX11MonitorLifecycleImplementsInterface` that asserts an `X11Monitor` struct satisfies the `MonitorLifecycle` interface.
    - CODE: Create `X11Monitor` struct at `internal/bar/components/traybar/x11_monitor.go` with stub methods `OwnSystemTray() error`, `ReleaseSystemTray() error`, `IsOwned() bool`.
    - VERIFY: Run `go test -v -run TestX11MonitorLifecycleImplementsInterface ./internal/bar/components/traybar/`. Expected: test passes (interface satisfied).

6.  **Test X11Monitor OwnSystemTray selects and claims the system tray**
    - TEST: Write a failing test at `internal/bar/components/traybar/x11_monitor_test.go`. Add `TestX11MonitorOwnSystemTray` that creates `X11Monitor`, calls `OwnSystemTray()`, and verifies `IsOwned()` returns true. Use an integration test tag.
    - CODE: Implement `OwnSystemTray()` in `X11Monitor` at `internal/bar/components/traybar/x11_monitor.go` to select the `_NET_SYSTEM_TRAY_S0` X11 atom and claim ownership.
    - VERIFY: Run `go test -v -tags integration -run TestX11MonitorOwnSystemTray ./internal/bar/components/traybar/`. Expected: test passes.

7.  **Test X11Monitor ReleaseSystemTray releases the system tray**
    - TEST: Write a failing test at `internal/bar/components/traybar/x11_monitor_test.go`. Add `TestX11MonitorReleaseSystemTray` that owns then releases, verifying `IsOwned()` returns false after release.
    - CODE: Implement `ReleaseSystemTray()` in `X11Monitor` at `internal/bar/components/traybar/x11_monitor.go` to release the X11 selection and clean up resources.
    - VERIFY: Run `go test -v -tags integration -run TestX11MonitorReleaseSystemTray ./internal/bar/components/traybar/`. Expected: test passes.

### Phase 4: Traybar Component Lifecycle Integration

8.  **Test Traybar component calls OwnSystemTray on start**
    - TEST: Write a failing test at `internal/bar/components/traybar/traybar_test.go`. Add `TestTraybarStartClaimsOwnership` that creates a Traybar with a mock `MonitorLifecycle`, calls `Start()`, and verifies the mock’s `OwnSystemTray()` was called.
    - CODE: Modify `Traybar` struct at `internal/bar/components/traybar/traybar.go` to accept a `MonitorLifecycle` via constructor injection. Update `Start()` to call `monitor.OwnSystemTray()`.
    - VERIFY: Run `go test -v -run TestTraybarStartClaimsOwnership ./internal/bar/components/traybar/`. Expected: test passes.

9.  **Test Traybar component calls ReleaseSystemTray on stop**
    - TEST: Write a failing test at `internal/bar/components/traybar/traybar_test.go`. Add `TestTraybarStopReleasesOwnership` that starts a Traybar with mock monitor, then calls `Stop()`, and verifies `ReleaseSystemTray()` was called.
    - CODE: Update `Stop()` in `Traybar` at `internal/bar/components/traybar/traybar.go` to call `monitor.ReleaseSystemTray()`.
    - VERIFY: Run `go test -v -run TestTraybarStopReleasesOwnership ./internal/bar/components/traybar/`. Expected: test passes.

### Phase 5: Multi-Monitor Primary Detection

10. **Test primary monitor detection helper**
    - TEST: Write a failing test at `internal/bar/components/traybar/monitor_detect_test.go`. Add `TestIsPrimaryMonitor` that verifies `IsPrimaryMonitor(xineramaScreen)` returns true only for the screen with `X:0, Y:0`.
    - CODE: Create `IsPrimaryMonitor(screen *XineramaScreen) bool` at `internal/bar/components/traybar/monitor_detect.go`. Compare X and Y to 0.
    - VERIFY: Run `go test -v -run TestIsPrimaryMonitor ./internal/bar/components/traybar/`. Expected: test passes.

11. **Test X11Monitor verifies primary monitor before claiming tray**
    - TEST: Write a failing test at `internal/bar/components/traybar/x11_monitor_test.go`. Add `TestX11MonitorOnlyClaimsOnPrimary` that sets up X11Monitor on a non-primary monitor, calls `OwnSystemTray()`, and expects an error or no-op (IsOwned remains false).
    - CODE: Update `OwnSystemTray()` in `X11Monitor` at `internal/bar/components/traybar/x11_monitor.go` to query Xinerama/RandR, detect the primary monitor, and only claim ownership if the current display is primary.
    - VERIFY: Run `go test -v -tags integration -run TestX11MonitorOnlyClaimsOnPrimary ./internal/bar/components/traybar/`. Expected: test passes.

12. **Test Traybar renders only on primary monitor**
    - TEST: Write a failing test at `internal/bar/components/traybar/traybar_test.go`. Add `TestTraybarRendersOnlyOnPrimary` that calls `Render()` with a mock driver, and verifies the render output only shows traybar content when the monitor context indicates primary.
    - CODE: Update `Render()` in `Traybar` at `internal/bar/components/traybar/traybar.go` to query `monitor.IsOwned()` before rendering content; skip rendering if not owned (non-primary).
    - VERIFY: Run `go test -v -run TestTraybarRendersOnlyOnPrimary ./internal/bar/components/traybar/`. Expected: test passes.

### Phase 6: Runtime Rebuild Path Fix

13. **Test that rebuilding the bar maintains traybar ownership**
    - TEST: Write a failing test at `internal/bar/components/traybar/traybar_test.go`. Add `TestTraybarOwnershipSurvivesRebuild` that starts Traybar (claims ownership), simulates a bar rebuild (calls `RenderRoot` equivalent), and verifies `IsOwned()` is still true and `OwnSystemTray()` was called exactly once.
    - CODE: Update `Traybar` at `internal/bar/components/traybar/traybar.go` to guard against re-claiming ownership if already owned (`if !monitor.IsOwned() { monitor.OwnSystemTray() }`).
    - VERIFY: Run `go test -v -run TestTraybarOwnershipSurvivesRebuild ./internal/bar/components/traybar/`. Expected: test passes.

14. **Test that stopping all bars releases tray ownership**
    - TEST: Write a failing test at `internal/bar/components/traybar/traybar_test.go`. Add `TestTraybarReleasesOnFinalStop` that starts multiple traybar instances (sharing a single monitor), stops all of them, and verifies `ReleaseSystemTray()` was called and `IsOwned()` is false.
    - CODE: Update `Stop()` in `Traybar` at `internal/bar/components/traybar/traybar.go` to call `monitor.ReleaseSystemTray()` only when the last instance using the monitor stops. Add reference counting to the monitor or Traybar.
    - VERIFY: Run `go test -v -run TestTraybarReleasesOnFinalStop ./internal/bar/components/traybar/`. Expected: test passes.

### Phase 7: Integration & Wiring

15. **Wire X11Monitor into the bar runtime startup**
    - TEST: Write a failing test at `internal/bar/runtime_test.go`. Add `TestRuntimeWiresX11Monitor` that creates a `Bar`, starts it, and verifies the Traybar module has an `X11Monitor` injected (via interface assertion on `MonitorLifecycle`).
    - CODE: Update `New()` in `internal/bar/runtime.go` to create an `X11Monitor`, pass it to the Traybar component constructor during module registration.
    - VERIFY: Run `go test -v -run TestRuntimeWiresX11Monitor ./internal/bar/`. Expected: test passes.

16. **Verify full lifecycle: start, rebuild, remove all bars, restart**
    - TEST: Write a failing test at `test/integration/traybar_lifecycle_test.go`. Add `TestTraybarFullLifecycle` (tagged integration) that starts the bar, triggers a rebuild, removes all bars, verifies other traybar instances can claim ownership, then restarts and verifies ownership again.
    - CODE: Ensure all previous steps wire together correctly. No new code if prior steps complete.
    - VERIFY: Run `go test -v -tags integration -run TestTraybarFullLifecycle ./test/integration/`. Expected: all lifecycle transitions pass.

---

# Original Plan

- traybar component is only working when bar start
- later, when i remove all the process bars, still no able to see the traybar again. look like some way is no release the traybar from the x11 and because this no other bar can get this
- in some situation, it's possible to have multiple monitor, so traybar component need to smart enought to render just for primiary monitor, the responsibility is for traybar
-
