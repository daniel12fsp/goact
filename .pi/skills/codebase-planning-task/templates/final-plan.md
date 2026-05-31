---
template: final-plan
---

Use this exact approved-file section structure. For draft review, generate the same Machine Implementation Plan in-session but do not save it. For approved final, save this Markdown file with `plan_status: approved`, `review_state: approved_final`, Human Review Summary first, then `---`, then Machine Implementation Plan.

````md
---
plan_status: approved | draft
feature_slug: <slug>
generated_at: <iso-datetime>
source_prompt_type: user_feature_prompt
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

## Interface Contracts

| ID  | Interface / Contract | Type                                                      | Producer | Consumer | Notes |
| --- | -------------------- | --------------------------------------------------------- | -------- | -------- | ----- |
| I1  | ...                  | API / props / data model / event / config / CLI / storage | ...      | ...      | ...   |

## Structural File Change Plan

| ID  | File / File Group | Change Type | Structural Role | Depends On |
| --- | ----------------- | ----------- | --------------- | ---------- |
| F1  | `path/types.ts`   | modify      | shared contract | —          |

## File Modification DAG

```mermaid
graph TD
  F1["path/types.ts"] --> F2["path/service.ts"]
  F1 --> F3["path/component.tsx"]
  F2 --> F4["path/service.test.ts"]
  F3 --> F5["path/component.test.tsx"]
```

## DAG Validity

| Check                            | Status            | Notes |
| -------------------------------- | ----------------- | ----- |
| No cycles                        | pass / fail       | ...   |
| Parallel-safe levels computed    | pass / fail       | ...   |
| Conflicts converted to decisions | pass / fail / n/a | ...   |

## Execution Levels

### Level 0 — modify first

- `F1` — `path/types.ts`

### Level 1 — parallel-safe after Level 0

- `F2` — `path/service.ts`
- `F3` — `path/component.tsx`

### Level 2 — after Level 1

- `F4` — `path/service.test.ts`
- `F5` — `path/component.test.tsx`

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

```ts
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
| V1  | `npm test`        | codebase / user / inferred | no        | T1, T2 | exit 0          |
| V2  | manual check: ... | inferred                   | no        | T3     | ...             |

## Dependency Traceability Matrix

| Chain | Assumption | Evidence | Interface | File Node | Task | Risk | Validation |
| ----- | ---------- | -------- | --------- | --------- | ---- | ---- | ---------- |
| DTM1  | A1         | E1       | I1        | F1        | T1   | R1   | V1         |

## Validation Traceability Matrix

| Task | Validation IDs | Commands / Checks        | Coverage status |
| ---- | -------------- | ------------------------ | --------------- |
| T1   | V1, V2         | `npm test`, manual check | covered         |

## Open Questions

Include only unresolved items.

| ID  | Question | Impact | Needed before implementation? |
| --- | -------- | ------ | ----------------------------- |
| Q1  | ...      | ...    | yes / no                      |

## Replan Policy

This plan is valid only as a complete reviewed artifact. If any objective, assumption, interface, file dependency, task, edge case, risk, validation rule, mutation, or rollout detail changes: re-enter interview/replan for the affected branch, regenerate the full plan, recompute DAG, execution levels, traceability matrices, and self-check, then return to plan review.

## Plan Quality Self-Check

| Check                                       | Status            | Notes |
| ------------------------------------------- | ----------------- | ----- |
| Original prompt preserved verbatim          | pass / fail       | ...   |
| Codebase recon completed or marked n/a      | pass / fail / n/a | ...   |
| Architecture read is repo-grounded          | pass / fail       | ...   |
| Scope defined                               | pass / fail       | ...   |
| Assumptions ledger complete                 | pass / fail       | ...   |
| Codebase evidence included                  | pass / fail / n/a | ...   |
| Interface contracts documented before tasks | pass / fail       | ...   |
| Structural file plan exists                 | pass / fail       | ...   |
| File DAG valid                              | pass / fail       | ...   |
| Execution levels computed                   | pass / fail       | ...   |
| Tasks have stable IDs                       | pass / fail       | ...   |
| Tasks avoid full implementation code        | pass / fail       | ...   |
| Risks and edge cases included               | pass / fail       | ...   |
| Validation covers each task                 | pass / fail       | ...   |
| Inferred validations marked as assumptions  | pass / fail / n/a | ...   |
| Mutating actions marked                     | pass / fail / n/a | ...   |
| Rollback included for mutating tasks        | pass / fail / n/a | ...   |
| Traceability matrices complete              | pass / fail       | ...   |
| Replan policy included                      | pass / fail       | ...   |
````
