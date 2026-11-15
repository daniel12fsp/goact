#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

export COVERAGE_THRESHOLD="${COVERAGE_THRESHOLD:=95}"
export TIMEOUT="${TIMEOUT:-5m}"

# Thin shim: the verifier is implemented in Go under ./verify.
VERIFY_BIN="$(mktemp /tmp/verify.XXXXXX)"

go build -o "$VERIFY_BIN" ./verify

should_start_xvfb() {
  # Don't start for help/list-only commands.
  for a in "$@"; do
    case "$a" in
      --help|-h|--list-steps)
        return 1
        ;;
    esac
  done

  # If RUN_INTEGRATION is disabled, don't start.
  if [[ "${RUN_INTEGRATION:-true}" =~ ^(0|false|no|off)$ ]]; then
    return 1
  fi

  # If no step filters were provided, integration will run.
  if [[ "$#" -eq 0 ]]; then
    return 0
  fi

  # If any provided step is "integration", it will run.
  for a in "$@"; do
    if [[ "$a" == "integration" ]]; then
      return 0
    fi
  done

  return 1
}

start_xvfb() {
  local display

  # If user specified a display, use it directly.
  if [[ -n "${VERIFY_XVFB_DISPLAY:-}" ]]; then
    display="$VERIFY_XVFB_DISPLAY"
  else
    # Let Xvfb pick a free display number automatically via -displayfd.
    local tmpdir
    tmpdir="$(mktemp -d /tmp/verify-xvfb.XXXXXX)"
    local display_file="$tmpdir/display"
    # Open fd 3 for reading, start Xvfb writing to it.
    exec 3<> "$display_file"
    Xvfb -displayfd 3 -screen 0 1920x1080x24 -nolisten tcp -ac >/dev/null 2>&1 &
    XVFB_PID=$!
    # Give Xvfb a moment to write the display number, then read it.
    sleep 0.3
    local display_num
    display_num="$(cat "$display_file" 2>/dev/null || true)"
    rm -rf "$tmpdir"
    exec 3>&-
    if [[ -z "$display_num" ]]; then
      echo "[verify] Xvfb failed to auto-select display" >&2
      exit 1
    fi
    display=":$display_num"
    echo "[verify] Xvfb auto-selected display $display (pid=$XVFB_PID)" >&2
  fi

  export DISPLAY="$display"

  local display_num="${display#:}"
  local lock_file="/tmp/.X${display_num}-lock"
  local sock_file="/tmp/.X11-unix/X${display_num}"

  # If we didn't start Xvfb ourselves (explicit display), kill any existing server.
  if [[ -n "${VERIFY_XVFB_DISPLAY:-}" ]]; then
    if [[ -f "$lock_file" ]]; then
      local lock_pid
      lock_pid="$(cat "$lock_file" 2>/dev/null || true)"
      if [[ -n "$lock_pid" ]] && kill -0 "$lock_pid" 2>/dev/null; then
        echo "[verify] killing existing X server on $display (pid=$lock_pid)" >&2
        kill -9 "$lock_pid" 2>/dev/null || true
        sleep 0.2
      fi
      rm -f "$lock_file" "$sock_file" || true
    fi
    Xvfb "$display" -screen 0 1920x1080x24 -nolisten tcp -ac >/dev/null 2>&1 &
    XVFB_PID=$!
  fi

  # Give Xvfb a moment to come up, then wait for it to accept connections.
  sleep 0.1
  if ! kill -0 "$XVFB_PID" 2>/dev/null; then
    echo "[verify] Xvfb failed to start (display=$display)" >&2
    exit 1
  fi

  # Some X11 utilities (xdpyinfo) can block indefinitely in misconfigured envs.
  # Probe readiness using a few lightweight clients, each guarded by `timeout`.
  probe_x() {
    local d="$1"
    if command -v xset >/dev/null 2>&1 && timeout 1s xset -display "$d" q >/dev/null 2>&1; then
      return 0
    fi
    if command -v xprop >/dev/null 2>&1 && timeout 1s xprop -display "$d" -root >/dev/null 2>&1; then
      return 0
    fi
    if command -v xrandr >/dev/null 2>&1 && timeout 1s xrandr -display "$d" --query >/dev/null 2>&1; then
      return 0
    fi
    if command -v xdpyinfo >/dev/null 2>&1 && timeout 1s xdpyinfo -display "$d" >/dev/null 2>&1; then
      return 0
    fi
    return 1
  }

  for _ in {1..40}; do
    if probe_x "$display"; then
      return 0
    fi
    sleep 0.1
  done

  echo "[verify] Xvfb did not become ready (display=$display)" >&2
  exit 1
}

cleanup() {
  if [[ -n "${XVFB_PID:-}" ]]; then
    # Best-effort: Xvfb sometimes ignores SIGTERM. Don't leave it behind.
    kill "$XVFB_PID" 2>/dev/null || true
    for _ in {1..20}; do
      if ! kill -0 "$XVFB_PID" 2>/dev/null; then
        break
      fi
      sleep 0.05
    done
    if kill -0 "$XVFB_PID" 2>/dev/null; then
      kill -9 "$XVFB_PID" 2>/dev/null || true
    fi
  fi
  # Never remove sockets belonging to an inherited host display.
  if [[ -n "${XVFB_PID:-}" && -n "${DISPLAY:-}" ]]; then
    local dn="${DISPLAY#:}"
    rm -f "/tmp/.X${dn}-lock" "/tmp/.X11-unix/X${dn}" 2>/dev/null || true
  fi
  rm -f "$VERIFY_BIN"
}
trap cleanup EXIT

if should_start_xvfb "$@"; then
  start_xvfb
fi

"$VERIFY_BIN" "$@"
exit $?
