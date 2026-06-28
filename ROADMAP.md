# Go NetAnalyzer — Roadmap

## Short Term (next 1–2 weeks)

- [ ] **IPv6 support** — Extend `processPacket` in `cmd/netanalyzer/main.go` to handle `layers.LayerTypeIPv6`; update `FlowKey` to support 16-byte addresses
- [ ] **Flow eviction** — Add TTL-based expiry to `FlowMap` to prevent unbounded memory growth in long-running captures
- [ ] **Bidirectional flow aggregation** — Match forward/reverse flows by swapping src/dst and aggregate stats
- [ ] **Sample PCAPs** — Add a `pcaps/` directory with small sample captures for testing

## Medium Term (next 1–2 months)

- [ ] **Port-scan detection** — New detector rule in `internal/detector/` that flags flows with many unique destinations from a single source
- [ ] **Integration tests** — End-to-end tests that run the binary against sample PCAPs and verify alert output
- [ ] **Configuration file** — Support a YAML/TOML config file for thresholds, interfaces, and filters
- [ ] **TUI enhancements** — Sorting, filtering, detail view for individual flows in the Bubble Tea dashboard

## Long Term (3+ months)

- [ ] **Performance profiling** — Benchmark packet processing throughput; optimize for 10G+ links
- [ ] **Plugin detection rules** — Allow loading custom detection modules at runtime
- [ ] **Remote capture** — Support capture from remote sensors / agent mode
- [ ] **Export formats** — Add PCAPng, CSV, and structured log export
- [ ] **Web dashboard** — Optional web UI via embedded HTTP server

## Documentation

- [ ] **GoDoc comments** — Add proper doc comments to all exported types and functions
- [ ] **Usage examples** — Expand README with common usage patterns and recipes
- [ ] **Architecture doc** — Describe packet flow, detection pipeline, and TUI event model

## Testing & CI

- [ ] **Fuzz testing** — Add fuzz tests for packet parsing and flow tracking
- [ ] **Benchmarks** — Add Go benchmarks for hot paths (packet processing, flow lookup)
- [ ] **Cross-platform CI** — Test on macOS and Windows (where libpcap is available)

## Security

- [ ] **Input validation** — Sanitize BPF filter expressions and PCAP file paths
- [ ] **Drop privileges** — Investigate dropping root after opening the capture handle
- [ ] **Disk-write limits** — Rate-limit or rotate JSON alert output files
