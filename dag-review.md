# DAG Review

## Context

This file supersedes the previous DAG review. The implementation goal is:

1. Core/runtime foundation.
2. Headless flex layout foundation.
3. Automation foundation.
4. `apps/sample` containing `SampleCount` and `SampleInput`.
5. `apps/bar` containing CPU, Volume, and Datetime segments arranged through flex.

The DAG keeps app work dependent on the runtime and flex features it proves. It excludes X11 sub-windows, `toolkit/ui/renderer`, OS service readers, pixels/screenshots, and renderer-specific duplicate flex codepaths from v0.

## Confirmed Decisions

- D001: Use locked `toolkit/...` package map.
- D002: `go.mod` module path is `toolkit` at project root.
- D003: Scope starts with v0 foundation, extended to final app targets.
- D004: Use root-level package directories so imports are `toolkit/core`, `toolkit/component`, etc.
- D005: Use `component.NewSignal[T](initial).Named("name")`.
- D006: Unmount order: mark unmounted -> cancel ctx -> close signals -> `WillUnmount` -> wait workers.
- D007: Reuse `*render.RenderNode` for element and render trees; components may return Row/Col.
- D008: `Component.Render` returns `(*render.RenderNode, error)`.
- D009: `InternalRender` wraps returned node as `RenderTree.Root`; nil means no visible output.
- D010: Layout constructors return `*render.RenderNode` and accept `*render.RenderNode` children.
- D011: Raw `RenderNode` construction lint applies only to app/component packages; allowed in `dsl`, `render`, `layout`, `flex`, and tests.
- D012: V0 includes fake adapter/renderer plus terminal capability structs only; no real terminal I/O.
- D013: Import boundaries enforced with Go tests; no `golangci-lint` dependency for v0.
- D014: Add minimal benchmarks for no-op frame, signal Get/Set, dirty scheduling, and draw-op build.
- D015: Include skeleton contracts/fake-test hooks for all v0 traceability areas; no real platform implementations.
- D016: `Signal[T comparable]` for v0.
- D017: `Event` includes `Target`, convenience `Action`, `PreventDefault`, and `StopPropagation`.
- D018: V0 input includes `State`, `Props`, `Binding`, and pure `ApplyEvent` subset for text insertion/backspace/arrows.
- D019: V0 snapshots include focus, named signals, rendered input props, visible texts, draw ops, diagnostics; semantic tree hook skeletal.
- D020: Write `dag-review.md` at project root, then commit after showing the commit message and getting approval.
- D021: DAG stages are core/runtime foundation -> automation foundation -> count app -> bar app.
- D022: V0 bar implements CPU -> Volume -> Datetime only.
- D023: Bar services are headless contracts with fake service adapters; real OS readers deferred.
- D024: Final apps live under `apps/sample` and `apps/bar`.
- D025: `apps/sample` has one screen mounting `SampleCount` and `SampleInput`, with component unit tests and combined integration test.
- D026: Injected fake clock/scheduler drives polling; runtime enforces 30 Hz bar redraw cap.
- D027: App visuals are asserted through normalized `RenderNode`/`DrawOp` data including text/actions/colors/border/background/order.
- D028: Bar icons use SVG assets in v0.
- D029: Tasks create deterministic SVG assets under `apps/bar/assets/icons`.
- D030: SVG icons render as `KindImage` with `image.Props{Src, Alt}`; fake renderer uses deterministic fallback alt text.
- D031: `SampleCount` `+1`/`-1` colors are button background colors.
- D032: `SampleInput` uses component `OnEvent` for input/change handling, not `Binding.OnChange`.
- D033: Input binding updates first, then `EventChange`; `SampleInput.OnEvent` copies binding value into label signal.
- D034: CPU/Volume error state omits segment background and renders icon/default foreground plus red `ERR`.
- D035: Add deterministic unit tests for CPU, Volume, Datetime render states, plus one fake-runtime integration test for bar order `CPU -> Volume -> Datetime`.
- D036: Add headless flex v0 with RenderNode bridge; exclude X11/`toolkit/ui` renderer.
- D037: Layout containers are exposed through a flex package, not public `dsl.Row`/`dsl.Col`.
- D038: Public `toolkit/flex` exposes `Row`/`Col` RenderNode helpers; remove planned public `dsl.MountRow`/`dsl.MountCol`; headless algorithm stays in same public flex contract.
- D039: Public `toolkit/flex` exposes `Container`, `Item`, `Rect`, enums, `Compute`, options, and `Row`/`Col` RenderNode helpers.
- D040: Flex line spacing always uses `Gap`; `RowGap`/`ColumnGap` override only same-line item spacing.
- D041: Fully implement `AlignContent` cross-axis line distribution.
- D042: Flex `Item.Margin` and `Item.Padding` are parsed/stored but unused in v0 computation.
- D043: Bar uses one headless flex tree: outer `Row` with `JustifySpaceBetween`, inner `Row` CPU -> Volume -> Datetime; no renderer-specific two-pass path.
- D044: `AlignContent` modes are `Normal/FlexStart`, `Center`, `FlexEnd`, `SpaceBetween`, `SpaceAround`, `SpaceEvenly`, `Stretch`; apply only to wrapped multi-line layout with extra cross-axis space.

