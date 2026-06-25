#!/usr/bin/env bash
set -euo pipefail

# ── headless bar renderer benchmark with interval profiling ──
# Runs BenchmarkBarSceneHeadless for 1, 2, 3, 4 minutes.
# Captures CPU and memory profiles at each interval.
# Also runs the staged benchmarks (layout-only, render-only, no-text).

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
REPORT_DIR="$PROJECT_DIR/benchmark_results/headless"
mkdir -p "$REPORT_DIR"

BENCH_PKG="./renderer/headless/"
BENCH_FILTER="BenchmarkBarSceneHeadless$"  # Full scene only
DURATIONS=(60 120 180 240)

echo "=== Headless Bar Benchmark ==="
echo "Project: $PROJECT_DIR"
echo "Results: $REPORT_DIR"
echo ""

cd "$PROJECT_DIR"

# ── Phase 1: Full scene benchmark at each duration ──
echo "── Phase 1: Full bar scene (1920×36) at 60/120/180/240s ──"
for d in "${DURATIONS[@]}"; do
    echo ""
    echo ">>> Duration: ${d}s"
    go test -bench="$BENCH_FILTER" \
        -benchtime="${d}s" \
        -cpuprofile="$REPORT_DIR/cpu_full_${d}s.prof" \
        -memprofile="$REPORT_DIR/mem_full_${d}s.prof" \
        -count=1 \
        "$BENCH_PKG" 2>&1 | tee "$REPORT_DIR/bench_full_${d}s.log"
done

# ── Phase 2: Staged benchmarks (single run, 10s each) ──
echo ""
echo "── Phase 2: Staged breakdown ──"
for bench in BenchmarkBarSceneHeadlessLayoutOnly BenchmarkBarSceneHeadlessRenderOnly \
             BenchmarkBarSceneHeadlessNoText BenchmarkBarSceneHeadlessSingleComponent; do
    echo ""
    echo ">>> $bench (10s)"
    go test -bench="^${bench}$" \
        -benchtime=10s \
        -cpuprofile="$REPORT_DIR/cpu_${bench}.prof" \
        -memprofile="$REPORT_DIR/mem_${bench}.prof" \
        -count=1 \
        "$BENCH_PKG" 2>&1 | tee "$REPORT_DIR/bench_${bench}.log"
done

# ── Phase 3: Generate pprof reports ──
echo ""
echo "── Phase 3: CPU profile analysis (top 20) ──"
for d in "${DURATIONS[@]}"; do
    prof="$REPORT_DIR/cpu_full_${d}s.prof"
    if [ -f "$prof" ]; then
        echo ""
        echo "=== CPU top 20 @ ${d}s ==="
        go tool pprof -top -nodecount=20 "$prof" 2>&1
    fi
done

echo ""
echo "── Phase 4: Memory profile summary ──"
for d in "${DURATIONS[@]}"; do
    prof="$REPORT_DIR/mem_full_${d}s.prof"
    if [ -f "$prof" ]; then
        echo ""
        echo "=== Memory top 10 @ ${d}s ==="
        go tool pprof -top -nodecount=10 -sample_index=alloc_space "$prof" 2>&1
    fi
done

# ── Phase 5: Compare CPU profiles across durations ──
echo ""
echo "── Phase 5: CPU spike comparison (cumulative, top functions) ──"
for d in "${DURATIONS[@]}"; do
    prof="$REPORT_DIR/cpu_full_${d}s.prof"
    if [ -f "$prof" ]; then
        size=$(stat -c%s "$prof" 2>/dev/null || stat -f%z "$prof" 2>/dev/null)
        echo "  ${d}s: profile size=${size} bytes"
    fi
done

echo ""
echo "=== Done. Results in $REPORT_DIR ==="
