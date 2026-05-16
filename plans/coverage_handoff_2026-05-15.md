# Test Coverage Handoff Plan

**Created:** 2026-05-15 session
**Overall state:** ~90%+ across all modules except `demo/components` (0%) and `verify` core (62%)

## What Was Done

### Phase 1 Complete (Easy Wins)

| Package | Before | After | Tests Added |
|---------|--------|-------|-------------|
| `bar/components/shared` | 98.6% | 100% | `safecast_test.go` — overflow/success paths for all 4 safe-cast functions |
| `bar/components/testing` | 88.2% | ~94% | AssertType/Render success paths (failure paths require `*testing.T` — left for later) |
| `toolkit/automation` | 38.1% | 89.6% | dispatchAction (all types incl. error paths), dispatchStepAction, dispatchKeyPress, dispatchTyping, execKeyPress, Unwrap, runAction missing branches, execAssert all variants, LoadStepsFile valid/invalid/missing, validateSetState/Dispatch/KeyPress/Wait, locator nil-guard branches |
| `toolkit/dsl` | 75.4% | 100% | `keyevent_test.go` — StopPropagation/PropagationStopped |

## What Remains (Ordered by Impact)

### 1. `demo/components/suggest_input.go` — All 0% (~15 fns)

**File:** `apps/demo/components/suggest_input.go`
**Test file:** `apps/demo/components/suggest_input_test.go` (does not exist — create it)
**Difficulty:** Easy. Pure Go, no platform deps. Needs `mock flux.Store` + `mock fuzzy.Matcher`.

**Functions to test:**
- `CityListComponent.{ID, Start, Stop, HandleEvent, GetState, SetState}` — 5 trivial one-liners
- `CityListComponent.readQuery()` — 3 paths (no component map, no component in map, value not string)
- `CityListComponent.Render(ctx)` — 3 paths (empty query → all cities sorted, query with matches, no matches → empty children)
- `buildMultiSpanHighlight(text, spans)` — 5+ paths (single span, multiple spans, span at start, span at end, empty spans, overlapping spans)
- `inputCooldown.{handle, flushIfReady}` — 4 paths (never called, before wait, after wait, zero time)
- `SuggestInputDemo(items, store, onSelect)` — returns non-nil dsl.Element with Input + Module children

**Mock strategy:** Create a minimal `flux.Store` with preset state data. Use real `fuzzy.Matcher` with `fuzzy.New(0.1)` and a test dataset.

### 2. `verify/` — Core runner/phases/exec/verifier (~20 fns at 0%)

**Files:** `verify/{phases,runner,exec,verifier,main}.go`
**Test file:** `verify/verify_test.go` (exists, has config/phases/shell-join tests)

**Priority by file:**

#### 2a. `verify/phases.go` (easiest, pure data construction)
- Test each `phase*()` function: verify correct Name, task count, task Step names
- Test `buildPhases` with default config → 7 phases
- Test `normalizeAllowList` whitespace trimming
- Test `collectRegistered`, `disableUnlisted`
- Test `filterPhases` with `failOnUnregisteredStep=false` path

#### 2b. `verify/exec.go` (subprocess, integration-ish)
- `runCommand` — test with `echo hello` (success), empty argv (error), disallowed binary (error), context cancellation
- `newAllowedCmd` — test all whitelisted binaries (go, gofmt, golangci-lint, xvfb-run), test disallowed

#### 2c. `verify/runner.go` (core execution, needs mock Parser)
- Mock `parsers.Parser` interface for `parseTask`
- Test `runPhases`: all-pass, fatal-error stops early
- Test `runPhase`: parallel mode, sequential mode, disabled tasks skipped
- Test `runTask`: success, exec error, parse error, fail-on-findings, missing parser
- Test `taskPaths` dir-creation errors (use unwritable `logRoot`)
- Test `parseTask` nil parser, rerun commands
- Test `writeParsedJSON` success
- Test `terminateProcessGroup` (may need pid of a child process)
- Test `exitCodeFromErr` with exec.ExitError

#### 2d. `verify/verifier.go` (orchestration)
- Test `verifier.run`: all-pass (mock phases), buildPhases error path, failed task path
- Test `verifier.printFailure`: output format verification

#### 2e. `verify/config.go` remaining edge cases
- `envString`: empty-after-trim → default
- `envInt`: empty string → default
- `envBool`: empty string → default, case variants not tested
- `envDuration`: empty string → default, parse error → error

### 3. `verify/parsers/` — Small edge cases (6 fns below 100%)

**Files:** `verify/parsers/{boundary,build,coverage,gofmt,test}.go`
**Test file:** `verify/parsers/` (existing test files)

- `boundary.Parse`: forbidden import NOT found path
- `build.Parse`: parseBuildLine malformed output paths  
- `coverage.Parse`: below-threshold reporting
- `gofmt.Parse`: output without issues
- `test.Parse`: scanGoTestEvents edge cases, extractGoFileLoc non-matching lines

### 4. `verify/report/` — 2 fns below 100%

