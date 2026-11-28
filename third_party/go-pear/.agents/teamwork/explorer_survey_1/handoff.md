# Survey Explorer 1: Comprehensive Codebase Package & Style Inventory

## 1. Observation

### 1.1 Codebase Scale and File Counts
Direct execution of `go list -json ./...` and filesystem line analysis revealed:
- **Total Packages:** 24 packages (1 in `/cmd`, 21 in `/pkg`, 2 in `/tests`)
- **Total Go Files:** 123 files (80 non-test source files, 43 test files)
- **Total Lines of Code (LOC):** 21,083 lines (14,479 source LOC, 6,604 test LOC)

#### Complete Package Inventory Table
| Package Directory | Package Name | Source Files | Source LOC | Test Files | Test LOC | Total Files | Total LOC |
| :--- | :--- | :---: | :---: | :---: | :---: | :---: | :---: |
| `/cmd/pear` | `main` | 1 | 21 | 0 | 0 | 1 | 21 |
| `/pkg/autobase` | `autobase` | 2 | 307 | 1 | 121 | 3 | 428 |
| `/pkg/cli` | `cli` | 7 | 1,595 | 6 | 771 | 13 | 2,366 |
| `/pkg/compactenc` | `compactenc` | 5 | 445 | 1 | 302 | 6 | 747 |
| `/pkg/corestore` | `corestore` | 3 | 395 | 1 | 187 | 4 | 582 |
| `/pkg/flattree` | `flattree` | 2 | 240 | 1 | 220 | 3 | 460 |
| `/pkg/hyperbeam` | `hyperbeam` | 3 | 365 | 1 | 185 | 4 | 550 |
| `/pkg/hyperbee` | `hyperbee` | 6 | 1,057 | 1 | 317 | 7 | 1,374 |
| `/pkg/hypercore` | `hypercore` | 9 | 2,327 | 6 | 782 | 15 | 3,109 |
| `/pkg/hyperdht` | `hyperdht` | 5 | 913 | 2 | 178 | 7 | 1,091 |
| `/pkg/hyperdrive` | `hyperdrive` | 4 | 1,254 | 1 | 414 | 5 | 1,668 |
| `/pkg/hyperswarm` | `hyperswarm` | 4 | 642 | 2 | 349 | 6 | 991 |
| `/pkg/hypertracker` | `hypertracker` | 3 | 430 | 1 | 85 | 4 | 515 |
| `/pkg/localdrive` | `localdrive` | 1 | 502 | 1 | 188 | 2 | 690 |
| `/pkg/logger` | `logger` | 3 | 398 | 2 | 207 | 5 | 605 |
| `/pkg/mirrordrive` | `mirrordrive` | 1 | 326 | 1 | 249 | 2 | 575 |
| `/pkg/policy` | `policy` | 2 | 275 | 1 | 185 | 3 | 460 |
| `/pkg/protomux` | `protomux` | 2 | 328 | 1 | 149 | 3 | 477 |
| `/pkg/runtime/gno` | `gno` | 5 | 746 | 4 | 465 | 9 | 1,211 |
| `/pkg/secretstream` | `secretstream` | 3 | 588 | 2 | 275 | 5 | 863 |
| `/pkg/tui` | `tui` | 4 | 606 | 1 | 137 | 5 | 743 |
| `/pkg/udx` | `udx` | 4 | 597 | 1 | 245 | 5 | 842 |
| `/tests` | `tests` | 0 | 0 | 1 | 264 | 1 | 264 |
| `/tests/interop` | `interop` | 1 | 122 | 4 | 329 | 5 | 451 |
| **TOTAL** | **24 packages** | **80** | **14,479** | **43** | **6,604** | **123** | **21,083** |

---

### 1.2 Per-Package Detailed Inventory & Roles

1. **/cmd/pear (package `main`)**
   - **Path:** `/cmd/pear`
   - **Role:** CLI entry point executable. Sets up root signal context handling (`SIGINT`, `SIGTERM`), instantiates handcrafted `cli.Router`, registers default commands, and executes CLI arguments.
   - **Files:** `main.go` (21 lines)
   - **Internal Dependencies:** `go-pear/pkg/cli`
   - **External Dependencies:** `context`, `os`, `os/signal`, `syscall`

2. **/pkg/autobase (package `autobase`)**
   - **Path:** `/pkg/autobase`
   - **Role:** Multi-writer causal linearization and consensus engine for distributed Hypercores. Uses vector clocks (`VectorClock`), causal message framing (`CausalBlock`), dependency tracking, and deterministic DAG topological sorting for eventual consistency.
   - **Files:** `autobase.go` (128 lines), `causal.go` (179 lines) | Tests: `autobase_test.go` (121 lines)
   - **Internal Dependencies:** `go-pear/pkg/compactenc`, `go-pear/pkg/hypercore`
   - **External Dependencies:** `bytes`, `encoding/hex`, `errors`, `sort`, `sync`

