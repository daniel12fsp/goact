#!/usr/bin/env bash
set -Eeuo pipefail

BAR_LAUNCHER="${BAR_LAUNCHER:-/mnt/6e55b6e6-2f8f-4cf8-9f04-e2e2cfb28569/home/code/personal/mydotfiles/linux/bin/launch_bar.sh}"
BAR_PID_FILE="${BAR_PID_FILE:-/tmp/my_bar.pid}"
BAR_LOG_FILE="${BAR_LOG_FILE:-/tmp/my_bar.log}"
TIMEOUT_SECONDS="${TIMEOUT_SECONDS:-5}"
POLL_SECONDS="${POLL_SECONDS:-0.25}"
RESTARTS="${RESTARTS:-3}"
LOOPS="${LOOPS:-1}"
ATTACH_REGEX="${ATTACH_REGEX:-operation=tray_item_attach.*slack|slack.*operation=tray_item_attach}"
SLACK_CMD="${SLACK_CMD:-}"
SLACK_MATCH_REGEX="${SLACK_MATCH_REGEX:-}"
RUN_DIR="${RUN_DIR:-/tmp/slack-tray-recovery.$(date +%Y%m%d-%H%M%S)}"
SLACK_PROFILE_DIR="${SLACK_PROFILE_DIR:-$RUN_DIR/slack-profile}"
REDOCKER_DONE=0
LAST_LAUNCHER_LOG=""

usage() {
  cat <<EOF
Usage: $0 --redocker-done [options]

Options:
  --redocker-done       Required. Confirms you manually reset/redockered first.
  --loops N             Repeat full two-phase recovery N times. 0 = forever. Default: $LOOPS
  --timeout seconds     Per attach timeout. Default: $TIMEOUT_SECONDS
  --attach-regex regex  grep -E -i regex required in bar log. Default: $ATTACH_REGEX
  --slack-cmd command   Slack launch command. Default: /snap/bin/slack when present.
  --slack-match-regex r pgrep -f regex for the Slack instance under test.
  --bar-launcher path   Full bar launcher. Default: $BAR_LAUNCHER
  -h, --help            Show this help.

Environment overrides: BAR_LAUNCHER BAR_PID_FILE BAR_LOG_FILE TIMEOUT_SECONDS
POLL_SECONDS RESTARTS LOOPS ATTACH_REGEX SLACK_CMD RUN_DIR
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --redocker-done) REDOCKER_DONE=1; shift ;;
    --loops) LOOPS="$2"; shift 2 ;;
    --timeout) TIMEOUT_SECONDS="$2"; shift 2 ;;
    --attach-regex) ATTACH_REGEX="$2"; shift 2 ;;
    --slack-cmd) SLACK_CMD="$2"; shift 2 ;;
    --slack-match-regex) SLACK_MATCH_REGEX="$2"; shift 2 ;;
    --bar-launcher) BAR_LAUNCHER="$2"; shift 2 ;;
    -h|--help) usage; exit 0 ;;
    *) echo "error: unknown argument: $1" >&2; usage >&2; exit 2 ;;
  esac
done

if [[ "$REDOCKER_DONE" != 1 ]]; then
  echo "error: missing --redocker-done; manually redocker/reset the bar runtime first" >&2
  exit 2
fi
if [[ ! -x "$BAR_LAUNCHER" ]]; then
  echo "error: bar launcher is not executable: $BAR_LAUNCHER" >&2
  exit 2
fi
mkdir -p "$RUN_DIR"
SUMMARY="$RUN_DIR/summary.tsv"
printf 'iteration\tphase\tstep\tstatus\tbar_pid\tslack_pids\tlog\n' > "$SUMMARY"

log() { printf '[%s] %s\n' "$(date +%H:%M:%S)" "$*"; }

resolve_slack_cmd() {
  if [[ -n "$SLACK_CMD" ]]; then
    return 0
  fi
  if [[ -x /snap/bin/slack ]]; then
    SLACK_CMD="/snap/bin/slack"
    return 0
  fi
  if command -v slack >/dev/null 2>&1; then
    SLACK_CMD="$(command -v slack)"
    return 0
  fi
  if command -v flatpak >/dev/null 2>&1 && flatpak info com.slack.Slack >/dev/null 2>&1; then
    SLACK_CMD="flatpak run com.slack.Slack"
    SLACK_MATCH_REGEX="com\\.slack\\.Slack"
    return 0
  fi
  return 1
}

