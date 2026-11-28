# UI Toolkit: Agent Context & Guardrails

## Architecture Overview

- **Core:** `./toolkit/` (Displayers, Flux, Layout, Automation). High stability, no external app imports.
- **Apps:** `./apps/` (Bar, SearchTower). Consumer layer.
- **Side-Effects:** Backend registration occurs via blank imports in `apputil`.

## Coding Laws (Guardrails)

- **Dependency Isolation:** `toolkit` MUST NOT import anything from `apps`.
- **Interface-First:** Always consume interfaces. Flag concrete cross-boundary imports as violations.
- **State Integrity:** Mutations ONLY via `flux.Store`. No direct member variable mutation for UI state.
- **Zero Global Runtime State:** Components MUST receive dependencies via constructors (DI). If a package-level variable influences runtime behavior, refactor to struct-held state injected at `New...(...)`.
- **Popup Input:** Regression tests must exercise backend pointer delivery, month navigation, and outside-click dismissal; visual popup rendering alone does not prove interactivity.
- **Launcher Refresh Input:** Regression tests must deliver native keyboard input after background discovery completes; blocking the scanner only tests responsiveness, not focus preservation.
- **Multi-Monitor Isolation:** Regression tests must render both bars after both runtimes are initialized and assert distinct per-output workspace labels, not just distinct component pointers.
- **Errors (Contextual Wrapping):** When returning an error, wrap it with package/component context: `fmt.Errorf("toolkit/<pkg>: %w", err)`. Avoid `errors.New` for non-sentinel failures.
- **Resource Management:**
  - Components using `shared.Poller` must call `.Stop()` in their `Stop()` method.
  - Pollers must use the provided `context.Context` to avoid orphaned goroutines.
- **Naming Conventions:**
  - Implementation: `*.component.go`
  - Interfaces: `*.interfaces.go`
  - Logic/Metrics: `metrics.go` or `tracker.go`
- **Performance (Mechanical Sympathy):** Prefer value types for small structs unless sharing/mutation requires pointers (reduce GC pressure).
- **Logging:** Use `toolkit/log`. All error paths must be logged with context; no silent failures.
- **Linting:** Fix all issues. `//nolint:` is forbidden.

## Boundary Guardrails

- **Validation Tool:** `depguard` via `golangci-lint`.
- **Failure Condition:** Any import from `bar`, `demo`, or `search_tower` within the `toolkit/` or `toolkit/apputil/` directories.
- **Refactoring Instruction:** Extract required logic into a shared interface in `toolkit/` and use Dependency Injection instead of a direct import.

## Recovery Protocol (SoC Violations)

If a Boundary Violation (e.g., Toolkit imports App) is detected:

1. **Identify the Data/Logic:** What specific struct/function is actually needed?
2. **Extract Interface:** Move the interface definition to `toolkit/` (or a dedicated `toolkit/interfaces/` package).
3. **Invert Dependency:** The `apps/*` package implements the interface; `toolkit/*` consumes it via DI.
4. **Delete Import + Re-Verify:** Remove the illegal import and re-run `./scripts/verify.sh`.

## Agent Operations

- **Feedback Loop:** If a pitfall recurs, append a 1-sentence bullet to "Coding Laws".
- **Concise Reporting:** When editing, report only: 1) Files changed, 2) Logic changed, 3) Verify result.
- **Verification (Hard Stop):** No task is complete until `./scripts/verify.sh` passes (exit 0).
- **Verify implementation:** `scripts/verify.sh` is a shim; behavior/output lives in Go under `./verify/`.
- **Verification Skip:** If no `*.go` or `*.mod` files changed, verify can be skipped for commit/planning.
- **Coverage Policy:** Total coverage ≥95%. Never decrease coverage. Any drop is a regression.

## Go Coverage: Verifying Uncovered Lines (Pitfall Prevention)

When improving test coverage toward 100%, the model frequently misidentifies uncovered
lines. Follow this workflow **strictly** to avoid wasted cycles.

### 1. Generate coverage profile (text-only, no HTML)

```bash
go test -count=1 -coverprofile=/tmp/cov.out ./the/package/...
```

Always use `-count=1` to bypass the test cache.

### 2. View per-function percentages

```bash
go tool cover -func=/tmp/cov.out | grep -v '100.0%'
```

This lists every function below 100% with its current line number — the single
source of truth for what remains uncovered.

### 3. Extract the exact uncovered line spans

```bash
grep ' 0$' /tmp/cov.out | grep -v ' 0 0$'
```

- Lines ending in `0` (third column) are uncovered **executable statements**.
- Lines ending in `0 0` are **non-executable** (closing braces, blank lines) — ignore them.
- Format: `file:startLine.startCol,endLine.endCol numStmts count`