3. **/pkg/cli (package `cli`)**
   - **Path:** `/pkg/cli`
   - **Role:** Zero-dependency, handcrafted command registry and router based on `flag.FlagSet` and `os.Args` (strictly no Cobra/Pflag). Manages global flags (`--json`, `--verbose`, `--config`, `--help`, `--version`) and dispatches 9 subcommands: `stage`, `info`, `release`, `seed`, `run`, `contract`, `mirror`, `beam`, `track`.
   - **Files:** `command.go` (26 lines), `commands.go` (642 lines), `router.go` (219 lines), `contract.go` (215 lines), `mirror.go` (199 lines), `beam.go` (148 lines), `track.go` (146 lines) | Tests: `beam_test.go` (49 lines), `commands_test.go` (290 lines), `contract_test.go` (74 lines), `mirror_test.go` (67 lines), `router_test.go` (261 lines), `track_test.go` (30 lines)
   - **Internal Dependencies:** `go-pear/pkg/autobase`, `go-pear/pkg/corestore`, `go-pear/pkg/hyperbeam`, `go-pear/pkg/hyperbee`, `go-pear/pkg/hypercore`, `go-pear/pkg/hyperdrive`, `go-pear/pkg/hyperswarm`, `go-pear/pkg/hypertracker`, `go-pear/pkg/localdrive`, `go-pear/pkg/logger`, `go-pear/pkg/mirrordrive`, `go-pear/pkg/policy`, `go-pear/pkg/protomux`, `go-pear/pkg/runtime/gno`
   - **External Dependencies:** `context`, `encoding/hex`, `encoding/json`, `errors`, `flag`, `fmt`, `io`, `net`, `os`, `path/filepath`, `strings`, `time`

4. **/pkg/compactenc (package `compactenc`)**
   - **Path:** `/pkg/compactenc`
   - **Role:** High-performance Holepunch compact binary encoding codec matching JavaScript `compact-encoding`. Encodes/decodes variable-width uints, signed ints, fixed-width ints, variable byte slices, strings, and pre-allocates buffer state.
   - **Files:** `bytes.go` (94 lines), `fixed.go` (81 lines), `int.go` (35 lines), `state.go` (70 lines), `uint.go` (165 lines) | Tests: `codec_test.go` (302 lines)
   - **Internal Dependencies:** None (Foundation layer)
   - **External Dependencies:** `encoding/binary`, `errors`, `fmt`

5. **/pkg/corestore (package `corestore`)**
   - **Path:** `/pkg/corestore`
   - **Role:** Multi-Hypercore storage coordinator and session manager. Derives deterministic signing keys using master seed `primaryKey`, handles storage namespaces, coordinates Protomux replication streams, and enforces access control via policy authorizers.
   - **Files:** `corestore.go` (254 lines), `crypto.go` (41 lines), `replicate.go` (100 lines) | Tests: `corestore_test.go` (187 lines)
   - **Internal Dependencies:** `go-pear/pkg/hypercore`, `go-pear/pkg/policy`, `go-pear/pkg/protomux`
   - **External Dependencies:** `crypto/ed25519`, `crypto/rand`, `encoding/hex`, `errors`, `fmt`, `golang.org/x/crypto/blake2b`, `net`, `os`, `path/filepath`, `sync`

6. **/pkg/flattree (package `flattree`)**
   - **Path:** `/pkg/flattree`
   - **Role:** 1D Merkle flat-tree array indexing math matching Holepunch `flat-tree`. Implements coordinate conversions between node indices and depths/offsets, parent/child/sibling relationships, spans, and full root calculations with tree iterators.
   - **Files:** `flattree.go` (124 lines), `iterator.go` (116 lines) | Tests: `flattree_test.go` (220 lines)
   - **Internal Dependencies:** None (Foundation layer)
   - **External Dependencies:** `errors`, `math/bits`

