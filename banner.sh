#!/bin/bash

# Build banner-gen if main.go is newer or banner-gen doesn't exist
if [ ! -f "./banner-gen" ] || [ "main.go" -nt "./banner-gen" ]; then
    echo "Building banner-gen..."
    go build -o banner-gen . || { echo "Build failed"; exit 1; }
    echo "Build complete."
    echo ""
fi

mkdir -p generated

SIZES=(
    "160x600"
    "300x250"
    "728x90"
    "320x50"
    "300x600"
    "1200x628"
)

echo "=========================================="
echo "Banner Generation Report"
echo "=========================================="
echo ""

for size in "${SIZES[@]}"; do
    echo "Generating ${size}..."
    output=$(./banner-gen banner "$size" "generated/banner-${size}.jpg" 2>&1)

    if [ $? -eq 0 ]; then
        # Parse JSON output
        requested=$(echo "$output" | jq -r '.requested_size')
        req_aspect=$(echo "$output" | jq -r '.requested_aspect_ratio')
        original=$(echo "$output" | jq -r '.original_size')
        orig_aspect=$(echo "$output" | jq -r '.original_aspect_ratio')
        aspect_diff=$(echo "$output" | jq -r '.aspect_ratio_diff')
        final=$(echo "$output" | jq -r '.final_size')
        file_size=$(echo "$output" | jq -r '.file_size_bytes')
        file_size_kb=$((file_size / 1024))
        prompt_tokens=$(echo "$output" | jq -r '.prompt_tokens')
        candidate_tokens=$(echo "$output" | jq -r '.candidate_tokens')
        total_tokens=$(echo "$output" | jq -r '.total_tokens')
        duration=$(echo "$output" | jq -r '.duration_ms')
        duration_sec=$(echo "scale=2; $duration / 1000" | bc)
        output_file=$(echo "$output" | jq -r '.output_file')

        echo "  File: $output_file"
        echo "  Requested: $requested (aspect: $req_aspect)"
        echo "  AI Output: $original (aspect: $orig_aspect, diff: $aspect_diff)"
        echo "  Final:     $final"
        echo "  File size: ${file_size_kb} KB"
        echo "  Tokens: prompt=$prompt_tokens, output=$candidate_tokens, total=$total_tokens"
        echo "  Duration: ${duration_sec}s"
        echo ""
    else
        echo "  ERROR: $output"
        echo ""
    fi
done

echo "=========================================="
echo "Generation Complete!"
echo "=========================================="

# Summary table
echo ""
echo "Summary:"
echo "--------"
printf "%-12s %-12s %-12s %-8s %-10s %-8s\n" "Requested" "AI Output" "Final" "AspDiff" "Size(KB)" "Time(s)"
printf "%-12s %-12s %-12s %-8s %-10s %-8s\n" "-----------" "-----------" "-----------" "-------" "---------" "-------"

for size in "${SIZES[@]}"; do
    file="generated/banner-${size}.jpg"
    if [ -f "$file" ]; then
        # Get actual dimensions
        actual_size=$(identify -format "%wx%h" "$file" 2>/dev/null || echo "N/A")
        file_kb=$(( $(stat -f%z "$file" 2>/dev/null || stat --format=%s "$file" 2>/dev/null) / 1024 ))

        printf "%-12s %-12s %-12s %-8s %-10s\n" "$size" "-" "$actual_size" "-" "${file_kb}KB"
    fi
done
