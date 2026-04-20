#!/usr/bin/env bash

set -euo pipefail

SCREEN="${1:-0}"
DISPLAY_VALUE="${DISPLAY:-:0}"
ATOM="_NET_SYSTEM_TRAY_S${SCREEN}"

if ! command -v xprop >/dev/null 2>&1; then
  echo "error: xprop is required" >&2
  exit 1
fi

echo "[tray-debug] DISPLAY=${DISPLAY_VALUE} SCREEN=${SCREEN}"
echo "[tray-debug] querying root atom: ${ATOM}"

ROOT_LINE="$(DISPLAY="${DISPLAY_VALUE}" xprop -root "${ATOM}" 2>/dev/null || true)"
if [[ -z "${ROOT_LINE}" ]] || [[ "${ROOT_LINE}" == *"not found"* ]]; then
  echo "[tray-debug] no tray owner (atom not found or unset)"
  exit 0
fi

echo "[tray-debug] ${ROOT_LINE}"

OWNER_RAW="$(echo "${ROOT_LINE}" | sed -n 's/.*# \(0x[0-9a-fA-F]\+\).*/\1/p')"
if [[ -z "${OWNER_RAW}" ]]; then
  OWNER_RAW="$(echo "${ROOT_LINE}" | sed -n 's/.*= \([0-9]\+\).*/\1/p')"
fi

if [[ -z "${OWNER_RAW}" ]]; then
  echo "[tray-debug] could not parse owner window id"
  exit 1
fi

OWNER_DEC=$((OWNER_RAW))
printf '[tray-debug] owner window: raw=%s dec=%d hex=0x%x\n' "${OWNER_RAW}" "${OWNER_DEC}" "${OWNER_DEC}"

echo "[tray-debug] window properties:"
DISPLAY="${DISPLAY_VALUE}" xprop -id "${OWNER_RAW}" WM_CLASS WM_NAME _NET_WM_NAME _NET_WM_PID 2>/dev/null || true

PID="$(DISPLAY="${DISPLAY_VALUE}" xprop -id "${OWNER_RAW}" _NET_WM_PID 2>/dev/null | sed -n 's/.*= \([0-9]\+\).*/\1/p' || true)"
if [[ -n "${PID}" ]]; then
  echo "[tray-debug] owner pid: ${PID}"
  if [[ -r "/proc/${PID}/cmdline" ]]; then
    CMD="$(tr '\0' ' ' < "/proc/${PID}/cmdline" | sed 's/[[:space:]]\+$//')"
    echo "[tray-debug] owner cmd: ${CMD}"
  else
    echo "[tray-debug] owner cmd: unavailable (/proc/${PID}/cmdline not readable)"
  fi
else
  echo "[tray-debug] owner pid: unavailable (_NET_WM_PID missing)"
fi
