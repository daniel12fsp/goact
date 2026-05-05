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
- **Verification (Hard Stop):** No task is complete until verification passes.

## Test & Verify Policy

- **Validation:** Run `./scripts/verify.sh` (includes `golangci-lint` and `go test`).
- **Assertion Changes:** Explain _why_ a test assertion is wrong before modifying it.
- **Requirement:** Final response must state: `Verification: PASS (Exit 0)`.

```bash
./scripts/verify.sh
```
