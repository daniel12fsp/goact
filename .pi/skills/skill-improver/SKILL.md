---
name: skill-improver
description: Post-mortem a failed skill invocation to identify blind spots and append branch entries that make the skill more effective.
---

# Skill Improver

Analyze a failed session to find what the skill file didn't cover, then append a branch entry so the model handles that case next time.

## Procedure

### 1. Resolve Skill

Parse `<skill-name>` from invocation. Grep `./.pi/skills/**/*.md` and `~/.pi/agent/skills/**/*.md` for `name: <skill-name>` in frontmatter. Project scope first; agent scope second. Fail with "skill not found" if no match.

Read the full skill file into context.

### 2. Scan Session for Backtracking Signals

Scan all prior turns in the session for signal patterns (see Signal Catalog). Collect each match with 3 lines of surrounding context. Do not re-read the full transcript — use only signals + context window.

If no signals found, output: "No backtracking signals detected — no branch entries added." Exit.

### 3. Extract Wrong Assumptions

For each signal cluster, determine: *What must the model have believed to take this action?* Work backwards from the failed action to the assumption that drove it.

Correlate signals that trace to the same root assumption into one entry. Signals with distinct root assumptions produce separate entries.

### 4. Cross-Reference Against Skill File

For each extracted assumption, search the skill file (semantic match via reasoning — the file is already in context): does any instruction address or prevent this wrong belief?

- **Covered:** output "Skill already covers: [matching instruction]" — skip entry.
- **Uncovered:** this is a blind spot — build a branch entry.

### 5. Build Branch Entry

Format:
```
#### [trigger condition — when to apply this branch]
- **Do:** [corrective action the model should take]
- **Constraint:** [when NOT applicable / trade-off]
```

### 6. Dedup

Check existing `### Branches` entries for a semantic match. If a matching condition + action already exists: output "Already covered by existing branch: [condition]" — skip.

### 7. Write

Anchor on `### Branches` header. If the section doesn't exist, create it at the end of the skill file.

Use the `edit` tool with exact `oldText` = `### Branches\n` and `newText` = `### Branches\n\n#### [condition]\n...`. Preview the change inline in your response, then apply the edit in the same turn.

If `edit` fails (oldText not unique, file changed), report the attempted oldText and current `### Branches` content. Do not retry with `write`.

### 8. Immutability

This skill does not self-modify. If invoked on `skill-improver`, respond: "The skill-improver is immutable. Report blind spots manually."

## Signal Catalog

Scan for these patterns. Each is a backtracking indicator:

| Signal | Detection | Assumption Class |
|--------|-----------|-----------------|
| Bash retry | Same command fails 2+ times | Wrong API, path, or syntax assumption |
| Empty grep/rg | `rg`/`grep` returns 0 results, model acts surprised | Wrong pattern, wrong file, wrong assumption about code structure |
| Re-read | `read` on a file already read in session | Didn't trust first result; assumed different content |
| Hedging | "actually", "wait", "hmm", "that's not right" in model output | Assumption collision; prior belief contradicted |
| User pushback | User says "not working", "still broken", "doesn't fix" | Model's fix targeted symptom, not root cause |
| Escalation loop | Model cycles through same diagnostic steps without progress | Skill doesn't cover the failure mode; model guessing |

## Branch Schema

Every branch entry follows this exact structure:

```
### Branches

#### [trigger condition]
- **Do:** [corrective action]
- **Constraint:** [when NOT to apply / trade-off / scope limit]
```

Conditions should be concrete and checkable. Actions should be specific instructions. Constraints prevent over-application.
