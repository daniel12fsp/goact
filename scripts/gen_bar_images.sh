#!/bin/bash

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"
cd "$PROJECT_DIR"

OUTPUT_DIR="./images/bar_images"
mkdir -p "$OUTPUT_DIR"

echo "Building my_bar..."
go build -o my_bar .

THEMES=("modern" "minimalist" "random" "obsidian" "steel" "ember")

echo "Generating bar images for ${#THEMES[@]} themes..."

for theme in "${THEMES[@]}"; do
    output_file="${OUTPUT_DIR}/${theme}.png"
    echo "  Rendering: $theme -> $output_file"
    ./my_bar -headless-render -theme "$theme" -debug-image "$output_file"
done

echo ""
echo "Generated images:"
ls -la "$OUTPUT_DIR"