- `GroupFindingsByFile`: nil/empty input, duplicate files
- `GroupedByFileJSON`: marshal error path (hard to induce)

### 5. Toolkit scattered 0% functions (platform-dependent or hard)

These are mostly X11/windowing functions that require a display server. They can ONLY be tested via integration tests with Xvfb or by abstracting behind mock interfaces.

| Function | File | Notes |
|----------|------|-------|
| `NewRealX11Conn` + all X11Conn methods | `toolkit/displayer/x11/x11conn.go` | 30+ methods at 0%. These are thin wrappers around xgb. Would need mock X11Conn interface or integration tests. |
| `safeLenToUint16` | `toolkit/displayer/x11/main.go` | Simple conversion, add standalone test |
| `safeIntToUint16` | `toolkit/displayer/x11/main.go` | Edge case path |
| `safeIntToInt16` | `toolkit/displayer/x11/main.go` | Edge case path |
| `safeIntToUint32` | `toolkit/displayer/x11/tray/tray.go` | Edge case path |
| `safeIntToInt16` | `toolkit/displayer/x11/tray/tray.go` | Edge case path |
| `Trigger` (container, dropdown, input, search, text_button) | `toolkit/ui/components/` | These are no-op Trigger methods — trivial tests |
| `ComponentNodeTree` (app) | `toolkit/ui/components/app.go` | 0% — returns nil |
| `findNodeByComponentID` | `toolkit/ui/framework_runtime.go` | Complex recursive search, requires full UI tree setup |
| `buildFallbackFlexItems`, `buildFallbackLayoutUnits` | `toolkit/ui/framework_runtime.go` | Fallback layout path, requires specific runtime state |
| `HandleKey` | `toolkit/ui/framework_runtime.go` | 0% — forwards to event handler |
| `composeDeadKey` | `toolkit/ui/components/input.go` | Dead key composition |
| `stripDiacriticForFuzzyMatch` | `toolkit/ui/components/dropdown.go` | Unicode diacritic stripping |
| `NewWindowID`, `CreateWindow` | `toolkit/ui/renderer_xconn.go` | X11-specific, requires display |

### 6. `cmd` packages (main functions) — All 0%

**Strategy:** Extract core logic into testable functions, test those. Can't test `func main()` directly.

- `apps/bar/cmd/main.go` — `parseFlags`, `createBarInstances`, `collectModuleNames`, `setupSignalHandler`, `cleanupStaleResources`
- `apps/demo/cmd/main.go` — `mainErr`, `mainCode`
- `apps/search_tower/cmd/main.go` — `launchCommand`, `loadHistory`, `saveHistory`

### 7. Remaining toolkit edge cases (near 100%)

| Function | File | Gap |
|----------|------|-----|
| `toolkit/render/canvas_renderer.go` | `clampedCopySize`, `copySingleRow`, `drawPlaceholderLabel` | 5-20% each |
| `toolkit/ui/framework_runtime.go` | `closeLogError`, `applyFluxActionSetState`, `applyFluxActionTypeText`, `blurIfNotInput`, `computeFallbackFlexLayout`, `findWrappedFlex`, `settleErrIfTimedOut` | Various gaps |
| `toolkit/ui/renderer.go` | `NewRenderer`, `Render`, `renderBounds` | Small gaps |
| `toolkit/runtime/runtime.go` | `RuntimeRoot`, `FluxStore`, `ComponentNodeTree`, `IsCanceled`, `Stop`, `Render` | Mix of getters and runtime loop |
| `toolkit/flex/debug_test2.go` | `TestAlignDebugWithLines` | This is a test file itself — just need to make it an actual test function |

### 8. `bar/` remaining small gaps

| Function | File |
|----------|------|
| `disk.readDiskUsageImpl` | `bar/components/disk/metrics.go` |
| `cpu.parseCPUStat` | `bar/components/cpu/metrics.go` |
| `ram.readMemInfoImpl` | `bar/components/ram/metrics.go` |
| `shared.getPulseAudioVolume/MicLevel` | `bar/components/shared/audio.go` |
| `shared.getALSAPulseVolume/MicLevel` | `bar/components/shared/audio.go` |
| `traybar.tryEnsureTrayHost` | `bar/components/traybar/traybar.component.go` |
| `traybar.SetIconSize/Spacing` | `bar/components/traybar/traybar.component.go` |
| `traybar.createAndAcquireTrayHost` | `bar/components/traybar/traybar.component.go` |
| `traybar.errorOutput` | `bar/components/traybar/traybar.component.go` |
| `tray_process.PositionRelativeTo` | `bar/components/traybar/tray_process.go` |
| `tray_process.calculateTrayPosition` | `bar/components/traybar/tray_process.go` |
| `tray_process.SendBarWindow` | `bar/components/traybar/tray_process.go` |
| `tray_process.safeUint16/32/Int16/...` | `bar/components/traybar/tray_process.go` |
| `wm_i3.handleReaderError/readMessage/writeMessage` | `bar/components/wm/wm_i3.go` |
| `workspace.renderWorkspaceItems/cleanupStaleButtons/watchEvents` | `bar/components/workspace/workspace.component.go` |
| `bar/instance_lock.*` | `bar/instance_lock.go` |
| `bar/runtime.*` | `bar/runtime.go` |

