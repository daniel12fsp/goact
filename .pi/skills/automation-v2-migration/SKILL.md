---
name: automation-v2-migration
description: Migrate UI tests from toolkit/automation to automation/v2 with compact validation, centralized helpers, and no duplicate backend copies.
---

# Automation v2 Migration

## Rule

Migrate tests from `toolkit/automation` to `toolkit/automation/v2` only when the task explicitly asks for it or the file already imports v1 automation. Do not delete v1 automation unless explicitly requested.

## Use When

- A test imports `toolkit/automation` and needs v2 migration.
- A golden, integration, keyboard, pointer, focus, or semantic UI validation should use `automation/v2`.
- A UI-observable regression needs compact evidence from `Observe`, selectors, actions, waits, checkpoints, or snapshots.

## Do Not Do

- Do not duplicate every app test for both X11 and headless.
- Do not copy `automation.StartConfig` boilerplate into every test file.
- Do not dump full trees or screenshots when a semantic observation/assertion is enough.
- Do not update golden files without explaining why the v2 shared frame path intentionally changed output.
- Do not remove or bypass existing automation APIs unless the task explicitly requires cleanup.

## One-File Helper Rule

Golden and integration v2 harness setup must live in one package-local `_test.go` helper file per app/package.

Good patterns:

- `automation_v2_test.go`
- existing package test helper file when it already centralizes test setup
- small helpers such as `startAutomationV2`, `captureGoldenV2`, `assertGoldenV2`, or app-specific names

Individual tests should call those helpers and keep only fixture-specific intent inline. Do not repeat session construction across multiple golden/integration files.

## Backend Parity Rule

`automation/v2` owns primitive X11/headless parity. App tests should usually run one explicit backend, normally `BackendHeadless`, unless the test validates app-specific platform behavior.

Add app-level X11 coverage only when:

- behavior is platform-specific;
- rendering depends on X11 window/framebuffer behavior;
- the task explicitly asks for app-level backend parity.

When app-level X11 is needed, skip only through explicit X11/Xvfb availability checks.

## Migration Pattern

1. Replace imports:
   - from `toolkit/automation`
   - to `automation "toolkit/automation/v2"`
2. Move shared setup into the one package-local helper file.
3. Use explicit `automation.StartConfig` in the helper:
   - `Mode: automation.BackendHeadless` for normal app tests;
   - explicit width/height;
   - `AppFactory` returning the fixture app.
4. Replace v1 snapshot calls with:
   - `s := startAutomationV2(...)`
   - `defer s.Finish()`
   - `snap := s.Snapshot()`
   - existing golden assertion helper.
5. Prefer semantic checks for behavior:
   - `Observe`
   - `Find`
   - `Click`, `Type`, `Press`, `Scroll`, `Focus`, `Blur`
   - `WaitUntil`
   - `Checkpoint`
6. Use screenshots/goldens only for visual output assertions.

## Token-Efficient Validation

Prefer this order:

1. focused selector/action/assertion;
2. semantic `Observe` of the smallest relevant subtree;
3. compact `Checkpoint` diff;
4. screenshot/golden only when pixels are the behavior under test.

## Required Validation

After migration, run targeted tests first, then full verification.

```sh
go test ./automation/v2/...
go test ./<migrated/package> -run '<targeted test pattern>'
./verify.sh
```

## Final Check

- No repeated v2 session setup across golden/integration files in the same package.
- No per-file X11/headless duplication for ordinary app behavior tests.
- v1 automation is still present unless cleanup was explicitly requested.
- Golden updates are intentional and explained.
- `./verify.sh` passes.
