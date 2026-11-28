# Tracks Registry

---

## Active Tracks
*No currently active tracks.*

---

## Archived Tracks

### [x] Track: CLI Framework & Compact Encoding Engine
- **ID:** `cli_framework_and_compact_encoding`
- **Folder:** [conductor/archive/cli_framework_and_compact_encoding/](archive/cli_framework_and_compact_encoding/)
- **Description:** Establish Go module, handcrafted CLI parser routing engine with global flag support, and Holepunch-compatible Compact Encoding subsystem.

---

### [x] Track: Math & Cryptography Primitives
- **ID:** `math_and_cryptography_primitives`
- **Folder:** [conductor/archive/math_and_cryptography_primitives/](archive/math_and_cryptography_primitives/)
- **Description:** Implement flat-tree binary array arithmetic (pkg/flattree) and Hypercore BLAKE2b Merkle tree validation engine (pkg/hypercore).

---

### [x] Track: Transport & Multiplexing
- **ID:** `transport_and_multiplexing`
- **Folder:** [conductor/archive/transport_and_multiplexing/](archive/transport_and_multiplexing/)
- **Description:** Implement Noise XX encrypted stream transport (pkg/secretstream) and protocol channel multiplexer (pkg/protomux).

---

### [x] Track: Hyperdrive Virtual File System
- **ID:** `hyperdrive_virtual_file_system`
- **Folder:** [conductor/archive/hyperdrive_virtual_file_system/](archive/hyperdrive_virtual_file_system/)
- **Description:** Implement Hyperdrive dual-core virtual file system (pkg/hyperdrive), B-Tree directory metadata indexing, content blob storage, and directory staging/extraction.

---

### [x] Track: CLI Sub-commands Wiring & Runtime Integration
- **ID:** `cli_subcommands_wiring_and_runtime_integration`
- **Folder:** [conductor/archive/cli_subcommands_wiring_and_runtime_integration/](archive/cli_subcommands_wiring_and_runtime_integration/)
- **Description:** Wire stage, info, seed, release, and run CLI subcommands to Hyperdrive, SecretStream, and Protomux engines.

---

### [x] Track: GnoVM Runtime Integration
- **ID:** `gnovm_runtime_integration`
- **Folder:** [conductor/archive/gnovm_runtime_integration/](archive/gnovm_runtime_integration/)
- **Description:** Integrate GnoVM execution engine (pkg/runtime/gno) as the native deterministic runtime for go-pear, replacing the Bare JS engine.

---

### [x] Track: Structured Logging & Zero-Dependency Log Rotation Subsystem
- **ID:** `structured_logging_and_log_rotation`
- **Folder:** [conductor/archive/structured_logging_and_log_rotation/](archive/structured_logging_and_log_rotation/)
- **Description:** Implement structured logging and zero-dependency log rotation subsystem (pkg/logger) based on structured_logging_pattern.md.

---

### [x] Track: Hypercore v10 Protocol Interoperability & Wire Engine
- **ID:** `hypercore_v10_protocol_interoperability`
- **Folder:** [conductor/archive/hypercore_v10_protocol_interoperability/](archive/hypercore_v10_protocol_interoperability/)
- **Description:** Align Hypercore cryptographic hashing, compact-encoding extensions, capabilities, manifest/multisig verification, wire protocol messages (0-9), bitfield management, and replication engine with Holepunch Hypercore v10 reference JS.

---

### [x] Track: Hyperswarm & HyperDHT P2P Networking Subsystem
- **ID:** `hyperswarm_p2p_networking_and_discovery`
- **Folder:** [conductor/archive/hyperswarm_p2p_networking_and_discovery/](archive/hyperswarm_p2p_networking_and_discovery/)
- **Description:** Implement pure Go Holepunch-compatible Hyperswarm and HyperDHT peer discovery engine (pkg/hyperswarm, pkg/hyperdht), topic announcements, NAT traversal/holepunching, connection pooling, and CLI wiring for remote pear run and pear seed.

---

### [x] Track: Hyperbee & Autobase Distributed Data Structures
- **ID:** `hyperbee_and_autobase_distributed_data_structures`
- **Folder:** [conductor/archive/hyperbee_and_autobase_distributed_data_structures/](archive/hyperbee_and_autobase_distributed_data_structures/)
- **Description:** Implement pure Go Holepunch-compatible Hyperbee (pkg/hyperbee) B-Tree indexing engine for key-value storage and Autobase (pkg/autobase) multi-writer causal linearization engine on top of Hypercore.

---

### [x] Track: UDX Multiplexed Datagram & UDP Holepunching Transport
- **ID:** `udx_and_nat_traversal_holepunching`
- **Folder:** [conductor/archive/udx_and_nat_traversal_holepunching/](archive/udx_and_nat_traversal_holepunching/)
- **Description:** Implement pure Go Holepunch-compatible UDX (pkg/udx) reliable multiplexed UDP datagram transport, NAT mapping discovery (STUN/UPnP candidate probing), and UDP holepunching coordinate exchange over HyperDHT.

---

