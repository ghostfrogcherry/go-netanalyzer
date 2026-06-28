#!/bin/bash
# ai-test.sh — Validate Go NetAnalyzer project
# Runs: go mod tidy, go vet ./..., go build ./..., go test ./...
# Exits nonzero on failure.

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"

cd "$PROJECT_DIR"

echo "=========================================="
echo "  Go NetAnalyzer — Validation Suite"
echo "=========================================="

# --- Step 1: go mod tidy ---
echo ""
echo "[1/4] Running go mod tidy..."
if go mod tidy 2>&1; then
    echo "  PASS: go mod tidy succeeded"
else
    echo "  FAIL: go mod tidy failed"
    exit 1
fi

# --- Step 2: go vet ---
echo ""
echo "[2/4] Running go vet ./... (static analysis)..."
if go vet ./... 2>&1; then
    echo "  PASS: go vet found no issues"
else
    echo "  FAIL: go vet reported issues"
    exit 1
fi

# --- Step 3: go build ---
echo ""
echo "[3/4] Running go build ./... (compilation)..."
if go build ./... 2>&1; then
    echo "  PASS: all packages build successfully"
else
    echo "  FAIL: build failed"
    exit 1
fi

# --- Step 4: go test ---
echo ""
echo "[4/4] Running go test ./... (unit tests)..."
if go test ./... 2>&1; then
    echo "  PASS: all tests passed"
else
    echo "  FAIL: tests failed"
    exit 1
fi

echo ""
echo "=========================================="
echo "  All validations passed!"
echo "=========================================="