7. **/pkg/hyperbeam (package `hyperbeam`)**
   - **Path:** `/pkg/hyperbeam`
   - **Role:** Ephemeral 1-to-1 end-to-end encrypted streaming tunnel over Hyperswarm using memorable 4-word passphrase generation (BIP-39 inspired wordlist). Coordinates initiator/receiver rendezvous and BLAKE2b key derivation.
   - **Files:** `beam.go` (262 lines), `crypto.go` (38 lines), `words.go` (65 lines) | Tests: `beam_test.go` (185 lines)
   - **Internal Dependencies:** `go-pear/pkg/hyperswarm`, `go-pear/pkg/secretstream`
   - **External Dependencies:** `context`, `crypto/rand`, `errors`, `fmt`, `golang.org/x/crypto/blake2b`, `io`, `math/big`, `net`, `strings`, `sync`, `time`

8. **/pkg/hyperbee (package `hyperbee`)**
   - **Path:** `/pkg/hyperbee`
   - **Role:** Distributed append-only B-Tree key-value database built on Hypercore blocks. Implements Header Block 0 metadata encoding, binary search node indexing, compare-and-swap (CAS) writes, range iterators, atomic batches, diff streams, and historical snapshots.
   - **Files:** `batch.go` (89 lines), `diff.go` (143 lines), `header.go` (67 lines), `hyperbee.go` (461 lines), `iterator.go` (118 lines), `node.go` (179 lines) | Tests: `hyperbee_test.go` (317 lines)
   - **Internal Dependencies:** `go-pear/pkg/compactenc`, `go-pear/pkg/hypercore`
   - **External Dependencies:** `bytes`, `errors`, `fmt`, `sort`, `sync`

9. **/pkg/hypercore (package `hypercore`)**
   - **Path:** `/pkg/hypercore`
   - **Role:** Core append-only cryptographic log implementing the Hypercore v10 protocol specification. Handles block storage, Merkle tree root hashing and verification with BLAKE2b, manifest and multisig verification, bitfield paging and run-length encoding, cryptographic capabilities (tree signable, auth caps), Protomux wire protocol messaging (`Handshake`, `Sync`, `Request`, `Cancel`, `Data`, `Want`, `Bitfield`, `Range`, `Extension`), and peer replication state machine.
   - **Files:** `bitfield.go` (183 lines), `caps.go` (70 lines), `core.go` (198 lines), `hash.go` (85 lines), `manifest.go` (444 lines), `node.go` (15 lines), `replicator.go` (295 lines), `tree.go` (202 lines), `wire.go` (835 lines) | Tests: `bitfield_test.go` (70 lines), `caps_test.go` (91 lines), `manifest_test.go` (121 lines), `replicator_test.go` (92 lines), `tree_test.go` (191 lines), `wire_test.go` (217 lines)
   - **Internal Dependencies:** `go-pear/pkg/compactenc`, `go-pear/pkg/flattree`, `go-pear/pkg/protomux`
   - **External Dependencies:** `context`, `crypto/ed25519`, `crypto/rand`, `encoding/binary`, `errors`, `fmt`, `golang.org/x/crypto/blake2b`, `os`, `path/filepath`, `sort`, `strings`, `sync`, `time`

10. **/pkg/hyperdht (package `hyperdht`)**
    - **Path:** `/pkg/hyperdht`
    - **Role:** Kademlia XOR metric Distributed Hash Table (DHT) for peer discovery, RPC, and NAT traversal. Implements 256-bit XOR metric routing tables, bucket management, UDP RPC message encoding, topic announce and lookup queries, and UDP NAT probing / port mapping detection.
    - **Files:** `dht.go` (478 lines), `nat.go` (77 lines), `routable.go` (45 lines), `routing.go` (150 lines), `rpc.go` (163 lines) | Tests: `dht_test.go` (136 lines), `nat_test.go` (42 lines)
    - **Internal Dependencies:** `go-pear/pkg/compactenc`
    - **External Dependencies:** `bytes`, `context`, `crypto/rand`, `errors`, `fmt`, `math/bits`, `net`, `sort`, `sync`, `time`

11. **/pkg/hyperdrive (package `hyperdrive`)**
    - **Path:** `/pkg/hyperdrive`
    - **Role:** POSIX-like virtual file system backed by two Hypercores: a Metadata core (indexed as a Hyperbee B-Tree storing file metadata and entry descriptors) and a Content core (chunked binary blobs via Hyperblobs). Provides file operations (`Put`, `Get`, `Del`, `List`, `Stat`), folder staging (`Stage`), directory checkout, and filesystem extraction.
    - **Files:** `blobs.go` (373 lines), `drive.go` (540 lines), `entry.go` (181 lines), `stage.go` (160 lines) | Tests: `drive_test.go` (414 lines)
    - **Internal Dependencies:** `go-pear/pkg/compactenc`, `go-pear/pkg/corestore`, `go-pear/pkg/hyperbee`, `go-pear/pkg/hypercore`
    - **External Dependencies:** `bytes`, `crypto/ed25519`, `crypto/rand`, `errors`, `fmt`, `io`, `io/fs`, `os`, `path`, `path/filepath`, `sort`, `strings`, `sync`, `time`

