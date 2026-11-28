# Specification: Codebase Remediation & Hardening

## Overview

This track drives systematic remediation of all **117 findings** identified in the
adversarial codebase review at `conductor/review/codebase-review.md` (2026-09-28).
The findings span 24 packages across `cmd/`, `pkg/`, and `tests/` and are classified
into four priority phases executed in strict order: integrity & critical security first,
then wire protocol correctness, then transport & concurrency reliability, and finally
CLI integration & production hardening.

The source-of-truth for every fix is the review report. Each implementation phase is
complete when its specific subset of findings is resolved and independently verified
by `go test -count=1 -race ./...` plus, where applicable, a cross-language interop
assertion against authentic Holepunch npm packages.

---

## Phase 1 — Integrity & Critical Security Remediation

Fix all **24 CRITICAL** findings plus the subset of HIGH findings that constitute
integrity violations or remote-exploitable security vulnerabilities. These defects
permit cryptographic bypass, unauthenticated tunnels, remote memory exhaustion,
and arbitrary filesystem escape — they block all other phases.

### 1.1 Hypercore Merkle Verification (`pkg/hypercore/replicator.go:153`)
Restore genuine `Tree.Verify` execution. The blank-identifier discard
`_ = p.core.Tree.Verify(...)` must be replaced with a proper error return.
Any block whose Merkle proof fails verification must be rejected and the
replication session terminated with an appropriate error.

### 1.2 HyperBeam Key Derivation (`pkg/hyperbeam/beam.go:103-112`)
Wire `DeriveEncryptionKey` (already implemented in `pkg/hyperbeam/crypto.go`)
into `beam.go`. The passphrase must be fed through BLAKE2b-256 KDF before use
as an AES-GCM key. Mutual Noise PSK authentication must be enforced so sessions
cannot be intercepted by DHT observers.

### 1.3 HyperDHT Remote DoS (`pkg/hyperdht/rpc.go:137-138`)
Enforce an explicit upper bound on `numPeers` decoded from untrusted UDP payloads
(suggested cap: 128 peers per response packet, matching Holepunch JS behaviour).
Add a corresponding fuzz-style test that sends oversize `numPeers` values and
asserts the process does not panic.

### 1.4 Protomux Unbounded Frame Allocation (`pkg/protomux/mux.go`)
Cap `frameLen` decoded from the wire to a configurable maximum (e.g. 4 MiB).
Return an error and close the connection on any frame exceeding the cap.

### 1.5 Filesystem Path Traversal & Symlink Escape
- `pkg/hyperdrive/stage.go`: Validate every extracted path with
  `filepath.Rel(destRoot, absPath)` and reject paths that resolve outside
  `destRoot`. Validate symlink targets before creating them.
- `pkg/localdrive/localdrive.go:80-82`: Replace `strings.HasPrefix(cleanFull, d.root)`
  with `strings.HasPrefix(cleanFull, d.root+string(filepath.Separator))` to
  prevent sibling-directory traversal.
- `pkg/mirrordrive/mirror.go`: Add symlink hop counters (max 40) and cycle
  detection via inode tracking in all recursive traversal loops.

### 1.6 Compact Encoding ZigZag Overflow (`pkg/compactenc/int.go:9,19`)
Fix the two's-complement arithmetic for `math.MinInt64`. Re-enable the
suppressed test vector at `pkg/compactenc/codec_test.go:64` and add boundary
tests for `math.MinInt64`, `math.MaxInt64`, `-1`, and `0`.

### 1.7 Interop Fixture Test Evasion (`tests/interop/fixtures/`)
Replace all mock Node.js fixtures with scripts that import authentic Holepunch
npm packages (`hypercore`, `hyperbee`, `hyperdrive`, `hyperswarm`). Remove the
hardcoded `0x02` message-type override in `hypercore_interop_test.go` and make
the test pass against the real wire encoding.

---

## Phase 2 — Wire Protocol & Holepunch JS Interoperability

