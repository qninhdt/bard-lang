#!/bin/bash
# Run all Bard Lang example files

set -e

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"
EXAMPLES_DIR="$PROJECT_DIR/examples"
BINARY="$PROJECT_DIR/bard-lang"

# Build the project
echo "=== Building bard-lang ==="
cd "$PROJECT_DIR"
go build -o "$BINARY" .
echo ""

passed=0
failed=0
total=0

for file in "$EXAMPLES_DIR"/*.bard; do
    name=$(basename "$file")
    total=$((total + 1))
    echo "--- Running: $name ---"
    if "$BINARY" "$file"; then
        passed=$((passed + 1))
    else
        echo "FAILED: $name (exit code $?)"
        failed=$((failed + 1))
    fi
    echo ""
done

echo "=== Results: $passed/$total passed, $failed failed ==="
[ "$failed" -eq 0 ] && exit 0 || exit 1
