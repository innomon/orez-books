# Tech Stack - go-pear

## Core Language & Runtime
- **Language:** Go 1.23+
- **Build Mode:** Pure Go with `CGO_ENABLED=0` (Zero CGO)
- **Target Platforms:** Linux (`amd64`, `arm64`), macOS (`amd64`, `arm64`), Windows (`amd64`)

## Core Libraries & Subsystems
- **CLI Framework:** Custom handcrafted router built on `flag.FlagSet` and `os.Args` (Zero third-party CLI frameworks; strict prohibition of `cobra` and `pflag`).
- **Cryptographic Primitives:**
  - `golang.org/x/crypto/blake2b` (Merkle tree leaf/parent hashing & key derivation)
  - `golang.org/x/crypto/chacha20poly1305` (Authenticated AEAD encryption for Noise / SecretStream)
  - `golang.org/x/crypto/curve25519` / `crypto/ed25519` (Noise handshake & public key identities)
- **Networking & Multiplexing:**
  - Standard library `net` (UDP / TCP sockets)
  - Handcrafted `pkg/protomux` (Protocol stream multiplexer)
  - Handcrafted `pkg/secretstream` (Noise_XX_25519_ChaChaPoly_BLAKE2b encrypted session wrapper)
  - Handcrafted `pkg/udx` (Universal Datagram eXtension reliable stream multiplexing over UDP)
  - Handcrafted `pkg/hyperdht` (Kademlia XOR distance routing table, UDP RPC protocol, NAT mapping prober, peer topic discovery)
  - Handcrafted `pkg/hyperswarm` (Holepunch P2P swarming, peer discovery loops, connection pooling, deduplication, exponential retry backoff)
  - Handcrafted `pkg/hyperbeam` (Ephemeral end-to-end encrypted 1-to-1 streaming tunnel over HyperDHT with wordlist passphrase generation)
  - Handcrafted `pkg/hypertracker` (Real-time network telemetry, sliding-window throughput rate calculators, and peer metrics engine)
  - Handcrafted `pkg/policy` (Dual-stage peer replication access control engine, thread-safe whitelist/blacklist filtering, and config parsing)
- **Data Serialization & Math:**
  - Handcrafted `pkg/compactenc` (Holepunch compact binary codec)
  - Handcrafted `pkg/flattree` (1D Merkle flat-tree array indexing)
- **Storage, Multi-Core Management & Indexing:**
  - Handcrafted `pkg/corestore` (Multi-Hypercore management, deterministic primaryKey key derivation, session namespaces, and all-to-all Protomux replication)
  - Handcrafted `pkg/hypercore` (Append-only Merkle-validated log with Hypercore v10 wire protocol, manifest/multisig verification, bitfield paging, and replication engine)
  - Handcrafted `pkg/hyperbee` (Distributed append-only B-Tree key-value database with Header Block 0, CAS writes, range iterators, transactions, diffs, and history streams)
  - Handcrafted `pkg/autobase` (Multi-writer causal linearization engine using vector clocks and deterministic DAG sorting)
  - Handcrafted `pkg/hyperdrive` (POSIX virtual file system with Hyperbee B-Tree metadata indexing and Hyperblobs chunked content streaming)
  - Handcrafted `pkg/localdrive` (POSIX filesystem adapter implementing universal Drive interface)
  - Handcrafted `pkg/mirrordrive` (Differential drive diffing and batch/live mirroring engine)
- **Embedded Application Runtime & TUI Framework:**
  - `github.com/gnolang/gno/gnovm` (`pkg/runtime/gno`): Deterministic pure Go interpreted VM replacing the Bare JS runtime.
  - Native host packages `gno.land/p/pear` and `gno.land/p/pear/tui` exposing Hyperdrive, state storage, and UI widgets.
  - Handcrafted `pkg/tui`: Pure Go terminal controller, VT100/ANSI escape codes, differential cell buffer renderer, event tokenizer, and declarative widgets (`Box`, `Text`, `List`, `Input`, `Table`, `ProgressBar`).
- **Structured Logging & Rotation:**
  - Handcrafted `pkg/logger` (`LogRotator`, `MultiHandler`, `CustomLogger`) providing zero-dependency size-based file rotation and source-preserving JSONL/console logging.

## Testing & Quality Assurance
- **Testing:** Standard Go `testing` package with table-driven tests, Holepunch JS protocol test vectors, and automated cross-language Node.js E2E wire harness (`tests/interop`).
- **Linting & Formatting:** `gofmt`, `go vet`, `staticcheck`.
- **Static Linking Verification:** CI verification ensuring `ldd` returns statically linked binaries.
