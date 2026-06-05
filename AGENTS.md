# Project Agent Instructions

## Architecture

- Define contracts in core.
- Inject platform implementations.
- Keep rendering separate.
- Use plugins for extension.
- Use adapters for platform behavior.
- Use headless packages for reusable logic.
- Test through fake adapters.

## Go Standards

- Project language: Go.
- Use Go idioms and standards.
- Keep code type safe.
- Do not add `//nolint:*`.
- Never change `.golangci.yml`.

## Performance

- Deterministic tests.
- 60 FPS minimum.
- 16.67 ms total frame time.
- UI cost under 1–2 ms.
- No unnecessary UI work every frame.

## Verify Output Policy

- `./verify.sh` prints `logs_dir: <path>` and one `STEP ... duration_ms=N status=S` line per step.
- `status=0` means that step passed.
- The task succeeds only when `./verify.sh` exits 0 and every required step has `status=0`.
- Each `output: <path>` line points to that step's log file.
- Do not read logs for successful steps unless the user asks or timing/debug evidence is needed.
- When a step fails, read only the failed step's `output: <path>` log first.
- Use `duration_ms` as the timing hint when optimizing verify runtime.

## Quality Gate

- Any command/process must exit 0 to pass.
- Before finishing code changes, run `./verify.sh`.
- Commit workflow exception: if `./verify.sh` passed immediately before `git commit` and no files changed after the commit, do not rerun `./verify.sh` after committing.
- The task is only passed when the required pre-finish/pre-commit `./verify.sh` reports success and exits 0.
- Any error/failure from `./verify.sh` must be fixed, then `./verify.sh` rerun until it exits 0 before finishing.
