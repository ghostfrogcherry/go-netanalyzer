# Go NetAnalyzer — Project Status

## Project

**Go Network Traffic Analyzer & Anomaly Detector**

A command-line tool written in Go that captures live network traffic or reads PCAP files,
tracks unidirectional network flows, and performs simple anomaly detection on traffic.

- **Language**: Go 1.24.2
- **Module**: `github.com/ghostfrogcherry/go-netanalyzer`
- **License**: MIT

## How to Install

```bash
# Install libpcap headers (Fedora)
sudo dnf install libpcap-devel

# Install libpcap headers (Debian/Ubuntu)
sudo apt-get install libpcap-dev

# Install libpcap headers (macOS)
brew install libpcap
```

## How to Build

```bash
go mod tidy
go build -o go-netanalyzer ./cmd/netanalyzer
```

## How to Run

```bash
# Live capture (requires root)
sudo ./go-netanalyzer -i eth0

# Read PCAP file
./go-netanalyzer -r example.pcap

# With BPF filter
sudo ./go-netanalyzer -i eth0 -bpf "tcp port 80"

# JSON alert output
sudo ./go-netanalyzer -i eth0 -o alerts.json

# TUI mode (default, use -tui=false for CLI-only)
sudo ./go-netanalyzer -i eth0 -tui=false
```

## How to Test

```bash
go test ./...
go vet ./...
```

## Current State

**Completed and buildable** on systems with libpcap development headers.

- Live interface capture with `-i` flag
- Offline PCAP analysis with `-r` flag
- Optional BPF filtering with `-bpf` flag
- Flow tracking: packet counts, byte counts, payload bytes, first-seen, last-seen
- Anomaly detection: byte-rate spikes and z-score outliers
- CLI and TUI (Bubble Tea) modes
- Alerts to stdout and optional JSON file output
- Unit tests for flow tracking and anomaly detection
- GitHub Actions CI workflow
- Desktop integration (`.desktop` file, icons, install/launch scripts)

## Missing Pieces

- IPv6 support (IPv4 only)
- Bidirectional flow aggregation (unidirectional only)
- Automatic flow expiration / memory cleanup
- More sophisticated detection rules (e.g., port-scan heuristics)
- Sample PCAP files for integration testing
- Integration / end-to-end tests

## Next Steps

1. Add IPv6 support
2. Add bidirectional flow aggregation
3. Add flow eviction for long-running captures
4. Add more detection rules such as port-scan heuristics
5. Add sample PCAPs and integration tests

*Last updated: 2026-04-20*