slack_pids() {
  if [[ -n "$SLACK_MATCH_REGEX" ]]; then
    pgrep -f "$SLACK_MATCH_REGEX" |
      awk -v self="$$" '$1 != self {print $1}' | sort -n -u | tr '\n' ' ' | sed 's/[[:space:]]*$//'
    return 0
  fi
  { pgrep -x slack || true; pgrep -x Slack || true; pgrep -f 'com\.slack\.Slack' || true; } |
    awk -v self="$$" '$1 != self {print $1}' | sort -n -u | tr '\n' ' ' | sed 's/[[:space:]]*$//'
}

bar_pid() {
  if [[ -f "$BAR_PID_FILE" ]]; then
    local pid
    pid="$(tr -dc '0-9' < "$BAR_PID_FILE" || true)"
    if [[ -n "$pid" ]] && kill -0 "$pid" 2>/dev/null; then
      printf '%s\n' "$pid"
    fi
  fi
}

wait_until() {
  local deadline expr
  deadline=$((SECONDS + TIMEOUT_SECONDS))
  expr="$1"
  while (( SECONDS <= deadline )); do
    if eval "$expr"; then
      return 0
    fi
    sleep "$POLL_SECONDS"
  done
  return 1
}

ensure_slack_running() {
  local cmd
  resolve_slack_cmd || {
    echo "error: Slack executable not found; set --slack-cmd or install Slack" >&2
    return 1
  }
  cmd="$SLACK_CMD"
  log "launching Slack: $cmd"
  nohup bash -lc "$cmd" >/dev/null 2>&1 &
  wait_until '[[ -n "$(slack_pids)" ]]'
}

stop_slack() {
  local pids kill_log
  pids="$(slack_pids)"
  [[ -z "$pids" ]] && return 0
  kill_log="$RUN_DIR/stop_slack.$(date +%s%N).log"
  log "stopping Slack PIDs: $pids"
  # shellcheck disable=SC2086
  if ! kill -TERM $pids >"$kill_log" 2>&1; then
    echo "warning: TERM failed for one or more Slack PIDs; see $kill_log" >&2
  fi
  if ! wait_until '[[ -z "$(slack_pids)" ]]'; then
    pids="$(slack_pids)"
    # shellcheck disable=SC2086
    if ! kill -KILL $pids >>"$kill_log" 2>&1; then
      echo "warning: KILL failed for one or more Slack PIDs; see $kill_log" >&2
    fi
  fi
  if ! wait_until '[[ -z "$(slack_pids)" ]]'; then
    while read -r win; do
      [[ -z "$win" ]] && continue
      xdotool windowactivate --sync "$win" key ctrl+q >>"$kill_log" 2>&1 || true
    done < <(xdotool search --onlyvisible --class Slack 2>>"$kill_log" || true)
  fi
  if ! wait_until '[[ -z "$(slack_pids)" ]]'; then
    echo "error: unable to stop Slack; pids still alive: $(slack_pids)" >&2
    echo "       close Slack manually, run redocker/reset, or set SLACK_CMD to a controllable Slack launcher" >&2
    echo "       kill log: $kill_log" >&2
    return 1
  fi
}

stop_bar() {
  local pid
  pid="$(bar_pid || true)"
  [[ -z "$pid" ]] && return 0
  log "stopping bar PID: $pid"
  kill -TERM "$pid" 2>/dev/null || true
  if ! wait_until '! kill -0 "'$pid'" 2>/dev/null'; then
    kill -KILL "$pid" 2>/dev/null || true
  fi
}

start_bar() {
  LAST_LAUNCHER_LOG="$RUN_DIR/launcher.$(date +%s%N).log"
  log "launching full bar: $BAR_LAUNCHER"
  if ! "$BAR_LAUNCHER" >"$LAST_LAUNCHER_LOG" 2>&1; then
    echo "error: bar launcher failed: $LAST_LAUNCHER_LOG" >&2
    return 1
  fi
  if ! wait_until '[[ -n "$(bar_pid)" ]]'; then
    echo "error: bar PID did not appear after launcher: $LAST_LAUNCHER_LOG" >&2
    return 1
  fi
}

copy_bar_log() {
  local dst="$1"
  if [[ -f "$BAR_LOG_FILE" ]]; then
    cp "$BAR_LOG_FILE" "$dst"
  else
    : > "$dst"
  fi
}

