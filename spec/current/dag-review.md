# DAG Review: GUI Input Features

## Context

Implementation DAG derived from `./spec/2026-05-31-gui-input-features-spec.md` and 10 resolved design decisions (D001–D010).

## Decision Log

| ID   | Decision                                                    |
| ---- | ----------------------------------------------------------- |
| D001 | Cursor position: rune offset everywhere                     |
| D002 | input.State: hard break, remove old signal-based state      |
| D003 | Conditional style priority: error > focused > hover > base  |
| D004 | CursorShape: shared `toolkit/cursor/` package               |
| D005 | No separate EventDragStart event type                       |
| D006 | HitRegion: typed fields (TabIndex, ScrollAxis, CursorShape) |
| D007 | Keysym mapping in X11 adapter, not core                     |
| D008 | Clipboard interface unchanged                               |
| D009 | ScrollAxis enum: Vertical, Horizontal, Both                 |
| D010 | Validation: per-keystroke (no blur-only mode)               |

## Mermaid DAG

```mermaid
graph TD
  %% Phase 1: Foundation - no deps
  TASK-001["TASK-001<br/>Move CursorShape to toolkit/cursor/"]
  TASK-002["TASK-002<br/>Add core event types"]
  TASK-003["TASK-003<br/>Controlled input.State migration"]

  %% Phase 2: Core pipeline state
  TASK-004["TASK-004<br/>Pipeline: MouseState + hover tracking"]
  TASK-005["TASK-005<br/>Pipeline: ModifierState + key event modifiers"]
  TASK-006["TASK-006<br/>Pipeline: Drag capture"]

  %% Phase 3: Keysym + extended editing
  TASK-007["TASK-007<br/>adapter/keysym package"]
  TASK-008["TASK-008<br/>ApplyEvent: extended editing keys"]
  TASK-009["TASK-009<br/>ApplyEvent: selection + word nav"]

  %% Phase 4: HitRegion + DSL extensions
  TASK-010["TASK-010<br/>HitRegion + RenderNode new fields"]
  TASK-011["TASK-011<br/>DSL: new options"]

  %% Phase 5: Pipeline integration
  TASK-012["TASK-012<br/>Pipeline: Tab navigation"]
  TASK-013["TASK-013<br/>Pipeline: shortcut dispatch"]
  TASK-014["TASK-014<br/>Pipeline: scroll routing"]
  TASK-015["TASK-015<br/>Pipeline: context menu + auto-focus"]

  %% Phase 6: Clipboard
  TASK-016["TASK-016<br/>Clipboard: Ctrl+C/V/X"]
  TASK-017["TASK-017<br/>X11 clipboard protocol + async chan"]

  %% Phase 7: Validation + disabled
  TASK-018["TASK-018<br/>Validation hook + error style"]
  TASK-019["TASK-019<br/>Disabled + read-only states"]

  %% Phase 8: Rendering
  TASK-020["TASK-020<br/>Renderer: cursor/selection/placeholder"]
  TASK-021["TASK-021<br/>Renderer: conditional styles + cursor blink"]

  %% Phase 9: Focus management
  TASK-022["TASK-022<br/>FocusManager: Push/Pop + auto-focus wiring"]

  %% Phase 10: IME
  TASK-023["TASK-023<br/>IME composition event types + routing"]

  %% Phase 11: TestKit
  TASK-024["TASK-024<br/>Testkit: event injection API"]
  TASK-025["TASK-025<br/>Testkit: InputSequence builder"]

  %% Phase 12: Migration
  TASK-026["TASK-026<br/>Migrate sample_input.go + bar app"]

  %% Phase 13: Integration tests
  TASK-027["TASK-027<br/>Input integration tests"]

  %% Edges
  TASK-001 --> TASK-003
  TASK-001 --> TASK-010
  TASK-002 --> TASK-004
  TASK-002 --> TASK-005
  TASK-002 --> TASK-006
  TASK-002 --> TASK-014
  TASK-002 --> TASK-015
  TASK-002 --> TASK-023
  TASK-003 --> TASK-008
  TASK-003 --> TASK-009
  TASK-003 --> TASK-011
  TASK-003 --> TASK-026
  TASK-004 --> TASK-006
  TASK-004 --> TASK-011
  TASK-005 --> TASK-007
  TASK-005 --> TASK-009
  TASK-007 --> TASK-008
  TASK-007 --> TASK-013
  TASK-010 --> TASK-012
  TASK-010 --> TASK-013
  TASK-010 --> TASK-014
  TASK-010 --> TASK-015
  TASK-010 --> TASK-020
  TASK-010 --> TASK-021
  TASK-011 --> TASK-012
  TASK-011 --> TASK-013
  TASK-011 --> TASK-014
  TASK-011 --> TASK-015
  TASK-011 --> TASK-018
  TASK-011 --> TASK-019
  TASK-011 --> TASK-020
  TASK-011 --> TASK-021
  TASK-011 --> TASK-022
  TASK-016 --> TASK-017
  TASK-018 --> TASK-021
  TASK-024 --> TASK-025
  TASK-024 --> TASK-027
  TASK-025 --> TASK-027
```

