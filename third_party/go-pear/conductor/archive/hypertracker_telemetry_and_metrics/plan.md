# Implementation Plan: HyperTracker Telemetry & Swarm Metrics Engine

## Phase 1: Metric Collectors & Rolling Calculators (`pkg/hypertracker/`)
- [x] Task: Implement atomic counters and sliding-window rate calculation primitives.
- [x] Task: Implement `CoreTracker`, `PeerTracker`, and `SwarmTracker` collector structs.
- [x] Task: Wire metric instrumentation hooks into `pkg/hypercore`, `pkg/hyperswarm`, and `pkg/corestore`.
- [x] Task: Write unit tests verifying rate calculations, bandwidth counters, and concurrency safety.

## Phase 2: Telemetry Aggregation & Event Stream
- [x] Task: Implement `Tracker` engine aggregating multi-core and multi-peer telemetry.
- [x] Task: Implement snapshot serialization for JSON output and live metric streams.
- [x] Task: Write integration tests testing telemetry collection across replicated Hypercore peers.

## Phase 3: CLI Subcommand & Terminal Dashboard
- [x] Task: Implement handcrafted CLI subcommand `pear track` in `pkg/cli/commands.go` and `pkg/cli/track.go`.
- [x] Task: Implement real-time terminal status formatter and NDJSON streaming mode.
- [x] Task: Verify static binary compilation with `CGO_ENABLED=0 go build -o bin/pear ./cmd/pear`.

