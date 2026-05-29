# DAG Review — CSS Flexbox Content-Box Compatibility Preview and X11 Pixel Parity

## Context

This file contains the proposed implementation DAG generated from `./spec/2026-05-28-css-flexbox-content-box-x11-parity-spec.md` and the confirmed decision log.

Baseline and planning constraints:

- Source spec: `./spec/2026-05-28-css-flexbox-content-box-x11-parity-spec.md`.
- Current planning artifacts live under `./spec/current/`.
- This phase generates only `./spec/current/dag-review.md`; JSONL artifacts are not regenerated until approval.
- Go package boundaries must keep contracts in responsibility-specific packages, rendering contracts separate from renderer implementations, platform behavior behind adapters, reusable headless logic in headless/testkit, and deterministic tests through fakes where practical.
- Full validation command is `go test ./...`; after X11 parity tasks land, full validation fails when X11/Xvfb is unavailable.
- The implementation claim is “CSS Flexbox content-box compatibility preview,” not full CSS Flexbox parity.

Decision log applied:

- D001: First fixture batch starts with canonical local scenarios only; WPT-derived fixtures expand later by property group after harness stability.
- D002: `manifest.json.tree` uses a minimal explicit JSON tree DSL with kind, container options, item options, style, text/image payload, and children.
- D003: Known-failure “failed differently” matching uses validator stage, fixture path, and declared behavior category, not exact error text.
- D004: Golden/X11 failure artifacts are written under `./testdata/artifacts/<fixture-id>/<renderer>/...` with gitignore protection.
- D005: Border-box follow-up is ignored for this spec; current work only rejects `box-sizing: border-box`.
- D006: `go test ./...` remains the required full validation command; machines without X11/Xvfb fail full validation after mandatory parity tests exist.
- D007: Existing `spec/current/*` planning artifacts may be overwritten for this active planning run.

## Mermaid DAG

```mermaid
graph TD
  TASK-001["TASK-001: Define CSS flex compatibility contracts and validation scaffolding"]
  TASK-002["TASK-002: Implement CSS string value parsers and aggregated errors"]
  TASK-003["TASK-003: Implement canonical fluent flex builder API"]
  TASK-004["TASK-004: Add deterministic intrinsic measurement contracts and bitmap metrics"]
  TASK-005["TASK-005: Implement source-order, order-modified layout metadata, and canonical rect rounding"]
  TASK-006["TASK-006: Implement content-box sizing, padding, border, margin, and basis resolution"]
  TASK-007["TASK-007: Implement core flex line layout for wrap, gap, grow, shrink, justify, and align"]
  TASK-008["TASK-008: Implement CSS order paint semantics in layout-to-draw-op flow"]
  TASK-009["TASK-009: Implement auto margins and baseline alignment"]
  TASK-010["TASK-010: Add compatibility manifest schema, JSON tree DSL, and fixture runner foundation"]
  TASK-011["TASK-011: Add canonical geometry fixtures for 2-column, 4x4 grid, and centering"]
  TASK-012["TASK-012: Add order, auto-margin, content-sized text, baseline, and known-failure fixtures"]
  TASK-013["TASK-013: Harden headless golden validation and artifact output"]
  TASK-014["TASK-014: Add X11-vs-headless primitive pixel parity harness"]
  TASK-015["TASK-015: Require X11 parity for every canonical flex compatibility fixture"]
  TASK-016["TASK-016: Migrate first-party apps and tests to the canonical fluent flex API"]
  TASK-017["TASK-017: Final compatibility report, docs, performance, and full-suite validation"]

  TASK-001 --> TASK-002
  TASK-001 --> TASK-004
  TASK-001 --> TASK-005
  TASK-002 --> TASK-003
  TASK-003 --> TASK-005
  TASK-004 --> TASK-006
  TASK-005 --> TASK-006
  TASK-006 --> TASK-007
  TASK-007 --> TASK-008
  TASK-007 --> TASK-009
  TASK-008 --> TASK-010
  TASK-009 --> TASK-010
  TASK-010 --> TASK-011
  TASK-011 --> TASK-012
  TASK-010 --> TASK-013
  TASK-011 --> TASK-013
  TASK-013 --> TASK-014
  TASK-014 --> TASK-015
  TASK-012 --> TASK-015
  TASK-003 --> TASK-016
  TASK-015 --> TASK-016
  TASK-016 --> TASK-017
```