Fix all HIGH findings that represent byte-level wire divergences from official
Holepunch JavaScript specifications. These prevent any real cross-language session
from succeeding.

### 2.1 SecretStream Endianness & HKDF (`pkg/secretstream/`)
- `conn.go:104,118`: Change frame-length header encoding from Big-Endian to
  Little-Endian to match the `secretstream` JS reference.
- `crypto.go`: Fix the HKDF2 derivation chain to include the $T(1)$ output when
  computing $T(2)$, conforming to RFC 5869 §2.3.

### 2.2 Hypercore Caps Keyed BLAKE2b (`pkg/hypercore/caps.go`)
Replace `blake2b.New256(nil)` (unkeyed) with `blake2b.New256(base)` (keyed),
where `base` is the standard Holepunch namespace key. Verify all derived
capability hashes against the JS reference test vectors published in
`docs/hypercore-protocol.md`.

### 2.3 Hyperbee Protobuf Wire Format (`pkg/hyperbee/`)
Port the Header Block 0 encoding and B-Tree node encoding from the current
`compactenc`-based format to `google.golang.org/protobuf` schemas that match
the Holepunch `hyperbee` message definitions. Existing `codec_test.go` must be
updated to assert byte-for-byte equality against JS-generated reference blobs.

### 2.4 Protomux Channel Negotiation Frames (`pkg/protomux/`)
Implement the missing wire-level channel-open and channel-close negotiation
frames as defined in the Holepunch `protomux` JS source. Remove the redundant
double length-prefix that causes frame desynchronisation on the remote end.

### 2.5 UDX Protocol Header Alignment (`pkg/udx/`)
Replace the proprietary 13-byte Big-Endian header with the canonical `libudx`
protocol header layout. Verify against the `libudx` specification in
`docs/hyperswarm-protocol.md`. Add packet round-trip tests that assert header
byte layout directly.

---

## Phase 3 — Transport & Concurrency Reliability

Fix all remaining HIGH findings plus MEDIUM findings related to data races,
goroutine leaks, denial-of-service vectors, and protocol state machine
correctness.

### 3.1 UDX Reliability Layer (`pkg/udx/stream.go`)
Implement genuine reliability: sequence-number tracking, ACK processing,
retransmission on timeout, SACK-based selective acknowledgement, and in-order
delivery reassembly. The current implementation discards ACKs and appends
packets in receive order rather than sequence order.

### 3.2 Corestore Session Race (`pkg/corestore/corestore.go`)
Add a `sync.RWMutex` guarding `s.cores` in `Session()` to prevent concurrent
map read/write fatal panics under parallel replication sessions. Write a
`-race`-passing test that opens multiple sessions concurrently.

### 3.3 Hyperswarm & SecretStream Slowloris (`pkg/hyperswarm/`, `pkg/secretstream/`)
Apply `conn.SetDeadline` during Noise XX handshakes. Default handshake timeout:
10 s. Make it configurable via options structs. Add a test that asserts a
stalled handshake is terminated within the deadline.

### 3.4 TUI Raw Mode & Goroutine Leak (`pkg/tui/app.go`)
Switch `os.Stdin` to raw terminal mode (using `golang.org/x/term`) so that
individual keystrokes are delivered without line buffering. Cancel the input
reader goroutine on `App.Close()` to eliminate the goroutine leak identified in
the review.

### 3.5 GnoVM Runtime Wiring (`pkg/runtime/gno/`)
- `consensus.go:168`: Replace the string-saving fake with genuine GnoVM
  method dispatch against the loaded contract package.
- `host.go:25-33`: Replace static boolean stubs with live queries against the
  connected `pkg/corestore` and `pkg/hyperbee` instances.
- `state.go`: Implement persistent state storage via Hyperbee so contract state
  survives process restart.

### 3.6 MirrorDrive ConcurrentPool Integration (`pkg/mirrordrive/mirror.go:289`)
Connect the already-implemented `ConcurrentPool` into the main `Mirror()` loop
so file synchronisation operations execute concurrently under the configured
worker count, rather than sequentially.

