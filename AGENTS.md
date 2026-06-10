# Project Agent Instructions

## Architecture

- Define contracts in core.
- Inject platform implementations.
- Keep rendering separate.
- Use plugins for extension.
- Use adapters for platform behavior.
- Use headless packages for reusable logic.
- Test through fake adapters.

## Rules

- Prefer explicit, simple, flat, sparse, readable code.
- Errors must not pass silently unless explicitly silenced.
- One obvious way to do it. Refuse to guess when ambiguous.
- Hard to explain = bad idea. Easy to explain = good idea.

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

## Error Reporting

- Framework errors: explicit, actionable, structured. Must carry operation, cause, minimal reproducing input, severity, source.
- Preserve causal chains with `%w`. Never replace the original cause.
- Errors go to stderr (stdout only if explicit diagnostic transport).
- Don't swallow. If handled, emit diagnostic record.
- Test files exempt from error format but must assert production errors follow it.
- New/changed production code handling errors must follow this format.

## Verify Output Policy

- `./verify.sh` prints `logs_dir: <path>` and one `STEP ... duration_ms=N status=S` per step.
- Success = exit 0 AND all required steps `status=0`.
- On failure: the failed step gets `full output: <path>`, `re run failing steps: <cmd>`, and inline grep-extracted error lines.
- Use `duration_ms` for timing hints.

## Quality Gate

- Any command/process must exit 0.
- Run `./verify.sh` before finishing. Rerun on failure until exit 0.
- Commit exception: skip rerun if verify passed immediately before commit and no files changed after.

## Code Hygiene

- Remove dead code. If only tests reference it, delete it.
- Shared code lives in the framework. No app-level duplication.
- One way to do each thing. No backward compatibility shims.
