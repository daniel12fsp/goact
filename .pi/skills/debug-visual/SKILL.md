---
name: debug-visual
description: Debug visual, adapter, or runtime-path failures by validating expected code branches with logs/probes until the divergent path is isolated and fixed.
---

# Debug by Code-Path Validation

Use this when behavior differs across adapters/run modes, UI is blank/invisible, or expected code appears not to run.

Goal: prove the exact branch/layer where reality diverges from the expected path, then make the smallest fix and verify behavior.

## Core Rules

- Do not guess-fix first. Prove the failing branch or layer before editing behavior.
- Use existing logs/tests first. Add only the smallest missing probe at the first unproven assumption.
- Validate one branch at a time: entry, inputs, chosen path, skipped path reason, error, output.
- Read only relevant failed logs. Do not dump broad traces unless the narrow probe is insufficient.
- Prefer deterministic tests/headless runs before live adapters when they exercise the same shared path.
- If one adapter passes and another fails, treat shared upstream output as a contract and isolate the first adapter-specific divergence.

## Diagnostic Loop

Repeat until root cause is proven:

1. Observe the failure using the cheapest reliable command/test **with the user's exact input files/arguments**. Never substitute different test data without confirming the failure reproduces.
2. State one code-path assumption: "expected branch X runs with input Y and emits Z."
3. Check existing logs for proof.
4. If missing, add a tiny gated probe at that branch.
5. Run the narrowest command that reaches it.
6. Read only the relevant output.
7. If the assumption holds, move downstream. If it fails, move upstream or inspect the skipped branch reason.
8. Fix only after the divergent branch/layer is proven.

## Intermediate Output Validation

When a pipeline transforms data through multiple stages (diff → chunk detection → selection → merge → recompute), validate each intermediate output against the user's expectations BEFORE concluding downstream logic is correct.

Common traps:
- User says "two chunks" but chunk detection produces one (check merging constants, context padding).
- User says "click does nothing" but the event dispatches correctly and the merge is a no-op (check chunk selection state, buffer content).
- A unit test passes with synthetic data but fails with the user's real files (different line counts, spacing, edge cases).

For each pipeline stage, probe compact facts:
```text
DIAG layer=detect_chunks event=exit runs=N chunks=M
DIAG layer=merge event=enter chunk_idx=N changed_lines=[...] dst_len=N
DIAG layer=merge event=exit chunks_after=M buffer_len=N
```

Validate that the user's stated expectation matches the internal state. A claim of "two chunks" means `len(GetChunks()) == 2`. If it's 1, the problem is in chunk detection, not the merge action.

## Config/Constant Checklist

Before deep-diving into logic, check configuration constants that affect grouping/merging/threshold behavior:
- Chunk detection: `mergeGap`, `chunkContextLines` — do they merge runs the user expects to be separate?
- Diff engine: `Context` lines — does padding cause distinct hunks to overlap?
- Adapter: key mappings, modifier handling, event buffer sizes.

A wrong constant produces correct-looking code with wrong behavior.

## Log Policy

Errors:
- Log all real errors unconditionally.
- Include operation, adapter/run mode, key input, and error value.

Branch probes:
- Keep probes gated by diagnostics/debug config/env unless they are permanent error logs.
- Use compact, grep-able messages.
- Do not log full objects by default. Log IDs/counts/sizes/state names only.

Recommended format:

```text
DIAG layer=<layer> adapter=<adapter> branch=<branch> event=<enter|skip|exit|error> reason=<reason> key=<value>
```

Examples:

```text
DIAG layer=raster adapter=x11 branch=text event=enter ops=42
DIAG layer=raster adapter=x11 branch=text event=skip reason=no-font-provider
DIAG layer=layout adapter=headless branch=node-size event=exit w=960 h=32
```

## Adapter Divergence Rule

When the same scenario works in one adapter/run mode but fails in another:

1. Prove both receive the same semantic input at the boundary before divergence.
2. Compare compact facts, not huge dumps: tree count, layout rects, op count/kinds, style IDs, clip count, font family/size, output pixel/sample count.
3. If shared facts match, debug only the failing adapter-specific code path.
4. If facts differ before the adapter boundary, debug the shared pipeline upstream.

Visual example:

```text
Render tree -> layout -> draw ops -> adapter rasterizer -> pixels/window
```

If headless renders correctly but X11 is blank, assume render tree/layout/draw ops are likely valid. Prove X11 receives equivalent ops, then validate X11-specific branches: font provider, style/font resolution, clip stack, paint order, glyph/pixel write, window capture.