## Execution Order (Next Session)

### Day 1 — Highest ROI (likely +300 stmts)

1. **demo/components** — Write `suggest_input_test.go`. Highest impact, easiest. ~80 stmts.
2. **verify/phases.go** — Test all phase constructors. Pure data. ~40 stmts.
3. **verify/config.go** — Edge cases for envString/Int/Bool/Duration. ~5 stmts.
4. **verify/exec.go** — runCommand + newAllowedCmd. ~20 stmts.
5. **Toolkit Trigger methods** — One-liner tests for container, dropdown, input, search, text_button. ~10 stmts.

### Day 2 — verify/runner (complex, ~100 stmts)

6. **verify/runner.go** — Mock `parsers.Parser`, test runPhases/runPhase/runTask/parseTask/writeParsedJSON.
7. **verify/verifier.go** — Test verifier.run and printFailure.
8. **verify/parsers** — Remaining edge cases in boundary/build/coverage/gofmt/test.
9. **verify/report** — GroupFindingsByFile edge cases.

### Day 3 — cmd packages + bar gaps (~80 stmts)

10. **apps/demo/cmd** — Extract and test mainErr/mainCode.
11. **apps/search_tower/cmd** — Extract and test launchCommand/loadHistory/saveHistory.
12. **apps/bar/cmd** — Extract and test parseFlags/createBarInstances/etc.
13. **bar remaining small gaps** — safecast in tray_process, metrics edge cases, instance_lock.

### Day 4 — Toolkit platform-dependent + edge cases (~100 stmts)

14. **toolkit/displayer/x11** — safeLenToUint16, safeIntToUint16, safeIntToInt16 edge cases.
15. **toolkit/ui/components** — stripDiacriticForFuzzyMatch, composeDeadKey, ComponentNodeTree.
16. **toolkit/ui/framework_runtime.go** — findNodeByComponentID, buildFallbackFlexItems/LayoutUnits, HandleKey.
17. **toolkit/render** — clampedCopySize, copySingleRow, drawPlaceholderLabel edge cases.

## Verification Commands

After each batch, run:

```bash
# Per-module coverage checks
go test -count=1 -coverprofile=/tmp/cov_t.out ./toolkit/... 2>&1 | grep -E "coverage:|FAIL"
go tool cover -func=/tmp/cov_t.out | grep -v '100.0%'

go test -count=1 -coverprofile=/tmp/cov_v.out . ./verify/... ./apps/apputil/... 2>&1 | grep -E "coverage:|FAIL"
go tool cover -func=/tmp/cov_v.out | grep -v '100.0%'

go test -count=1 -coverprofile=/tmp/cov_b.out ./apps/bar/... 2>&1 | grep -E "coverage:|FAIL"
go tool cover -func=/tmp/cov_b.out | grep -v '100.0%'

go test -count=1 -coverprofile=/tmp/cov_d.out ./apps/demo/... 2>&1 | grep -E "coverage:|FAIL"
go tool cover -func=/tmp/cov_d.out | grep -v '100.0%'

go test -count=1 -coverprofile=/tmp/cov_s.out ./apps/search_tower/... 2>&1 | grep -E "coverage:|FAIL"
go tool cover -func=/tmp/cov_s.out | grep -v '100.0%'

# Uncovered exact lines:
grep ' 0$' /tmp/cov_*.out | grep -v ' 0 0$'

# Full verification
./scripts/verify.sh
```

## Files Created This Session

| File | Purpose |
|------|---------|
| `apps/bar/components/shared/safecast_test.go` | SafeUint16/32/Int16/Uint64FromInt64 tests |
| `apps/bar/components/testing/mock_host_test.go` | Extended with AssertType/AssertRender tests |
| `toolkit/automation/executor_test.go` | Extended with 25+ new test functions |
| `toolkit/automation/steps_test.go` | Extended with LoadStepsFile + validator tests |
| `toolkit/automation/locator_test.go` | Extended with nil-receiver/empty-input tests |
| `toolkit/dsl/keyevent_test.go` | StopPropagation/PropagationStopped tests |

## Known Issues / Gotchas

1. **External test files in `bar/components/testing/`**: Adding new `_test.go` files to this package causes "found packages module and module_test" error. Workaround: append tests to existing `mock_host_test.go`.
2. **AssertType/AssertRender failure paths**: These take `*testing.T` (not `testing.TB`) and call `t.Fatalf()` which terminates the goroutine. Failure path coverage requires goroutine-based test pattern.
3. **X11 functions**: All `x11conn.go` functions require a real X11 display or Xvfb. These are integration-test territory. Don't try to unit-test them.
4. **cmd packages**: Cannot test `func main()` directly. Must extract logic into return-value functions. Currently all at 0%.
5. **`apps/apputil` setup failure**: The `./apps/apputil/...` test target fails at setup. Needs investigation — possibly missing build tags or import cycle.
