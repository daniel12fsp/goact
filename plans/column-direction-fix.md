# Column Direction Fix — Handoff Plan

## Status: Complete ✅

Verified with `UNIT_TIMEOUT=1m INTEGRATION_TIMEOUT=1m ./scripts/verify.sh` (unit + integration) — all checks passed.

## What's been done

### 1. Flex engine fix (`toolkit/flex/types.go`) ✅
- **`computeItemSize`**: swapped `parentW`/`parentH` for Column direction so main axis = `parentH` (vertical), cross axis = `parentW` (horizontal)
- **`computeColumnItemSize`**: now applies `flex-grow`/`flex-shrink` on the main axis (height for columns)

### 2. Flex tests (`toolkit/flex/flex_test.go`) ✅
- Fixed `TestColumnDirection` assertion: W=150→50 (parentW, not parentH)
- Added `TestColumnStretchWidthUsesParentWidthNotParentHeight`
- Added `TestColumnFlexGrowAppliedToHeight`
- Added `TestColumnFlexShrinkAppliedToHeight`

### 3. FlattenRenderTree — NOT changed ✅
- `toolkit/ui/render.go`: **reverted to original** (no layout container preservation)
- All FlattenRenderTree tests back to original expectations

### 4. Layout units — NOT changed ✅
- `toolkit/ui/layout_units.go`: **reverted to original** (no wrapper walking, no preserved container handling)

### 5. Fallback flex layout (`toolkit/ui/framework_runtime.go`) ⚠️
- Added `computeFallbackFlexLayout` function that is called when `ComputeTopLevelLayoutUnits` returns nil (e.g., when top-level child is Scrollable wrapping a Flex)
- Walks through non-flex wrappers to find the first flex container
- Computes layout using flex engine with correct column direction
- **Critical fix**: only sets `IntrinsicH = parentH` for Row layouts (not Column), otherwise items overflow on Y axis
- Container trees (inner flex) get `ContentHeight = parentH` in layout units so child components have adequate vertical space

### 6. WM mock race fix (`apps/bar/components/wm/wm_manager_test.go`) ✅
- Added `autoReply` map to `mockI3Conn`
- Modified `Write` to automatically echo replies when commands are written
- Added `addReplyLocked` helper and `msgTypeFromHeader` function
- Eliminates race between `readerLoop` consuming pre-populated data and `sendCommand` registering pending request

### 7. Integration tests (`toolkit/ui/layout_test.go`) ✅
- 9 column direction integration tests through `ComputeLayout`

## Verification

Ran:
```bash
UNIT_TIMEOUT=1m INTEGRATION_TIMEOUT=1m ./scripts/verify.sh
```
Result: PASS

## Key files changed (git status)

```
modified:   apps/bar/components/wm/wm_manager_test.go
modified:   toolkit/flex/flex_test.go
modified:   toolkit/flex/types.go
modified:   toolkit/ui/framework_runtime.go
modified:   toolkit/ui/layout_test.go
```

## If integration tests fail

### If demo automation tests fail:
Check `regions` count in debug output. Should be > 1 (Button + Input + Dropdown). If still 1:
1. Add debug log in `computeFallbackFlexLayout` after `flex.Compute` to see rects
2. Check that `buildFallbackFlexItems` produces correct IntrinsicH values
3. Verify that `buildFallbackLayoutUnits` sets `contentH = parentH` for container trees (line with `trees[i].Root.Type == components.RenderNodeContainer`)

### If bar visual regression fails:
Check that `ComputeTopLevelLayoutUnits` returns non-nil (bar has Flex directly under Window, no wrapper). The fallback should NOT be used for bar. If it is:
- Check that `ComputeTopLevelLayoutUnits` still returns proper layout units
- Bar should have `tree_count:2` in debug output (not 1)

### If WM tests fail (timeout):
The mock auto-reply might have issues with specific message types. Check:
- `addReply` now registers `autoReply[msgType]` AND adds to readBuf
- `Write` checks `autoReply` and echoes reply
- Message type extraction uses `msgTypeFromHeader` which parses i3 IPC format
