#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT_DIR"

export TIMEOUT="${TIMEOUT:-5m}"
VERIFY_GO_P="${VERIFY_GO_P:-2}"
VERIFY_LOG_DIR="$(mktemp -d "${TMPDIR:-/tmp}/verify.XXXXXX")"

now_ms() {
  date +%s%3N
}

require_runtime() {
  if ((BASH_VERSINFO[0] < 5 || (BASH_VERSINFO[0] == 5 && BASH_VERSINFO[1] < 1))); then
    echo "bash 5.1+ is required for wait -n -p" >&2
    exit 2
  fi

  if ! command -v setsid >/dev/null 2>&1; then
    echo "setsid is required" >&2
    exit 2
  fi
}

print_step_summary() {
  local name="$1"
  local cmd="$2"
  local duration="$3"
  local status="$4"
  local log="${5:-}"

  echo "STEP ${name} ${cmd} duration_ms=${duration} status=${status}"
  if [[ -n "$log" ]]; then
    echo "full output: $log"
  fi
}

step_log_path() {
  local name="$1"

  echo "${VERIFY_LOG_DIR}/verify.${name}.$$.log"
}

run_step() {
  local name="$1"
  shift

  local cmd="$*"
  local log
  local start
  local end
  local duration
  local status

  log="$(step_log_path "$name")"
  start="$(now_ms)"

  if "$@" >"$log" 2>&1; then
    status=0
  else
    status="$?"
  fi

  end="$(now_ms)"
  duration=$((end - start))
  print_step_summary "$name" "$cmd" "$duration" "$status" "$log"

  if [[ "$status" -ne 0 ]]; then
    echo "re run failing steps: $cmd"
    emit_hint "$name" "$log"
    exit "$status"
  fi
}

active_pids=()
declare -A step_name_by_pid=()
declare -A step_log_by_pid=()
declare -A step_log_by_name=()
declare -A step_start_by_pid=()
declare -A step_status_by_name=()
declare -A step_duration_by_name=()
declare -A step_cmd_by_name=()

remove_active_pid() {
  local finished_pid="$1"
  local pid
  local remaining=()

  for pid in "${active_pids[@]}"; do
    if [[ "$pid" != "$finished_pid" ]]; then
      remaining+=("$pid")
    fi
  done

  active_pids=("${remaining[@]}")
}

kill_active_groups() {
  local signal="$1"
  local pid

  for pid in "${active_pids[@]}"; do
    kill "-${signal}" -- "-${pid}" 2>/dev/null || true
  done
}

stop_active_groups() {
  local pid

  kill_active_groups TERM
  sleep 1
  kill_active_groups KILL

  for pid in "${active_pids[@]}"; do
    wait "$pid" 2>/dev/null || true
  done

  active_pids=()
}

on_signal() {
  stop_active_groups
  exit 130
}

trap on_signal INT TERM

launch_parallel_step() {
  local name="$1"
  shift

  local cmd="$*"
  local log
  local start
  local pid

  log="$(step_log_path "$name")"
  start="$(now_ms)"

  setsid bash -c 'exec "$@"' bash "$@" >"$log" 2>&1 &
  pid="$!"

  active_pids+=("$pid")
  step_name_by_pid["$pid"]="$name"
  step_log_by_pid["$pid"]="$log"
  step_log_by_name["$name"]="$log"
  step_start_by_pid["$pid"]="$start"
  step_cmd_by_name["$name"]="$cmd"
}