record() {
  local iter="$1" phase="$2" step="$3" status="$4" log_path="$5"
  local bp sp
  bp="$(bar_pid || true)"
  sp="$(slack_pids)"
  printf '%s\t%s\t%s\t%s\t%s\t%s\t%s\n' "$iter" "$phase" "$step" "$status" "${bp:-none}" "${sp:-none}" "$log_path" >> "$SUMMARY"
}

assert_recovered() {
  local iter="$1" phase="$2" step="$3" out_log="$4"
  local deadline=$((SECONDS + TIMEOUT_SECONDS))
  while (( SECONDS <= deadline )); do
    if [[ -z "$(slack_pids)" ]]; then
      echo "warning: Slack PID died during $phase/$step; relaunching with: $SLACK_CMD" >&2
      ensure_slack_running || {
        copy_bar_log "$out_log"
        record "$iter" "$phase" "$step" "FAIL_SLACK_PID" "$out_log"
        echo "error: Slack PID died during $phase/$step" >&2
        return 1
      }
      deadline=$((SECONDS + TIMEOUT_SECONDS))
    fi
    if [[ -z "$(bar_pid)" ]]; then
      copy_bar_log "$out_log"
      record "$iter" "$phase" "$step" "FAIL_BAR_PID" "$out_log"
      echo "error: bar PID died during $phase/$step" >&2
      return 1
    fi
    if [[ -f "$BAR_LOG_FILE" ]] && grep -Eiq "$ATTACH_REGEX" "$BAR_LOG_FILE"; then
      copy_bar_log "$out_log"
      record "$iter" "$phase" "$step" "PASS" "$out_log"
      return 0
    fi
    sleep "$POLL_SECONDS"
  done
  copy_bar_log "$out_log"
  record "$iter" "$phase" "$step" "FAIL_ATTACH_LOG" "$out_log"
  echo "error: no Slack tray attach log for $phase/$step within ${TIMEOUT_SECONDS}s" >&2
  echo "       regex: $ATTACH_REGEX" >&2
  echo "       log: $out_log" >&2
  return 1
}

restart_and_check() {
  local iter="$1" phase="$2" step="$3" out_log="$4"
  if ! start_bar; then
    record "$iter" "$phase" "$step" "FAIL_BAR_START" "${LAST_LAUNCHER_LOG:-none}"
    return 1
  fi
  assert_recovered "$iter" "$phase" "$step" "$out_log"
}

run_phase_slack_before_bar() {
  local iter="$1" phase="slack_before_bar" r
  stop_bar
  stop_slack
  ensure_slack_running
  restart_and_check "$iter" "$phase" "initial_attach" "$RUN_DIR/$iter.$phase.initial.log"
  for r in $(seq 1 "$RESTARTS"); do
    restart_and_check "$iter" "$phase" "restart_$r" "$RUN_DIR/$iter.$phase.restart_$r.log"
  done
}

run_phase_slack_after_bar() {
  local iter="$1" phase="slack_after_bar" r
  stop_bar
  stop_slack
  if ! start_bar; then
    record "$iter" "$phase" "initial_start" "FAIL_BAR_START" "${LAST_LAUNCHER_LOG:-none}"
    return 1
  fi
  ensure_slack_running
  assert_recovered "$iter" "$phase" "initial_attach" "$RUN_DIR/$iter.$phase.initial.log"
  for r in $(seq 1 "$RESTARTS"); do
    restart_and_check "$iter" "$phase" "restart_$r" "$RUN_DIR/$iter.$phase.restart_$r.log"
  done
}

print_summary() {
  echo
  echo "logs_dir: $RUN_DIR"
  column -t -s $'\t' "$SUMMARY" || cat "$SUMMARY"
}

main() {
  resolve_slack_cmd || {
    echo "error: Slack executable not found; set --slack-cmd or install Slack" >&2
    return 1
  }
  log "logs: $RUN_DIR"
  log "slack command: $SLACK_CMD"
  [[ -n "$SLACK_MATCH_REGEX" ]] && log "slack pid regex: $SLACK_MATCH_REGEX"
  local iter=1
  while :; do
    log "iteration $iter: slack before bar"
    run_phase_slack_before_bar "$iter"
    log "iteration $iter: slack after bar"
    run_phase_slack_after_bar "$iter"
    if [[ "$LOOPS" != 0 && "$iter" -ge "$LOOPS" ]]; then
      break
    fi
    iter=$((iter + 1))
  done
  print_summary
  log "bar left visible; Slack left running"
}

trap 'status=$?; if [[ $status -ne 0 ]]; then print_summary; fi; exit $status' EXIT
main
