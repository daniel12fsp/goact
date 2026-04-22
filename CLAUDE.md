<!-- gitnexus:start -->

# GitNexus — Code Intelligence

This project is indexed by GitNexus as **my_bar** (3808 symbols, 7829 relationships, 184 execution flows). Use the GitNexus MCP tools to understand code, assess impact, and navigate safely.

> If any GitNexus tool warns the index is stale, run `npx gitnexus analyze` in terminal first.

## Always Do

- **MUST run impact analysis before editing any symbol.** Before modifying a function, class, or method, run `gitnexus_impact({target: "symbolName", direction: "upstream"})` and report the blast radius (direct callers, affected processes, risk level) to the user.
- **MUST run `gitnexus_detect_changes()` before committing** to verify your changes only affect expected symbols and execution flows.
- **MUST warn the user** if impact analysis returns HIGH or CRITICAL risk before proceeding with edits.
- When exploring unfamiliar code, use `gitnexus_query({query: "concept"})` to find execution flows instead of grepping. It returns process-grouped results ranked by relevance.
- When you need full context on a specific symbol — callers, callees, which execution flows it participates in — use `gitnexus_context({name: "symbolName"})`.

## Never Do

- NEVER edit a function, class, or method without first running `gitnexus_impact` on it.
- NEVER ignore HIGH or CRITICAL risk warnings from impact analysis.
- NEVER rename symbols with find-and-replace — use `gitnexus_rename` which understands the call graph.
- NEVER commit changes without running `gitnexus_detect_changes()` to check affected scope.

## Resources

| Resource                                | Use for                                  |
| --------------------------------------- | ---------------------------------------- |
| `gitnexus://repo/my_bar/context`        | Codebase overview, check index freshness |
| `gitnexus://repo/my_bar/clusters`       | All functional areas                     |
| `gitnexus://repo/my_bar/processes`      | All execution flows                      |
| `gitnexus://repo/my_bar/process/{name}` | Step-by-step execution trace             |

## CLI

| Task                                         | Read this skill file                                        |
| -------------------------------------------- | ----------------------------------------------------------- |
| Understand architecture / "How does X work?" | `.claude/skills/gitnexus/gitnexus-exploring/SKILL.md`       |
| Blast radius / "What breaks if I change X?"  | `.claude/skills/gitnexus/gitnexus-impact-analysis/SKILL.md` |
| Trace bugs / "Why is X failing?"             | `.claude/skills/gitnexus/gitnexus-debugging/SKILL.md`       |
| Rename / extract / split / refactor          | `.claude/skills/gitnexus/gitnexus-refactoring/SKILL.md`     |
| Tools, resources, schema reference           | `.claude/skills/gitnexus/gitnexus-guide/SKILL.md`           |
| Index, status, clean, wiki CLI commands      | `.claude/skills/gitnexus/gitnexus-cli/SKILL.md`             |

<!-- gitnexus:end -->

## Operational Notes

Until this is fixed, AI clients should avoid sending more than 2-3 GitNexus tool calls in parallel, especially for cypher() and query(). Simple lookups (impact, context, list_repos) are safe at higher parallelism.

Agents that use batched parallel tool calls (Claude Code, Cursor, opencode) should be configured or prompted to serialize heavy GitNexus queries.

<!-- gitnexus:end -->

# Development Guide

## 🏗️ Architectural Mandates (STRICT)

- **Dependency Inversion:** `ui_toolkit` must have **zero imports** from `internal/bar`. Use interfaces (e.g., `Renderable`) or callbacks for app logic.
- **Backend-Agnostic:** All rendering flows through `render.Driver`. Implement new backends (X11, PNG) via interface; do **not** modify `CanvasRenderer`.
- **Component Registry:** No hardcoding. The `bar` layer must register components at startup.
- **Image Handling:** Use `AssetProvider` only. `CanvasRenderer` handles fallbacks; no direct loading in `ui_toolkit`.

## 🐹 Go Development Workflow

**Pre-Completion Checklist:**

1. `golangci-lint run`
2. `go clean -testcache`
3. `go test -race -timeout 3m ./...`
4. `go build`

**Verification Rules:**

- **Testability:** Use `MockDriver`. Avoid physical display/FS dependencies.
- **Location:** Backend-specific code lives in `internal/ui_toolkit/backend/{name}`.

## 💡 Feature Standards

1. **DSL First:** Declare UI components via the `dsl` package.
2. **Genericity:** All component `Props` must be generic and type-safe.
3. **Strict Decoupling:** If `ui_toolkit` imports `internal/bar`, **Refactor immediately** to a provider/interface pattern.
   """
