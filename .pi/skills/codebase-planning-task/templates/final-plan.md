---
template: final-plan
---

Use this exact approved-file section structure. For draft review, generate the same Machine Implementation Plan in-session but do not save it. For approved final, save this Markdown file with `plan_status: approved`, `review_state: approved_final`, Human Review Summary first, then `---`, then Machine Implementation Plan.

````md
---
plan_status: approved | draft
feature_slug: <slug>
generated_at: <iso-datetime>
source_prompt_type: user_feature_prompt | user_bug_prompt | user_debug_prompt | mixed_prompt
review_state: draft_plan_review | approved_final
has_unresolved_items: true | false
---

# Human Review Summary: <Feature Name>

## Goal

<1-3 bullets or one short paragraph>

## In / Out / Not Decided

**In**
- <item>

**Out**
- <item>

**Not Decided**
- <item, or `None`>

## Areas touched

- <package/module/component area; max 5 bullets>

## Validation

- <command/check and expected result; keep concise>

## Risks / rollback

- <risk and mitigation/rollback; include `None known` only when justified>

---

# Machine Implementation Plan: <Feature Name>

## Original Feature Prompt

<verbatim user prompt>

## Refined Objective

<clear final objective>

## Prompt Classification

- **Type:** feature / bug / debug / mixed
- **Why:** <short classification rationale>

## In Scope

- <item>

## Out of Scope

- <item>

## Architecture Read

<short repo-grounded explanation of how this area currently works>

## Assumptions Ledger

| ID  | Assumption / Decision | Status                            | Source                     | Impact if wrong |
| --- | --------------------- | --------------------------------- | -------------------------- | --------------- |
| A1  | ...                   | confirmed / inferred / unresolved | user / codebase / inferred | ...             |

## Codebase Evidence

| ID  | File / Source   | Finding | Impact |
| --- | --------------- | ------- | ------ |
| E1  | `path/file.ext` | ...     | ...    |

## Bug / Diagnostic Evidence

Include for bug/debug/mixed prompts; otherwise write `n/a`.

| ID  | Symptom / Trigger / Log Point | Evidence | Impact |
| --- | ----------------------------- | -------- | ------ |
| D1  | ...                           | ...      | ...    |

## Trigger Trace (Adjacency List)

Include for bug/debug/mixed prompts involving integration tests, missed triggers, logs, Function Interaction DAG, call graphs, function flow, or pass points; otherwise write `n/a`. No Mermaid. No separate node/edge tables.

- **Path:** `FN1 (test entry: TestName, path/file_test.go) -> FN2 (API: Package.Func, path/file.go) -> FN3 (handler: handleEvent, path/file.go) -> [DP1 suspected drop: guard/filter/nil/no-op] -> P1 (assert: require.Equal, path/file_test.go)`
- **Edge reasons:** `FN1->FN2: call`; `FN2->FN3: event/dispatch`; `FN3->DP1: guard/filter`; `DP1->P1: expected observable assertion`
- **Pass points:** `P1`: `<assertion/checkpoint>` expects `<state/event/output>` after upstream edge `<FN# -> FN#>`; proof surface `<observable outcome | fake-adapter observation | internal assertion>`
- **Instrumentation links:** `L1`: `<FN# or FN#->FN#>`, fields `<field list>`, lifetime `<temporary/gated/permanent>`

## Interface Contracts

| ID  | Interface / Contract | Type                                                      | Producer | Consumer | Notes |
| --- | -------------------- | --------------------------------------------------------- | -------- | -------- | ----- |
| I1  | ...                  | API / props / data model / event / config / CLI / storage | ...      | ...      | ...   |

## Execution & File Levels

Use one compact dependency list. Same-level files are parallel-safe unless noted.

### Level 0 — core/contracts

- `F1` — `path/types.go` — modify shared contract — depends: `none`

### Level 1 — logic/adapters

- `F2` — `path/service.go` — update behavior — depends: `F1`
- `F3` — `path/adapter.go` — align platform adapter — depends: `F1`

### Level 2 — tests/fixtures

- `F4` — `path/service_test.go` — reproduce/validate — depends: `F2`

- **Cycle/conflict check:** `<pass/fail; conflicts converted to Q#/A# decision>`

## Bug Resolution Pipeline (Test-Trace-Fix-Clean)

Include for bug/regression/debug/mixed prompts; otherwise write `n/a`. For bugs, this is the required execution order.

1. **Failing Test Target:** `<test file/function>`
2. **Reproduce Command:** `<exact CLI command; e.g. go test ./path -run TestName -count=1>`
3. **Trigger Path:** `FN1 -> FN2 -> FN3 -> [DP1 suspected drop] -> P1`
4. **Temporary Instrumentation:** `L1` at `<FN# or edge>` to capture `<fields>` during only the failing test run.
5. **Trace Command:** `<exact CLI command to run with instrumentation enabled, if different>`
6. **Fix Strategy:** update `<F# path>` to handle `<edge case/root cause>`.
7. **Cleanup:** remove `L#`/test hooks from `<files>` after `<P#>` passes.
8. **Post-clean Validation:** re-run `<exact CLI command>` and required suite/lint/build commands with diagnostics removed.

