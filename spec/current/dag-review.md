# DAG Review — Go Run Apps Runtime

## Context

This file contains the proposed implementation DAG generated from `./spec/2026-05-27-go-run-apps-spec.md` and the confirmed decision log.

Baseline and planning constraints:

- Source spec: `./spec/2026-05-27-go-run-apps-spec.md`.
- Current planning artifacts remain under `./spec/current/`.
- This phase generates only `./spec/current/dag-review.md`; JSONL artifacts are not regenerated until approval.
- Go package layout must keep contracts in `core`, platform behavior in `adapter`, rendering contracts in `render`, rendering implementations in `renderer`, reusable headless logic in `headless`, and deterministic fixtures in `testkit`.
- `apps/bar` and `apps/sample` must become `package main` command directories.
- App-specific reusable code stays below app subpackages such as `apps/bar/app` and `apps/sample/app`; shared non-UI code goes to responsibility-specific toolkit packages, not `apps/shared`.
- `go test ./...`, `go run ./apps/bar`, and `go run ./apps/sample` are final validation targets.

Decision log applied:

- D001: App-specific reusable code stays under app subpackages such as `apps/bar/app`; shared code goes outside `apps/*`.
- D002: X11 integration tests fail when neither usable `DISPLAY` nor Xvfb is available.
- D003: Default app commands run interactively until a normalized close source occurs.
- D004: X11 first milestone may present a placeholder visible frame; headless must render the real app tree.
- D005: `--headless --snapshot` generates PNG file output.
- D006: `--headless --snapshot` writes deterministic PNG to `./snapshot-<app>.png`.
- D007: Percentage sizes use integer floor division, then clamp final minimum to `1px`.
- D008: Use `github.com/BurntSushi/xgb` as the pure Go X11 backend.
- D009: Snapshot PNG overwrites existing `./snapshot-<app>.png`.
- D010: Include a later DAG task that makes `--snapshot` work in X11 mode after X11 rendering is capable.
- D011: In X11 mode, `--snapshot` captures one PNG to `./snapshot-<app>.png`, overwrites existing file, then exits after cleanup.
- D012: `--diagnostics` writes stable JSON Lines to stdout; errors go to stderr.
- D013: Default sizes are bar `100% × 32px`, sample `640px × 480px`, and sample should be centered on the display.
- D014: Sample centering applies only to X11 window placement; headless snapshots use size only.
- D015: Bar X11 placement is bottom-left of selected display/work-area with width `100%` and height `32px`.
- D016: Use primary/default X11 screen/work-area only; no multi-monitor selection.
- D017: X11 real app-tree rendering must land before X11 snapshot; X11 snapshot captures the rendered app frame, not placeholder.
- D018: X11 percentage sizes and placement use primary/default screen size, not EWMH work-area.
- D019: Shared non-UI app support goes into responsibility-specific packages, not `apps/shared`.
- D020: X11 real app-tree rendering uses the same draw operations as headless with a minimal X11 raster path for current bar/sample primitives.
- D021: Snapshot tests must run commands from a temporary working directory and assert `snapshot-<app>.png` there.
- D022: Existing `./spec/current/dag-review.md` may be overwritten for this active planning run; JSONL files remain untouched until DAG approval.

## Mermaid DAG

```mermaid
graph TD
  TASK-001["TASK-001: Define launch, lifecycle, size, and diagnostics contracts"]
  TASK-002["TASK-002: Define render frame and draw operation contracts"]
  TASK-003["TASK-003: Add deterministic testkit fakes and harness primitives"]
  TASK-004["TASK-004: Implement size expression resolution and CLI validation"]
  TASK-005["TASK-005: Extract reusable bar and sample app subpackages"]
  TASK-006["TASK-006: Implement shared runner lifecycle and dirty frame loop"]
  TASK-007["TASK-007: Implement headless driver lifecycle parity"]
  TASK-008["TASK-008: Implement headless renderer real app-tree PNG snapshots"]
  TASK-009["TASK-009: Convert app command directories to main-only wiring"]
  TASK-010["TASK-010: Wire headless command snapshot PNG behavior"]
  TASK-011["TASK-011: Add diagnostics JSONL output and frame budget signals"]
  TASK-012["TASK-012: Add Xvfb harness and X11 environment policy"]
  TASK-013["TASK-013: Implement xgb X11 driver window lifecycle and geometry"]
  TASK-014["TASK-014: Implement X11 placeholder renderer and lifecycle smoke"]
  TASK-015["TASK-015: Wire default X11 interactive commands"]
  TASK-016["TASK-016: Implement minimal X11 real app-tree raster path"]
  TASK-017["TASK-017: Implement X11 snapshot PNG capture"]
  TASK-018["TASK-018: Add final integration, boundary, and performance validation"]

  TASK-001 --> TASK-004
  TASK-001 --> TASK-006
  TASK-001 --> TASK-007
  TASK-001 --> TASK-012
  TASK-001 --> TASK-013

  TASK-002 --> TASK-005
  TASK-002 --> TASK-008
  TASK-002 --> TASK-014

  TASK-003 --> TASK-006
  TASK-003 --> TASK-007
  TASK-003 --> TASK-008
  TASK-003 --> TASK-012

  TASK-004 --> TASK-009
  TASK-004 --> TASK-013

  TASK-005 --> TASK-008
  TASK-005 --> TASK-009
  TASK-005 --> TASK-016

  TASK-006 --> TASK-010
  TASK-006 --> TASK-011
  TASK-006 --> TASK-015

  TASK-007 --> TASK-010
  TASK-008 --> TASK-010
  TASK-009 --> TASK-010
  TASK-009 --> TASK-015
  TASK-010 --> TASK-011

  TASK-012 --> TASK-013
  TASK-013 --> TASK-014
  TASK-014 --> TASK-015
  TASK-015 --> TASK-016
  TASK-016 --> TASK-017

  TASK-011 --> TASK-018
  TASK-017 --> TASK-018
```