12. **/pkg/hyperswarm (package `hyperswarm`)**
    - **Path:** `/pkg/hyperswarm`
    - **Role:** High-level P2P networking and swarm discovery coordinator. Manages topic-based peer joining/announcing over HyperDHT, connection pooling, deduplication, exponential backoff retries, dual-transport negotiation (TCP/UDX with SecretStream Noise encryption), and integration with peer replication gating policies.
    - **Files:** `connections.go` (91 lines), `discovery.go` (101 lines), `retry.go` (57 lines), `swarm.go` (393 lines) | Tests: `replicate_test.go` (127 lines), `swarm_test.go` (222 lines)
    - **Internal Dependencies:** `go-pear/pkg/hyperdht`, `go-pear/pkg/secretstream`, `go-pear/pkg/udx`
    - **External Dependencies:** `context`, `errors`, `fmt`, `math/rand`, `net`, `strconv`, `sync`, `time`

13. **/pkg/hypertracker (package `hypertracker`)**
    - **Path:** `/pkg/hypertracker`
    - **Role:** Real-time network observability, bandwidth telemetry, and health monitoring engine. Tracks inbound/outbound byte transfers, active peer counts, rolling sliding-window throughput rate calculators (1s, 5s, 15s), block replication stats, and event streaming for CLI telemetry displays (`pear track`).
    - **Files:** `metrics.go` (62 lines), `rolling.go` (108 lines), `tracker.go` (260 lines) | Tests: `tracker_test.go` (85 lines)
    - **Internal Dependencies:** `go-pear/pkg/hypercore`, `go-pear/pkg/hyperswarm`
    - **External Dependencies:** `context`, `encoding/hex`, `fmt`, `sync`, `sync/atomic`, `time`

14. **/pkg/localdrive (package `localdrive`)**
    - **Path:** `/pkg/localdrive`
    - **Role:** Local host filesystem abstraction implementing the universal Drive interface matching Hyperdrive. Provides secure POSIX filesystem operations (`Put`, `Get`, `Del`, `List`, `Stat`), directory traversal, atomic writes, root escape validation (preventing directory traversal attacks), and filesystem change polling/watching.
    - **Files:** `localdrive.go` (502 lines) | Tests: `localdrive_test.go` (188 lines)
    - **Internal Dependencies:** `go-pear/pkg/hyperdrive`
    - **External Dependencies:** `errors`, `fmt`, `io`, `io/fs`, `os`, `path/filepath`, `sort`, `strings`, `sync`, `time`

15. **/pkg/logger (package `logger`)**
    - **Path:** `/pkg/logger`
    - **Role:** Zero-dependency structured logging framework conforming to `log/slog`. Implements `CustomLogger`, `MultiHandler` (multiplexing console formatting and structured JSONL), and `LogRotator` (thread-safe, size-based log file rotation with historical archive retention).
    - **Files:** `custom.go` (81 lines), `logger.go` (141 lines), `rotator.go` (176 lines) | Tests: `logger_test.go` (100 lines), `rotator_test.go` (107 lines)
    - **Internal Dependencies:** None (Foundation layer)
    - **External Dependencies:** `context`, `fmt`, `io`, `log/slog`, `os`, `path/filepath`, `runtime`, `sort`, `strings`, `sync`, `time`

16. **/pkg/mirrordrive (package `mirrordrive`)**
    - **Path:** `/pkg/mirrordrive`
    - **Role:** Differential file synchronization engine between any Drive implementations (`Hyperdrive` <-> `LocalDrive`, `LocalDrive` <-> `LocalDrive`, `Hyperdrive` <-> `Hyperdrive`). Computes diff plans (adds, updates, deletes), executes parallel transfers with worker pools, supports filtering rules (`include`/`exclude` globs), prune deletions, and live continuous watching/mirroring.
    - **Files:** `mirror.go` (326 lines) | Tests: `mirror_test.go` (249 lines)
    - **Internal Dependencies:** `go-pear/pkg/hyperdrive`, `go-pear/pkg/localdrive`
    - **External Dependencies:** `context`, `fmt`, `io`, `strings`, `sync`