### 4. Map spans to current source BEFORE writing tests

```bash
awk 'NR>=X && NR<=Y' path/to/file.go
```

**Critical rule:** After ANY edit to a source file, the coverage profile line numbers
are stale. Re-run step 1 before mapping again. Never assume line numbers from a
previous run are still valid.

### 5. Common false assumptions when reading coverage spans

- **bufio.Writer traps:** `w.Write(header)` and `w.Write(payload)` are buffered.
  Errors surface at `w.Flush()`, not at the individual `Write` calls. To test a
  `Write` error directly, shrink the buffer below the write size so the write
  bypasses the buffer (`bufio.NewWriterSize(w, smallerThanData)`).
- **Error wrapping can mask paths:** `fmt.Errorf("socket not found: %w", err)`
  makes the string **contain** "socket not found". If production code branches on
  `strings.Contains(err.Error(), "socket not found")`, a test that expects to hit
  a _different_ branch must ensure the error message does NOT contain that substring.
- **Goroutine reconnect races:** If `reconnect()` is called from both `readerLoop`
  (goroutine) and `sendCommand` (caller goroutine), the two can overwrite each
  other's connections, causing deadlocks in tests. Avoid starting `readerLoop`
  when testing retry paths that also call `reconnect`.
- **Test hits wrong error branch:** A test named `TestCoverageParseInvalidNumber`
  may pass because the regex never matches the input, so a *different* error
  returns ("failed to extract total coverage" instead of "parse total percent").
  Before adding an error-path test, verify the regex/guard actually lets the
  input reach the error you intend to trigger. Use `grep` on the regex and the
  input string to confirm a match.

### 6. Dead code, unreachable paths, and untestable functions

Before spending cycles writing tests for a 0-count span, classify it:

- **Dead code (stop — no test needed):**
  - Defensive empty-line checks AFTER `splitNonEmptyLines`: the split function
    already strips empties. Grep the source to confirm the guard is redundant, then
    leave uncovered.
  - Regex-precluded error paths: if a `regexp.MustCompile` only captures
    well-formed floats (`[0-9]+\.[0-9]+`), `strconv.ParseFloat` can never fail on
    the captured group. Check the regex character class before writing a
    "ParseFloat error" test.
  - Unreachable branches from hardcoded invariants: e.g. `runtime.NumCPU() >= 1`
    is always true, so `if jobs < 1` is dead.

- **Struct-impossible paths (stop — no test possible):**
  - `json.MarshalIndent` error on structs without `map[string]any` fields: no
    cycle possible, no marshal error possible. Only types with `Meta
    map[string]any` (like `ParsedResult`) can trigger marshal failures via cyclic
    maps.
  - `json.Encoder.Encode` error on `bytes.Buffer`: the writer never fails. The
    error branch exists for interface correctness but is unreachable without a
    mock writer.

- **Timing-dependent paths (investigate, then likely skip):**
  - `terminateProcessGroup` warn in `runCommand` timeout handler fires only when
    the process dies between context expiry and SIGTERM delivery — a
    sub-millisecond race. Unreliable to test.
  - `runTask`'s `if res.FatalErr != nil` check after `executeTaskCmd`: FatalErr
    is set only by raw-log write failures. `taskPaths` creates writable dirs;
    there is no reliable way to cause `WriteFile` to fail post-mkdir.

- **`main()` at 0% (accept):**
  - `main()` calls `os.Exit` and cannot be tested directly. Unless refactored
    into `run(args []string) int`, accept 0% coverage here. It typically
    dominates uncovered statements (~30 in this project).

- **Platform-dependent paths (classify as bonus):**
  - Tests that `t.Skip` on `/proc/...` paths don't contribute coverage. Mark
    these in comments and accept the gap on non-Linux CI.

- **Single-test coverage ≠ full-suite coverage:**
  - A function may show 100% in `-run TestX` but <100% in the full suite if
    other tests skip or the function is called through different callers that hit
    different branches. Always re-check full-suite coverage after adding tests.

### 7. Verify after each round of test additions

```bash
go test -count=1 -coverprofile=/tmp/cov.out ./the/package/...
go tool cover -func=/tmp/cov.out | grep -v '100.0%'
```

If the list shrinks, the new tests hit their targets. If not, re-map the
remaining spans against the **current** source (step 4).

## Verify Quality Gate

Exit codes: **0** = all checks passed. **1** = one or more failures.
Fails on first error, aborts remaining phases.

### Invocation

