# Implementation Plan: Codebase Remediation & Hardening

Source of truth: `conductor/review/codebase-review.md`
Reference: `conductor/tracks/codebase_remediation_and_hardening/spec.md`

---

## Phase 1 — Integrity & Critical Security (24 CRITICAL)

- [x] **1.1** Restore `Tree.Verify` in `pkg/hypercore/replicator.go:153` — replace `_ = p.core.Tree.Verify(...)` with proper error propagation; reject and drop blocks on verification failure.
- [x] **1.2** Wire `DeriveEncryptionKey` into `pkg/hyperbeam/beam.go:103-112`; enforce Noise PSK mutual authentication on tunnel establishment.
- [x] **1.3** Cap `numPeers` ≤ 128 in `pkg/hyperdht/rpc.go:137-138`; add fuzz/boundary test asserting no panic on oversized values.
- [x] **1.4** Cap `frameLen` to 4 MiB in `pkg/protomux/mux.go`; return error and close connection on violation.
- [x] **1.5a** Fix Zip Slip in `pkg/hyperdrive/stage.go:126-157`: validate each extracted path with `filepath.Rel`, reject paths outside `destRoot`.
- [x] **1.5b** Fix sibling prefix traversal in `pkg/localdrive/localdrive.go:80-82`: append `string(filepath.Separator)` to root before `HasPrefix` check.
- [x] **1.5c** Add symlink hop counter (max 40) and inode-based cycle detection in `pkg/mirrordrive/mirror.go` recursive traversal.
- [x] **1.6** Fix ZigZag encoding for `math.MinInt64` in `pkg/compactenc/int.go:9,19`; restore suppressed test vector at `codec_test.go:64`; add boundary tests.
- [x] **1.7** Replace all mock Node.js fixtures in `tests/interop/fixtures/` with scripts using authentic Holepunch npm packages; remove hardcoded `0x02` override in `hypercore_interop_test.go`.

---

## Phase 2 — Wire Protocol & Holepunch JS Interoperability (39 HIGH)

- [x] **2.1a** Fix frame-length encoding in `pkg/secretstream/conn.go:104,118` from Big-Endian → Little-Endian.
- [x] **2.1b** Fix HKDF2 chain in `pkg/secretstream/crypto.go` to include $T(1)$ when computing $T(2)$ per RFC 5869 §2.3.
- [x] **2.2** Replace `blake2b.New256(nil)` with `blake2b.New256(base)` in `pkg/hypercore/caps.go`; verify all capability hashes against JS reference vectors.
- [x] **2.3** Port Hyperbee Header Block 0 and B-Tree node encoding to `google.golang.org/protobuf` schemas matching Holepunch JS definitions; update `codec_test.go` with byte-for-byte reference blob assertions.
- [x] **2.4** Implement missing channel-open and channel-close negotiation frames in `pkg/protomux/`; remove redundant double length-prefix.
- [x] **2.5** Replace proprietary 13-byte Big-Endian UDX header with canonical `libudx` protocol layout in `pkg/udx/`; add packet round-trip header layout assertion tests.

---

## Phase 3 — Transport & Concurrency Reliability (34 MEDIUM)

- [x] **3.1** Implement full UDX reliability in `pkg/udx/stream.go`: sequence tracking, ACK processing, retransmission, SACK, in-order reassembly.
- [x] **3.2** Add `sync.RWMutex` to `pkg/corestore/corestore.go:Session()` guarding `s.cores`; add concurrent-session `-race` passing test.
- [x] **3.3** Apply `conn.SetDeadline` (10 s default, configurable) to Noise XX handshake in `pkg/hyperswarm/` and `pkg/secretstream/`; add stalled-handshake timeout test.
- [x] **3.4** Switch `os.Stdin` to raw mode in `pkg/tui/app.go` via `golang.org/x/term`; cancel input goroutine on `App.Close()`.
- [x] **3.5a** Replace fake string-save in `pkg/runtime/gno/consensus.go:168` with genuine GnoVM method dispatch.
- [x] **3.5b** Replace static boolean stubs in `pkg/runtime/gno/host.go:25-33` with live Corestore/Hyperbee queries.
- [x] **3.5c** Implement persistent Hyperbee-backed contract state in `pkg/runtime/gno/state.go`.
- [x] **3.6** Connect `ConcurrentPool` into `pkg/mirrordrive/mirror.go` main sync loop; verify concurrent file operations under configured worker count.
- [x] **3.7** Replace O(N²) full-history re-scan in `pkg/autobase/autobase.go:93-106` with incremental checkpoint frontier and partial topological sort.
- [x] **3.8** Remove hardcoded `HolepunchSuccessPct: 100.0` from `pkg/hypertracker/tracker.go:208`; wire to real counters; replace monotonic slice with a fixed-size ring buffer.

---

## Phase 4 — CLI Integration & Production Hardening (19 LOW, 1 INFO)

- [x] **4.1a** Persist `pear release` staged drive to on-disk Corestore-backed Hyperdrive instead of in-memory.
- [x] **4.1b** Attach persisted drive to Hyperswarm replicator in `pear seed` instead of seeding empty core with `0x55`.
- [x] **4.1c** Block `pear run` on block download completion before executing application.
- [x] **4.2** Refactor `cmd/pear/main.go` to `run() int` pattern; add `cmd/pear/main_test.go` (signal, dispatch, flags, exit codes).
- [x] **4.3** Fix `MultiHandler` in `pkg/logger/` to continue on handler error; add partial-failure test.
- [x] **4.4a** Return explicit error on invalid mode strings in `pkg/policy/policy.go`; remove fail-open fallback.
- [x] **4.4b** Document and enforce deny-overrides-allow precedence in `pkg/policy/policy.go`.
- [x] **4.5** Run `gofmt -w .`; confirm `gofmt -l .` returns empty output (target files: `pkg/hyperswarm/swarm.go`, `pkg/hyperbeam/beam.go`, `pkg/hyperbeam/beam_test.go`, `pkg/runtime/gno/state.go`, `pkg/tui/widgets.go`, `pkg/tui/tui_test.go`, `pkg/cli/commands.go`).
- [x] **4.6a** Cap goroutine pool in `pkg/hyperdht/` `readLoop` to configurable size (default 64).
- [x] **4.6b** Implement real STUN/UPnP NAT candidate resolution in `pkg/udx/holepunch.go:142-158`; remove `127.0.0.1:0` stub.

---

## Verification Gates

After each phase, the following must pass before proceeding:

| Gate | Command / Check |
|------|----------------|
| Build | `CGO_ENABLED=0 go build ./...` → zero errors |
| Tests | `go test -count=1 -race ./...` → zero failures, zero races |
| Format | `gofmt -l .` → empty output (Phase 4 only) |
| Interop | `go test -count=1 -v ./tests/interop/...` → green against authentic npm peers (Phase 2+) |
| Critical review | All 24 CRITICAL finding locations manually verified corrected (Phase 1 gate) |
| Wire conformance | SecretStream Little-Endian and BLAKE2b keyed caps confirmed via byte comparison (Phase 2 gate) |