17. **/pkg/policy (package `policy`)**
    - **Path:** `/pkg/policy`
    - **Role:** Dual-stage peer replication access control and security gating engine. Implements thread-safe peer evaluation supporting `all`, `whitelist`, and `blacklist` modes. Gates inbound/outbound connections at the transport layer (Hyperswarm peer ID / public key) and at the application channel layer (Corestore / Protomux core discovery keys), with JSON configuration loading and hot reload support.
    - **Files:** `config.go` (130 lines), `policy.go` (145 lines) | Tests: `policy_test.go` (185 lines)
    - **Internal Dependencies:** None (Foundation layer)
    - **External Dependencies:** `encoding/hex`, `encoding/json`, `fmt`, `io`, `os`, `strings`, `sync`

18. **/pkg/protomux (package `protomux`)**
    - **Path:** `/pkg/protomux`
    - **Role:** Compact-encoded protocol stream multiplexer over generic stream connections (`net.Conn`). Multiplexes multiple independent protocol channels (identified by protocol name and optional channel ID) over a single duplex transport, handling channel opening, message framing with compactenc, message dispatching, and graceful channel teardown.
    - **Files:** `channel.go` (85 lines), `mux.go` (243 lines) | Tests: `mux_test.go` (149 lines)
    - **Internal Dependencies:** `go-pear/pkg/compactenc`
    - **External Dependencies:** `errors`, `fmt`, `io`, `net`, `sync`

19. **/pkg/runtime/gno (package `gno`)**
    - **Path:** `/pkg/runtime/gno`
    - **Role:** Deterministic smart contract and interpreted application runtime powered by GnoVM (`github.com/gnolang/gno/gnovm`) replacing Node.js/Electron. Exposes native host packages `gno.land/p/pear` (for Hyperdrive file I/O and state storage) and `gno.land/p/pear/tui` (for interactive terminal UI), persists state in Hyperbee with atomic commit/rollback and version snapshots, and supports multi-writer causal consensus via Autobase.
    - **Files:** `consensus.go` (252 lines), `host.go` (34 lines), `state.go` (197 lines), `tui.go` (129 lines), `vm.go` (134 lines) | Tests: `consensus_test.go` (121 lines), `state_test.go` (121 lines), `tui_test.go` (80 lines), `vm_test.go` (143 lines)
    - **Internal Dependencies:** `go-pear/pkg/autobase`, `go-pear/pkg/hyperbee`, `go-pear/pkg/hyperdrive`, `go-pear/pkg/tui`
    - **External Dependencies:** `bytes`, `context`, `crypto/rand`, `encoding/hex`, `encoding/json`, `errors`, `fmt`, `github.com/gnolang/gno/gnovm/pkg/gnolang`, `github.com/gnolang/gno/gnovm/pkg/test`, `io`, `strings`, `sync`, `time`

20. **/pkg/secretstream (package `secretstream`)**
    - **Path:** `/pkg/secretstream`
    - **Role:** Authenticated, encrypted streaming session transport implementing the Noise XX protocol handshake (`Noise_XX_25519_ChaChaPoly_BLAKE2b`). Performs mutual peer authentication with Curve25519 ephemeral/static keys, establishes forward-secret symmetrical cipher states (ChaCha20-Poly1305), and wraps raw connections into encrypted framed `net.Conn` streams with automatic nonce incrementation.
    - **Files:** `conn.go` (219 lines), `crypto.go` (122 lines), `noise.go` (247 lines) | Tests: `conn_test.go` (181 lines), `integration_test.go` (94 lines)
    - **Internal Dependencies:** None (Foundation layer)
    - **External Dependencies:** `bytes`, `crypto/cipher`, `crypto/rand`, `encoding/binary`, `errors`, `fmt`, `golang.org/x/crypto/blake2b`, `golang.org/x/crypto/chacha20poly1305`, `golang.org/x/crypto/curve25519`, `io`, `net`, `sync`, `time`

21. **/pkg/tui (package `tui`)**
    - **Path:** `/pkg/tui`
    - **Role:** Pure Go reactive Terminal User Interface (TUI) engine. Implements ANSI/VT100 escape sequence terminal control, raw mode terminal handling, ANSI keyboard/mouse event tokenization, double-buffered character/style cell grid renderer, and declarative UI widgets (`Box`, `Text`, `List`, `Input`, `Table`, `ProgressBar`).
    - **Files:** `app.go` (159 lines), `events.go` (112 lines), `terminal.go` (144 lines), `widgets.go` (191 lines) | Tests: `tui_test.go` (137 lines)
    - **Internal Dependencies:** None (Foundation layer)
    - **External Dependencies:** `context`, `fmt`, `io`, `os`, `strings`, `sync`, `time`, `unicode/utf8`

