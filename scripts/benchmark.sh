#!/bin/bash

set -e

echo "================================"
echo "mybar Performance Benchmark Suite"
echo "================================"
echo ""

# Check if release binary exists
if [ ! -f "./src-tauri/target/release/mybar" ]; then
    echo "Release binary not found. Building..."
    cd src-tauri && cargo build --release
fi

BINARY="./src-tauri/target/release/mybar"

echo "Testing cold boot time..."
echo "(This measures time to first window render)"
hyperfine --warmup 0 --runs 5 './target/release/mybar --oneshot' || echo "hyperfine not installed, skipping"

echo ""
echo "Testing memory usage..."
./target/release/mybar &
PID=$!
sleep 5

echo "RSS Memory (after 5s idle):"
cat /proc/$PID/status | grep VmRSS || echo "Cannot read /proc/$PID/status"

echo ""
echo "Testing CPU usage (average over 60s)..."
pidstat -p $PID 1 60 2>/dev/null | tail -1 | awk '{print "CPU Usage: " $8 "%"}' || echo "pidstat not installed, skipping"

# Cleanup
kill $PID 2>/dev/null || true

echo ""
echo "Testing bundle size..."
if [ -d "./dist" ]; then
    echo "Frontend bundle:"
    du -sh ./dist
    
    echo ""
    echo "Gzipped size estimate:"
    find ./dist -type f \( -name "*.js" -o -name "*.css" \) -exec gzip -k {} \; -exec du -ch {}.gz \; | grep total
fi

echo ""
echo "================================"
echo "Performance Targets:"
echo "- Cold boot: <200ms"
echo "- Idle RAM: <60MB RSS"
echo "- CPU usage: <1% average"
echo "- Bundle size: <50KB gzip"
echo "================================"
