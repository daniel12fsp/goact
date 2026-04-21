<!-- gitnexus:start -->

# GitNexus — Code Intelligence

This project is indexed by GitNexus as **my_bar** (3598 symbols, 7132 relationships, 120 execution flows). Use the GitNexus MCP tools to understand code, assess impact, and navigate safely.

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

## Architectural Mandates (STRICT)

- **Dependency Inversion (CRITICAL):** - `ui_toolkit` MUST NOT import anything from `internal/bar`. `ui_toolkit` is a low-level primitive library.
  - If `ui_toolkit` needs to render app-specific logic, it must do so via interfaces (e.g., `Renderable`) or registered callbacks.
- **Backend-Agnosticism:** - All rendering must flow through the `render.Driver` interface.
  - Adding a new backend (X11, PNG, Console) requires implementing the `Driver` interface, NOT modifying the `CanvasRenderer` logic.
- **Component Registry:** - Do not hardcode components in the renderer. Use a registry pattern where the `bar` layer registers components at startup.
- **Image Handling:** - Do not load images directly in `ui_toolkit`. Use the `AssetProvider` interface. If an image is missing, the `CanvasRenderer` must trigger the "No Image" fallback.

## Go Development Rules

- **Before marking any Go work as complete**:
  1. Run `golangci-lint run`
  2. Run `go clean -testcache`
  3. Run `go test -race ./... -timeout 3m ./...` (Failures only)
  4. RUn `go build`
- **Verification Workflow**:
  - All new code must be testable via `MockDriver`. Do not write code that requires a physical display/file system access to unit test.
  - If a backend-specific feature is added, it must live in `internal/ui_toolkit/backend/{name}`.

## Standards for New Features

1. **DSL First:** UI components should be declared via the `dsl` package.
2. **Genericity:** Ensure all `Props` objects in components are generic and type-safe.
3. **Decoupling:** If you find yourself importing `my_bar/internal/bar` inside `ui_toolkit`, **STOP**. Refactor to an interface/provider pattern instead.
