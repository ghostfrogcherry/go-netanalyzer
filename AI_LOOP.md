# OpenCode AI Loop — Go NetAnalyzer

This document describes how to use OpenCode effectively with this repository.

## Workflow

```
1. Understand → 2. Plan → 3. Implement → 4. Validate → 5. Review
```

### 1. Understand

Before making changes, read the relevant source files and project docs:

```bash
# Read project status and this guide
cat AGENTS.md PROJECT_STATUS.md AI_LOOP.md

# Read source files relevant to the task
cat cmd/netanalyzer/main.go
cat internal/flow/flow.go
cat internal/detector/anomaly.go
```

### 2. Plan

Describe the change you want to make. Ask OpenCode to:
- Read the affected files
- Explain the current logic
- Propose a minimal change

### 3. Implement

Use OpenCode to make the change. Prefer:
- Targeted edits (edit) over full file rewrites
- Following existing code patterns (naming, error handling, imports)

### 4. Validate

Always run validation after changes:

```bash
# Option A — use the test script
bash scripts/ai-test.sh

# Option B — run commands directly
go mod tidy
go vet ./...
go build ./...
go test ./...
```

### 5. Review

Review the diff before committing:

```bash
# Option A — use the review script
bash scripts/ai-review.sh

# Option B — manual review
git diff
git status
```

## Example Prompts

### Fix a bug

> Read cmd/netanalyzer/main.go and internal/flow/flow.go. The flow key uses a fixed-size [4]byte for IPs. I want to add IPv6 support. Plan the minimal changes needed, then implement them, then run scripts/ai-test.sh.

### Add a feature

> Read internal/detector/anomaly.go. Add a new detection rule that flags flows with more than 10 unique destination ports from a single source IP (port scan heuristic). Add a unit test for it. Validate with scripts/ai-test.sh.

### Improve documentation

> Read the exported types in internal/flow/flow.go and add GoDoc comments to all exported types and functions.

### Security fix

> Read cmd/netanalyzer/main.go. The BPF filter string comes directly from user input. Add a length check (max 256 chars) and reject invalid expressions before passing to SetBPFFilter. Run scripts/ai-test.sh after.

## CI Equivalent

The CI pipeline runs these exact steps:

```yaml
- go test ./...
- go build -o go-netanalyzer ./cmd/netanalyzer
```

The `scripts/ai-test.sh` script mirrors this plus adds `go vet ./...`.
