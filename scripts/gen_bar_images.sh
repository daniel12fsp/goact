#!/bin/bash

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"
cd "$PROJECT_DIR"

OUTPUT_DIR="./images/bar_images"
mkdir -p "$OUTPUT_DIR"

echo "Building ui_toolkit..."
go build -o ui_toolkit .

THEMES=("modern" "minimalist" "random" "obsidian" "steel" "ember")

echo "Generating bar images for ${#THEMES[@]} themes..."

for theme in "${THEMES[@]}"; do
    output_file="${OUTPUT_DIR}/${theme}.png"
    echo "  Rendering: $theme -> $output_file"
    ./ui_toolkit -headless-render -theme "$theme" -debug-image "$output_file"
done

echo ""
echo "Generated images:"
ls -la "$OUTPUT_DIR"