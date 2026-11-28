# Specification: HyperTracker Telemetry & Swarm Metrics Engine

## 1. Overview
This track implements **HyperTracker** ([holepunchto/hypertracker](https://github.com/holepunchto/hypertracker)) in pure Go. HyperTracker provides real-time observability, network telemetry, throughput counters, and health monitoring for all Hypercores, Hyperswarms, and Corestores running in a Pear application.

---

## 2. Functional Requirements

### 2.1 HyperTracker Engine (`pkg/hypertracker/`)
1. **Core & Swarm Metric Collectors**:
   - `CoreMetrics`: Tracks downloaded blocks, uploaded blocks, verified Merkle nodes, cache hit ratios, and storage sizes.
   - `PeerMetrics`: Tracks peer IP/port, connection duration, bytes sent/received, ping round-trip times (RTT), and remote bitfield coverage.
   - `SwarmMetrics`: Tracks total active connections, pending connections, NAT mapping candidates, holepunch success rate, and DHT query latencies.
2. **Throughput Windows & Rates**:
   - Rolling sliding-window rate calculators for instantaneous upload/download speed (B/s, KB/s, MB/s).
3. **Event Stream & Subscriber Hooks**:
   - Real-time subscriber channels emitting metrics deltas for live dashboards and diagnostic logs.

### 2.2 CLI Integration (`pkg/cli/track.go`)
- Handcrafted `pear track` subcommand:
  - `pear track <pear://key>` or `pear track --store <path>`
  - Flags: `--interval <duration>` (default `1s`), `--json` (emits NDJSON metric streams), `--summary`.

---

## 3. Architecture & Constraints
- **Zero CGO**: Pure Go compiling with `CGO_ENABLED=0`.
- **Zero Third-Party Observability Deps**: Pure Go atomic counters and rolling windows without external frameworks.
- **Performance**: Near-zero overhead monitoring via thread-safe atomic primitives.
