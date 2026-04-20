# Go Network Traffic Analyzer

A lightweight command-line tool for capturing network traffic, extracting flow statistics, and detecting anomalies (byte-rate spikes and z-score outliers) in real-time.

## Features

- Live packet capture from network interface or reading from PCAP files
- BPF filter support
- Flow tracking (unidirectional) with packet/byte counts
- Anomaly detection:
  - Byte-rate spike detection (configurable threshold)
  - Z-score outlier detection on byte rate over a sliding window
- Real-time alerting to stdout and optional JSON output
- Periodic summary reporting (flows, packets, bytes)
- Graceful shutdown on SIGINT (Ctrl+C)

## Requirements

- Go 1.22 or later
- libpcap development headers (required for the gopacket pcap package)

### Installing Dependencies

#### Debian/Ubuntu
```bash
sudo apt-get install libpcap-dev
```

#### Fedora
```bash
sudo dnf install libpcap-devel
```

#### macOS (Homebrew)
```bash
brew install libpcap
```

## Building

```bash
go mod tidy
go build -o go-netanalyzer ./cmd/netanalyzer
```

## Running

**Note:** Packet capture requires root privileges on most systems.

```bash
# Capture from live interface (e.g., eth0)
sudo ./go-netanalyzer -i eth0

# Read from a PCAP file
sudo ./go-netanalyzer -r example.pcap

# With BPF filter (e.g., only HTTP traffic)
sudo ./go-netanalyzer -i eth0 -bpf "tcp port 80"

# Output alerts to JSON file
sudo ./go-netanalyzer -i eth0 -o alerts.json

# Adjust detection thresholds
sudo ./go-netanalyzer -i eth0 -thresh 2.5 -byteratethresh 500
```

## Output

- **Real-time alerts**: Printed to stderr with prefix `ALERT:`
- **JSON alerts** (if `-o` specified): Each alert as a JSON line in the output file
- **Periodic summaries**: Printed to stderr every `interval` seconds (default 5s)
- **Final summary**: Printed on shutdown (Ctrl+C)

## Project Structure

```
.
├── cmd/netanalyzer/          # Main application and CLI
├── internal/flow/            # Flow tracking logic
├── internal/detector/        # Anomaly detection algorithms
├── pcaps/                    # Sample PCAP files for testing
├── .github/workflows/        # CI workflow (GitHub Actions)
├── go.mod
├── go.sum
└── README.md
```

## License

MIT

## Contributing

Feel free to open issues or submit pull requests.
