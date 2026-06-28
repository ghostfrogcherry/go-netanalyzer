# Go NetAnalyzer — Security Review

## Security-Sensitive Areas

### 1. Raw Packet Capture (`cmd/netanalyzer/main.go:36`, `cmd/netanalyzer/main.go:48`)

- **Risk**: Uses `gopacket/pcap` to open live interfaces and read PCAP files. Requires root/`CAP_NET_RAW` on Linux.
- **Mitigation**: The tool explicitly documents that root is required. No privilege-dropping is implemented yet.
- **Recommendation**: Consider dropping capabilities after opening the capture handle (e.g., `CAP_NET_RAW` then drop to nobody).

### 2. BPF Filter Injection (`cmd/netanalyzer/main.go:42-44`, `cmd/netanalyzer/main.go:53-55`)

- **Risk**: User-supplied BPF filter expression is passed directly to `handle.SetBPFFilter()`.
- **Impact**: BPF is kernel-level — a malformed expression could crash or hang the kernel filter, though Go's libpcap bindings do not expose raw BPF bytecode injection from the CLI.
- **Recommendation**: Validate / limit BPF expression length; consider blocking dangerous patterns.

### 3. PCAP File Path (`cmd/netanalyzer/main.go:47-51`)

- **Risk**: `pcap.OpenOffline` is called with a user-supplied path. If the tool were setuid, this could be a path-traversal vector.
- **Recommendation**: Ensure the tool is not installed setuid (it's not). Validate path resolution to prevent traversal.

### 4. JSON Output File Handling (`cmd/netanalyzer/main.go:96-99`, `cmd/netanalyzer/main.go:155-158`)

- **Risk**: Append-mode file writes with no size or rate limits. A long-running capture could fill the filesystem.
- **Recommendation**: Add optional file rotation or maximum size checks.

### 5. Unbounded Flow Map Memory (`internal/flow/flow.go`)

- **Risk**: `FlowMap` stores every unique flow in memory with no eviction. A high-traffic capture could lead to OOM.
- **Recommendation**: Implement flow eviction (TTL or max-size) — this is already in the roadmap.

### 6. TUI / Bubble Tea (`internal/tui/`)

- **Risk**: Terminal UI rendering libraries process escape sequences. Bubble Tea is a well-audited library, but raw packet data rendered to TUI could theoretically contain escape sequences if not sanitized.
- **Recommendation**: Sanitize any user-visible packet payload strings before rendering.

## Dependency Concerns

| Dependency | Concern |
|------------|---------|
| `github.com/google/gopacket` | CGo dependency on libpcap; version 1.19 is mature but receives infrequent updates |
| `github.com/charmbracelet/bubbletea` | Well-maintained; used for TUI rendering |
| `github.com/charmbracelet/lipgloss` | Style library; low risk |
| `golang.org/x/sys` | Low-level syscall access; managed by Go team |

## Supply Chain

- All dependencies are fetched via `go mod tidy` from trusted sources (GitHub, Go proxy).
- Go modules are checksum-verified via `go.sum`.
- No vendored dependencies.

## Privilege & Sandboxing

- **Current**: Must run as root or with `CAP_NET_RAW`+`CAP_NET_ADMIN`.
- **Future**: Optionally drop to an unprivileged user after opening the capture handle.
- No network services are exposed — the tool is a local CLI/TUI application only.

## Summary

The most critical areas are **BPF filter handling** (kernel impact) and **unbounded memory growth** (availability). No remote code execution or data exfiltration vectors are evident. The tool's network access is read-only (packet capture only) — it does not inject packets or make outbound connections.