## Task Coverage Summary

| Task | Primary coverage |
|---|---|
| TASK-001 | REQ-SCOPE-001, REQ-API-003, REQ-CSS-001, data contracts for CSS container/item/length, validation path model |
| TASK-002 | REQ-CSS-001, REQ-CSS-002, REQ-CSS-003, REQ-CSS-006, CSS option validation algorithm |
| TASK-003 | REQ-API-001, REQ-API-002, REQ-API-003, REQ-API-004, fluent builder finalization state machine |
| TASK-004 | REQ-CSS-009, REQ-CSS-010, REQ-FONT-001, measurement adapter contract |
| TASK-005 | REQ-CSS-007, REQ-GEOM-001, source-order preservation, order-modified metadata |
| TASK-006 | REQ-CSS-004, REQ-CSS-005, REQ-CSS-006, content-box sizing and basis resolution |
| TASK-007 | REQ-CSS-004, REQ-CSS-011, core supported flex placement for wrap/gap/grow/shrink/justify/align |
| TASK-008 | REQ-CSS-007, render/draw-op ordering without source tree mutation |
| TASK-009 | REQ-CSS-008, REQ-CSS-010, auto margin and baseline behavior |
| TASK-010 | REQ-FIXTURE-001, REQ-FIXTURE-002, REQ-FIXTURE-004, manifest validation and JSON tree DSL; D001-D003 |
| TASK-011 | REQ-FIXTURE-002, REQ-FIXTURE-003, REQ-GEOM-001, canonical local geometry scenarios |
| TASK-012 | REQ-FIXTURE-003, REQ-FIXTURE-004, REQ-FIXTURE-005, content/order/auto/baseline fixture coverage |
| TASK-013 | REQ-GOLDEN-001, REQ-GOLDEN-002, REQ-ARTIFACT-001, headless golden hardening; D004 |
| TASK-014 | REQ-X11-001, REQ-X11-002, REQ-X11-003, REQ-X11-004, primitive X11 parity harness |
| TASK-015 | REQ-X11-001, REQ-X11-002, REQ-FIXTURE-003, every canonical fixture requires X11 parity |
| TASK-016 | REQ-FIRSTPARTY-001, REQ-API-001, REQ-API-002, first-party migration |
| TASK-017 | REQ-SCOPE-001, all test requirements, performance constraints, final `go test ./...` validation; D006 |

## Package/Boundary Plan

| Area | Package target | Boundary rule |
|---|---|---|
| CSS value/config types | `flex` with small stable contracts; reusable neutral helpers may live in `core` only if they do not import UI/render packages | Do not put renderer/platform behavior in flex/core contracts. |
| Builder API | `flex` | Accept child wrappers, validate at `.Node()`, preserve source order. |
| Intrinsic measurement contract | `layout` or `core` contract with adapters from `testkit`/font/image as needed | Measurement must be injected and deterministic; no renderer dependency. |
| Layout algorithm | `flex` and `layout` integration | Compute geometry separately from drawing. |
| Draw order | `layout`/`render` contracts | Rendering remains separate from layout metadata. |
| Manifest runner and fixtures | `testkit` plus package-local tests under `flex`, `layout`, and renderer packages | Deterministic JSON fixture loading; no browser at runtime. |
| Headless golden comparison | `testkit` and `renderer/headless` helpers | Headless is canonical pixel reference. |
| X11 parity | `testkit`, `renderer/x11`, and Xvfb helpers | Platform behavior through adapter/test harness, not layout code. |
| First-party migration | `apps/sample`, `apps/bar` | Apps use canonical API; no old raw-node Row/Col usage. |

## Validation Checklist

- [x] No circular dependencies in the proposed DAG.
- [x] First task has no dependencies.
- [x] Every node has a stable ID.
- [x] Every requirement group maps to at least one task.
- [x] Every task has at least one verification path planned.
- [x] Architecture boundaries are represented.
- [x] Rendering is separate from layout/headless/core logic.
- [x] Platform behavior uses adapters/test harness seams.
- [x] Deterministic fixtures and fake/test adapters are represented.
- [x] Performance constraints are represented in final validation.
- [x] No JSONL artifacts generated before DAG approval.

## Open Questions

None.

---

Dag review

**1)** approved  
**2)** request_changes  
**3)** has_questions
