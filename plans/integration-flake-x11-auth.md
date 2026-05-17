# Integration Test Flakiness: X11 Auth Refusal

## Symptom

`./scripts/verify.sh` reports 57 findings and integration failure ~40% of runs.
All 57 "issues" are test `t.Logf` lines containing `.go:NN:` patterns extracted by the
verifier's go-test-json parser — they're informational, not real failures.
The real failure is 3 tests dying with:

```
XGB: conn.go:69: Could not get authority info: EOF
XGB: conn.go:70: Trying connection without authority info...
x protocol authentication refused: Authorization required, but no authorization protocol specified
```

## Failing Tests (always fail together, always late in run order)

| Test | File |
|------|------|
| `TestDemo_KeyPress_BubblesToWindowAndCloses` | `test/integration/demo_keypress_bubble_integration_test.go:19` |
| `TestDemo_KeyPress_BubblesThroughFocusedComponent` | `test/integration/demo_keypress_bubble_integration_test.go:65` |
| `TestTraybar_X11Protocol_DockRequestRendersIcon` | `test/integration/traybar_protocol_integration_test.go:23` |

All 3 call `xgb.NewConnDisplay("")` (directly or via `apputil.NewFrameworkRuntime` →
`displayer.NewBackend("x11")` → `x11.backend.Init()`).

## Investigation So Far

1. **Verify passes on some runs, fails on others** — confirmed flaky (~3/8 run sample failed).
2. **Individual test runs always pass** — all 3 pass when run alone or together in isolation.
3. **Explicit display numbers (`xvfb-run -n`) pass** — 3/3 runs passed with `-n 201/202/203`
   vs. `-a` which failed 2/5 times.
4. **Clean git state** — no uncommitted changes.
5. **No `t.Parallel()`** in integration tests — sequential execution.
6. **All tests properly `defer Close()` their backends** — no X11 connection leak.
7. **Xauthority file exists and is correct** — verified `$XAUTHORITY` set by xvfb-run.
8. **Host machine runs real X11** — `~/.Xauthority` has a cookie for the real display.
   Possible interference: xgb may read `~/.Xauthority` instead of `$XAUTHORITY` under
   certain conditions.

## Hypotheses (ordered by likelihood)

### 1. `xvfb-run -a` display collision (MOST LIKELY)
`-a` picks the next available display number automatically. Multiple runs or leftover
Xvfb instances from aborted tests could pick the same number. The `-a` logic checks
lock files but may race with concurrent instances or stale lock files from earlier runs
sharing the same PID namespace.

**Fix**: Use deterministic display numbers in verify.sh (e.g. `:99` or `xvfb-run -n 99`)
instead of `-a`. The verify script already uses `-a`; just change it.

### 2. xgb reads wrong Xauthority file
xgb's `getAuth` (`conn.go:69`) may ignore `$XAUTHORITY` and read `$HOME/.Xauthority`
under certain conditions. The real display's cookie won't work for the Xvfb display.

**Fix**: In `x11.backend.Init()`, before `xgb.NewConnDisplay("")`, verify `$XAUTHORITY`
is set and readable, or pass the display explicitly.

### 3. X connection limit exhaustion
Xvfb default max clients is 256, but each `NewConnDisplay` + `realX11Conn` opens
exactly one client. By test 8-10 (failing tests), at most ~12 connections have been
opened (all previous tests closed theirs). Shouldn't hit limits.

**Fix**: If confirmed, `x11.backend.Init()` could reuse connections instead of opening
new ones per test (not worth the complexity).

## Recommended Fix

**Change verify.sh to use `-n 99` instead of `-a`:**

In `verify/phases.go` or wherever the integration test command is built,
replace `xvfb-run -a` with `xvfb-run -n 99` (or auto-select a free number
and log it).

Alternative: keep `-a` but add `--auto-servernum` or kill stale Xvfb instances first.

## Verification

```bash
# Run integration 5x and confirm 0 failures:
for i in 1 2 3 4 5; do
  echo "=== run $i ==="
  xvfb-run -n 99 -s '-screen 0 1920x1080x24' \
    go test -race -count=1 -tags integration -timeout 2m ./test/integration/...
done
```

## Files to Change

- `verify/phases.go` — change `xvfb-run -a` to `xvfb-run -n 99` in integration task
  command construction (or equivalent location).

## Status

- [x] Fix applied
- [x] Verified 5/5 runs pass
- [x] `./scripts/verify.sh` passes clean (0 issues, 0 findings)
