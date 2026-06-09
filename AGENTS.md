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

- Beautiful is better than ugly.
- Explicit is better than implicit.
- Simple is better than complex.
- Complex is better than complicated.
- Flat is better than nested.
- Sparse is better than dense.
- Readability counts.
- Special cases aren't special enough to break the rules.
- Although practicality beats purity.
- Errors should never pass silently.
- Unless explicitly silenced.
- In the face of ambiguity, refuse the temptation to guess.
- There should be one-- and preferably only one --obvious way to do it.
- Although that way may not be obvious at first unless you're Dutch.
- Now is better than never.
- Although never is often better than _right_ now.
- If the implementation is hard to explain, it's a bad idea.
- If the implementation is easy to explain, it may be a good idea.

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

- Applies to all production files. Test files are exempt from authoring this format, but tests must assert production errors follow it.
- Framework errors must be explicit and actionable: state what failed, why it failed, and the next debugging handle when known.
- Every framework error must carry structured data: operation/function, preserved cause, minimal reproducing input, diagnostic severity, and diagnostic source.
- Minimal reproducing input means the smallest set of function parameters needed to reproduce the same failure. Add caller/context IDs only when they affect behavior.
- Redact before output. Never emit secrets, credentials, tokens, raw private user data, or huge payloads. Truncate or summarize when needed.
- Framework errors must be visible in diagnostics and on stderr. Do not send errors to stdout unless stdout is the explicit diagnostic transport for that command.
- Do not swallow framework errors. If handled internally, emit a diagnostic record with operation/function, cause, and minimal reproducing input.
- Preserve causal chains with `fmt.Errorf("...: %w", err)` or structured wrapping. Never replace the original cause.
- New or changed production code that creates, handles, or propagates framework errors must follow this format before merge.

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
