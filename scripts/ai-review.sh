#!/bin/bash
# ai-review.sh — Review uncommitted changes with OpenCode
#
# Usage:
#   bash scripts/ai-review.sh
#
# This script:
#   1. Captures git diff of unstaged and staged changes
#   2. Calls OpenCode to review the diff without editing
#   3. Reports critical issues, concerns, and security findings

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
AGENTS_FILE="$PROJECT_DIR/AGENTS.md"

cd "$PROJECT_DIR"

if ! git rev-parse --is-inside-work-tree &>/dev/null 2>&1; then
    echo "ERROR: Not inside a git repository. Cannot generate a diff for review."
    exit 1
fi

# Capture the diff
DIFF_OUTPUT=$(git diff HEAD 2>/dev/null || git diff 2>/dev/null)

if [ -z "$DIFF_OUTPUT" ]; then
    echo "No uncommitted changes found."
    echo ""
    echo "Try: git diff HEAD~1 (to review last commit)"
    exit 0
fi

CHANGED_FILES=$(echo "$DIFF_OUTPUT" | git diff --name-only HEAD 2>/dev/null || git diff --name-only)

# Build context from AGENTS.md if available
AGENTS_CONTEXT=""
if [ -f "$AGENTS_FILE" ]; then
    AGENTS_CONTEXT=$(cat "$AGENTS_FILE")
fi

echo "=========================================="
echo "  Go NetAnalyzer — AI Code Review"
echo "=========================================="
echo ""
echo "Files changed:"
echo "$CHANGED_FILES"
echo ""
echo "Lines changed: $(echo "$DIFF_OUTPUT" | wc -l)"
echo ""
echo "Reviewing with OpenCode (read-only)..."
echo ""

PROJECT_STATUS=""
if [ -f "$PROJECT_DIR/PROJECT_STATUS.md" ]; then
    PROJECT_STATUS=$(cat "$PROJECT_DIR/PROJECT_STATUS.md")
fi

REVIEW_PROMPT="You are reviewing code changes for the Go NetAnalyzer project.

Project context:
$AGENTS_CONTEXT

Project status:
$PROJECT_STATUS

Here is the full git diff of uncommitted changes:

\`\`\`diff
$DIFF_OUTPUT
\`\`\`

Review the diff and report:
1. **Critical issues** — bugs, security vulnerabilities, race conditions, nil pointer dereferences
2. **Concerns** — code quality, missing error handling, logic errors, performance problems
3. **Security** — any new attack surface, unsafe input handling, privilege issues
4. **Style/Convention** — deviations from Go idioms or project patterns (only if significant)

Do NOT edit any files. Only report findings.
Be concise and specific. Reference exact line numbers from the diff."

opencode --prompt "$REVIEW_PROMPT" --yes --no-auto-run-commands

echo ""
echo "=========================================="
echo "  Review complete."
echo "=========================================="
