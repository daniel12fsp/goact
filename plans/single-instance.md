# Plan: Single-Instance Enforcement — Exit 1 + Log

## Goal

When a second `my_bar` process is launched while an instance is already running, the new process must:
1. Log a clear message: **"only one instance of my_bar can run"**
2. Exit with code **1** immediately

## Current State

The mechanism already exists and works correctly:

- **File:** `apps/bar/instance_lock.go` — `AcquireInstanceLock("my_bar")` uses `flock` (advisory file lock) to detect a running instance.
- **File:** `apps/bar/cmd/main.go` — calls `AcquireInstanceLock`, logs on failure, and calls `os.Exit(1)`.

### Current log output (needs consolidation):

```go
log.Error("startup: another my_bar instance is running", "error", err)
log.Error("startup: refusing to run second instance; stop existing my_bar first")
os.Exit(1)
```

Two separate structured log entries with slightly awkward wording. The user wants a single, clear message.

## What Changes

### 1. Consolidate log to a single `slog.Error` call

**File:** `apps/bar/cmd/main.go` (lines ~62–69)

Change the two `log.Error` calls into one:

```go
instanceLock, err := barpkg.AcquireInstanceLock("my_bar")
if err != nil {
    log.Error("only one instance of my_bar can run")
    os.Exit(1)
}
```

This:
- Uses the exact phrasing the user requested
- Single log line, no `"error"` key needed (the fact of logging at error level is enough)
- Exit code 1 is already present — no change needed

### 2. (Optional) Clean up unused `ErrInstanceAlreadyRunning` sentinel

**File:** `apps/bar/instance_lock.go`

The sentinel `var ErrInstanceAlreadyRunning = errors.New("instance already running")` is wrapped inside the error from `AcquireInstanceLock` but after this change the caller no longer inspects it. Consider:
- **Keep it** — still useful for tests (`TestAcquireInstanceLockBlocksSecondAcquire` checks `errors.Is(err, ErrInstanceAlreadyRunning)`)
- **No action needed** — tests still rely on it; keep as-is.

## Files Touched

| File | Change |
|------|--------|
| `apps/bar/cmd/main.go` | Replace two `log.Error` calls with one: `log.Error("only one instance of my_bar can run")` |

## Verification

```bash
# Build
go build ./apps/bar/cmd/

# Test existing instance lock tests still pass
go test ./apps/bar/ -run TestAcquireInstanceLock -v

# Manual test: launch bar, then try launching a second one
./bar &
sleep 1
./bar  # should log "only one instance of my_bar can run" and exit 1
echo $?  # should print 1
```

## Risk

**Low.** Only changes the log string; zero behavioral changes. The `flock` mechanism, stale lock cleanup, and exit code are untouched.