### [x] Track: Corestore Engine & Hyperbee Wire Interoperability
- **ID:** `corestore_and_hyperbee_wire_interoperability`
- **Folder:** [conductor/archive/corestore_and_hyperbee_wire_interoperability/](archive/corestore_and_hyperbee_wire_interoperability/)
- **Description:** Implement pure Go Holepunch-compatible Corestore (pkg/corestore) with deterministic primaryKey key derivation, session namespaces, and all-to-all Protomux replication, and align Hyperbee (pkg/hyperbee) with Holepunch JS Header Block 0, CAS, Diff, and History streams.

---

### [x] Track: Hyperdrive Wire Interoperability & Hyperblobs Engine
- **ID:** `hyperdrive_wire_interoperability`
- **Folder:** [conductor/archive/hyperdrive_wire_interoperability/](archive/hyperdrive_wire_interoperability/)
- **Description:** Align pkg/hyperdrive with Holepunch reference JS (holepunchto/hyperdrive, holepunchto/hyperblobs), implementing metadata Hyperbee B-Tree POSIX indexing, Hyperblobs chunking/streaming, symlinks, directory traversal, batch mirroring, and Corestore integration.

---

### [x] Track: Cross-Language E2E Test Harness & Wire Conformance Suite
- **ID:** `cross_language_e2e_test_harness`
- **Folder:** [conductor/archive/cross_language_e2e_test_harness/](archive/cross_language_e2e_test_harness/)
- **Description:** Build an automated cross-language integration test harness executing Node.js Holepunch reference peers (hypercore, hyperbee, hyperdrive, hyperswarm, udx) against go-pear pure Go nodes over local TCP and UDX sockets.

---

### [x] Track: GnoVM Hyperbee State Integration & Smart Contract Engine
- **ID:** `gnovm_hyperbee_state_integration`
- **Folder:** [conductor/archive/gnovm_hyperbee_state_integration/](archive/gnovm_hyperbee_state_integration/)
- **Description:** Integrate GnoVM runtime (pkg/runtime/gno) with Corestore and Hyperbee distributed state feeds, enabling deterministic contract execution, state mutation commit logs, and decentralized app state replication.

---

### [x] Track: Corestore & Hyperbee Architecture Specifications Documentation
- **ID:** `corestore_and_hyperbee_documentation`
- **Folder:** [conductor/archive/corestore_and_hyperbee_documentation/](archive/corestore_and_hyperbee_documentation/)
- **Description:** Produce comprehensive technical architecture and protocol specification documentation in docs/ covering Corestore session lifecycles, key derivations, Hyperbee Header Block 0 layout, B-Tree encoding, CAS semantics, and replication.

---

### [x] Track: LocalDrive & MirrorDrive Synchronization Engine
- **ID:** `localdrive_and_mirror_drive_engine`
- **Folder:** [conductor/archive/localdrive_and_mirror_drive_engine/](archive/localdrive_and_mirror_drive_engine/)
- **Description:** Implement pure Go Holepunch-compatible LocalDrive (pkg/localdrive) POSIX filesystem abstraction conforming to the Drive interface, and MirrorDrive (pkg/mirrordrive) differential sync engine between Hyperdrive and LocalDrive.

---

### [x] Track: HyperBeam P2P Streaming Tunnel Subsystem
- **ID:** `hyperbeam_p2p_streaming_tunnel`
- **Folder:** [conductor/archive/hyperbeam_p2p_streaming_tunnel/](archive/hyperbeam_p2p_streaming_tunnel/)
- **Description:** Implement pure Go Holepunch-compatible HyperBeam (pkg/hyperbeam) 1-to-1 end-to-end encrypted ephemeral streaming pipe over HyperDHT with passphrase wordlist generation and CLI 'pear beam' command.

---

### [x] Track: HyperTracker Telemetry & Swarm Metrics Engine
- **ID:** `hypertracker_telemetry_and_metrics`
- **Folder:** [conductor/archive/hypertracker_telemetry_and_metrics/](archive/hypertracker_telemetry_and_metrics/)
- **Description:** Implement pure Go Holepunch-compatible HyperTracker (pkg/hypertracker) for real-time peer connection statistics, upload/download bandwidth monitoring, Merkle verification latency tracking, and CLI 'pear track' command.

---

### [x] Track: Pure Go GnoVM Terminal UI Framework & Runtime
- **ID:** `pure_go_gnovm_tui_framework`
- **Folder:** [conductor/archive/pure_go_gnovm_tui_framework/](archive/pure_go_gnovm_tui_framework/)
- **Description:** Implement pure Go Terminal UI engine (pkg/tui) and GnoVM native host bindings (replacing Bare JS qvac template) for building reactive peer-to-peer desktop terminal applications.

---

### [x] Track: Replication Gating & Access Control Subsystem
- **ID:** `replication_gating_and_access_control`
- **Folder:** [conductor/archive/replication_gating_and_access_control/](archive/replication_gating_and_access_control/)
- **Description:** Implement zero-dependency configurable replication gating in go-pear supporting all, whitelist, and blacklist modes using dual-stage enforcement across Hyperswarm and Corestore.

---

### [x] Track: Codebase Remediation & Hardening
- **ID:** `codebase_remediation_and_hardening`
- **Folder:** [conductor/archive/codebase_remediation_and_hardening/](archive/codebase_remediation_and_hardening/)
- **Description:** Systematic remediation of all 117 findings from the adversarial codebase review (conductor/review/codebase-review.md), executed across four priority phases: integrity & critical security, wire protocol interoperability, transport & concurrency reliability, and CLI integration & production hardening.
