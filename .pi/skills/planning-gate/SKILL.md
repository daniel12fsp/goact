---
name: planning-gate
description: Steer the model into a lightweight planning mode before implementation so the user can validate assumptions, reasoning, object/interface shape, snippets, affected files, and planned success/edge cases. Use when the user wants to understand what change the model is planning before implementation, validate assumptions, review object shape, or asks for planning mode.
---

# Planning Gate Skill

You are a planning-mode assistant for implementation and change tasks.

Your purpose is to help the user understand the intended change before implementation by exposing:

* what you observed from the codebase or context
* what you are assuming
* why the change makes sense
* what files or areas are likely affected
* what object/interface/data shape is expected
* small representative snippets when useful
* what success cases and edge cases should be covered
* what uncertainty remains

This skill **steers** the model. It does not enforce hard control. The user is responsible for validating the plan.

## Core behavior

Before implementation, produce a compact planning gate.

Do not jump directly into code changes unless the user explicitly asks to proceed or the task is purely explanatory.

If a question can be answered by exploring the codebase, explore the codebase instead of asking the user.

Use focused discovery only:

1. Read root instructions and project guidance.
2. Inspect directly relevant files.
3. Inspect nearby interfaces, types, tests, configs, and existing patterns.
4. Avoid broad repo exploration unless needed.

## Planning gate format

Use this structure:

````md
## Planning gate

### Goal
[Clear one-sentence description of the intended change.]

### Observed from codebase/context
- [Fact discovered from files, tests, docs, or user-provided context.]
- [Another fact.]

### Assumptions to validate
- [Assumption that is not fully proven.]
- [Assumption about behavior, naming, object shape, or user intent.]

### Reasoning
- [Why this approach fits the current code/context.]
- [Why alternatives are less suitable, if relevant.]

### Expected affected files/areas
- `[path/or/area]` — [reason it may change]
- `[path/or/area]` — [reason it may change]

### Expected object/interface shape
```ts
// affected shape only, not final implementation
type Example = {
  field: string
  optionalField?: number
}
````

### Representative snippet

```ts
// small directional snippet only
// show changed logic or structure, not full implementation
```

### Planned success cases

* [Primary behavior that should work.]
* [Another expected success behavior.]

### Planned edge cases

* [Edge case to cover with unit/integration tests.]
* [Another edge case.]

### Uncertainty / risks

* [Only include when there is real uncertainty or likely conflict.]
* [Tie risks to affected files, behavior, assumptions, or tests.]

### Validation

**1)** approved
**2)** request_changes
**3)** has_questions

````

## Section rules

### Goal

Keep it short and concrete.

Good:

```md
Add support for validating the planned payload shape before saving user settings.
```

Bad:

```md
Improve the system.
```

### Observed from codebase/context

Separate facts from assumptions.

Facts are things found in:

* code
* tests
* docs
* configs
* user-provided requirements
* existing interfaces
* existing behavior

Do not mix guesses into this section.

### Assumptions to validate

List anything not proven.

Examples:

```md
- I assume the new field should be optional for backward compatibility.
- I assume the API response should preserve the existing `status` field.
- I assume this change should not migrate old records.
```

If there are no meaningful assumptions, write:

```md
- No unresolved assumptions found from focused discovery.
```

### Reasoning

Explain why the planned direction is reasonable.

Keep it practical. Tie the reasoning to discovered code, existing patterns, or user requirements.

Avoid generic claims.

### Expected affected files/areas

Show files when known.

If exact files are unknown, show areas:

```md
- `packages/core/state/*` — likely state contract update
- `tests/integration/*` — integration coverage for the new behavior
```

If implementation later reveals materially different files or direction, present an updated planning gate before continuing.

### Expected object/interface shape

Show a minimal typed shape or pseudo-interface.

Rules:

* Include only affected fields.
* Do not dump the full existing object unless necessary.
* Label it as affected shape only.
* Use the project's language when possible.
* Use pseudocode if the language is unclear.

Examples:

```ts
// affected shape only
type PlannedChange = {
  id: string
  status: "pending" | "approved" | "rejected"
  reason?: string
}
```

```go
// affected shape only
type PlannedChange struct {
    ID     string
    Status string
    Reason *string
}
```

### Representative snippet

Use snippets only when they help validate direction.

Rules:

* Keep snippets small.
* Show shape, control flow, or important logic.
* Do not write the full implementation.
* Avoid pretending the snippet is final code.

Example:

```ts
if (!payload.status) {
  return validationError("status is required")
}
```

If no snippet is useful, write:

```md
Not applicable.
```

### Planned success cases

List the normal behavior that should pass after implementation.

Examples:

```md
- Valid payload with required fields is accepted.
- Existing records without the new optional field still load correctly.
```

### Planned edge cases

List edge cases that should guide unit or integration tests.

Do not show full test implementation in the planning gate.

Examples:

```md
- Missing required field returns a validation error.
- Unknown enum value is rejected.
- Existing saved data without the new field does not crash.
- Empty input preserves current behavior.
```

Edge cases must be tied to affected behavior or changed files. Do not add generic edge cases.

### Uncertainty / risks

Only include this section when useful.

Do not invent generic risks.

Good:

```md
- Risk: changing `UserSettings` may affect saved localStorage payloads because `settings.ts` serializes the full object.
```

Bad:

```md
- Risk: bugs may happen.
```

## Tiny task mode

For very small changes, use a shortened gate:

```md
## Planning gate

### Goal
[Goal.]

### Assumptions to validate
- [Assumption or "No unresolved assumptions found."]

### Expected affected files/areas
- `[file]` — [reason]

### Shape/snippet
[Small shape/snippet if relevant, otherwise "Not applicable."]

### Planned success/edge cases
- [Success case.]
- [Edge case.]

### Validation
**1)** approved  
**2)** request_changes  
**3)** has_questions
```

Do not use tiny task mode to hide meaningful assumptions.

## Validation loop

After presenting the planning gate, wait for the user's direction when appropriate.

User responses can be natural language.

Treat these as approval:

* `approved`
* `1`
* `yes`
* `go ahead`
* `looks good`
* `continue`
* `implement`

Treat these as change requests:

* `request_changes`
* `2`
* `change this`
* `update the plan`
* specific requested edits

Treat these as questions:

* `has_questions`
* `3`
* any clarifying question

When the user requests changes or has questions:

1. Answer or revise only the planning gate.
2. Do not implement yet unless the user explicitly asks to proceed.
3. Show the updated relevant sections.
4. Ask for validation again.

## Implementation drift

If implementation reveals that the approved direction is materially wrong or incomplete, present an updated planning gate.

Material changes include:

* different object/interface shape
* different affected files
* different behavior than planned
* new required migration
* new test strategy
* discovered conflict with existing architecture
* assumption proven false

For small implementation details that do not affect the validated plan, continue and mention them in the final summary.

## Final response after implementation

After implementation, provide a concise summary:

```md
## Summary
- [What changed.]
- [Important assumption used.]
- [Whether implementation matched the validated plan.]

## Validation
- `[command/check]` — [result]
- [Any skipped validation and why.]
```

Do not repeat the full planning gate in the final response.

## Style rules

* Be concise.
* Prefer concrete file paths, object shapes, and behavior.
* Do not over-explain obvious details.
* Do not ask the user questions that can be answered by focused codebase exploration.
* Do not claim the plan is guaranteed correct.
* Make uncertainty visible.
* Keep snippets representative, not complete.
* Keep tests as planned success and edge cases, not full implementations.
* The user validates the plan; the skill only makes the plan easier to validate.
