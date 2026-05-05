# LLM Context Baseline

Use this file to capture before/after results for context optimization.

Token measurement note:
- Prompt tokens are tracked with a stable proxy in this document: `wc -w` word count over included files.
- This keeps comparisons deterministic even when providers change tokenizers.

## Representative Tasks

1. Add a new module.
2. Modify DSL prop flow.
3. Fix render output defect.
4. Adjust layout behavior.
5. Update module config path.

## Baseline Measurements

| Task | Prompt Tokens | Files Loaded | First-Pass Result | Notes |
| --- | ---: | ---: | --- | --- |
| Add module | 12612 | 37 | Not run | Broad package-level context |
| DSL prop flow | 4934 | 25 | Not run | DSL + most UI component files |
| Render defect | 13579 | 37 | Not run | Render/UI broad sweep |
| Layout change | 7805 | 27 | Not run | Flex + UI + component broad load |
| Config path update | 13179 | 38 | Not run | Full components directory load |

## Post-Optimization Measurements

| Task | Prompt Tokens | Files Loaded | First-Pass Result | Notes |
| --- | ---: | ---: | --- | --- |
| Add module | 2918 | 8 | Not run | Tiered + module-local files only |
| DSL prop flow | 2844 | 8 | Not run | Targeted DSL/materialization subset |
| Render defect | 5396 | 10 | Not run | Render path focused files |
| Layout change | 4792 | 7 | Not run | Layout core set |
| Config path update | 2707 | 7 | Not run | Config + module-local context |

## Comparison

| Task | Token Reduction | File Reduction |
| --- | ---: | ---: |
| Add module | 76.9% | 78.4% |
| DSL prop flow | 42.4% | 68.0% |
| Render defect | 60.3% | 73.0% |
| Layout change | 38.6% | 74.1% |
| Config path update | 79.5% | 81.6% |

## Summary

- Average token reduction: 59.5% (word-count proxy)
- First-pass success change: Pending task execution benchmark
- Regressions observed: None from lint/test/build validation

<!-- llmctx-eval:start -->
## Hybrid Routing Evaluation (2026-04-22)

Command used for each task:
- `go run ./tools/context-pack --repo ui_toolkit --max-files 12 --max-tokens 5000 --task "..."`

| Task | Route | Mode | Confidence | Prompt Tokens | Files Loaded | Summarized Files |
| --- | --- | --- | ---: | ---: | ---: | ---: |
| Add module | `component-ram` | hybrid | 0.60 | 4727 | 12 | 0 |
| DSL prop flow | `runtime-rebuild` | hybrid | 0.40 | 6108 | 12 | 1 |
| Render defect | `render` | hybrid | 0.64 | 6515 | 7 | 2 |
| Layout change | `render` | hybrid | 0.40 | 6518 | 7 | 3 |
| Config path update | `module-lifecycle` | hybrid | 0.44 | 5783 | 12 | 1 |
<!-- llmctx-eval:end -->