## Implementation Tasks

### T1 — <Task title>

- **Purpose:** ...
- **Files:** `F1`, `F2`
- **Depends on:** `A1`, `I1`
- **Behavior:** ...
- **Interface impact:** ...
- **Structural change:** ...
- **Snippets:** `S1`
- **Edge cases:** `R1`
- **Validation:** `V1`, `V2`
- **Done criteria:** ...

## Candidate Snippets

Short illustrative snippets only.

### S1 — <Snippet title>

```go
// short illustrative snippet only
```

## Global Risks and Edge Cases

| ID  | Risk / Edge case | Impact | Mitigation |
| --- | ---------------- | ------ | ---------- |
| R1  | ...              | ...    | ...        |

## Mutation Warnings

Include only if any action mutates state.

| ID  | Action | Why it mutates | Required approval | Dry-run alternative | Rollback |
| --- | ------ | -------------- | ----------------- | ------------------- | -------- |
| M1  | ...    | ...            | ...               | ...                 | RB1      |

## Rollback / Undo Plan

Required for every mutating implementation or rollout task.

| ID  | Related Task | Rollback / Undo | Backup needed | Verification after rollback | Cannot undo |
| --- | ------------ | --------------- | ------------- | --------------------------- | ----------- |
| RB1 | T1           | ...             | ...           | ...                         | ...         |

## Validation Plan

| ID  | Command / Check   | Source                     | Mutating? | Covers | Expected result |
| --- | ----------------- | -------------------------- | --------- | ------ | --------------- |
| V1  | `go test ./...`   | codebase / user / inferred | no        | T1, T2 | exit 0          |
| V2  | manual check: ... | inferred                   | no        | T3     | ...             |

## Coverage Map

Compact traceability only; one row per task or bug pipeline stage.

| ID  | Covers | Evidence | Files | Trace / Pass / Log | Validation |
| --- | ------ | -------- | ----- | ------------------ | ---------- |
| CM1 | T1     | E1, D1   | F1    | FN1, P1, L1        | V1         |

## Open Questions

Include only unresolved items.

| ID  | Question | Impact | Needed before implementation? |
| --- | -------- | ------ | ----------------------------- |
| Q1  | ...      | ...    | yes / no                      |

## Replan Policy

This plan is valid only as a complete reviewed artifact. If any objective, assumption, interface, file dependency, task, edge case, risk, validation rule, mutation, or rollout detail changes: re-enter interview/replan for the affected branch, regenerate the full plan, recompute execution levels, trigger trace, compact coverage map, and self-check, then return to plan review.

## Plan Quality Self-Check

| Check                                       | Status            | Notes |
| ------------------------------------------- | ----------------- | ----- |
| Original prompt preserved verbatim          | pass / fail       | ...   |
| Codebase recon completed or marked n/a      | pass / fail / n/a | ...   |
| Architecture read is repo-grounded          | pass / fail       | ...   |
| Scope defined                               | pass / fail       | ...   |
| Assumptions ledger complete                 | pass / fail       | ...   |
| Codebase evidence included                  | pass / fail / n/a | ...   |
| Bug/debug evidence handled when applicable  | pass / fail / n/a | ...   |
| Trigger trace adjacency list included when applicable | pass / fail / n/a | ...   |
| Pass points are integration-level | pass / fail / n/a | ...   |
| Diagnostic instrumentation is attached to trace nodes/edges, scoped, and redactable | pass / fail / n/a | ...   |
| Data field provenance checked — every consumed struct field has a verified producer | pass / fail / n/a | ...   |
| Production vs test data path divergence checked | pass / fail / n/a | ...   |
| Seam/TODO/placeholder comments along trigger path resolved | pass / fail / n/a | ...   |
| Temporary diagnostic logs/test hooks have explicit cleanup/removal and post-removal validation | pass / fail / n/a | ...   |
| Bug plans start with deterministic failing test target | pass / fail / n/a | ...   |
| Exact test-trace-fix-clean CLI commands included for bug plans | pass / fail / n/a | ...   |
| Interface contracts documented before tasks | pass / fail       | ...   |
| Execution/file levels computed             | pass / fail       | ...   |
| Tasks have stable IDs                       | pass / fail       | ...   |
| Tasks avoid full implementation code        | pass / fail       | ...   |
| Risks and edge cases included               | pass / fail       | ...   |
| Validation covers each task                 | pass / fail       | ...   |
| Inferred validations marked as assumptions  | pass / fail / n/a | ...   |
| Mutating actions marked                     | pass / fail / n/a | ...   |
| Rollback included for mutating tasks        | pass / fail / n/a | ...   |
| Compact coverage map complete              | pass / fail       | ...   |
| Trigger-trace terminology used consistently | pass / fail / n/a | ...   |
| Replan policy included                      | pass / fail       | ...   |
````
