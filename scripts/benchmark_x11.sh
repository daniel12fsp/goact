#!/usr/bin/env bash
set -euo pipefail

# ── X11 bar app benchmark with pprof interval profiling ──
# Builds bar, runs with pprof enabled, and fetches CPU/heap profiles
# at 1, 2, 3, 4 minute intervals.

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
REPORT_DIR="$PROJECT_DIR/benchmark_results/x11"
BAR_BIN="/tmp/bar_x11_bench"
PPROF_ADDR="localhost:6061"
PPROF_URL="http://${PPROF_ADDR}"

mkdir -p "$REPORT_DIR"

echo "=== X11 Bar App Benchmark ==="
echo "Project: $PROJECT_DIR"
echo "Results: $REPORT_DIR"
echo ""

cd "$PROJECT_DIR"

# ── Ensure DISPLAY is available ──
if [ -z "${DISPLAY:-}" ]; then
    echo "DISPLAY not set. Checking for Xvfb..."
    if command -v Xvfb &>/dev/null; then
        XVFB_DISPLAY=":99"
        echo "Starting Xvfb on $XVFB_DISPLAY..."
        Xvfb "$XVFB_DISPLAY" -screen 0 1920x1080x24 &
        XVFB_PID=$!
        export DISPLAY="$XVFB_DISPLAY"
        sleep 1
        echo "Xvfb started (PID=$XVFB_PID)"
    else
        echo "ERROR: No DISPLAY and Xvfb not found. Cannot run X11 benchmark."
        exit 1
    fi
else
    echo "Using existing DISPLAY=$DISPLAY"
    XVFB_PID=""
fi

# ── Build bar ──
echo ""
echo "Building bar..."
go build -o "$BAR_BIN" ./apps/bar/ 2>&1
echo "Build complete: $BAR_BIN"

# ── Start bar with pprof ──
echo ""
echo "Starting bar with pprof on $PPROF_ADDR..."
# Unset diagnostic mode to avoid stderr JSON spam during profiling.
BAR_PPROF_ADDR="$PPROF_ADDR" GOACT_OPTIONS="" "$BAR_BIN" 2>/dev/null &
BAR_PID=$!
echo "Bar PID=$BAR_PID"

# Wait for pprof endpoint to be ready.
echo "Waiting for pprof endpoint..."
for i in $(seq 1 30); do
    if curl -s -o /dev/null "$PPROF_URL/debug/pprof/" 2>/dev/null; then
        echo "pprof endpoint ready after ${i}s"
        break
    fi
    if ! kill -0 "$BAR_PID" 2>/dev/null; then
        echo "ERROR: Bar process died before pprof became available."
        wait "$BAR_PID" || true
        exit 1
    fi
    sleep 1
done

# ── Phase 1: Interval CPU + heap snapshots ──
# Take a 15s CPU profile at each checkpoint (not from start, to see current behavior).
# The heap profile is a point-in-time snapshot.
SAMPLES=(60 120 180 240)
PREV=0
SAMPLE_DURATION=10 # seconds per CPU profile snapshot

echo ""
echo "── Phase 1: Interval profiling ──"
echo "Taking ${SAMPLE_DURATION}s CPU profiles at ${SAMPLES[*]}s marks"

rm -f "$REPORT_DIR"/runtime_stats.txt

for t in "${SAMPLES[@]}"; do
    SLEEP=$((t - PREV - SAMPLE_DURATION))
    if [ "$SLEEP" -gt 0 ]; then
        echo "Sleeping ${SLEEP}s until checkpoint..."
        sleep "$SLEEP"
    fi
    echo ""
    echo ">>> Checkpoint: ${t}s mark"

    # CPU profile (blocks for SAMPLE_DURATION seconds).
    echo "  Capturing CPU profile (${SAMPLE_DURATION}s)..."
    curl -s -o "$REPORT_DIR/cpu_${t}s.prof" "$PPROF_URL/debug/pprof/profile?seconds=${SAMPLE_DURATION}" &
    CPU_CURL_PID=$!

    # While CPU profile is capturing, grab a heap snapshot (instant).
    sleep 2
    echo "  Capturing heap profile..."
    curl -s -o "$REPORT_DIR/heap_${t}s.prof" "$PPROF_URL/debug/pprof/heap"

    wait "$CPU_CURL_PID"

    # Grab goroutine count snapshot.
    GOROUTINES=$(curl -s "$PPROF_URL/debug/pprof/goroutine?debug=1" | head -1 | grep -oP '\d+' || echo "N/A")
    echo "  Runtime stats: goroutines=$GOROUTINES"

    # Record runtime stats.
    {
        echo "=== ${t}s mark ==="
        echo "goroutines=$GOROUTINES"
        echo ""
    } >> "$REPORT_DIR/runtime_stats.txt"

    PREV=$t
done

# ── Phase 2: Final heap and allocs ──
echo ""
echo "── Phase 2: Final snapshots ──"
curl -s -o "$REPORT_DIR/heap_final.prof" "$PPROF_URL/debug/pprof/heap"
curl -s -o "$REPORT_DIR/allocs_final.prof" "$PPROF_URL/debug/pprof/allocs"
echo "Final heap and allocs captured."

# ── Stop bar ──
echo ""
echo "Stopping bar (PID=$BAR_PID)..."
kill "$BAR_PID" 2>/dev/null || true
wait "$BAR_PID" 2>/dev/null || true
echo "Bar stopped."

# Stop Xvfb if we started it.
if [ -n "${XVFB_PID:-}" ]; then
    echo "Stopping Xvfb (PID=$XVFB_PID)..."
    kill "$XVFB_PID" 2>/dev/null || true
    wait "$XVFB_PID" 2>/dev/null || true
fi

# ── Phase 3: Analyze profiles ──
echo ""
echo "── Phase 3: CPU profile analysis (top 30 per checkpoint) ──"
for t in "${SAMPLES[@]}"; do
    prof="$REPORT_DIR/cpu_${t}s.prof"
    if [ -f "$prof" ] && [ -s "$prof" ]; then
        echo ""
        echo "=== CPU top 30 @ ${t}s ==="
        go tool pprof -top -nodecount=30 "$prof" 2>&1
    else
        echo "  WARNING: No CPU profile at ${t}s"
    fi
done

echo ""
echo "── Phase 4: Heap growth analysis ──"
for t in "${SAMPLES[@]}"; do
    prof="$REPORT_DIR/heap_${t}s.prof"
    if [ -f "$prof" ] && [ -s "$prof" ]; then
        echo ""
        echo "=== Heap top 15 @ ${t}s ==="
        go tool pprof -top -nodecount=15 -sample_index=inuse_space "$prof" 2>&1
    fi
done

echo ""
echo "── Phase 5: CPU profile diff (240s vs 60s) ──"
if [ -f "$REPORT_DIR/cpu_60s.prof" ] && [ -f "$REPORT_DIR/cpu_240s.prof" ]; then
    echo ""
    echo "=== CPU diff: 240s vs 60s (what grew) ==="
    go tool pprof -top -nodecount=20 -diff_base="$REPORT_DIR/cpu_60s.prof" "$REPORT_DIR/cpu_240s.prof" 2>&1 || true
fi

echo ""
echo "=== Done. Results in $REPORT_DIR ==="