# run_parallel_group runs vet/build/test_race concurrently for one build tag.
# Args: <suffix> [go_tag_args...]
#   suffix       - "" for the default (X11) tag, "_nox11" for the headless tag.
#   go_tag_args  - extra args forwarded to each go command (e.g. -tags nox11).
# Emits STEP lines: vet<suffix>, build<suffix>, test_race<suffix>, parallel<suffix>.
run_parallel_group() {
  local suffix="$1"; shift
  local -a go_args=("$@")

  local vet_name="vet${suffix}"
  local build_name="build${suffix}"
  local test_name="test_race${suffix}"
  local group_name="parallel${suffix}"

  local group_start
  local group_end
  local group_duration
  local finished_pid
  local status
  local name
  local end
  local duration

  active_pids=()
  step_name_by_pid=()
  step_log_by_pid=()
  step_log_by_name=()
  step_start_by_pid=()
  step_status_by_name=()
  step_duration_by_name=()
  step_cmd_by_name=()

  group_start="$(now_ms)"

  launch_parallel_step "$vet_name" go vet "${go_args[@]}" -p "$VERIFY_GO_P" ./...
  launch_parallel_step "$build_name" go build "${go_args[@]}" -p "$VERIFY_GO_P" ./...
  launch_parallel_step "$test_name" go test -race "${go_args[@]}" -p "$VERIFY_GO_P" -timeout "$TIMEOUT" ./...

  while ((${#active_pids[@]} > 0)); do
    finished_pid=""
    if wait -n -p finished_pid "${active_pids[@]}"; then
      status=0
    else
      status="$?"
    fi

    if [[ -z "$finished_pid" ]]; then
      stop_active_groups
      echo "parallel wait failed" >&2
      exit "$status"
    fi

    name="${step_name_by_pid[$finished_pid]}"
    end="$(now_ms)"
    duration=$((end - step_start_by_pid[$finished_pid]))

    step_status_by_name["$name"]="$status"
    step_duration_by_name["$name"]="$duration"
    remove_active_pid "$finished_pid"

    if [[ "$status" -ne 0 ]]; then
      stop_active_groups
      print_step_summary "$name" "${step_cmd_by_name[$name]}" "$duration" "$status" "${step_log_by_pid[$finished_pid]}"
      echo "re run failing steps: ${step_cmd_by_name[$name]}"
      emit_hint "$name" "${step_log_by_pid[$finished_pid]}"
      exit "$status"
    fi
  done

  group_end="$(now_ms)"
  group_duration=$((group_end - group_start))

  for name in "$vet_name" "$build_name" "$test_name"; do
    print_step_summary "$name" "${step_cmd_by_name[$name]}" "${step_duration_by_name[$name]}" "${step_status_by_name[$name]}" "${step_log_by_name[$name]}"
  done
  print_step_summary "$group_name" "$vet_name $build_name $test_name" "$group_duration" 0
}

declare -A STEP_HINT_GREP=(
  [lint]="grep -E '\.go:[0-9]+:'"
  [deadcode]="grep -E '(^deadcode:|\.go:[0-9]+| is unused$)'"
  [vet]="grep -E '(^#|\.go:[0-9]+)'"
  [build]="grep -E '(^#|\.go:[0-9]+)'"
  [test_race]="grep -E '(--- FAIL|panic|\.go:[0-9]+|^FAIL\b)'"
  [vet_nox11]="grep -E '(^#|\.go:[0-9]+)'"
  [build_nox11]="grep -E '(^#|\.go:[0-9]+)'"
  [test_race_nox11]="grep -E '(--- FAIL|panic|\.go:[0-9]+|^FAIL\b)'"
)

emit_hint() {
  local name="$1"
  local log="$2"
  local grep_cmd="${STEP_HINT_GREP[$name]:-}"

  if [[ -z "$grep_cmd" ]]; then
    return 0
  fi

  local hint_output
  hint_output="$(eval "$grep_cmd" "$log" 2>/dev/null || true)"
  if [[ -n "$hint_output" ]]; then
    echo "$hint_output"
  fi
}

require_runtime

echo "logs_dir: ${VERIFY_LOG_DIR}"

run_step fmt golangci-lint fmt ./...
run_step lint golangci-lint run --fix ./...
run_step deadcode deadcode -test ./...
run_parallel_group ""                    # default (X11) tag
run_parallel_group "_nox11" -tags nox11  # headless tag — X11/headless parity guard