```bash
# Full run (coverage≥95% enforced):
UNIT_TIMEOUT=2m INTEGRATION_TIMEOUT=2m ./scripts/verify.sh 2>&1

# Disable coverage gate for quick iteration:
COVERAGE_THRESHOLD=0 UNIT_TIMEOUT=2m INTEGRATION_TIMEOUT=2m ./scripts/verify.sh 2>&1

# Rerun only failing step (step name printed on failure):
./scripts/verify.sh lint_toolkit
./scripts/verify.sh test_root
```

Full verification builds every module for X11 (default) and Wayland (`-tags wayland`). Apps with a `cmd` entry point also refresh `build/<app>` and `build/<app>-wayland`. Rerun module checks with `build_<module>` / `build_<module>_wayland`, or artifact builds with `binary_apps_<app>_x11` / `binary_apps_<app>_wayland`.

### Phases (execution order)

| Phase                | Step names                                                                                | Parallel        | Fail condition                       |
| -------------------- | ----------------------------------------------------------------------------------------- | --------------- | ------------------------------------ |
| **format+boundary**  | `gofmt`, `boundary`                                                                       | yes             | gofmt findings + boundary violations |
| **discovery-audit**  | `discovery_audit`                                                                         | no              | informational only                   |
| **lint**             | `lint_`, `lint_apps_bar`, `lint_apps_demo`, `lint_apps_search_tower`, `lint_toolkit`      | no (cache lock) | any lint issue                       |
| **build**            | `build_`, `build_apps_bar`, `build_apps_demo`, `build_apps_search_tower`, `build_toolkit` | yes             | compile errors                       |
| **clean-testcache**  | `clean_`, `clean_apps_bar`, `clean_apps_demo`, `clean_apps_search_tower`, `clean_toolkit` | yes             | —                                    |
| **unit-tests-root**  | `test_root`, `coverage_root`                                                              | no              | test failures + coverage <95%        |
| **unit-tests-other** | `test_apps_bar`, `test_apps_demo`, `test_apps_search_tower`, `test_toolkit`               | yes             | test failures                        |
| **integration**      | `integration`                                                                             | no              | xvfb integration test failures       |

### Lint Configuration (`.golangci.yml`)

Enabled linters: `errcheck`, `gosimple`, `govet`, `ineffassign`, `staticcheck`, `unused`, `revive`, `cyclop` (max 10), `goconst` (≥3 occurrences, min len 3), `bodyclose`, `gosec` (G104/G115 excluded), `unparam`, `copyloopvar`, `misspell`, `whitespace`, `nolintlint` (require explanation+specific), `prealloc`, `unconvert`, `dupl`, `depguard`.

`//nolint:` directives forbidden. All lint issues cause failure.

### Coverage Gate

- Root module (`./...`) uses `-coverpkg ./...` for cross-package coverage.
- Tested with `-race -json -count=1`. Profile at `/tmp/verify.cover.out`.
- Gate enforces `total ≥ COVERAGE_THRESHOLD%` (default 98%).
- Other modules (apps/\*, toolkit) run `-race -json -count=1` without coverage gate.
- Integration: `xvfb-run -a go test -race -json -count=1 -tags integration ./test/integration/...`

### Verify Output

- Default (compact; `VERIFY_VERBOSE=0|unset`):
  - Heartbeat: `[verify] RUN <step>`
  - Success: `[verify] PASS <step>` (coverage step: `[verify] PASS coverage_root <pct>%`)
  - Failure: `[verify] FAIL <step>` then up to 20 issue lines for the failed step (sorted file/line/col/kind/message; `... and N more issues` when truncated)
  - Final: `[verify] PASS` or `[verify] FAIL`
  - Failure guidance: `rerun to verify if the failing step is fixed with ./scripts/verify.sh <step>`
- Verbose (`VERIFY_VERBOSE=1`):
  - Status lines only, using absolute per-step raw-log path: `[verify] RUN|PASS|FAIL <abs .../raw/<step>.log>`
  - No issue lines
  - End includes: `[verify] logs: <abs log root>`

## Test & Verify Policy

- **Test execution flags (races/deadlocks):** For _any_ unit or integration `go test` command, include `-race -count=1 -timeout 1m`.
- **Validation:** `./scripts/verify.sh` (gofmt, boundary, lint, build, test, coverage gate, integration).
- **Rerun single step:** `./scripts/verify.sh <step_name>` (step names listed in Verify Quality Gate table above).
- **Format Enforcement Before Finish:** Run `gofmt -s -w .` before finishing work.
- **Assertion Changes:** Explain _why_ a test assertion is wrong before modifying it.
- **Requirement:** Final response must state: `Verification: PASS (Exit 0)`.

```bash
./scripts/verify.sh
```