## Task Summary

| Task     | Title                                                           | Deps                         | Phase          |
| -------- | --------------------------------------------------------------- | ---------------------------- | -------------- |
| TASK-001 | Move CursorShape to shared package                              | none                         | Foundation     |
| TASK-002 | Add core event types (hover, drag, contextmenu, composition)    | none                         | Foundation     |
| TASK-003 | Controlled input.State migration                                | TASK-001                     | Foundation     |
| TASK-004 | Pipeline: MouseState + hover tracking                           | TASK-002                     | Pipeline state |
| TASK-005 | Pipeline: ModifierState + key event modifiers                   | TASK-002                     | Pipeline state |
| TASK-006 | Pipeline: Drag capture                                          | TASK-002, TASK-004           | Pipeline state |
| TASK-007 | adapter/keysym package                                          | TASK-005                     | Keysym         |
| TASK-008 | ApplyEvent: extended editing keys (Delete, Home, End, etc.)     | TASK-003, TASK-007           | Editing        |
| TASK-009 | ApplyEvent: selection + word navigation                         | TASK-003, TASK-005           | Editing        |
| TASK-010 | HitRegion + RenderNode new fields                               | TASK-001                     | Data shape     |
| TASK-011 | DSL: new options (WithHover, WithFocusedStyle, etc.)            | TASK-003                     | DSL            |
| TASK-012 | Pipeline: Tab navigation                                        | TASK-010, TASK-011           | Integration    |
| TASK-013 | Pipeline: shortcut dispatch                                     | TASK-007, TASK-010, TASK-011 | Integration    |
| TASK-014 | Pipeline: scroll routing                                        | TASK-002, TASK-010, TASK-011 | Integration    |
| TASK-015 | Pipeline: context menu + auto-focus                             | TASK-002, TASK-010, TASK-011 | Integration    |
| TASK-016 | Clipboard: Ctrl+C/V/X in default handler                        | TASK-009, TASK-013           | Clipboard      |
| TASK-017 | X11 clipboard protocol + async event chan on Driver             | TASK-016                     | Clipboard      |
| TASK-018 | Validation hook + error style wiring                            | TASK-011                     | Validation     |
| TASK-019 | Disabled + read-only states                                     | TASK-011                     | States         |
| TASK-020 | Renderer: cursor/selection/placeholder drawing                  | TASK-010, TASK-011           | Rendering      |
| TASK-021 | Renderer: conditional styles (focus/hover/error) + cursor blink | TASK-010, TASK-011, TASK-018 | Rendering      |
| TASK-022 | FocusManager: Push/Pop + auto-focus wiring                      | TASK-011                     | Focus          |
| TASK-023 | IME composition event types + routing                           | TASK-002                     | IME            |
| TASK-024 | Testkit: event injection API                                    | none                         | TestKit        |
| TASK-025 | Testkit: InputSequence builder                                  | TASK-024                     | TestKit        |
| TASK-026 | Migrate sample_input.go + bar app to new API                    | TASK-003, TASK-011           | Migration      |
| TASK-027 | Input integration tests (full pipeline scenarios)               | TASK-024, TASK-025           | Tests          |

## Validation Checklist

- [x] No circular dependencies
- [x] First tasks (TASK-001, TASK-002, TASK-024) have no dependencies
- [x] Every node has a stable ID
- [ ] Every spec requirement maps to at least one task (verified in JSONL phase)
- [x] Every task has at least one verification path (go test ./...)
- [x] Architecture boundaries respected: adapter/keysym separate from core, rendering separate
- [x] Platform behavior uses adapters (keysym in adapter, clipboard in adapter)
- [x] Tests use fake adapters (testkit injection, existing seam pattern)
- [x] Performance constraints: hit-test reuse, O(n log n) Tab sort on keypress only

## Open Questions

None.

---

**Approval:**

1. approved
2. request_changes
3. has_questions

```

```