## Input Event Debugging

### Event Lifecycle Map

For any keyboard/input bug, trace the full path and place probes at every dispatch boundary:

```text
Platform adapter -> normalize -> typed payload -> pipeline.Process -> dispatch boundary
  -> handleKeyDown (modifier tracking, focus check, shortcut check, dispatch)
  -> Dispatcher.DispatchKey -> Target.HandleEvent -> handler code
```

Place a probe at **each** of these points before diving deep into any one layer. The failure may be at a boundary you're skipping over.

### Silent Drop Pattern

The most dangerous bugs are **silent event drops**: a guard returns `false` or `return` with no log, no error, no crash. The event vanishes. Always probe these first:

```go
if focused == nil {
    // SILENT DROP — add a probe here FIRST.
    fmt.Fprintf(os.Stderr, "[pipeline] handleKeyDown DROP no focused target\n")
    return false
}
```

Common silent-drop points in a UI framework:
- `handleKeyDown` → `focused == nil` return false
- `DispatchKey` → `focused == nil` return
- `handleKey` → type assertion fails, return
- `handleKey` → modifier check fails, falls through switch
- Any `if !ok { return }` on event data type assertions

### Focus Is State

Keyboard input depends on **focus state** as much as event data. Always verify focus at each dispatch point:

```text
DIAG layer=pipeline branch=key-dispatch event=enter key=z focused=<id> focus-nil=<bool>
```

Focus can be lost through multiple independent mechanisms:
- **Platform blur**: X11 FocusOut → pipeline clears focus (even briefly from WM)
- **Click blur**: clicking non-focusable, non-action regions
- **Auto-focus expiry**: auto-focus only fires once, never re-applies
- **Disappearance**: target removed from tree
- **Platform focus cycles**: window loses/regains focus, saved target not restored

Each of these uses different code paths. Probe each independently.

### Multi-Layer Interaction

When multiple systems interact (platform focus + intra-app focus + auto-focus + click-to-focus), debug their interaction boundaries, not each system in isolation. A unit test for each system may pass while their combined behavior is broken.

Example: this bug session had 5 independent bugs across 4 layers:
1. Undo stack missing (app layer)
2. Auto-focus not requested (render layer)
3. Layout ignored AutoFocus nodes (layout layer)
4. Click cleared focus (pipeline layer)
5. Platform focus cycle killed focus permanently (FocusManager + pipeline interaction)

Each fix was individually correct. The user kept reporting failure because bugs 4 and 5 were invisible to unit tests — they only manifested in the real app with real X11 event ordering.

### Event Ordering Within a Tick

In a frame loop, `Process(events)` runs **before** `processFrame` (render+layout+UpdateTree) within the same tick. Platform events (FocusIn/FocusOut) can arrive in Poll() before the first render frame. This means:

- `PlatformFocus` may run before auto-focus has had a chance to execute
- `PlatformBlur` may save `nil` if focus was never set
- Click events may hit before UpdateTree has registered the auto-focus target

Probe the relative ordering: log which events arrive in each Poll() batch, and whether auto-focus has executed yet.

### Probe Placement Strategy

1. **First**: place probes at every dispatch boundary (event enters/exits pipeline, dispatcher, target)
2. **Second**: probe state that dispatch depends on (focus, modifier state, target identity)
3. **Third**: probe the handler code itself
4. **Last**: probe downstream logic (undo stack, recompute, render)

Going deep before proving the dispatch path is the #1 cause of wasted debugging rounds.

## Stop Conditions

Before fixing:
- You have log/test evidence for the first wrong branch, skipped branch, missing error, or bad adapter boundary value.
- **If the user reports a runtime failure and your tests pass, you have not proven the fix.** Tests hand-craft event sequences; the real app may have different ordering. Always verify with the user's exact command before claiming completion.

After fixing:
- Passing tests/output are the final acceptance gate.
- Diagnostic evidence does not need to be included in the final report unless needed to explain the fix.

## Cleanup

- Remove temporary probes after the fix.
- Keep only useful gated diagnostics and mandatory error logs.
- Keep diagnostics cheap when disabled.
- Add/adjust regression tests when the bug can recur through a stable path.
- **Regression tests should reproduce the exact failure scenario**, not just the isolated component. If the bug was "Ctrl+Z doesn't work after clicking an arrow," the test must simulate clicking an arrow then pressing Ctrl+Z through the pipeline.
