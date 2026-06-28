#!/bin/bash
# ai-task.sh — Execute a development task with OpenCode
#
# Usage:
#   bash scripts/ai-task.sh "description of the task"
#
# This script:
#   1. Reads AGENTS.md for context
#   2. Calls OpenCode with a prompt describing the task
#   3. After changes, runs ai-test.sh to validate
#   4. Shows git status

set -euo pipefail

if [ $# -lt 1 ]; then
    echo "Usage: $0 <task description>"
    echo ""
    echo "Example:"
    echo "  $0 \"Add a port-scan detection rule to internal/detector/anomaly.go\""
    exit 1
fi

TASK="$*"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
AGENTS_FILE="$PROJECT_DIR/AGENTS.md"

if [ ! -f "$AGENTS_FILE" ]; then
    echo "ERROR: AGENTS.md not found at $AGENTS_FILE"
    echo "This file is required for context. Create it first."
    exit 1
fi

echo "=========================================="
echo "  Go NetAnalyzer — AI Task Executor"
echo "=========================================="
echo ""
echo "Task: $TASK"
echo ""

# Read AGENTS.md and build the prompt
AGENTS_CONTENT=$(cat "$AGENTS_FILE")

PROMPT="You are working on the Go NetAnalyzer project.

Context from AGENTS.md:
$AGENTS_CONTENT

Task: $TASK

Important rules:
- Make the smallest change possible to accomplish this task.
- Follow existing code conventions (naming, imports, error handling).
- After making changes, the user will run validation scripts.
- Do NOT commit changes.
- Do NOT install dependencies.
- Read the relevant source files first, then plan, then implement."

echo "Calling OpenCode with task prompt..."
echo ""

# Execute OpenCode with the prompt
opencode --prompt "$PROMPT" --yes

echo ""
echo "=========================================="
echo "  Validating changes..."
echo "=========================================="

# Run validation
bash "$SCRIPT_DIR/ai-test.sh"

echo ""
echo "=========================================="
echo "  Git Status"
echo "=========================================="
cd "$PROJECT_DIR"
git status 2>/dev/null || echo "(not a git repository or no changes)"
git diff --stat 2>/dev/null || true

echo ""
echo "Task complete: $TASK"