## Mermaid DAG

```mermaid
graph TD
  TASK-001["TASK-001: Initialize root Go module and package skeleton"]
  TASK-002["TASK-002: Define render, styles, image, and theme data contracts"]
  TASK-003["TASK-003: Define core contracts, events, diagnostics, scheduler, capabilities"]
  TASK-004["TASK-004: Implement signal package with comparable values and batching hooks"]
  TASK-005["TASK-005: Implement component contracts, props boxing, lifecycle, scope"]
  TASK-006["TASK-006: Implement public flex package data contracts and Compute algorithm"]
  TASK-007["TASK-007: Implement flex Row/Col RenderNode bridge and option mapping"]
  TASK-008["TASK-008: Implement DSL leaf constructors and style/action option validation"]
  TASK-009["TASK-009: Implement headless layout, hit regions, measurement cache, draw-op builder using flex"]
  TASK-010["TASK-010: Implement input State, Props, Binding, ApplyEvent subset, change flow"]
  TASK-011["TASK-011: Implement runtime frame scheduler, dirty tracking, backpressure, redraw caps"]
  TASK-012["TASK-012: Implement event routing, focus ownership, hit-test dispatch"]
  TASK-013["TASK-013: Implement automation foundation and testkit fake adapters/renderers"]
  TASK-014["TASK-014: Add plugin, resource, accessibility, and platform capability skeletons"]
  TASK-015["TASK-015: Add terminal/web/mobile capability profiles and fake proofs"]
  TASK-016["TASK-016: Add import-boundary tests, public doc checks, and contract examples"]
  TASK-017["TASK-017: Add v0 benchmarks and performance counter tests"]
  TASK-018["TASK-018: Implement apps/sample SampleCount with unit tests"]
  TASK-019["TASK-019: Implement apps/sample SampleInput and combined integration test"]
  TASK-020["TASK-020: Define headless bar service contracts, config, and fake services"]
  TASK-021["TASK-021: Add deterministic SVG icon assets and resource/image rendering test path"]
  TASK-022["TASK-022: Implement CPU bar segment with unit tests"]
  TASK-023["TASK-023: Implement Volume bar segment interactions and unit tests"]
  TASK-024["TASK-024: Implement Datetime bar segment with fake-clock unit tests"]
  TASK-025["TASK-025: Compose apps/bar flex tree CPU -> Volume -> Datetime with integration tests"]
  TASK-026["TASK-026: Add final app visual golden tests and traceability validation"]

  TASK-001 --> TASK-002
  TASK-001 --> TASK-003
  TASK-001 --> TASK-004
  TASK-001 --> TASK-006

  TASK-002 --> TASK-005
  TASK-003 --> TASK-005
  TASK-004 --> TASK-005

  TASK-006 --> TASK-007
  TASK-002 --> TASK-007

  TASK-002 --> TASK-008
  TASK-003 --> TASK-008
  TASK-010 --> TASK-008

  TASK-002 --> TASK-009
  TASK-003 --> TASK-009
  TASK-006 --> TASK-009
  TASK-007 --> TASK-009

  TASK-003 --> TASK-010
  TASK-004 --> TASK-010

  TASK-003 --> TASK-011
  TASK-004 --> TASK-011
  TASK-005 --> TASK-011

  TASK-005 --> TASK-012
  TASK-009 --> TASK-012
  TASK-010 --> TASK-012
  TASK-011 --> TASK-012

  TASK-009 --> TASK-013
  TASK-011 --> TASK-013
  TASK-012 --> TASK-013

  TASK-002 --> TASK-014
  TASK-003 --> TASK-014
  TASK-014 --> TASK-015
  TASK-013 --> TASK-015

  TASK-001 --> TASK-016
  TASK-003 --> TASK-016
  TASK-005 --> TASK-016
  TASK-013 --> TASK-016

  TASK-004 --> TASK-017
  TASK-006 --> TASK-017
  TASK-009 --> TASK-017
  TASK-011 --> TASK-017
  TASK-013 --> TASK-017

  TASK-007 --> TASK-018
  TASK-008 --> TASK-018
  TASK-011 --> TASK-018
  TASK-012 --> TASK-018
  TASK-013 --> TASK-018

  TASK-007 --> TASK-019
  TASK-008 --> TASK-019
  TASK-010 --> TASK-019
  TASK-012 --> TASK-019
  TASK-013 --> TASK-019
  TASK-018 --> TASK-019

  TASK-003 --> TASK-020
  TASK-004 --> TASK-020
  TASK-011 --> TASK-020
  TASK-013 --> TASK-020

  TASK-002 --> TASK-021
  TASK-014 --> TASK-021

  TASK-007 --> TASK-022
  TASK-008 --> TASK-022
  TASK-013 --> TASK-022
  TASK-020 --> TASK-022
  TASK-021 --> TASK-022

  TASK-007 --> TASK-023
  TASK-008 --> TASK-023
  TASK-012 --> TASK-023
  TASK-013 --> TASK-023
  TASK-020 --> TASK-023
  TASK-021 --> TASK-023

  TASK-007 --> TASK-024
  TASK-008 --> TASK-024
  TASK-013 --> TASK-024
  TASK-020 --> TASK-024

  TASK-015 --> TASK-025
  TASK-022 --> TASK-025
  TASK-023 --> TASK-025
  TASK-024 --> TASK-025

  TASK-017 --> TASK-026
  TASK-019 --> TASK-026
  TASK-025 --> TASK-026
```