22. **/pkg/udx (package `udx`)**
    - **Path:** `/pkg/udx`
    - **Role:** Universal Datagram eXtension (UDX) implementation in pure Go. Provides reliable, multiplexed stream transport over UDP with congestion control, packet framing (SYN, ACK, DATA, FIN, DESTROY), sliding-window retransmission, and UDP holepunching packet bursts for NAT traversal.
    - **Files:** `holepunch.go` (51 lines), `packet.go` (104 lines), `socket.go` (215 lines), `stream.go` (227 lines) | Tests: `udx_test.go` (245 lines)
    - **Internal Dependencies:** None (Foundation layer)
    - **External Dependencies:** `bytes`, `context`, `encoding/binary`, `errors`, `fmt`, `io`, `math/rand`, `net`, `sync`, `sync/atomic`, `time`

23. **/tests (package `tests`)**
    - **Path:** `/tests`
    - **Role:** Top-level cross-package integration test suite. Validates end-to-end security and replication gating scenarios across Hyperswarm, Corestore, Protomux, and Policy (e.g. whitelist permitted/denied peers, blacklist blocked peers, dynamic peer revocation and eviction).
    - **Files:** 0 non-test source files | Tests: `replication_gating_test.go` (264 lines)
    - **Internal Dependencies:** None directly in source; tests import `go-pear/pkg/hypercore`, `go-pear/pkg/hyperswarm`, `go-pear/pkg/policy`, `go-pear/pkg/protomux`
    - **External Dependencies:** `context`, `crypto/ed25519`, `crypto/rand`, `encoding/hex`, `net`, `os`, `path/filepath`, `testing`, `time`

24. **/tests/interop (package `interop`)**
    - **Path:** `/tests/interop`
    - **Role:** Cross-language wire-level interoperability test harness and test suites. Launches Node.js companion test scripts running official Holepunch JS packages (`compact-encoding`, `hypercore`, `hyperbee`, `hyperdrive`, `hyperswarm`), orchestrates inter-process TCP/IPC communication, and verifies byte-for-byte binary and wire protocol compatibility.
    - **Files:** `harness.go` (122 lines) | Tests: `hyperbee_interop_test.go` (91 lines), `hypercore_interop_test.go` (104 lines), `hyperdrive_interop_test.go` (92 lines), `hyperswarm_interop_test.go` (42 lines)
    - **Internal Dependencies:** None directly in source; tests import `go-pear/pkg/compactenc`, `go-pear/pkg/hyperbee`, `go-pear/pkg/hypercore`, `go-pear/pkg/hyperdrive`
    - **External Dependencies:** `bufio`, `fmt`, `net`, `os`, `os/exec`, `path/filepath`, `strconv`, `strings`, `time`

---

### 1.3 High-Level Layering & Dependency Graph

Programmatic topological sort confirmed **0 circular dependencies** (Strict Directed Acyclic Graph). The architecture is structured into 8 clean vertical layers:

```
[Layer 7: Application & CLI]
       cmd/pear (main)
           │
           ▼
        pkg/cli
       /   │   \
      /    │    \-----------------------------------------------\
     /     │                                                     \
[Layer 6: VM & Smart Contracts]                                   \
   pkg/runtime/gno                                                 \
    /      |      \                                                 \
   /       |       \--------------------\                            \
  /        |                             \                            \
[Layer 5: Virtual File Systems & Drives]  \                            \
  pkg/mirrordrive                          \                            \
   /           \                            \                            \
  ▼             ▼                            \                            \
pkg/localdrive -> pkg/hyperdrive              \                            \
                    /    \    \                \                            \
                   /      \    \----------------\                            \
                  /        \                     \                            \
[Layer 4: Multi-Core Store, DB & Linearization]   \                            \
            pkg/corestore    pkg/hyperbee   pkg/autobase   pkg/hypertracker     \
                  \              /               /                /   \          \
                   \            /               /                /     \          \
[Layer 3: Cryptographic Append-Only Log]       /                /       \          \
                      pkg/hypercore <---------/                /         \          \
                       /    |    \                            /           \          \
                      /     |     \--------------------------/             \          \
                     /      |                                               \          \
[Layer 2: P2P Transport & Swarm]                                             \          \
                   |        \                                                 \          \
                   |         \------------> pkg/hyperbeam                      \          \
                   |                             \                              \          \
                   |                              ▼                              ▼          ▼
                   |                         pkg/hyperswarm                  pkg/logger  pkg/policy
                   |                          /     |     \
                   |                         /      |      \
[Layer 1: Protocol Multiplexing & DHT]      /       |       \
               pkg/protomux                /        |        \
                    \                     /         |         \
                     \------> pkg/hyperdht          |          \
                                  │                 |           \
                                  │                 ▼            ▼
[Layer 0: Core Primitives, Math & Transports]  pkg/secretstream pkg/udx
         pkg/compactenc      pkg/flattree      pkg/tui
```

