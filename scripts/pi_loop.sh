#!/bin/bash
set -euo pipefail

TASK_FILE="TODO.json"
LOG_FILE="pi_loop.log"
CORE_DIR_OVERRIDE=""
MAX_RETRIES=3
AUTO_MODE=false

# ---- helpers ----
die() { printf "ERROR: %s\n" "$*" >&2; exit 1; }

require_cmd() {
  command -v "$1" >/dev/null 2>&1 || die "$1 is required but not installed"
}

# ---- parse args ----
while [[ $# -gt 0 ]]; do
  case "$1" in
    --auto)          AUTO_MODE=true ;;
    --core-dir)      CORE_DIR_OVERRIDE="$2"; shift ;;
    --max-retries)   MAX_RETRIES="$2"; shift ;;
    -h|--help)
      printf "Usage: %s [--auto] [--core-dir DIR] [--max-retries N]\n" "$(basename "$0")"
      printf "  --auto          Run without interactive confirmation\n"
      printf "  --core-dir DIR  Override the core_dir from %s\n" "$TASK_FILE"
      printf "  --max-retries N Max failures before marking task as failed (default: 3)\n"
      exit 0
      ;;
    *) die "unknown flag: $1" ;;
  esac
  shift
done

# ---- preflight ----
require_cmd jq
require_cmd pi

# ---- load and validate JSON ----
if [ ! -f "$TASK_FILE" ]; then
  die "$TASK_FILE not found"
fi

JSON_DATA="$(<"$TASK_FILE")"

# Structural sanity check
if ! echo "$JSON_DATA" | jq -e '.tasks | type == "array"' > /dev/null 2>&1; then
  die "$TASK_FILE must contain a .tasks array"
fi

TOTAL_TASKS="$(echo "$JSON_DATA" | jq '.tasks | length')"
if [ "$TOTAL_TASKS" -eq 0 ]; then
  die "$TASK_FILE has no tasks in the .tasks array"
fi

# Resolve core_dir: CLI flag > JSON field > default
if [ -n "$CORE_DIR_OVERRIDE" ]; then
  CORE_DIR="$CORE_DIR_OVERRIDE"
else
  CORE_DIR="$(echo "$JSON_DATA" | jq -r '.core_dir // ""')"
  if [ -z "$CORE_DIR" ]; then
    die "No core_dir in $TASK_FILE and no --core-dir provided"
  fi
fi

printf "🔄 Starting Pi Loop: core_dir=%s  max_retries=%d  auto=%s\n" "$CORE_DIR" "$MAX_RETRIES" "$AUTO_MODE"
printf "📋 %d total tasks\n" "$TOTAL_TASKS"