## Task Coverage Summary

| Task | Primary requirement coverage |
|---|---|
| TASK-001 | REQ-004, REQ-005, REQ-013, REQ-014, REQ-015, REQ-018, REQ-019, REQ-020, REQ-021, REQ-023 |
| TASK-002 | REQ-008, REQ-012, REQ-026, REQ-027 |
| TASK-003 | REQ-006, REQ-007, REQ-016, REQ-017, REQ-024 |
| TASK-004 | REQ-019, REQ-020, REQ-021, REQ-022; D007 |
| TASK-005 | REQ-001, REQ-002, REQ-003, REQ-026; D001, D019 |
| TASK-006 | REQ-004, REQ-005, REQ-013, REQ-014, REQ-015, REQ-018, REQ-023 |
| TASK-007 | REQ-006, REQ-007, REQ-017 |
| TASK-008 | REQ-006, REQ-008, REQ-012, REQ-026; D005, D006, D009 |
| TASK-009 | REQ-001, REQ-002, REQ-003, REQ-009, REQ-022; D013 |
| TASK-010 | REQ-006, REQ-008, REQ-016, REQ-022, REQ-026; D005, D006, D009, D021 |
| TASK-011 | REQ-013, REQ-014, REQ-015, REQ-022; D012 |
| TASK-012 | REQ-016, REQ-024; D002 |
| TASK-013 | REQ-009, REQ-010, REQ-011, REQ-019, REQ-020, REQ-023, REQ-025; D008, D013-D018 |
| TASK-014 | REQ-011, REQ-012, REQ-027; D004 |
| TASK-015 | REQ-003, REQ-009, REQ-011, REQ-022, REQ-023; D003 |
| TASK-016 | REQ-011, REQ-012, REQ-026; D017, D020 |
| TASK-017 | REQ-012, REQ-022, REQ-026; D010, D011, D017 |
| TASK-018 | REQ-001 through REQ-027 final coverage, import boundaries, command smoke tests, deterministic tests, X11/Xvfb policy, performance diagnostics |

## Architecture Validation Notes

- Core contracts are introduced before adapters and renderers.
- Rendering contracts are separated into `render`; implementations land under `renderer/headless` and `renderer/x11`.
- Platform behavior is injected through `adapter/headless` and `adapter/x11`.
- Headless tests use deterministic testkit clocks, schedulers, drivers, and renderers.
- Command packages are migrated after contracts and reusable app packages exist, reducing package-mix breakage.
- X11 snapshot is intentionally after real X11 app-tree rendering, so it cannot bless placeholder output.
- Snapshot command tests use temporary working directories to avoid dirtying the repository root.

## Validation Checklist

- [ ] No circular dependencies.
- [ ] First task has no dependencies.
- [ ] Every Mermaid node has a stable task ID.
- [ ] Every requirement maps to at least one task.
- [ ] Every task has at least one verification path.
- [ ] Architecture boundaries are respected.
- [ ] Rendering is separate from headless/core logic.
- [ ] Platform behavior uses adapters.
- [ ] Tests use fake adapters where applicable.
- [ ] Performance constraints are represented.
- [ ] `apps/bar` and `apps/sample` end as `package main` command directories only.
- [ ] App-specific reusable code is below app subpackages, not mixed into command package roots.
- [ ] X11 uses `github.com/BurntSushi/xgb` in the normal runnable path.
- [ ] Headless snapshots write deterministic PNG files under a temporary working directory during tests.
- [ ] X11 snapshot depends on real X11 app-tree rendering, not placeholder rendering.

## Open Questions

None.

---

## Dag review

**1)** approved  
**2)** request_changes  
**3)** has_questions