## Dependency Rationale

- Flex is promoted to a foundation task before runtime layout and app tasks because both sample and bar visual layout depend on deterministic `flex.Compute` and `flex.Row`/`flex.Col` helpers.
- Core/runtime tasks still precede automation and apps because signals, events, input, focus, layout, styles, and scheduling must exist before product behavior can be validated.
- Automation foundation precedes app tasks so app behavior can be tested through fake drivers, snapshots, and normalized draw-op assertions instead of pixels or OS services.
- `apps/sample` proves direct signal state updates, button actions, input change flow, and app-level integration before the bar adds polling and service contracts.
- `apps/bar` depends on headless service contracts and fake services, not real `/proc/stat`, PulseAudio, PipeWire, X11, or wall-clock calls.
- Bar composition uses one headless flex tree, not a renderer-specific two-pass path.

## Task-to-Requirement Coverage Summary

| Task | Primary coverage |
| --- | --- |
| TASK-001 | Go module `toolkit`, root package layout, deterministic test baseline |
| TASK-002 | Pure render data, styles, image props, theme resolver contracts |
| TASK-003 | Core contracts only, events, scheduler, diagnostics, adapter/capability contracts |
| TASK-004 | Signal creation/read/write/close, comparable no-op writes, batching hooks |
| TASK-005 | Component identity, props boxing, lifecycle, unmount order, `InternalRender` single root |
| TASK-006 | `toolkit/flex` contracts, `Compute`, wrap, grow/shrink, justify, align, `AlignContent`, edge cases |
| TASK-007 | `flex.Row`/`flex.Col` RenderNode helpers, props/options bridge to flex items/containers |
| TASK-008 | DSL leaf constructors, style/action options, input/image/text/button/rect helpers |
| TASK-009 | Headless layout using flex, hit regions, measurement cache, deterministic draw ops |
| TASK-010 | Controlled input, binding snapshot/apply, key subset, `EventChange` after mutation |
| TASK-011 | Dirty tracking, no-op frames, backpressure, 60 FPS budget, 30 Hz bar cap support |
| TASK-012 | Event routing, focus, click/scroll/direct input routing, prevent/stop flags |
| TASK-013 | Automation snapshots, fake clock, fake adapter, fake renderer recorder, diagnostics |
| TASK-014 | Plugin/resource/accessibility/capability skeleton contracts |
| TASK-015 | Terminal capability limits and web/mobile readiness as explicit capability profiles |
| TASK-016 | Import-boundary enforcement and public API documentation/examples |
| TASK-017 | Benchmarks for no-op frame, signal Get/Set, dirty scheduling, flex compute, draw-op build |
| TASK-018 | `SampleCount`: red `+1`, blue `-1`, bordered label, unit-tested state updates |
| TASK-019 | `SampleInput`: text input, `OnEvent` listener, label mirror, integration test |
| TASK-020 | Bar service contracts/config/fakes for CPU, Volume, Datetime and polling intervals |
| TASK-021 | SVG asset files and image/render resource path proof |
| TASK-022 | CPU segment normal/error rendering, colors, no interactivity |
| TASK-023 | Volume normal/muted/error rendering, icon selection, click/scroll interactions |
| TASK-024 | Datetime rendering, format responsiveness, fake-clock polling |
| TASK-025 | Bar flex composition order `CPU -> Volume -> Datetime`, isolation, 30 Hz redraw cap |
| TASK-026 | Final app visual golden coverage and traceability validation |

## Compact Validation Checklist

- [x] No circular task dependencies.
- [x] First task has no dependencies.
- [x] Every Mermaid node has a stable task ID.
- [x] Flex algorithm is headless and platform-free.
- [x] Flex renderer-specific/X11 paths are excluded from v0.
- [x] `flex.Row`/`flex.Col` replace planned public `dsl.MountRow`/`dsl.MountCol`.
- [x] Every major runtime foundation requirement maps to at least one task.
- [x] Automation foundation is explicit before app implementation.
- [x] `SampleCount` and `SampleInput` are final app targets, not examples.
- [x] Bar app scope is explicit: CPU, Volume, Datetime only.
- [x] Bar OS dependencies are behind headless contracts and fake services.
- [x] SVG assets are generated deterministically inside the repo.
- [x] App visuals are validated through normalized render/draw-op data, not pixels.
- [x] Architecture boundaries are represented.
- [x] Rendering is separate from platform implementations.
- [x] Platform behavior uses adapters/fakes.
- [x] Tests use fake adapters where applicable.
- [x] Performance constraints are represented by counters and benchmarks.

## Open Questions

None.

---

Dag review

**1)** approved
**2)** request_changes
**3)** has_questions