### 3.7 Autobase Linearise Performance (`pkg/autobase/autobase.go:93-106`)
Replace full-history O(N²) re-scan with an incremental checkpoint frontier:
cache the confirmed linear prefix and topologically sort only unconfirmed
appended blocks since the last checkpoint.

### 3.8 HyperTracker Telemetry Stubs (`pkg/hypertracker/tracker.go:208`)
Remove the hardcoded `HolepunchSuccessPct: 100.0`. Wire `peersTracker` to real
success/failure counts. Replace the monotonically growing `Tracker.peers` slice
with a fixed-size ring buffer (capacity configurable, default 1024 peers).

---

## Phase 4 — CLI Integration & Production Hardening

Fix all remaining MEDIUM and LOW findings, unify CLI command state persistence,
and apply formatting and style-guide corrections.

### 4.1 CLI Command Persistence (`pkg/cli/`)
- `pear release`: Persist staged files to an on-disk Hyperdrive backed by
  Corestore instead of discarding the ephemeral in-memory drive on exit.
- `pear seed`: Attach the persisted staged drive to the Hyperswarm replicator
  instead of seeding an empty core with a hardcoded hash `0x55`.
- `pear run`: Wait for all required blocks to download from the swarm before
  executing the application, rather than closing the connection immediately.

### 4.2 `cmd/pear` Entrypoint Refactor (`cmd/pear/main.go`)
Refactor `main()` to call an unexported `run() int` helper so that
`defer cancel()` executes before `os.Exit`, conforming to Go idiomatic cleanup
rules. Add `cmd/pear/main_test.go` covering signal interception, router
dispatch, flag propagation, and exit-code correctness.

### 4.3 Logger MultiHandler Resilience (`pkg/logger/`)
Fix `MultiHandler` to continue writing to all remaining handlers when one
handler returns an error, logging the handler failure rather than aborting the
entire write. Add a test asserting partial-failure behaviour.

### 4.4 Policy Fail-Open & Precedence (`pkg/policy/policy.go`)
- Replace fail-open fallback on invalid mode strings with explicit error returns.
- Resolve the allow/deny list precedence ambiguity: document and enforce that
  `deny` always overrides `allow` when a peer key appears in both lists.

### 4.5 Formatting & Style Compliance
- Run `gofmt -w .` across the entire workspace to fix the 7 failing files:
  `pkg/hyperswarm/swarm.go`, `pkg/hyperbeam/beam.go`, `pkg/hyperbeam/beam_test.go`,
  `pkg/runtime/gno/state.go`, `pkg/tui/widgets.go`, `pkg/tui/tui_test.go`,
  `pkg/cli/commands.go`.
- Verify with `gofmt -l .` returning empty output.

### 4.6 HyperDHT Goroutine Bounds & NAT Stub (`pkg/hyperdht/`)
- Cap unbounded goroutine spawning in `readLoop` with a worker pool of
  configurable size (default: 64 concurrent RPC handlers).
- Replace the hardcoded `127.0.0.1:0` STUN stub in `pkg/udx/holepunch.go:142-158`
  with a genuine STUN/UPnP candidate resolution implementation.

---

## Success Criteria

- `CGO_ENABLED=0 go build ./...` passes with zero errors.
- `go test -count=1 -race ./...` passes with zero failures and zero race
  conditions detected.
- `gofmt -l .` returns empty output (zero unformatted files).
- All 24 CRITICAL findings confirmed resolved (reviewer manually verifies each
  original finding location is corrected).
- Cross-language interop tests in `tests/interop/` pass against authentic
  Holepunch npm peers (not mock fixtures) for: hypercore, hyperbee, hyperdrive,
  and hyperswarm.
- A wire-level byte comparison confirms SecretStream frame headers use
  Little-Endian encoding.
- A BLAKE2b capability hash comparison confirms `pkg/hypercore/caps.go` produces
  values matching Holepunch JS reference output.
- No finding from `conductor/review/codebase-review.md` marked CRITICAL or HIGH
  remains open at track completion.
