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

- Hard rule: primitive rendering must keep feature parity between X11 and headless. Any primitive added or changed in one backend must be added or changed and parity-tested in the other in the same change.
- Prefer explicit, simple, flat, sparse, readable code.
- Errors must not pass silently unless explicitly silenced.
- One obvious way to do it. Refuse to guess when ambiguous.
- Hard to explain = bad idea. Easy to explain = good idea.
- Missing context blocks action. State missing input, risk, smallest next step.

## Validation Harness

- AI agents may use `automation/v2` as a validation capability when work is UI-observable: reproducing a UI bug, validating a UI behavior change, checking keyboard/pointer flows, comparing styles/rendering, or collecting compact evidence before reporting results.
- Prefer `automation/v2` sessions over ad hoc pipeline/layout setup for UI behavior validation; use ordinary unit tests for pure logic with no UI-observable outcome.
- Keep validation token-efficient: use semantic `Observe`, focused selectors, compact checkpoints, and targeted assertions before screenshots or full tree dumps.
- Use screenshot/pixel captures only when visual/golden output is the behavior under test.
- When behavior, styles, or rendering must match across backends, validate the same scenario through headless and X11; skip X11 only via explicit availability checks.
- Do not delete or bypass existing automation APIs unless a task explicitly requires migration or cleanup.

## Agent Discipline

- Session audit: read `~/.pi/agent/sessions/**/<project>/**/*.jsonl` before claiming prior-session facts.
- Track failures: command/tool, exact error, cause, fix, verification.
- After failure: classify as expected/env/current-change; run smallest diagnostic, not broad retry.
- Use only declared tools. Do not invent `run`, `todo`, `exec`, `rg`; use `bash` for shell tools.
- Read exact target block before `edit`; if edit fails once, re-read. Merge overlapping edits.
- Use `read` only for files. Probe directories with `bash find/ls`.
- Avoid nested one-liners. For complex shell, write `/tmp/*.sh`; set timeouts for GUI/X11/lint/long tests.
- For expected no-match search, use `rg ... || true` / `grep ... || true`.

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