# ---- main loop ----
while true; do
  # 1. Re-read (file may have been updated by the retry/fail logic)
  JSON_DATA="$(<"$TASK_FILE")"

  # 2. Get the first pending task (todo and not yet exceeded retries)
  FIRST_TASK="$(echo "$JSON_DATA" | jq \
    --argjson max "$MAX_RETRIES" \
    '.tasks | map(select(.status == "todo" and ((.retries // 0) < $max))) | .[0]')"

  TASK_ID="$(echo "$FIRST_TASK" | jq -r '.id // "null"')"

  if [ "$TASK_ID" = "null" ]; then
    # Check if any failed tasks remain
    FAILED_COUNT="$(echo "$JSON_DATA" | jq '[.tasks[] | select(.status == "failed")] | length')"
    DONE_COUNT="$(echo "$JSON_DATA" | jq '[.tasks[] | select(.status == "done")] | length')"

    if [ "$FAILED_COUNT" -gt 0 ]; then
      printf "\n⚠️  No retriable tasks remain. %d done, %d failed.\n" "$DONE_COUNT" "$FAILED_COUNT"
    else
      printf "\n✅ All %d tasks complete!\n" "$TOTAL_TASKS"
    fi
    break
  fi

  TASK_TITLE="$(echo "$FIRST_TASK" | jq -r '.title')"
  TASK_DESC="$(echo "$FIRST_TASK" | jq -r '.description')"
  TASK_RETRIES="$(echo "$FIRST_TASK" | jq -r '.retries // 0')"
  TASK_TAGS="$(echo "$FIRST_TASK" | jq -r '(.tags // []) | join(", ")')"
  TASK_FILES="$(echo "$FIRST_TASK" | jq -r --arg cd "$CORE_DIR" '(.files // []) | map($cd + "/" + .) | join("\n")')"
  TASK_REFS="$(echo "$FIRST_TASK" | jq -r '(.refs // []) | join("\n")')"
  REMAINING="$(echo "$JSON_DATA" | jq --argjson max "$MAX_RETRIES" '[.tasks[] | select(.status == "todo" and ((.retries // 0) < $max))] | length')"

  printf "\n--------------------------------------------------\n"
  printf "🛠️  TASK: %s — %s\n" "$TASK_ID" "$TASK_TITLE"
  if [ "$TASK_RETRIES" -gt 0 ]; then
    printf "🔁  Attempt %d/%d\n" "$((TASK_RETRIES + 1))" "$MAX_RETRIES"
  fi
  printf "📊  %d task(s) remaining\n" "$REMAINING"
  printf -- "--------------------------------------------------\n"

  # 3. Gather context from CORE_DIR
  if [ -d "$CORE_DIR" ]; then
    TOWER_CONTEXT="$(find "$CORE_DIR" -maxdepth 3 -name '*.go' -not -path '*/.*' 2>/dev/null | sort || true)"
  else
    printf "ℹ️  Directory %s does not exist yet (expected on first task)\n" "$CORE_DIR"
    TOWER_CONTEXT="(directory does not exist yet — you will create it)"
  fi

  # 4. Gather toolkit reference files (interfaces, patterns)
  TOOLKIT_INTERFACES="$(find toolkit -maxdepth 3 -name 'interfaces.go' -o -name '*.interfaces.go' 2>/dev/null | sort || true)"

  # 5. Gather sibling app patterns (for structural reference)
  APP_PATTERNS="$(find apps -maxdepth 2 -name 'interfaces.go' -o -name 'main.go' 2>/dev/null | sort || true)"

  # 6. Build the full task queue table for context
  TASK_QUEUE="$(echo "$JSON_DATA" | jq -r '.tasks | map("  [\(.status)] \(.id): \(.title)") | join("\n")')"

  # 7. Construct the prompt for Pi Agent
  PROMPT=$(cat <<PROMPT_EOF
══════════════════════════════════════════════════
  PI LOOP — AUTOMATED TASK EXECUTION
══════════════════════════════════════════════════

PROJECT: Search Tower
WORKSPACE ROOT: $(pwd)

── TASK QUEUE ───────────────────────────────────
${TASK_QUEUE}
── CURRENT TASK ─────────────────────────────────
  ID:      $TASK_ID
  TITLE:   $TASK_TITLE
  TAGS:    ${TASK_TAGS:-(none)}
  RETRIES: $TASK_RETRIES / $MAX_RETRIES

  DESCRIPTION:
$TASK_DESC

── EXPECTED FILES (create or modify) ────────────
$TASK_FILES

── REFERENCE FILES (study these for patterns) ───
$TASK_REFS

── FILES ALREADY IN $CORE_DIR ──────────────────
${TOWER_CONTEXT:-"(none)"}

── TOOLKIT INTERFACES (for DI / boundary patterns) ──
$TOOLKIT_INTERFACES

── SIBLING APP PATTERNS (for structural reference) ──
$APP_PATTERNS

── FILE NAMING CONVENTIONS (from AGENTS.md) ─────
  Implementation:  *.component.go
  Interfaces:      *.interfaces.go
  Logic/Metrics:   metrics.go or tracker.go
  Tests:           *_test.go (alongside source)

── WORKFLOW ─────────────────────────────────────
1. Read the REFERENCE FILES first to learn patterns.
2. Create or modify the EXPECTED FILES listed above.
3. Follow Dependency Isolation: toolkit/ must NOT import apps/.
4. Consume interfaces — do not import concrete types across boundaries.
5. Run: gofmt -s -w .
6. Run: ./scripts/verify.sh
7. Only exit when verify.sh passes (exit 0).

── BOUNDARY RULES (from AGENTS.md) ──────────────
  - toolkit/ MUST NOT import from apps/ (enforced by depguard).
  - If you need shared logic: extract interface into toolkit/, implement in apps/.
  - State mutations ONLY via flux.Store.
  - Use DI (constructor injection), no package-level runtime state.
  - Errors: wrap with context: fmt.Errorf("search_tower/<pkg>: %w", err).
PROMPT_EOF
)

  # 5. Call Pi Agent (stdout + log, stderr to terminal only)
  printf "%s\n" "$PROMPT" | pi --provider openai-codex --model gpt-5.3-codex -p 2>&1 | tee -a "$LOG_FILE"
  AGENT_EXIT="${PIPESTATUS[0]}"

  if [ $AGENT_EXIT -ne 0 ]; then
    printf "⚠️  pi agent exited with code %d.\n" "$AGENT_EXIT"

    # Increment retries
    NEW_JSON="$(echo "$JSON_DATA" | jq --arg tid "$TASK_ID" '
      .tasks |= map(
        if .id == $tid then .retries = ((.retries // 0) + 1) else . end
      )')"

    RETRY_COUNT="$(echo "$NEW_JSON" | jq -r --arg tid "$TASK_ID" '.tasks[] | select(.id == $tid) | .retries')"

    if [ "$RETRY_COUNT" -ge "$MAX_RETRIES" ]; then
      NEW_JSON="$(echo "$NEW_JSON" | jq --arg tid "$TASK_ID" '
        .tasks |= map(if .id == $tid then .status = "failed" else . end)
      ')"
      printf "❌ Task %s failed after %d attempt(s). Marked as failed.\n" "$TASK_ID" "$RETRY_COUNT"
    else
      printf "🔁 Task %s will retry (%d/%d).\n" "$TASK_ID" "$RETRY_COUNT" "$MAX_RETRIES"
      if ! $AUTO_MODE; then
        read -rp "Continue to next retry? (y/n): " confirm
        if [ "$confirm" != "y" ]; then
          printf "Exiting loop.\n"
          break
        fi
      fi
    fi

    # Write updated JSON
    TMPFILE="${TASK_FILE}.tmp.$$"
    printf "%s\n" "$NEW_JSON" > "$TMPFILE"
    mv "$TMPFILE" "$TASK_FILE"

  else
    # Agent succeeded
    if $AUTO_MODE; then
      confirm="y"
    else
      read -rp "🚀 Task $TASK_ID finished? Mark as done? (y/n): " confirm
    fi

    if [ "$confirm" = "y" ]; then
      NEW_JSON="$(echo "$JSON_DATA" | jq --arg tid "$TASK_ID" '
        .tasks |= map(
          if .id == $tid then .status = "done" | del(.retries) else . end
        )')"

      TMPFILE="${TASK_FILE}.tmp.$$"
      printf "%s\n" "$NEW_JSON" > "$TMPFILE"
      mv "$TMPFILE" "$TASK_FILE"

      printf "✅ Task %s marked as done. Moving to next...\n" "$TASK_ID"
    else
      printf "⚠️  Task not marked as done. Exiting loop.\n"
      break
    fi
  fi
done