---

### 1.4 Conductor Style & Architecture Guidelines Inventory

From analysis of `/conductor/code_styleguides/general.md`, `/conductor/code_styleguides/go.md`, `/conductor/product.md`, `/conductor/tech-stack.md`, and `/conductor/product-guidelines.md`:

#### 1. Code Style Rules (`conductor/code_styleguides/go.md` & `general.md`)
1. **Automated Formatting (`gofmt`):** Non-negotiable standard. All Go code must be formatted with `gofmt`. Tab indentation.
2. **Naming Conventions:**
   - Multi-word identifiers must use `MixedCaps` / `mixedCaps` (no underscores).
   - Exported vs unexported casing controls visibility.
   - Package names: concise, single-word, lowercase.
   - Getters must NOT use `Get` prefix (e.g., `Owner()`, never `GetOwner()`).
   - Single-method interfaces must be named by method name + `-er` suffix (e.g., `Reader`, `Writer`).
3. **Control Structures:**
   - No parentheses around `if` conditions; mandatory curly braces `{}`. Encouraged initialization in `if` statements.
   - `for` is the only loop construct; `for...range` over slices, maps, channels.
   - `switch` does not fall through by default (explicit `fallthrough`).
4. **Functions & Error Handling:**
   - Multiple returns for result and error (`val, err`).
   - Named returns used where they enhance clarity.
   - Explicit `defer` for cleanup (mutex unlocks, file/socket closes).
   - Explicit error handling: never discard errors with `_`.
   - `panic` strictly reserved for unrecoverable startup/runtime corruption; libraries must not panic.
5. **Data Structures & Concurrency:**
   - Proper use of `new` (pointer to zeroed type) vs `make` (initialized slices, maps, channels).
   - Comma-ok idiom for map lookups and type assertions.
   - "Share Memory By Communicating": prefer channels and goroutines over raw mutex shared memory where appropriate.
6. **Simplicity & Documentation:**
   - Avoid overly clever constructs. Document *why* something is done, not just *what*.

#### 2. Architecture & Conductor Constraints (`conductor/tech-stack.md`, `product.md`, `product-guidelines.md`)
1. **CGO-Free Guarantee:** Strictly pure Go with `CGO_ENABLED=0` across all target platforms.
2. **Minimal External Dependencies:** Rely strictly on the Go standard library and approved crypto extensions (`golang.org/x/crypto`, `golang.org/x/net`).
3. **Handcrafted CLI Engine (Zero Cobra/Pflag):** CLI commands and routers must use `flag.FlagSet` and `os.Args` exclusively.
4. **Deterministic Output & Machine Readability:**
   - `stdout` reserved for primary output and deterministic JSON (`--json`).
   - `stderr` reserved for progress, warnings, and diagnostic logs.
5. **Context Cancellation & Graceful Termination:**
   - Long-running processes (seeding, streaming, network polling) must respect `context.Context` and handle OS signals (`SIGINT`, `SIGTERM`) without leaking locks or corrupting disk stores.
6. **Protocol Fidelity:**
   - Exact wire and state machine compatibility with standard Holepunch JS implementations (`compact-encoding`, `flat-tree`, `hypercore` v10, `hyperbee`, `hyperdrive`, `protomux`, `secretstream`, `udx`).
7. **Replication Gating & Access Control:**
   - Dual-stage security gating: transport level (Hyperswarm public keys) and channel level (Corestore discovery keys) across all, whitelist, and blacklist modes.

#### 3. User & Workspace Rules
1. **No Cobra/Pflag:** Prohibit `spf13/cobra` and `spf13/pflag`.
2. **Workspace-Relative Paths:** All markdown files (`.md`) and scripts (`.py`, `.sh`) must use workspace-root relative paths (`/pkg/...`, `/conductor/...`, etc.). No hardcoded absolute system paths (`/home/...`).
3. **Metadata Isolation:** `.agents/teamwork/` must only contain agent coordination metadata (plans, handoffs, progress), never application source code, test files, or project data.

---

### 1.5 Diagnostic Tooling & Formatting Audit
1. **Test Suite:**
   - `go test ./pkg/... ./cmd/... ./tests`: **PASS** (all unit and integration tests passing).
   - `go test ./tests/interop`: **PASS** (Node.js companion interop tests passing).
2. **Go Vet:**
   - `go vet ./...`: **PASS** (0 warnings).
