# Go NetAnalyzer — AI Agent Guide

## Project Overview

Go NetAnalyzer is a CLI/TUI network traffic analyzer written in Go.
It captures live packets or reads PCAP files, tracks unidirectional flows,
and detects anomalies (byte-rate spikes, z-score outliers).

- **Module**: `github.com/ghostfrogcherry/go-netanalyzer`
- **Language**: Go 1.24.2
- **Key deps**: bubbletea (TUI), gopacket (packet capture), lipgloss (styling)

## Repository Structure

```
.
├── cmd/netanalyzer/main.go    # Entry point, CLI flags, packet loop
├── internal/
│   ├── flow/flow.go           # Flow tracking (FlowMap, FlowKey, FlowStats)
│   ├── flow/flow_test.go      # Unit tests for flow tracking
│   ├── detector/anomaly.go    # Anomaly detection (z-score, byte-rate)
│   ├── detector/anomaly_test.go
│   └── tui/                   # Bubble Tea TUI (model.go, view.go, themes.go)
├── scripts/                   # AI workflow scripts (ai-test.sh, ai-task.sh, ai-review.sh)
├── .github/workflows/ci.yml   # CI pipeline (go test ./..., go build)
├── go.mod / go.sum
├── AGENTS.md                  # This file
├── PROJECT_STATUS.md          # Current project status
├── ROADMAP.md                 # Future plans
├── SECURITY_REVIEW.md         # Security analysis
└── AI_LOOP.md                 # OpenCode workflow
```

## Safe Workflow

1. **Understand first** — Read AGENTS.md, PROJECT_STATUS.md, and relevant source before editing.
2. **Make minimal changes** — Prefer targeted edits over rewrites.
3. **Validate** — Always run `go vet ./...` and `go build ./...` after changes.
4. **Never force-push or delete files** without explicit instruction.
5. **Never commit secrets** or sensitive data.
6. **Respect project conventions** — follow existing patterns for imports, error handling, naming.

## Testing

- Run tests: `go test ./...`
- Run vet: `go vet ./...`
- Run build: `go build ./...`
- CI runs: `go test ./...` then `go build -o go-netanalyzer ./cmd/netanalyzer`

## Common Tasks

| Task | Hint |
|------|------|
| Add a CLI flag | Edit `cmd/netanalyzer/main.go` in `var (...)` block |
| Add a detection rule | Edit `internal/detector/anomaly.go` |
| Modify TUI layout | Edit `internal/tui/view.go` or `internal/tui/model.go` |
| Add a flow field | Edit `internal/flow/flow.go` and update tests |
| Add IPv6 support | Touches `cmd/netanalyzer/main.go` and `internal/flow/flow.go` |

## Security Notes

- This tool captures raw network packets — requires root/administrator privileges.
- `gopacket` uses CGo and libpcap — validate user-supplied BPF filters and file paths.
- JSON alert output files are appended — be mindful of unbounded disk writes.
- See `SECURITY_REVIEW.md` for full details.