3. **Go Formatting (`gofmt -l .`):**
   - 7 files identified with formatting discrepancies:
     - `/pkg/cli/commands.go`
     - `/pkg/hyperbeam/beam.go`
     - `/pkg/hyperbeam/beam_test.go`
     - `/pkg/hyperswarm/swarm.go`
     - `/pkg/runtime/gno/state.go`
     - `/pkg/tui/tui_test.go`
     - `/pkg/tui/widgets.go`
4. **Staticcheck Tooling Note:**
   - Local `staticcheck` binary was built against Go 1.24.4, while repository specifies `go 1.25.6` and `golang.org/x/crypto@v0.48.0` requires Go 1.25+ support (`go125.go`). Reviewers should rely on compiler checks and manual semantic analysis for Go 1.25 specific constructs.

---

## 2. Logic Chain

1. **Premise 1 (Comprehensive Enumeration):** Running `go list -json ./...` coupled with line counting across all discovered files guarantees that 100% of all Go source and test files in `cmd/`, `pkg/`, and `tests/` are accounted for without omission.
   - *Supported by Observation 1.1 & 1.2:* Exactly 24 packages, 80 source files (14,479 LOC), 43 test files (6,604 LOC), total 123 files (21,083 LOC).
2. **Premise 2 (Architectural Coherence):** By analyzing the internal import statements of all 24 packages and executing a topological sort on both source and test dependency graphs, we verified that there are no circular dependencies.
   - *Supported by Observation 1.3:* Strict DAG confirmed with 8 well-defined architectural layers.
3. **Premise 3 (Style & Product Rule Compliance):** Cross-referencing `conductor/code_styleguides/`, `conductor/product.md`, `conductor/tech-stack.md`, and user rules provides the complete set of evaluation criteria for subsequent review phases.
   - *Supported by Observation 1.4:* Extracted 7 core style categories and 7 core architectural constraints.
4. **Premise 4 (Readiness for Review Sweep):** Baseline tool checks (`go test`, `go vet`, `gofmt`) demonstrate that the codebase builds and runs, but identified concrete formatting findings (7 files) and established baseline metrics to evaluate against in subsequent review tracks.
   - *Supported by Observation 1.5.*

---

## 3. Caveats

1. **External Interop Dependency:** The integration tests in `/tests/interop` require a local Node.js environment with npm packages installed in `tests/interop/fixtures`. While currently functional and passing, execution on machines lacking Node.js will skip or fail these specific tests.
2. **Staticcheck Toolchain Version:** As noted in Observation 1.5, the installed `staticcheck` binary is built for Go 1.24 and fails to compile `golang.org/x/crypto/blake2b/go125.go` due to the repository's `go 1.25.6` toolchain requirement.
3. **Read-Only Scope:** In accordance with the Explorer role constraints, this report surveys and inventories the codebase without modifying any source files or fixing the identified `gofmt` formatting discrepancies.

---

## 4. Conclusion

The `go-pear` repository is a coherent, pure Go (`CGO_ENABLED=0`) implementation of the Holepunch Pear protocol stack spanning 24 packages, 123 Go files, and 21,083 lines of code. It strictly adheres to the core user requirement prohibiting Cobra/Pflag (using a handcrafted `flag.FlagSet` router in `/pkg/cli`), exhibits zero dependency cycles across 8 distinct architectural layers, and maintains passing test suites across both native Go unit tests and cross-language Node.js interop harnesses. 

Seven files exhibit `gofmt` style guide violations, which should be flagged as findings in the subsequent per-package code reviews. This survey provides the complete inventory and rule set necessary for downstream review explorers to evaluate correctness, idiomatic style, architecture, protocol fidelity, security, and test quality.

---

## 5. Verification Method

To independently verify the observations and metrics in this report, execute the following commands from the workspace root:

1. **Verify Package Count and Total Go Files:**
   ```bash
   go list ./... | wc -l
   # Expected: 24 packages

   find . -name "*.go" -not -path '*/.*' | wc -l
   # Expected: 123 files
   ```

2. **Verify Test Suite Execution:**
   ```bash
   go test -v ./pkg/... ./cmd/... ./tests
   # Expected: All unit and gating tests PASS

   go test -v ./tests/interop
   # Expected: All Node.js interop tests PASS
   ```

3. **Verify Gofmt Formatting Discrepancies:**
   ```bash
   gofmt -l .
   # Expected: Lists exactly the 7 files identified in Section 1.5
   ```

4. **Verify Prohibition of Cobra / Pflag:**
   ```bash
   grep -rn "spf13" .
   # Expected: Only matches in documentation / specs prohibiting it; 0 occurrences in Go files.
   ```
