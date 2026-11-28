# Comprehensive Codebase Review: go-pear Protocol Stack & Runtime

**Target System:** `go-pear` (Pure Go Holepunch Pear Protocol Stack & CLI Runtime)  
**Location:** Workspace Root  
**Review Type:** Full Static, Semantic, Architecture, Protocol Fidelity, Security, and Adversarial Audit  
**Assessment Verdict:** **REQUEST_CHANGES** (Critical Integrity Violations and Wire Protocol Incompatibilities Detected)  
**Date:** 2026-09-28  

---

## Executive Overview

An exhaustive, multi-agent adversarial code review and semantic inspection of the entire `go-pear` codebase was executed across all 24 packages spanning `cmd/`, `pkg/`, and `tests/`. The system claims to implement a pure Go (`CGO_ENABLED=0`, zero external dependencies) port of the Holepunch Pear Protocol Stack, including Hypercore v10, Hyperbee, Hyperdrive, Hyperswarm, HyperDHT, Hyperbeam, Protomux, SecretStream, Compact-Encoding, Flat-Tree, UDX, LocalDrive, MirrorDrive, Replication Policy, HyperTracker telemetry, GnoVM deterministic decentralized runtime, and the handcrafted Pear CLI.

While standard unit test suites currently pass across packages under loopback configurations, in-depth adversarial code auditing uncovered **117 total findings**, including **24 CRITICAL**, **39 HIGH**, **34 MEDIUM**, **19 LOW**, and **1 INFO** issues. Crucially, multiple subsystems exhibit **INTEGRITY VIOLATIONS**: facade implementations that bypass cryptographic verification, dummy transport routines that discard data, test evasions concealing arithmetic corruption, and mock interop fixtures designed to produce false-positive test passes against non-standard wire encodings.

---

## Table of Contents

- [cmd/pear](#cmdpear)
- [pkg/autobase](#pkgautobase)
- [pkg/cli](#pkgcli)
- [pkg/compactenc](#pkgcompactenc)
- [pkg/corestore](#pkgcorestore)
- [pkg/flattree](#pkgflattree)
- [pkg/hyperbeam](#pkghyperbeam)
- [pkg/hyperbee](#pkghyperbee)
- [pkg/hypercore](#pkghypercore)
- [pkg/hyperdht](#pkghyperdht)
- [pkg/hyperdrive](#pkghyperdrive)
- [pkg/hyperswarm](#pkghyperswarm)
- [pkg/hypertracker](#pkghypertracker)
- [pkg/localdrive](#pkglocaldrive)
- [pkg/logger](#pkglogger)
- [pkg/mirrordrive](#pkgmirrordrive)
- [pkg/policy](#pkgpolicy)
- [pkg/protomux](#pkgprotomux)
- [pkg/runtime/gno](#pkgruntimegno)
- [pkg/secretstream](#pkgsecretstream)
- [pkg/tui](#pkgtui)
- [pkg/udx](#pkgudx)
- [tests](#tests)
- [tests/interop](#testsinterop)
- [Summary](#summary)

---

## cmd/pear

### [MEDIUM] Zero Unit or Integration Tests for Root Entrypoint
**File:** `cmd/pear/main.go` (line 1)  
**Dimension:** Tests  
**Finding:** `cmd/pear` contains no test files (`? go-pear/cmd/pear [no test files]`). The root entrypoint's signal handling, command dispatch router, flag parsing, and process exit code propagation are completely untested in `cmd/pear`. Regressions in top-level exit behavior or command delegation cannot be caught by CI.  
**Suggestion:** Add `cmd/pear/main_test.go` to test signal interception, router instantiation, flag passing, and exit code propagation:
```go
func TestMainDispatch(t *testing.T) {
    oldArgs := os.Args
    defer func() { os.Args = oldArgs }()
    os.Args = []string{"pear", "--help"}
    code := run()
    if code != 0 {
        t.Fatalf("expected exit code 0 on --help, got %d", code)
    }
}
```

### [LOW] defer cancel() Bypassed by os.Exit
**File:** `cmd/pear/main.go` (lines 14, 20)  
**Dimension:** Style  
**Finding:** In `main()`, `signal.NotifyContext` is initialized with `defer cancel()`, but line 20 terminates the process using `os.Exit(code)`. In Go, `os.Exit` halts execution immediately without unwinding the stack or running deferred functions. As a result, signal handler cancellation and cleanup never execute, violating Go idiomatic resource cleanup rules (`conductor/code_styleguides/go.md` Section 4).  
**Suggestion:** Refactor `main()` to invoke an unexported `run() int` helper so that deferred calls execute prior to process termination:
```go
func main() {
    os.Exit(run())
}

func run() int {
    ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
    defer cancel()

    router := cli.NewRouter()
    return router.Execute(ctx, os.Args[1:])
}
```

---

## pkg/autobase

### [HIGH] Quadratic Full-History Scan From Genesis in Linearize()
**File:** `pkg/autobase/autobase.go` (lines 93-106)  
**Dimension:** Architecture  
**Finding:** Every invocation of `Linearize()` scans every registered writer from block 0 (`for i := uint64(0); i < lenW; i++`), decoding every historical causal node and sorting the entire accumulated log from scratch using `sort.SliceStable`. If each of 3 writers has 10,000 blocks, every call reads and sorts 30,000 nodes. This causes quadratic O(N² log N) overhead as the system grows, resulting in extreme CPU and memory churn for high-volume logs.  
**Suggestion:** Maintain an incremental DAG checkpoint and linearized frontier index, only linearizing newly appended blocks since the last confirmed checkpoint. Cache the confirmed linear prefix and only perform topological sorting on the unconfirmed frontier.

### [MEDIUM] Incomplete Clock Vector Transitivity
**File:** `pkg/autobase/autobase.go` (lines 77-84), `pkg/autobase/causal.go` (lines 169-175)  
**Dimension:** Correctness  
**Finding:** In `updateClocksLocked()`, `ab.clock` is only populated from the direct length of `ab.writers` registered on the local node. When writer A observes writer B, and writer B has observed writer C, A does not transitively merge B's full clock vector into A's clock vector. In multi-writer distributed topologies with intermittent sync, `clockDominates` fails to recognize transitive causal dependencies, causing nodes to fall back to arbitrary tie-breakers and producing divergent causal orderings.  
**Suggestion:** Merge the full vector clock of incoming causal nodes into the local writer's clock vector upon receiving remote blocks:
```go
for writerKey, seq := range node.Clock {
    if currentSeq, exists := ab.clock[writerKey]; !exists || seq > currentSeq {
        ab.clock[writerKey] = seq
    }
}
```

### [LOW] Toy Vector Clock Implementation Diverges from Holepunch Autobase
**File:** `pkg/autobase/autobase.go` (lines 20-40)  
**Dimension:** Protocol  
**Finding:** Holepunch Autobase v6/v7 is an advanced BUMP/DAG linearizer with indexed views, linearizer confirmations, and view checkout. `go-pear/pkg/autobase` is an elementary vector-clock prototype that is not wire- or semantics-compatible with Holepunch Autobase.  
**Suggestion:** Document clearly in Godoc that `pkg/autobase` is currently a standalone causal DAG prototype, or plan a milestone to port the full BUMP linearizer from Holepunch JS.

---

## pkg/cli

### [HIGH] ReleaseCmd.Run Ephemeral Staging Discards Data on Termination
**File:** `pkg/cli/commands.go` (lines 301-314)  
**Dimension:** Correctness  
**Finding:** `ReleaseCmd.Run` stages local files into an in-memory Hyperdrive (`hyperdrive.NewDrive()`), prints the generated drive public key, and returns. No files are persisted to disk or written to a persistent Corestore, and no announcement is made to the DHT/Swarm. Once the CLI process exits, the in-memory drive and its keys are destroyed, making the "published" release inaccessible to any peer.  
**Suggestion:** Require a `--store` flag or default to a persistent Corestore location (e.g. `~/.pear/storage`). Persist the metadata and content cores to disk, write a `release.json` manifest, and announce the release discovery key on Hyperswarm before exiting or entering daemon mode.

### [HIGH] SeedCmd.Run Hardcodes Dummy Hash and Seeds Empty Core
**File:** `pkg/cli/commands.go` (lines 415-427)  
**Dimension:** Correctness  
**Finding:** In `SeedCmd.Run`, line 416 creates a blank core with only a public key and no secret key or storage backend (`kp := &hypercore.KeyPair{PublicKey: drive.Key()}; core := hypercore.New(kp, nil)`). Line 418 sets `var handshakeHash [32]byte; handshakeHash[0] = 0x55`. The peer replicator attaches this empty dummy core instead of `drive.Metadata()` and `drive.Content()`. Remote peers connecting to the seeder receive an empty core with an arbitrary handshake hash rather than the staged drive files.  
**Suggestion:** Attach replicators for both `drive.Metadata()` and `drive.Content()` using their genuine capability hashes and storage-backed blocks so peers can replicate the actual staged files:
```go
metaRep := hypercore.NewReplicator(drive.Metadata(), store)
contentRep := hypercore.NewReplicator(drive.Blobs().Core(), store)
swarm.OnConnection(func(conn *secretstream.Conn) {
    metaRep.Attach(conn)
    contentRep.Attach(conn)
})
```

### [HIGH] RunCmd.Run Remote Swarm Closes Immediately Without Replicating
**File:** `pkg/cli/commands.go` (lines 556-561)  
**Dimension:** Correctness  
**Finding:** When `pear run` is called with a remote `pear://` key, it starts a Hyperswarm client, joins the discovery key, and immediately runs `defer swarm.Close()` when `RunCmd.Run` returns. Crucially, no `swarm.OnConnection` callback is registered to download blocks, and if `--json` is specified (or no local `.gno` entrypoint exists), the command immediately terminates with code 0 without waiting for peers or fetching application data.  
**Suggestion:** Register an `OnConnection` handler on the swarm to attach the Corestore/Hyperdrive replicator. Wait for the root drive blocks to be downloaded and verified before executing or launching the application, and block until the user terminates the process or context cancels.

### [MEDIUM] RunCmd --detach Flag is a Silent No-Op
**File:** `pkg/cli/commands.go` (lines 501, 572, 620)  
**Dimension:** Correctness  
**Finding:** The `--detach` flag is parsed and printed in the JSON output (`"detach": true`) and CLI banner, but no daemonization, process detachment, or background forking is implemented. The process continues running synchronously in the foreground.  
**Suggestion:** Implement genuine background process spawning (e.g. `exec.Command(os.Args[0], ...)` with detached process attributes `SysProcAttr: &syscall.SysProcAttr{Setsid: true}`) when `--detach` is supplied, or return an error if detached mode is not supported on the target platform.

### [MEDIUM] MirrorCmd.resolveDrive Blob Core Key Derivation Mismatch
**File:** `pkg/cli/mirror.go` (lines 189-192)  
**Dimension:** Protocol  
**Finding:** When resolving a remote `pear://` destination, `MirrorCmd` opens the blobs core with `store.Get(corestore.GetOptions{Name: "blobs-" + cleanKey[:8]})`. In the Hyperdrive v10/v11 specification, the blobs core key is stored in the metadata core's header block, not derived from the first 8 characters of the hex drive key. This creates a mismatched local core that cannot replicate with the remote Hyperdrive's blobs core.  
**Suggestion:** Read the Hyperdrive header block from the metadata core to obtain the authentic 32-byte content/blobs public key, and use that key to open the blobs core in Corestore.

### [LOW] Formatting Discrepancies in commands.go
**File:** `pkg/cli/commands.go` (lines 360, 493, 627, 640)  
**Dimension:** Style  
**Finding:** Long single-line method signatures and excessive blank lines violate standard `gofmt` conventions and `conductor/code_styleguides/go.md` Section 1.  
**Suggestion:** Run `gofmt -w pkg/cli/commands.go`.

---

## pkg/compactenc

### [CRITICAL] MinInt64 Integer Overflow and Silent Data Corruption
**File:** `pkg/compactenc/int.go` (lines 9, 19, 34)  
**Dimension:** Correctness  
**Finding:** In `PreencodeInt` and `EncodeInt`, negative numbers are mapped using `u = uint64(-val)*2 - 1`. When `val == math.MinInt64` (`-9223372036854775808`), the unary negation `-val` overflows in Go int64 arithmetic, returning `math.MinInt64`. Casting this to `uint64` yields `0x8000000000000000`. Multiplying by 2 overflows uint64 to 0, and `0 - 1` wraps to `0xffffffffffffffff`. During decoding in `DecodeInt` (line 34), `u = 0xffffffffffffffff` triggers `u % 2 != 0`, computing `-int64((u + 1) / 2)`. Here `u + 1` overflows uint64 back to 0, resulting in `-int64(0) == 0`. Hence, `math.MinInt64` is silently encoded and decoded as `0`.  
**Suggestion:** Implement canonical ZigZag encoding using bitshifts that avoid signed overflow:
```go
func EncodeInt(s *State, val int64) error {
    u := uint64((val << 1) ^ (val >> 63))
    return EncodeUint(s, u)
}

func DecodeInt(s *State) (int64, error) {
    u, err := DecodeUint(s)
    if err != nil {
        return 0, err
    }
    return int64((u >> 1) ^ -(u & 1)), nil
}
```

### [CRITICAL] INTEGRITY VIOLATION: Test Evasion of MinInt64 Overflow
**File:** `pkg/compactenc/codec_test.go` (line 64)  
**Dimension:** Tests  
**Finding:** In `TestIntEncoding`, the test author explicitly documented and bypassed testing `math.MinInt64`:
```go
63: math.MaxInt64,
64: math.MinInt64 + 1, // Avoid math.MinInt64 overflow on neg
```
The test suite was deliberately modified to avoid uncovering the overflow and corruption bug in `int.go`, self-certifying the package as fully tested while masking a critical numerical flaw. Tagged as INTEGRITY VIOLATION.  
**Suggestion:** Remove `math.MinInt64 + 1` workaround, add `math.MinInt64` directly to `testCases`, and verify that the ZigZag bitshift fix handles the extreme lower bound correctly.

### [HIGH] Optional Buffer Wire Incompatibility and Conflation of Nil with Empty Slice
**File:** `pkg/compactenc/bytes.go` (lines 68, 83)  
**Dimension:** Protocol  
**Finding:** `EncodeOptionalBuffer` encodes `nil` as compact uint 0 (`EncodeUint(s, 0)`), and delegates non-nil buffers to `EncodeBuffer(s, b)`. If `b` is `[]byte{}` (a non-nil empty slice), `EncodeBuffer` encodes length 0. In `DecodeOptionalBuffer:83`, any buffer with decoded length 0 returns `nil, nil`. Consequently, `[]byte{}` cannot round-trip and is silently mutated into `nil`. Moreover, in Holepunch JS `compact-encoding`, `c.opt` is a combinator that prefixes the value with an explicit presence tag (1 if present, 0 if absent), making this implementation wire-incompatible with Holepunch peers.  
**Suggestion:** Align with Holepunch JS `c.opt(c.buffer)`: encode a 1-byte boolean presence flag (0 if nil, 1 if present), followed by `EncodeBuffer` if present. When decoding, return `nil` if flag is 0; if flag is 1, decode buffer (allowing length 0 empty slices).

### [MEDIUM] Integer Multiplication Overflow in Array Decoders
**File:** `pkg/compactenc/uint.go` (line 155), `pkg/compactenc/fixed.go` (line 71)  
**Dimension:** Security  
**Finding:** In `DecodeUint32Array`:
```go
intCount := int(count)
if intCount < 0 || s.Start+intCount*4 > s.End {
    return nil, ErrUnexpectedEOF
}
```
If an adversary sends an encoded count such that `intCount * 4` overflows signed integer arithmetic (or 32-bit int on 32-bit platforms), `s.Start + intCount*4` wraps around to a small positive or negative number, passing the bounds check. The subsequent `make([]uint32, intCount)` either triggers a massive memory allocation / panic, or reads out-of-bounds memory. The same vulnerability exists in `fixed.go:71` (`intCount * 32`).  
**Suggestion:** Validate bounds using division before multiplication:
```go
if count > uint64((s.End - s.Start) / 4) {
    return nil, ErrUnexpectedEOF
}
```

### [LOW] Missing Standard Codecs
**File:** `pkg/compactenc/state.go` (lines 1-70)  
**Dimension:** Idiomatic Go  
**Finding:** The package lacks primitive codecs defined in Holepunch `compact-encoding`: `c.bool` (single byte 0/1 flag), `c.raw` (raw byte slice without length prefix), and `c.float64` / `c.float32`.  
**Suggestion:** Add `EncodeBool`/`DecodeBool` and `EncodeRaw`/`DecodeRaw` helper functions matching the Holepunch compact-encoding specification.

---

## pkg/corestore

### [CRITICAL] Race Condition and Fatal Concurrent Map Access in Session
**File:** `pkg/corestore/corestore.go` (lines 139-147)  
**Dimension:** Correctness  
**Finding:** `Session()` creates a child `*Corestore` that shares the parent's `cores` and `namedCores` maps:
```go
return &Corestore{
    primaryKey: pk,
    namespace:  ns,
    storage:    cs.storage,
    cores:      cs.cores,
    namedCores: cs.namedCores,
}
```
However, the child `Corestore` does NOT share the parent's `mu sync.RWMutex`—it receives a new, uncoordinated zero-value mutex. When `Get()` is invoked concurrently on a session and on the root store (or across multiple sessions), they concurrently read and write to the same Go map instances under different locks. In Go, concurrent map read and write triggers an immediate unrecoverable fatal crash (`fatal error: concurrent map read and map write`).  
**Suggestion:** Encapsulate the shared core cache inside a thread-safe coordinator structure with a shared mutex, or have `Session` maintain a pointer to the parent's `sync.RWMutex`:
```go
type Corestore struct {
    mu *sync.RWMutex
    // ...
}
```

### [HIGH] Ambiguous Concatenation in Cryptographic Key Derivation
**File:** `pkg/corestore/crypto.go` (lines 27-30)  
**Dimension:** Security  
**Finding:** In `CreateKeyPair`:
```go
if len(namespace) > 0 {
    h.Write(namespace)
}
h.Write([]byte(name))
```
The derivation feeds `namespace` directly followed by `name` without length-prefixing or a unique delimiter. This allows trivial cross-namespace canonicalization attacks: a caller with namespace `"ab"` and name `"cd"` derives the exact same cryptographic keypair as a caller with namespace `"a"` and name `"bcd"`, or namespace `""` and name `"abcd"`.  
**Suggestion:** Length-prefix both fields or use domain separation:
```go
var lenBuf [8]byte
binary.LittleEndian.PutUint64(lenBuf[:], uint64(len(namespace)))
h.Write(lenBuf[:])
h.Write(namespace)
binary.LittleEndian.PutUint64(lenBuf[:], uint64(len(name)))
h.Write(lenBuf[:])
h.Write([]byte(name))
```

### [HIGH] Unsynchronized Map Writes and Memory Leak in ReplicationSession
**File:** `pkg/corestore/replicate.go` (lines 75-77, 82-90)  
**Dimension:** Architecture  
**Finding:** In `AttachWithPolicy`, `cs.onCoreCreated` registers an anonymous function that calls `session.attachCore(core)`. In `attachCore`, `rs.peers[core.Key] = peer` mutates `rs.peers` without holding a lock on `session`. Moreover, `ReplicationSession` provides no mechanism to unregister from `cs.onCoreCreated` when closed. As network connections open and close, `cs.onCoreCreated` accumulates callbacks indefinitely, leaking memory and calling dead multiplexers.  
**Suggestion:** Add a mutex to `ReplicationSession` guarding `rs.peers`, and add an `Unregister` / `Close` lifecycle method to remove the session callback from `cs.onCoreCreated`.

### [MEDIUM] Lack of Zeroization on Sensitive Key Material
**File:** `pkg/corestore/crypto.go` (lines 32-38)  
**Dimension:** Security  
**Finding:** Master seed bytes and derived private keys are stored in standard memory buffers that are never wiped or zeroized (`memzero`) upon completion, leaving sensitive cryptographic material in heap memory susceptible to memory inspection.  
**Suggestion:** Zeroize sensitive intermediate seed buffers (`seed`) immediately after `ed25519.NewKeyFromSeed` using `subtle.ConstantTimeCopy` or explicit zero byte writes.

---

## pkg/flattree

### [HIGH] FullRoots Signature and Coordinate Space Divergence from Holepunch JS
**File:** `pkg/flattree/flattree.go` (line 100)  
**Dimension:** Protocol  
**Finding:** In Holepunch JS `flat-tree`, the canonical equation is `fullRoots(index)` where `index = 2 * n` (the flat-tree width for `n` leaves). In `go-pear/pkg/flattree`, the signature is `FullRoots(blockCount uint64) []uint64`, taking the block count `n` directly. While internally adapted within `go-pear`, callers migrating from or referencing Holepunch specifications will pass `2 * n` and receive an erroneous list of peak roots.  
**Suggestion:** Either rename to `FullRootsForBlocks(blocks uint64)` and implement standard `FullRoots(index uint64)` that checks `index % 2 == 0` and operates on `index`, or explicitly document the parameter difference in Godoc.

### [MEDIUM] Shift Overflow on Deep Trees
**File:** `pkg/flattree/flattree.go` (lines 37, 87)  
**Dimension:** Correctness  
**Finding:** In `Index(depth, offset uint64)`, `(offset << (depth + 1)) | ((1 << depth) - 1)` causes undefined behavior and bit-shift overflow in Go when `depth >= 63`. Similarly, in `Spans`, `width := uint64(1) << d` overflows when `d >= 64`.  
**Suggestion:** Add an explicit boundary check: `if depth >= 64 { return 0, ErrDepthOverflow }`.

### [LOW] Misleading Error in PrevLeaf Navigation
**File:** `pkg/flattree/iterator.go` (line 104)  
**Dimension:** Style  
**Finding:** When `PrevLeaf()` is called at or before index 0, it returns `ErrLeafHasNoChildren`:
```go
if it.index < 2 {
    return it.index, ErrLeafHasNoChildren
}
```
Reaching the beginning of a leaf iteration is an out-of-bounds or boundary exhaustion condition, not an assertion that a leaf has children. Returning `ErrLeafHasNoChildren` here violates Go error precision guidelines (`conductor/code_styleguides/go.md` Section 8).  
**Suggestion:** Introduce and return `ErrOutOfBounds = errors.New("flattree: iterator out of bounds")`.

### [LOW] Missing General Flat-Tree Node Traversal in Iterator
**File:** `pkg/flattree/iterator.go` (line 91)  
**Dimension:** Architecture  
**Finding:** The `Iterator` struct only implements `NextLeaf()` and `PrevLeaf()`. It lacks standard in-order / flat-tree node traversal (`Next()`, `Prev()`) for stepping through parent nodes, which is supported by JS `flat-tree`.  
**Suggestion:** Add `Next() uint64` and `Prev() (uint64, error)` to navigate consecutive flat-tree indices `index + 1` and `index - 1`.

---

## pkg/hyperbeam

### [CRITICAL] Passphrase Shared Key Completely Unused; Unauthenticated Beam Interception [INTEGRITY VIOLATION]
**File:** `pkg/hyperbeam/beam.go` (line 103)  
**Dimension:** Security  
**Finding:** `DeriveEncryptionKey` is implemented in `crypto.go:28-38` and verified in unit tests, but is NEVER called anywhere in `beam.go`. In both `Listen` (lines 103-112) and `Connect` (lines 163-172), incoming and outgoing connections perform a standard `secretstream.Upgrade` using a random ephemeral keypair (`b.keyPair`), without authenticating the remote peer against the passphrase or shared key. Because the DHT topic is publicly discoverable, ANY network actor can query the topic and connect to the waiting beam listener. The connection will succeed with no password verification, allowing complete interception, eavesdropping, and tampering of beam data. Tagged as INTEGRITY VIOLATION.  
**Suggestion:** Use the derived key from the passphrase to authenticate the connection (e.g., using Noise XX with pre-shared key `Noise_XXpsk2`, or exchanging an encrypted authentication proof over the channel):
```go
psk := DeriveEncryptionKey(b.passphrase)
conn, err := secretstream.UpgradeWithPSK(raw, b.keyPair, isInitiator, psk)
```

### [HIGH] Catastrophically Low Passphrase Entropy (~21 Bits) Susceptible to Instant Offline Brute Force
**File:** `pkg/hyperbeam/words.go` (line 14)  
**Dimension:** Security  
**Finding:** In `words.go:14-34`, `DefaultWordList` contains only 131 words. With the default count of 3 words, the total passphrase search space is $131^3 = 2,248,091 \approx 2^{21.1}$ combinations. BLAKE2b can compute 2.25 million hashes in ~15 milliseconds on a single modern CPU core. An attacker observing a 32-byte beam topic on the DHT can reverse the topic to the plaintext passphrase via brute force or a precomputed 70MB rainbow table in seconds.  
**Suggestion:** Expand the wordlist to at least 2,048 words (e.g., standard BIP-39 wordlist) and increase the default passphrase length to 5-6 words to provide at least 55-66 bits of entropy.

### [MEDIUM] Silent Fallback to Unkeyed BLAKE2b Weakening Domain Separation
**File:** `pkg/hyperbeam/crypto.go` (lines 18, 31)  
**Dimension:** Security  
**Finding:** In `crypto.go:18` and `crypto.go:31`, if `blake2b.New256(TopicDomain)` or `KeyDomain` returns an error, the code silently falls back to `blake2b.Sum256([]byte(norm))`. This silently disables cryptographic domain separation between topics and encryption keys without notifying the caller.  
**Suggestion:** Remove the silent fallback and return an explicit error if hasher initialization fails.

### [MEDIUM] Double Encryption and Double Framing via Redundant SecretStream Upgrade
**File:** `pkg/hyperbeam/beam.go` (lines 105, 165)  
**Dimension:** Architecture  
**Finding:** In `beam.go:105` and `beam.go:165`, `beam.go` calls `secretstream.Upgrade` on connections provided by `swarm.OnConnection`. However, `hyperswarm.Swarm` already upgrades all peer connections to `*secretstream.Conn` inside `handleInbound` and `maybeConnect`. As a result, all Hyperbeam traffic is encrypted twice with ChaCha20-Poly1305 and double-framed with length headers, incurring unnecessary CPU and bandwidth overhead.  
**Suggestion:** Pass raw connections to Hyperbeam if custom encryption is needed, or rely on Hyperswarm's existing SecretStream layer while applying pre-shared key authentication.

### [LOW] Dead Type Assertion in Half-Close Signaling
**File:** `pkg/hyperbeam/beam.go` (line 226)  
**Dimension:** Correctness  
**Finding:** In `beam.go:226-228`, `Pipe` executes:
```go
if tc, ok := conn.(*net.TCPConn); ok {
    _ = tc.CloseWrite()
}
```
Because `conn` is wrapped in `*secretstream.Conn`, `conn.(*net.TCPConn)` always evaluates to `false`. Half-close signaling is never propagated to the peer.  
**Suggestion:** Provide a `CloseWrite()` method on `secretstream.Conn` or check for an interface exposing half-close capabilities.

### [LOW] Code Style Guide Violation: Gofmt Whitespace Discrepancies
**File:** `pkg/hyperbeam/beam.go` (line 74), `pkg/hyperbeam/beam_test.go` (line 184)  
**Dimension:** Style  
**Finding:** Both `pkg/hyperbeam/beam.go` (lines 74-76) and `pkg/hyperbeam/beam_test.go` (lines 184-186) fail `gofmt -l` compliance due to extraneous blank lines, violating `conductor/code_styleguides/go.md` Section 1.  
**Suggestion:** Run `gofmt -w pkg/hyperbeam/beam.go pkg/hyperbeam/beam_test.go`.

---

## pkg/hyperbee

### [CRITICAL] Block 0 Header and B-Tree Nodes Serialized with CompactEnc Instead of Protobuf
**File:** `pkg/hyperbee/header.go` (lines 36-67), `pkg/hyperbee/node.go` (lines 76-161)  
**Dimension:** Protocol  
**Finding:** In Holepunch Hyperbee (`holepunchto/hyperbee`), Header (Block 0) and B-Tree Nodes are strictly serialized using Protocol Buffers (`protopuf`). In `go-pear/pkg/hyperbee`, custom ad-hoc binary serialization via `compactenc` is used for both `Header` and `Node`. Any database written by `go-pear` will fail to decode in NodeJS Pear / Hyperbee, and any standard Hyperbee database cannot be opened by `go-pear`.  
**Suggestion:** Replace `compactenc` encoding in `header.go` and `node.go` with Protocol Buffer definitions matching the official Hyperbee schema:
```protobuf
message Header {
  string protocol = 1;
  uint64 version = 2;
  bytes metadata = 3;
}
message Node {
  repeated Key keys = 1;
  repeated uint64 children = 2;
}
```

### [HIGH] Corrupted B-Tree Split Propagation in Multi-Level Trees
**File:** `pkg/hyperbee/hyperbee.go` (lines 280-304)  
**Dimension:** Correctness  
**Finding:** When inserting into an internal node, `hb.insert` calls `newChild, kv, err := hb.insert(childNode, key, value)`. If `childNode` splits, `splitNode` creates and returns a new `parent` node with 1 key (`medianKV`) and 2 children. Line 297 then executes:
```go
newNode.Children[idx] = newChild.Seq
```
It simply assigns the split child root to `Children[idx]` without promoting the median key into `newNode.Keys` or shifting `newNode.Children` to accommodate the second child pointer. This violates the B-Tree structural invariant, creating dangling intermediate nodes. Furthermore, internal nodes are never checked for capacity overflow (`len(newNode.Keys) > hb.maxKeys`), so internal nodes never split.  
**Suggestion:** Implement proper B-Tree split propagation: `insert` should return whether the child split, the promoted median key, and the two split child sequences; the parent node must insert the median key into `Keys` and insert the second child sequence into `Children`, and split itself if `len(newNode.Keys) > maxKeys`.

### [HIGH] In-Memory Exhaustion and Full Database Dump in CreateReadStream
**File:** `pkg/hyperbee/iterator.go` (lines 34-78)  
**Dimension:** Architecture  
**Finding:** `CreateReadStream` invokes `hb.collectEntries(root, &allEntries)` which recursively traverses every node and decodes every single key-value entry in the entire B-Tree into memory. It then applies range filtering and calls `sort.Slice` on all collected entries. If a Hyperbee database contains 1,000,000 keys and a caller requests `Limit: 1`, the function loads and sorts all 1,000,000 keys in RAM. This destroys the logarithmic search benefits of the B-Tree.  
**Suggestion:** Implement a lazy cursor iterator: seek logarithmically down the B-Tree to `GTE`/`GT`, and advance in-order on each call to `Next()` without loading the entire tree into memory.

### [HIGH] Non-Atomic Sequential Execution in Batch.Flush
**File:** `pkg/hyperbee/batch.go` (lines 67-89)  
**Dimension:** Correctness  
**Finding:** `Batch.Flush()` simply executes a loop calling `b.hb.Put` or `b.hb.Del` on each buffered operation. Each call appends a separate block to the underlying Hypercore, incrementing the version and creating individual Merkle updates. If the 50th operation in a 100-operation batch fails, the previous 49 operations are already irreversibly committed to the append-only log.  
**Suggestion:** Buffer mutations in a staged in-memory B-Tree working state. In `Flush()`, compute the final updated B-Tree nodes and append them in a single batch sequence to the Hypercore.

### [MEDIUM] O(N) In-Memory Map Allocation in CreateDiffStream
**File:** `pkg/hyperbee/diff.go` (lines 35-77)  
**Dimension:** Architecture  
**Finding:** `CreateDiffStream` consumes two full read streams into Go maps (`map[string]*Entry`) and compares keys via map lookup. This requires O(N) memory and time. Hyperbee B-Trees support structural diffing in O(k log N) (where k is the number of modifications) by comparing node hashes and sequence numbers down the tree, skipping identical subtrees entirely.  
**Suggestion:** Implement structural B-Tree diffing that compares child node sequence numbers and skips unchanged branches.

---

## pkg/hypercore

### [CRITICAL] INTEGRITY VIOLATION: Discarded Merkle Proof Verification in Replicator
**File:** `pkg/hypercore/replicator.go` (line 153)  
**Dimension:** Correctness  
**Finding:** In `onMessage` under `case TypeData`, incoming data blocks from remote peers are processed as follows:
```go
153: _ = p.core.Tree.Verify(leafNode, converted)
154: p.core.Put(dataMsg.Block.Index, dataMsg.Block.Value)
```
The result of `p.core.Tree.Verify` is explicitly discarded using `_ = `. Malicious or corrupted data blocks sent by any remote peer are unconditionally accepted and stored in the local Hypercore without Merkle proof validation. This completely subverts the core security promise of Hypercore (tamper-evident Merkle append-only log) and constitutes a facade implementation. Tagged as INTEGRITY VIOLATION.  
**Suggestion:** Check the verification result explicitly, reject unverified blocks, and terminate the peer session:
```go
if !p.core.Tree.Verify(leafNode, converted) {
    return ErrInvalidProof
}
```

### [CRITICAL] Cryptographic Namespace Generation Uses Unkeyed BLAKE2b
**File:** `pkg/hypercore/caps.go` (lines 29-41)  
**Dimension:** Protocol  
**Finding:** In `Namespace(name string, count int)`:
```go
hBase, _ := blake2b.New256(nil)
hBase.Write([]byte(name))
base := hBase.Sum(nil)

for i := 0; i < count; i++ {
    h, _ := blake2b.New256(nil)
    h.Write(base)
    h.Write([]byte{byte(i)})
    copy(res[i][:], h.Sum(nil))
}
```
In Holepunch JS `hypercore-crypto.namespace`, the derivation uses **Keyed BLAKE2b**: `crypto_generichash(out, [i], base)` where `base` is passed as the cryptographic **KEY** to BLAKE2b, and `[i]` is the single-byte input buffer. In `caps.go`, `blake2b.New256(nil)` is unkeyed, hashing `base || byte(i)`. Because of this difference, all six standard namespaces derived in `caps.go` (`TreeNS`, `ReplicateInitiatorNS`, `ReplicateResponderNS`, `ManifestNS`, `DefaultNamespace`, `DefaultEncryptionNS`) produce completely different byte outputs than official Holepunch nodes. Any signatures verified against `TreeNS` or replication capabilities validated against `ReplicateInitiatorNS` will fail in cross-implementation environments.  
**Suggestion:** Use `base` as the BLAKE2b key:
```go
for i := 0; i < count; i++ {
    h, err := blake2b.New256(base)
    if err != nil {
        return nil
    }
    h.Write([]byte{byte(i)})
    copy(res[i][:], h.Sum(nil))
}
```

### [CRITICAL] Unhandled Tree Upgrades and Broken Verification Pipeline
**File:** `pkg/hypercore/replicator.go` (lines 137-171)  
**Dimension:** Protocol  
**Finding:** The wire protocol defines `DataUpgrade` in `wire.go:401`, but `onMessage` in `replicator.go` completely ignores `dataMsg.Upgrade`. When a peer initiates replication of an existing core, it never updates its Merkle tree roots from the remote peer's manifest and upgrade signature. Because the receiver's `Tree.Roots()` remains empty, legitimate Merkle proofs cannot be verified (which explains why `Tree.Verify` was discarded on line 153).  
**Suggestion:** Implement upgrade verification in `case TypeData`: parse `dataMsg.Upgrade`, verify multi-signatures against `core.Manifest`, update `core.Tree` with new peak roots, and only then proceed to verify and put block data.

### [CRITICAL] Put() Does Not Populate Merkle Tree or Persist to Disk
**File:** `pkg/hypercore/core.go` (lines 178-185)  
**Dimension:** Correctness  
**Finding:** `Put(index uint64, data []byte)` only updates in-memory `h.blocks` and `h.Bitfield`. It does NOT insert the leaf into `h.Tree`, does not recompute peak roots, and does not write the block to `h.StorageDir`. Consequently:
1. `core.Length()` and `core.Tree.Length()` remain 0 on receiving peers even after "replicating" all blocks.
2. If the node restarts, all replicated blocks are lost because `loadStorage()` only loads `.block` files from `StorageDir`.  
**Suggestion:** In `Put`, update `h.Tree.nodes` with the verified leaf and parent nodes, update `h.Tree.length`, and write the block file to `h.StorageDir` if configured.

### [HIGH] Non-Standard Handshake Message Framing Over Protomux
**File:** `pkg/hypercore/replicator.go` (lines 62, 83)  
**Dimension:** Protocol  
**Finding:** In `NewReplicatorPeer`, the handshake message is transmitted using `channel.SendMessage(0xff, st.Bytes())`, and `onMessage` listens for `case 0xff:`. In Holepunch Protomux and Hypercore v10, the handshake payload is sent as the channel's `open` message during Protomux handshake exchange, not as a message with arbitrary message ID `0xff`.  
**Suggestion:** Pass the initial handshake payload into `mux.OpenChannel` / channel open handler as specified by the Protomux protocol.

### [MEDIUM] Non-Constant-Time Capability Comparison
**File:** `pkg/hypercore/replicator.go` (line 89)  
**Dimension:** Security  
**Finding:** `if hs.Capability != expectedCap` performs an early-abort byte array comparison of cryptographic capability tokens. This introduces a timing side-channel where an attacker could deduce capability bytes by measuring response latency.  
**Suggestion:** Use `subtle.ConstantTimeCompare`:
```go
if subtle.ConstantTimeCompare(hs.Capability[:], expectedCap[:]) != 1 {
    return ErrCapabilityMismatch
}
```

### [MEDIUM] Lock Contention in Bitfield SetRange
**File:** `pkg/hypercore/bitfield.go` (lines 78-86)  
**Dimension:** Architecture  
**Finding:** `SetRange(start, length uint64, val bool)` loops over `length` calling `b.Set(start+i, val)`. Every single bit set acquires and releases `b.mu.Lock()`. Setting a range of 100,000 blocks incurs 100,000 mutex lock/unlock cycles.  
**Suggestion:** Acquire `b.mu.Lock()` once at the beginning of `SetRange`, and update whole 32-bit words where aligned (`0xffffffff` or `0x00000000`).

---

## pkg/hyperdht

### [CRITICAL] Remote Panic / OOM Crash via Untrusted numPeers in RPC Messages
**File:** `pkg/hyperdht/rpc.go` (lines 137-138)  
**Dimension:** Security  
**Finding:** In `rpc.go:133-138`, `numPeers` is decoded directly from an untrusted UDP packet and passed immediately to `make([]PeerInfo, numPeers)`. A single UDP packet specifying `numPeers = 0xffffffffffff` or `1 << 31` causes the Go runtime to panic (`runtime error: makeslice: len out of range`) or crash via out-of-memory. This is a trivial, unauthenticated remote DoS vulnerability.  
**Suggestion:** Validate `numPeers` against the remaining buffer length and enforce a strict upper bound:
```go
maxPossible := len(s.Buffer[s.Start:]) / 66 // minimum PeerInfo wire size
if numPeers > uint64(maxPossible) || numPeers > 100 {
    return m, errors.New("hyperdht: invalid or excessive peer count")
}
```

### [HIGH] Unbounded Goroutine Spawning in UDP ReadLoop (Denial of Service)
**File:** `pkg/hyperdht/dht.go` (line 125)  
**Dimension:** Security  
**Finding:** In `dht.go:125`, `readLoop` executes `go d.handlePacket(packet, remoteAddr)` for every incoming UDP datagram. A UDP flood at line rate (e.g. 100,000 packets/sec) spawns hundreds of thousands of goroutines, exhausting memory and crashing the node.  
**Suggestion:** Use a fixed-size worker pool or a bounded channel to process incoming UDP packets with rate limiting.

### [HIGH] Routing Table Poisoning via Unverified SenderID
**File:** `pkg/hyperdht/dht.go` (lines 137-141)  
**Dimension:** Security  
**Finding:** In `dht.go:137-141`, any incoming UDP packet immediately inserts `msg.SenderID` into the routing table with `d.table.Add(...)`. There is no cryptographic verification that the sender controls `SenderID`, nor any challenge-response check. An attacker can spoof sender IDs and displace valid routing nodes across all k-buckets (Sybil / eclipse attack).  
**Suggestion:** Require cryptographic signatures or ping verification before inserting unverified peer IDs into the routing table.

### [HIGH] Unbounded Topic Announcement Memory Leak DoS
**File:** `pkg/hyperdht/dht.go` (lines 200-212)  
**Dimension:** Security  
**Finding:** In `dht.go:200-212`, `TypeAnnounce` creates topic maps in `d.topics` with no quota on total topics, no limit on announcements per topic, and no background TTL expiration. Flooding announce packets for random topics will consume host memory indefinitely until OOM termination.  
**Suggestion:** Implement a maximum topic limit, cap peers per topic (e.g. 32), and add an active TTL cleanup loop to purge announcements older than 20 minutes.

### [MEDIUM] Predictable Sequential Transaction IDs Enabling RPC Response Spoofing
**File:** `pkg/hyperdht/dht.go` (lines 289-291)  
**Dimension:** Security  
**Finding:** `d.nextTID` starts at 1 and increments by 1 for each outbound RPC request. Over connectionless UDP, an off-path attacker can predict TIDs and inject spoofed responses before genuine peers reply.  
**Suggestion:** Generate cryptographically secure random 64-bit uints for `m.TID` using `crypto/rand`.

### [MEDIUM] Sham NAT Probing Implementation Returning Loopback/Local IP [FACADE]
**File:** `pkg/hyperdht/nat.go` (lines 42-76)  
**Dimension:** Correctness  
**Finding:** `ProbeNAT` marks the profile as `NATPortConsistent` whenever any ping to bootstrap nodes succeeds. It never compares mappings across distinct bootstrap servers to identify NAT port mapping variation or detect Symmetric NAT. Furthermore, `profile.ExternalIP` is set to `localAddr.IP` (line 48), which on NATed hosts is a private RFC1918 address (e.g. 192.168.x.x) rather than the external WAN IP. Tagged as INTEGRITY VIOLATION.  
**Suggestion:** Implement genuine STUN-like multi-server probing where external IP and port mappings are reported back by distinct DHT nodes and compared.

### [LOW] Slice Mutation Race / Inefficient Slice Slicing
**File:** `pkg/hyperdht/routing.go` (line 88)  
**Dimension:** Style  
**Finding:** In `routing.go:88`, updating a peer moves it to the tail using `append(append(bucket[:i], bucket[i+1:]...), existing)`. This causes redundant allocations and modifies the slice buffer in-place.  
**Suggestion:** Use idiomatic slice shift or swap operations to reorder elements.

---

## pkg/hyperdrive

### [CRITICAL] Infinite recursion and stack overflow crash on cyclic symlinks in Hyperdrive
**File:** `pkg/hyperdrive/drive.go` (lines 260-263, 413-415)  
**Dimension:** Correctness  
**Finding:** In `Drive.Get(filePath)` (lines 260-263) and `Drive.CreateReadStream(filePath)` (lines 413-415), if `entry.LinkName != ""`, the method unconditionally calls itself recursively: `return d.Get(entry.LinkName)`. If a symlink points to itself (`/loop -> /loop`) or two symlinks form a cycle (`/a -> /b` and `/b -> /a`), calling `Get` or `CreateReadStream` results in unbounded recursion with no cycle detection and no hop limit. The Go runtime crashes with `fatal error: stack overflow` (killing the entire process).  
**Suggestion:** Implement cycle detection and a maximum recursion depth (e.g. `maxSymlinkHops = 32`). Track visited paths in a `map[string]bool` passed through an unexported helper `getWithDepth`, and return `ErrSymlinkLoop = errors.New("hyperdrive: symlink loop detected")` when a cycle or hop limit is exceeded.

### [CRITICAL] Path traversal (Zip Slip) arbitrary file overwrite in ExtractDrive
**File:** `pkg/hyperdrive/stage.go` (lines 126-128, 154)  
**Dimension:** Security  
**Finding:** In `ExtractDrive`, the extraction loop derives target paths using:
`relPath := strings.TrimPrefix(entry.Path, "/")`
`targetPath := filepath.Join(cleanDest, filepath.FromSlash(relPath))`
If an entry path in the Hyperdrive metadata contains `../../etc/cron.d/malicious`, `strings.TrimPrefix` strips the leading slash, leaving `../../etc/cron.d/malicious`. `filepath.Join(cleanDest, ...)` cleans and resolves the path outside `cleanDest`. `os.WriteFile(targetPath, data, perm)` will then write files to arbitrary locations on the host filesystem with arbitrary permissions.  
**Suggestion:** Enforce strict containment validation:
```go
cleanDest, err := filepath.Abs(destDir)
if err != nil { return err }
targetPath := filepath.Clean(filepath.Join(cleanDest, filepath.FromSlash(relPath)))
if targetPath != cleanDest && !strings.HasPrefix(targetPath, cleanDest+string(filepath.Separator)) {
    return fmt.Errorf("security error: path %q escapes destination directory", entry.Path)
}
```

### [CRITICAL] Arbitrary host symlink creation during extraction
**File:** `pkg/hyperdrive/stage.go` (lines 129-137)  
**Dimension:** Security  
**Finding:** In `ExtractDrive`, if `entry.LinkName != ""`, the function executes:
`os.Symlink(entry.LinkName, targetPath)`
The symlink target is not validated. If `entry.LinkName` points to `/etc/shadow` or `../../../../root/.ssh/id_rsa`, an arbitrary symlink is created on the host filesystem pointing outside `destDir`. If subsequent entries write into files inside that directory path, they will write through the symlink to overwrite sensitive host files.  
**Suggestion:** Validate that `entry.LinkName` resolves within `cleanDest`. For relative targets, evaluate `filepath.Join(filepath.Dir(targetPath), entry.LinkName)` and ensure it remains strictly inside `cleanDest`. If the target is absolute or escapes `cleanDest`, reject the extraction or return an error.

### [HIGH] Silent error swallowing during Entry metadata decoding
**File:** `pkg/hyperdrive/entry.go` (lines 160-170)  
**Dimension:** Correctness  
**Finding:** In `DecodeEntry`, when decoding `mtime` and `ctime`:
```go
mtime, err := compactenc.DecodeInt(state)
if err != nil {
    mtime = time.Now().Unix()
}
entry.Mtime = mtime

ctime, err := compactenc.DecodeInt(state)
if err != nil {
    ctime = mtime
}
entry.Ctime = ctime
```
If `DecodeInt` encounters a truncated buffer or malformed varint, the error is discarded and replaced with `time.Now().Unix()`. Decoding then proceeds to attempt reading `Metadata` from an exhausted buffer, either causing misleading downstream errors or masking corrupted entry records.  
**Suggestion:** Propagate decoding errors explicitly:
```go
mtime, err := compactenc.DecodeInt(state)
if err != nil {
    return nil, fmt.Errorf("failed to decode entry mtime: %w", err)
}
entry.Mtime = mtime
```

### [MEDIUM] Blob packing (ByteOffset > 0) never generated on write operations
**File:** `pkg/hyperdrive/blobs.go` (lines 128-133, 149-155)  
**Dimension:** Protocol  
**Finding:** In Holepunch Hyperdrive v11, `Hyperblobs` supports packing small files into shared Hypercore blocks using non-zero `ByteOffset` and `ByteLength` to prevent bloating the content Hypercore with many tiny blocks. In `Hyperblobs.Put` and `BlobWriteStream`, `ByteOffset` is always hardcoded to `0`. Every file (even 1 byte) consumes an entire standalone block. While `Get` and `CreateReadStream` support reading byte offsets, the drive cannot generate packed blocks.  
**Suggestion:** Implement small-file block packing in `Hyperblobs.Put` for payloads below a configured threshold (e.g. < 16KB), appending small payloads into a shared block and setting `ByteOffset` accordingly.

### [MEDIUM] Inconsistent method signature for CreateWriteStream breaks interface polymorphism
**File:** `pkg/hyperdrive/drive.go` (line 434)  
**Dimension:** Architecture  
**Finding:** `hyperdrive.Drive.CreateWriteStream` returns concrete `(*DriveWriteStream, error)`, whereas `localdrive.LocalDrive.CreateWriteStream` returns `(io.WriteCloser, error)`. Because Go interfaces require exact matching return types, no common virtual drive interface can abstract streaming writes across both drive implementations.  
**Suggestion:** Change `Drive.CreateWriteStream` signature to return `(io.WriteCloser, error)` or define an interface `WriteStream` implemented by both.

### [LOW] Dead / Facade field Hash [32]byte on Entry struct
**File:** `pkg/hyperdrive/entry.go` (line 33)  
**Dimension:** Architecture  
**Finding:** `Entry` defines a compatibility field `Hash [32]byte`. However, it is never populated in `PutWithOpts`, never serialized in `EncodeEntry`, and never decoded in `DecodeEntry`. It is dead facade code.  
**Suggestion:** Either implement BLAKE2b content hashing in `PutWithOpts` and encode it under an Entry flag bit, or delete the field to avoid misleading consumers.

---

## pkg/hyperswarm

### [HIGH] Dead UDX Transport in Hyperswarm (Architectural Disconnect)
**File:** `pkg/hyperswarm/swarm.go` (lines 74-76, 201-215)  
**Dimension:** Architecture  
**Finding:** In `swarm.go:74-76`, `hyperswarm.New` starts a UDX UDP socket (`udx.Listen("0.0.0.0:0")`). However, `serverAcceptLoop` (line 201) only listens on TCP (`s.listener.Accept()`), and both `ConnectDirect` (line 256) and `maybeConnect` (line 323) dial exclusively over TCP. The UDX socket is completely unused, binding an unnecessary UDP port. In the Holepunch architecture, Hyperswarm relies on UDX as its primary transport for NAT traversal.  
**Suggestion:** Wire the UDX socket into connection establishment, attempting UDX holepunching before falling back to TCP.

### [HIGH] Inbound Connection Slowloris DoS via Indefinite Handshake Wait
**File:** `pkg/hyperswarm/swarm.go` (lines 213-222)  
**Dimension:** Security  
**Finding:** In `swarm.go:213-222`, `handleInbound` spawns a goroutine for each accepted TCP connection and delegates to `secretstream.Upgrade(raw, ...)`. Because no read deadline is set on `raw`, idle connections tie up server goroutines and file descriptors indefinitely.  
**Suggestion:** Set a 5-second deadline on `raw` before calling `secretstream.Upgrade`, resetting it once the handshake succeeds.

### [HIGH] Localhost SSRF / Internal Network Port Scanning via Unspecified IP Fallback
**File:** `pkg/hyperswarm/swarm.go` (lines 318-321)  
**Dimension:** Security  
**Finding:** In `swarm.go:318-321`:
```go
ipStr := peer.Addr.IP.String()
if peer.Addr.IP == nil || peer.Addr.IP.IsUnspecified() {
    ipStr = "127.0.0.1"
}
targetAddr := net.JoinHostPort(ipStr, strconv.Itoa(peer.Addr.Port))
rawConn, err := net.DialTimeout("tcp", targetAddr, 2*time.Second)
```
If a malicious DHT peer advertises `0.0.0.0` with arbitrary ports (e.g. 6379, 22, 2375), Hyperswarm rewrites the IP to `127.0.0.1` and initiates a TCP connection. This allows remote DHT attackers to use the node as a port scanner and SSRF conduit against local services.  
**Suggestion:** Reject or ignore peer endpoints advertising unspecified (`0.0.0.0`), loopback, or private addresses received from untrusted DHT nodes.

### [MEDIUM] Goroutine Leak on Periodic Discovery Lookups
**File:** `pkg/hyperswarm/discovery.go` (lines 78-87)  
**Dimension:** Architecture  
**Finding:** In `discovery.go:78-87`, every 2 seconds `refresh` queries the DHT and spawns goroutines calling `maybeConnect`. Under high DHT peer counts or network latency, outbound connection attempts accumulate without concurrency limits.  
**Suggestion:** Use a bounded worker pool or dial queue to throttle concurrent connection attempts.

### [LOW] Code Style Guide Violation: Irregular Whitespace / Gofmt Discrepancy
**File:** `pkg/hyperswarm/swarm.go` (lines 356-357)  
**Dimension:** Style  
**Finding:** `pkg/hyperswarm/swarm.go` fails `gofmt -l` compliance due to extraneous blank lines preceding `dispatchConnection`, violating `conductor/code_styleguides/go.md` Section 1.  
**Suggestion:** Run `gofmt -w pkg/hyperswarm/swarm.go` to normalize whitespace.

---

## pkg/hypertracker

### [CRITICAL] Hardcoded telemetry metrics and dummy implementations in Snapshot() [INTEGRITY VIOLATION]
**File:** `pkg/hypertracker/tracker.go` (lines 186, 208, 193-202)  
**Dimension:** Protocol  
**Finding:** Multiple telemetry metrics in `pkg/hypertracker` are hardcoded or dummy facades:
1. Line 208: `HolepunchSuccessPct: 100.0` is hardcoded to 100.0 without any telemetry measurement from the DHT or UDX subsystem.
2. Line 186: `PeersCount: len(ct.peersTracker)`. The `peersTracker` map is initialized in `TrackCore` but never updated anywhere in the codebase. As a result, `PeersCount` in `CoreMetrics` is a facade that always returns 0.
3. Lines 193-202: In `PeerMetrics`, `RemoteKeyHex` is formatted from `pt.remoteKey`, which is never initialized in `RecordPeerActivity`. It outputs 64 hex zeroes (`0000...`). Similarly, `isInitiator`, `blocksShared`, and `latencyRTT` are never set or tracked.
This creates a false impression of full peer telemetry. Tagged as INTEGRITY VIOLATION.  
**Suggestion:** Wire real holepunch events from `pkg/hyperdht` and `pkg/hyperswarm` into tracker metrics instead of hardcoding 100.0. Provide `RecordPeerConnection(coreKey, peerKey [32]byte, addr string, isInitiator bool, latency time.Duration)` to populate peer metrics accurately, or clearly document unsupported fields and omit them from the serialized JSON rather than emitting fake zero values.

### [HIGH] Memory leak and GC allocation churn in RollingRate.pruneLocked
**File:** `pkg/hypertracker/rolling.go` (lines 33-51)  
**Dimension:** Correctness  
**Finding:** In `RollingRate.Add(n uint64)`, samples are appended to `r.samples` and pruned via `r.samples = r.samples[idx:]`. In Go, slicing off the front does not reclaim the backing array capacity. As new elements are appended, capacity is repeatedly exhausted, forcing continuous reallocations and GC sweeps. Under high network traffic (thousands of packets/sec), this creates severe heap churn.  
**Suggestion:** Implement a fixed-size circular ring buffer (e.g. `[64]rateSample` with head/tail indices) or a bucketed rolling window (e.g. 5 one-second buckets) that updates in O(1) time and requires zero heap allocations in steady state.

### [MEDIUM] Artificial clamping of short burst durations in RollingRate.Rate()
**File:** `pkg/hypertracker/rolling.go` (lines 74-76)  
**Dimension:** Correctness  
**Finding:** In `RollingRate.Rate()`:
```go
dur := now.Sub(r.samples[0].timestamp).Seconds()
if dur <= 0.001 {
    dur = 1.0
}
return float64(totalBytes) / dur
```
If two samples arrive within 1 millisecond of each other (e.g. 100KB across 0.5ms), `dur` is overridden to `1.0` second. The rate is calculated as 100 KB/s instead of the true 200 MB/s—an error of 2,000x.  
**Suggestion:** If `dur < 0.001`, use the configured window duration `r.window.Seconds()` as the divisor, or use `math.Max(dur, 0.0001)` to calculate true instantaneous throughput.

### [MEDIUM] Unbounded growth of Tracker.peers map over time
**File:** `pkg/hypertracker/tracker.go` (lines 50, 128-147)  
**Dimension:** Correctness  
**Finding:** `Tracker.peers` is a map keyed by `remoteAddr string`. In `RecordPeerActivity`, new entries are added whenever an unknown address is encountered. There is no `RecordPeerDisconnect` or cleanup mechanism. In long-running nodes that connect to hundreds of transient peers across the swarm, `t.peers` grows monotonically without bound, causing both a memory leak and inaccurate `ActivePeersCount` in `SwarmMetrics`.  
**Suggestion:** Add `RecordPeerDisconnect(remoteAddr string)` or an eviction timer based on `time.Since(lastActivity) > timeout` to prune stale peer entries.

### [LOW] Naming inconsistency between UploadRateFormatted and DownloadRateFormat
**File:** `pkg/hypertracker/metrics.go` (lines 19-20, 56-57)  
**Dimension:** Style  
**Finding:** In `CoreMetrics` and `TelemetrySnapshot`, the upload rate string field is named `UploadRateFormatted`, but the download rate string field is named `DownloadRateFormat` (missing the "ed" suffix).  
**Suggestion:** Rename `DownloadRateFormat` to `DownloadRateFormatted` for consistency.

---

## pkg/localdrive

### [CRITICAL] Infinite recursion and stack overflow crash on cyclic symlinks in LocalDrive
**File:** `pkg/localdrive/localdrive.go` (lines 147-150, 399-402)  
**Dimension:** Correctness  
**Finding:** In `LocalDrive.Get(filePath)` and `LocalDrive.CreateReadStream(filePath)`:
```go
if entry.LinkName != "" {
    // Follow symlink
    return d.Get(entry.LinkName)
}
```
If a local symlink points to itself or participates in a symlink cycle, `Get` and `CreateReadStream` recurse infinitely until the Go runtime runs out of stack space and terminates with a fatal stack overflow crash.  
**Suggestion:** Add a recursion depth limiter (e.g. max 32 hops) and visited path tracking set to terminate cycles with `ErrTooManySymlinks`.

### [HIGH] Directory traversal and sibling prefix bypass in resolveDiskPath
**File:** `pkg/localdrive/localdrive.go` (lines 80-82)  
**Dimension:** Security  
**Finding:** `resolveDiskPath` verifies that a path stays inside the drive root using:
`if !strings.HasPrefix(cleanFull, d.root)`
If `d.root` is `/var/app/data`, any path resolving to `/var/app/data_private/keys.pem` passes this check because the string `/var/app/data_private` starts with `/var/app/data`. An attacker can escape the designated root and access sibling directories with shared prefix names.  
**Suggestion:** Enforce boundary checks using the path separator:
```go
if cleanFull != d.root && !strings.HasPrefix(cleanFull, d.root+string(filepath.Separator)) {
    return "", ErrPathEscapesRoot
}
```
Alternatively, use `rel, err := filepath.Rel(d.root, cleanFull)` and check that `err == nil && !strings.HasPrefix(rel, "..") && !filepath.IsAbs(rel)`.

### [HIGH] Arbitrary host symlink creation allowing filesystem escape
**File:** `pkg/localdrive/localdrive.go` (lines 234-237)  
**Dimension:** Security  
**Finding:** In `LocalDrive.Symlink(linkPath string, targetPath string)`:
`if err := os.Symlink(filepath.FromSlash(targetPath), diskLink); err != nil`
`targetPath` is passed directly to `os.Symlink` without verifying that it resides within `d.root`. A caller can create symlinks pointing to `/etc/shadow` or sensitive user directories. Subsequent calls to `drive.Get(linkPath)` or `CreateReadStream(linkPath)` will read arbitrary host files outside the drive root.  
**Suggestion:** Validate `targetPath` against `d.root`. If relative, verify that `filepath.Join(filepath.Dir(diskLink), targetPath)` does not escape `d.root`. If absolute, verify that it resides within `d.root`.

### [MEDIUM] Unbounded watcher channel registration and memory leak in Watch()
**File:** `pkg/localdrive/localdrive.go` (lines 486-493, 495-502)  
**Dimension:** Correctness  
**Finding:** `LocalDrive.Watch()` creates a channel and appends it to `d.watchers` under mutex. There is no `Unwatch()` method, no context cancellation, and no removal mechanism. When callers discard their watch channels, `d.watchers` retains them indefinitely. `emitEvent` will continue attempting non-blocking sends to dead channels, leaking memory and degrading performance.  
**Suggestion:** Return an unregister closure or accept a `context.Context`:
```go
func (d *LocalDrive) Watch(ctx context.Context) <-chan WatchEvent
```
Start a goroutine that monitors `ctx.Done()` and removes the channel from `d.watchers`.

### [LOW] opts.Ctime ignored and overwritten with opts.Mtime in PutWithOpts
**File:** `pkg/localdrive/localdrive.go` (lines 211-214)  
**Dimension:** Correctness  
**Finding:** In `PutWithOpts`:
```go
if opts != nil && opts.Mtime > 0 {
    entry.Mtime = opts.Mtime
    entry.Ctime = opts.Mtime
}
```
If a caller explicitly specifies `opts.Ctime` along with `opts.Mtime`, `entry.Ctime` is overwritten with `opts.Mtime`, discarding the provided creation timestamp.  
**Suggestion:** Set `entry.Ctime = opts.Ctime` if `opts.Ctime > 0`, falling back to `opts.Mtime` only if `opts.Ctime == 0`.

---

## pkg/logger

### [HIGH] Error in one handler of MultiHandler aborts execution of subsequent handlers
**File:** `pkg/logger/logger.go` (lines 32-41)  
**Dimension:** Correctness  
**Finding:** In `MultiHandler.Handle(ctx context.Context, record slog.Record) error`:
```go
for _, h := range m.handlers {
    if h.Enabled(ctx, record.Level) {
        if err := h.Handle(ctx, record); err != nil {
            return err
        }
    }
}
```
If the file handler experiences an error (e.g. disk full, permission issue, or rotation failure), `Handle` immediately returns `err` without invoking the remaining handlers. Consequently, critical error logs will not be emitted to `consoleOut` (stderr/stdout) when file logging fails.  
**Suggestion:** Collect errors into a multi-error or log handler failures to stderr, while ensuring that all enabled handlers in `m.handlers` are executed.

### [HIGH] CustomLogger circumvents standard slog structured logging and hardcodes stack caller depth
**File:** `pkg/logger/custom.go` (lines 32-61)  
**Dimension:** Style  
**Finding:**
1. Lines 40-41: `var pcs [4]uintptr; n := runtime.Callers(3, pcs[:])`. The buffer size of 4 frames is too small. If `CustomLogger` is called through standard helper wrappers, middleware, or closures, the actual caller frame is missed, resulting in `pc = 0` (losing source location attributes).
2. `CustomLogger` only provides printf-style formatting methods (`Debugf`, `Infof`, `Warnf`, `Errorf`). It does not support structured `slog.Attr` or key-value pairs (e.g. `Info(msg string, args ...any)` or `With(...)`), nullifying the benefits of Go 1.21 `slog`.  
**Suggestion:** Expand the PC buffer to at least 16 frames (`var pcs [16]uintptr`). Add standard structured logging methods (`Info`, `Debug`, `Warn`, `Error`) taking `(msg string, args ...any)` that propagate `slog.Attr` to the underlying handler.

### [MEDIUM] Timestamp collision risk and platform-dependent file locking in LogRotator.rotate()
**File:** `pkg/logger/rotator.go` (lines 99-109)  
**Dimension:** Correctness  
**Finding:** `timestamp := time.Now().Format("20060102-150405.000")`. In high-throughput logging environments where rotations occur within the same millisecond, `backupPath` will collide. On Windows, `os.Rename` fails if the target file exists, aborting rotation. On Unix, it silently overwrites the previous backup, losing log history.  
**Suggestion:** Append a monotonic rotation counter or random hex suffix if `backupPath` already exists (e.g., `backupName := fmt.Sprintf("%s.%s.%d%s", base, timestamp, counter, ext)`).

### [LOW] Unconditional process-wide mutation via slog.SetDefault(l) in library Init
**File:** `pkg/logger/logger.go` (line 137)  
**Dimension:** Style  
**Finding:** In `logger.Init`, `slog.SetDefault(l)` is called unconditionally. When `go-pear` packages are imported by external tools or applications, calling `logger.Init` mutates the global default logger of the entire Go runtime process.  
**Suggestion:** Document this side-effect, or provide an option `cfg.SetAsDefault = true` so callers can opt-in to replacing the standard library default logger.

---

## pkg/mirrordrive

### [CRITICAL] Denial of service and crash on cyclic symlinks during mirror execution
**File:** `pkg/mirrordrive/mirror.go` (lines 94-95, 252-253)  
**Dimension:** Correctness  
**Finding:** In `Mirror` (line 94) and `Live` (line 252), processing items calls `data, entry, err := src.Get(item.Path)`. If `item.Path` is a cyclic symlink in either `hyperdrive` or `localdrive`, `src.Get` triggers an unrecoverable stack overflow panic that crashes the application.  
**Suggestion:** Check `item.SrcEntry.LinkName != ""` before attempting `src.Get`. Handle symlinks via `dst.Symlink` rather than attempting to read bytes via `src.Get`.

### [HIGH] Symlinks are flattened into regular files during mirroring
**File:** `pkg/mirrordrive/mirror.go` (lines 15-22, 94-109)  
**Dimension:** Architecture  
**Finding:** The `Drive` interface in `mirror.go` does not include `Symlink(linkPath string, targetPath string) (*hyperdrive.Entry, error)`. Consequently, `Mirror` processes all files by calling `src.Get` and `dst.PutWithOpts`. If `item.Path` is a symlink, `src.Get` follows the link to read the target file's content, and `dst.PutWithOpts` writes a full duplicate file at the link path. This breaks symlink topology, wastes disk/core storage, and inflates content Hypercores.  
**Suggestion:** Add `Symlink(linkPath, targetPath string) (*hyperdrive.Entry, error)` to the `Drive` interface. When `item.SrcEntry.LinkName != ""`, call `dst.Symlink(item.Path, item.SrcEntry.LinkName)` instead of `PutWithOpts`.

### [HIGH] ConcurrentPool is an unused facade implementation [INTEGRITY VIOLATION]
**File:** `pkg/mirrordrive/mirror.go` (lines 289-326)  
**Dimension:** Architecture  
**Finding:** `ConcurrentPool` defines a worker pool with `Submit` and `Close`. It has a standalone unit test in `mirror_test.go:230-249`. However, `ConcurrentPool` is NEVER referenced or used anywhere in `Mirror`, `Diff`, or `Live`. The mirror engine runs strictly sequentially on a single goroutine. The pool exists purely as a facade to give the impression of concurrent transfer capabilities without real implementation. Tagged as INTEGRITY VIOLATION.  
**Suggestion:** Either integrate `ConcurrentPool` into `Mirror` to execute file transfers across concurrent worker goroutines with thread-safe stats aggregation and error collection, or remove the unused struct and its test.

### [HIGH] Memory exhaustion risk: entire files are buffered into memory during mirroring
**File:** `pkg/mirrordrive/mirror.go` (lines 94-109)  
**Dimension:** Correctness  
**Finding:** `Mirror` calls `data, entry, err := src.Get(item.Path)` followed by `dst.PutWithOpts(item.Path, data, fileOpts)`. This buffers the entire file contents in RAM as a single `[]byte`. Transferring large files (e.g. video assets, database snapshots, or multi-gigabyte ISOs) causes extreme memory spikes and out-of-memory (OOM) fatal crashes.  
**Suggestion:** Use `src.CreateReadStream` and streaming writes (`io.Copy` to `dst.CreateWriteStream`) for files exceeding a threshold (e.g. > 1MB) to stream data chunk by chunk rather than loading the entire file into memory.

### [MEDIUM] Diff heuristic relies solely on size/mtime/exec without cryptographic content hash verification
**File:** `pkg/mirrordrive/mirror.go` (lines 189-198)  
**Dimension:** Protocol  
**Finding:** Line 189 decides whether a file needs update via:
`else if srcEntry.Size != dstEntry.Size || srcEntry.Mtime != dstEntry.Mtime || srcEntry.Executable != dstEntry.Executable`
If a file's content was modified but its timestamp was preserved or truncated (common across filesystems with coarse mtime granularity or during rsync), changes will be silently skipped. Conversely, if files have identical contents but different modification times, the entire file is unnecessarily re-transferred. No content hash comparison is supported.  
**Suggestion:** Support an optional cryptographic hash check (or BLAKE2b/SHA256 checksum) in `Options` (e.g. `Opts.VerifyHash = true`), or compare Hypercore block root hashes when mirroring between Hyperdrives.

---

## pkg/policy

### [HIGH] SetMode does not validate mode parameter, leading to fail-open security bypass
**File:** `pkg/policy/policy.go` (lines 64-68, 75-86)  
**Dimension:** Security  
**Finding:** `SetMode(m Mode)` sets `p.mode = m` without calling `NormalizeMode` or validating that `m` is one of the valid modes (`ModeAllAllowed`, `ModeWhitelist`, `ModeBlacklist`). In `IsAllowed`:
```go
switch p.mode {
case ModeWhitelist: ...
case ModeBlacklist: ...
case ModeAllAllowed: fallthrough
default:
    return true
}
```
If an invalid, mistyped, or uninitialized mode (such as `"white-list"`, `"deny"`, or `"disabled"`) is passed to `SetMode`, the policy silently falls into `default: return true`—failing OPEN and allowing all replication traffic. In security gating, default behavior should fail closed.  
**Suggestion:** Validate `m` in `SetMode` (returning an error if invalid), or change the `default:` branch in `IsAllowed` to return `false` (fail-closed) when the mode is unrecognized.

### [MEDIUM] Inconsistent whitelist precedence between config loading and runtime manipulation
**File:** `pkg/policy/config.go` (lines 117-121), `pkg/policy/policy.go` (lines 75-86, 103-108)  
**Dimension:** Correctness  
**Finding:** When loading configuration via `ApplyConfig`, if a key is present in both `Whitelist` and `Blacklist`, the code explicitly applies whitelist precedence:
`if _, inWhite := whitelists[k]; inWhite { continue }`
However, at runtime, if a key is added to `whitelist` via `AddWhitelist` and later added to `blacklist` via `AddBlacklist`, both maps contain the key. If the policy is then set to `ModeBlacklist`, `IsAllowed` checks only `p.blacklist` and BLOCKS the peer, completely ignoring `p.whitelist`.  
**Suggestion:** Either enforce whitelist precedence dynamically inside `IsAllowed`:
```go
case ModeBlacklist:
    if _, allowed := p.whitelist[nodePK]; allowed {
        return true
    }
    _, blocked := p.blacklist[nodePK]
    return !blocked
```
Or automatically remove the key from `blacklist` when `AddWhitelist` is called (and vice versa).

### [LOW] Missing test coverage for invalid modes, key parsing edge cases, and empty configs
**File:** `pkg/policy/policy_test.go` (lines 1-80)  
**Dimension:** Tests  
**Finding:** `policy_test.go` does not test `SetMode` with invalid mode strings, does not test `Clear()`, does not test `WhitelistKeys()` or `BlacklistKeys()`, and does not test `LoadConfigFile` with corrupted file paths or malformed JSON.  
**Suggestion:** Add comprehensive unit tests covering invalid modes in `SetMode`, corrupted JSON in `LoadConfigFile`, and accessor methods.

---

## pkg/protomux

### [CRITICAL] Complete Lack of Wire-Level Channel Negotiation / Protocol Interop Broken
**File:** `pkg/protomux/mux.go` (lines 47-66, 68-93)  
**Dimension:** Architecture  
**Finding:** In Holepunch JS `protomux`, channel opening is an asynchronous wire protocol message where peers exchange protocol names and agree upon channel IDs. In `pkg/protomux/mux.go:47-66`, `OpenChannel` merely increments a local ID (`m.nextID++`) and stores the channel in a local map without sending any frame over the wire. Peers cannot coordinate channel assignments; if peer A and peer B open channels in different orders, messages will be delivered to the wrong protocol handlers. Unit tests in `mux_test.go:23,33` and integration tests in `secretstream/integration_test.go:51` were forced to bypass `OpenChannel` by calling `OpenChannelWithID` with hardcoded IDs.  
**Suggestion:** Implement wire-level channel control frames (Open, Close) that negotiate channel IDs dynamically using protocol name strings.

### [HIGH] Double Length-Prefixed Wire Framing
**File:** `pkg/protomux/mux.go` (lines 116-127)  
**Dimension:** Protocol  
**Finding:** In `mux.go:116-127`, `sendFrame` encodes payload with `compactenc.EncodeBuffer(state, payload)`, which prepends the payload length. It then wraps the entire frame buffer with `compactenc.EncodeBuffer(frameState, data)`, adding a second redundant compact-encoding length prefix. In official Holepunch protomux, outer framing is managed by the underlying transport (secret-stream), while protomux messages only serialize the message header (`channelID` + `typeID`) followed by raw message bytes.  
**Suggestion:** Align protomux framing with official Holepunch JS wire encoding by eliminating the redundant nested buffer length prefix.

### [HIGH] Remote Unbounded Memory Allocation / OOM Crash in readLoop
**File:** `pkg/protomux/mux.go` (lines 179-182)  
**Dimension:** Security  
**Finding:** In `mux.go:179-182`, `readLoop` decodes `frameLen` via `compactenc.DecodeUint` and immediately allocates `make([]byte, frameLen)` without upper bounds validation. An adversary sending a compact uint indicating $2^{32}-1$ bytes can force an out-of-memory crash or runtime panic.  
**Suggestion:** Validate that `frameLen` does not exceed a reasonable maximum (e.g. `MaxMessageSize = 8 * 1024 * 1024`) before allocating memory:
```go
if frameLen > MaxFrameSize {
    return ErrFrameTooLarge
}
```

### [MEDIUM] Synchronous Callback Execution Blocking Demuxing Loop
**File:** `pkg/protomux/mux.go` (lines 207-209)  
**Dimension:** Architecture  
**Finding:** In `mux.go:207-209`, `readLoop` directly executes `handler(typeID, payload)` synchronously. If any registered channel message handler performs blocking I/O or acquires a contentious mutex, the entire multiplexer read loop halts, starving all other multiplexed channels on the connection.  
**Suggestion:** Dispatch handlers asynchronously or pass messages into buffered per-channel queues.

### [MEDIUM] Missing Interop Tests and Synthetic ID Pairing
**File:** `pkg/protomux/mux_test.go` (lines 23, 33)  
**Dimension:** Tests  
**Finding:** Tests in `mux_test.go` do not test channel negotiation; they hardcode ID 1 and ID 2 manually on both sides using `OpenChannelWithID`. There are no tests verifying behavior when channel IDs conflict or when corrupted wire frames arrive.  
**Suggestion:** Add comprehensive tests covering wire negotiation, out-of-order channel creation, and corrupted frame handling.

---

## pkg/runtime/gno

### [CRITICAL] Smart Contract Call Does Not Dispatch to Method and Fakes State Mutation (INTEGRITY VIOLATION)
**File:** `pkg/runtime/gno/consensus.go` (line 153, lines 167-170)  
**Dimension:** Correctness  
**Finding:** In `ContractEngine.Call`, the method dispatch `execErr := e.vm.RunScript(context.Background(), tx.Contract+"_call.gno", source)` executes the contract's top-level script (`main()`) rather than calling the invoked `tx.Method` with `tx.Args`. Furthermore, state mutation is completely faked on the Go host side: lines 168-170 format a metadata string `fmt.Sprintf("caller=%s;args=%s;ts=%d", tx.Caller, strings.Join(tx.Args, ","), tx.Timestamp)` and save it under `state:Contract:Method`. `Query` simply returns this string. The contract logic never receives arguments, never executes methods, and its internal state cannot be persisted or queried. Tagged as INTEGRITY VIOLATION.  
**Suggestion:** Update `ContractEngine.Call` to construct and execute an entrypoint invocation script that imports the contract package and invokes the specified function with parsed arguments (e.g. `package main; import c "gno.land/r/..."; func main() { c.Method(...) }`). Provide a native host bridge (`gno.land/p/pear/state`) that allows GnoVM code to read and mutate state directly in `StateStore`.

### [CRITICAL] GnoVM Host Package gno.land/p/pear is a Dummy Facade (INTEGRITY VIOLATION)
**File:** `pkg/runtime/gno/host.go` (lines 3-34)  
**Dimension:** Architecture  
**Finding:** The project documentation and architecture specifications claim that GnoVM serves as a deterministic decentralized runtime replacing Node.js/Electron with full P2P host bindings. In reality, `gno.land/p/pear` provides no bindings to Hypercore, Hyperbee, Hyperdrive, or Hyperswarm. It merely contains stub functions returning hardcoded constants (`func HasHyperbee() bool { return true }`, `func HasAutobase() bool { return true }`). The test `TestGnoHyperbeeAndAutobaseHostIntegration` asserts against these stub functions to manufacture a passing test. Tagged as INTEGRITY VIOLATION.  
**Suggestion:** Implement genuine Gno native host bindings or syscall extensions that expose Hyperdrive read/write operations and Hyperbee key-value queries to GnoVM scripts. Replace static boolean mocks with functional interfaces.

### [HIGH] RunScript Discards Execution State and Ignores Context Cancellation
**File:** `pkg/runtime/gno/vm.go` (lines 55, 59-60)  
**Dimension:** Correctness  
**Finding:** `VM.RunScript` instantiates an ephemeral in-memory store on every invocation (`test.ProdStore("", output, nil)`). Any variables or package state mutated by a script are destroyed when `RunScript` exits. Furthermore, `RunScript` accepts `ctx context.Context` but never passes it to the Gno machine or checks `ctx.Done()`. If a script enters an infinite loop, execution blocks indefinitely, hanging the host process without timeout or gas limiting.  
**Suggestion:** Maintain a shared, persistent Gno `Store` across executions within the same VM/drive session. Implement cooperative execution timeout or gas consumption metering so scripts can be terminated when `ctx.Done()` is signalled.

### [MEDIUM] TUIRunner.RunReactiveLoop Does Not Mount Widgets and Fakes Block Sync
**File:** `pkg/runtime/gno/tui.go` (lines 100-126)  
**Dimension:** Correctness  
**Finding:** In `RunReactiveLoop`, widgets `txt` (`Text`) and `pb` (`ProgressBar`) are allocated, but never added as children to `box` or set as root (`r.app.SetRoot(box)` only sets the border box). Consequently, the widgets never render on screen. In addition, the background goroutine sleeps in a hardcoded loop `for i := 1; i <= 5` emitting `"Synced block %d"`, simulating reactivity rather than hooking into actual Hypercore block append events.  
**Suggestion:** Mount child widgets properly into the root container or implement a layout container (e.g. `Flex` or `VBox`). Connect the progress bar and text widgets to genuine Hypercore/Hyperbee block append listener events.

### [MEDIUM] StateStore.ListPrefix Performs Full Database Scan on Mismatch
**File:** `pkg/runtime/gno/state.go` (lines 185-194)  
**Dimension:** Correctness  
**Finding:** In `StateStore.ListPrefix`, when iterating through the Hyperbee read stream starting at `GTE: prefix`, if `!bytes.HasPrefix(entry.Key, prefix)` is encountered, the loop executes `continue` instead of `break`. In a lexicographically sorted B-tree, once keys exceed the prefix range, no subsequent keys can match the prefix. Using `continue` causes the loop to scan every remaining entry in the database. Furthermore, active transaction writes in `txBuf` are not merged into `ListPrefix`.  
**Suggestion:** Replace `continue` with `break` when `entry.Key` is greater than `prefix` (or supply `LT` range upper bound to `hyperbee.RangeOptions`). Merge uncommitted keys from `s.txBuf` into the returned map when `s.inTx` is true.

### [LOW] Formatting Discrepancies in state.go
**File:** `pkg/runtime/gno/state.go` (lines 18-27)  
**Dimension:** Style  
**Finding:** Struct field alignment in `StateStore` does not comply with standard `gofmt` formatting, violating Section 1 of `conductor/code_styleguides/go.md`.  
**Suggestion:** Run `gofmt -w pkg/runtime/gno/state.go`.

### [INFO] Re-invented Discard Writer in tui_test.go
**File:** `pkg/runtime/gno/tui_test.go` (lines 78-80)  
**Dimension:** Idiomatic Go  
**Finding:** Defines a custom `ioDiscard` struct implementing `io.Writer` instead of using the standard library's `io.Discard`.  
**Suggestion:** Replace `ioDiscard{}` with standard library `io.Discard`.

---

## pkg/secretstream

### [CRITICAL] Incorrect HKDF-Expand Calculation in Noise XX Handshake
**File:** `pkg/secretstream/crypto.go` (lines 67-72)  
**Dimension:** Correctness  
**Finding:** In `crypto.go:67-72`, `hkdf2` calculates the second key derivation as:
```go
out1 := blake2bKeyed(temp[:], []byte{0x01})
out2 := blake2bKeyed(temp[:], []byte{0x02})
```
Noise Specification (Section 4.1) and RFC 5869 require HKDF-Expand to chain output blocks: $T(1) = \text{HMAC}(PRK, \text{info} \parallel 0x01)$ and $T(2) = \text{HMAC}(PRK, T(1) \parallel \text{info} \parallel 0x02)$. By omitting `out1` in the computation of `out2`, the derived cipher keys in `MixKey` and `Split` diverge from standard Noise XX. This completely breaks interoperability with official Holepunch JS `hyperswarm-secret-stream` peers.  
**Suggestion:** Update `hkdf2` to chain `out1` into `out2`:
```go
func hkdf2(ck [32]byte, ikm []byte) ([32]byte, [32]byte) {
    temp := blake2bKeyed(ck[:], ikm)
    out1 := blake2bKeyed(temp[:], []byte{0x01})
    in2 := append(out1[:], 0x02)
    out2 := blake2bKeyed(temp[:], in2)
    return out1, out2
}
```

### [HIGH] Silent 64-bit Nonce Overflow Wrapping in CipherState
**File:** `pkg/secretstream/crypto.go` (lines 106, 120)  
**Dimension:** Security  
**Finding:** In `crypto.go:106` and `crypto.go:120`, `cs.nonce++` increments the 64-bit counter without checking for overflow. Under Go semantics, unsigned integer overflow wraps silently to zero. If $2^{64}-1$ frames are transmitted, the nonce wraps and reuses $(key, nonce=0)$ with ChaCha20-Poly1305, allowing an adversary to recover keystreams and forge authentication tags. Noise specification Section 4.1 requires encryption to return an error when $n = 2^{64}-1$.  
**Suggestion:** Check for maximum nonce before incrementing:
```go
if cs.nonce == math.MaxUint64 {
    return nil, errors.New("secretstream: nonce overflow, rekey required")
}
cs.nonce++
```

### [HIGH] Big-Endian Frame Length Encoding Violating Holepunch Specification
**File:** `pkg/secretstream/conn.go` (lines 105, 118, 150, 191)  
**Dimension:** Protocol  
**Finding:** In `conn.go:105, 118, 150, 191`, frame lengths are encoded and decoded using `binary.BigEndian.PutUint16` and `binary.BigEndian.Uint16`. Holepunch JS secret-stream protocol uses Little-Endian 16-bit integers (`UInt16LE`). Interoperating with official Holepunch peers will cause framing length corruption and stream disconnects.  
**Suggestion:** Replace `binary.BigEndian` with `binary.LittleEndian` across all frame length read and write paths in `conn.go`.

### [HIGH] Handshake Slowloris Denial of Service via Missing Deadlines
**File:** `pkg/secretstream/conn.go` (lines 29-90)  
**Dimension:** Security  
**Finding:** `Upgrade(raw net.Conn, localStatic *KeyPair, isInitiator bool)` performs blocking reads (`io.ReadFull`) on `raw` without establishing read or write deadlines. A malicious client connecting to a server can send zero bytes or pause mid-handshake, permanently pinning the server goroutine and exhausting connection descriptors.  
**Suggestion:** Set a default handshake deadline (e.g. 5 seconds) on `raw` at the start of `Upgrade`, and clear or restore deadlines upon successful handshake completion.

### [MEDIUM] Loopback-Only Tests Concealing Spec Incompatibilities
**File:** `pkg/secretstream/conn_test.go` (lines 60-80)  
**Dimension:** Tests  
**Finding:** All unit and integration tests in `pkg/secretstream` test Go-to-Go loopbacks using `net.Pipe()` or local TCP. Because both the sender and receiver use the identical non-compliant `hkdf2` implementation and Big-Endian encoding, the tests pass while remaining wholly incompatible with the external Holepunch ecosystem.  
**Suggestion:** Incorporate test vectors from official Holepunch JS `hyperswarm-secret-stream` / Noise XX test suites to validate wire-level compatibility.

### [LOW] Unbuffered Plaintext Dropped on Read After Close
**File:** `pkg/secretstream/conn.go` (lines 141-143)  
**Dimension:** Correctness  
**Finding:** In `conn.go:141-143`, `Read()` immediately returns `ErrConnectionClosed` if `c.closed == true`, before checking if `c.readBuf.Len() > 0`. Any decrypted data remaining in the read buffer cannot be retrieved once the connection is closed.  
**Suggestion:** Check and drain `c.readBuf` before returning `ErrConnectionClosed` if `c.readBuf.Len() > 0`.

---

## pkg/tui

### [HIGH] Permanent Goroutine Leak in App.Run Input Reader
**File:** `pkg/tui/app.go` (lines 117-126)  
**Dimension:** Correctness  
**Finding:** In `App.Run`, a background goroutine is spawned to read terminal events from `eventReader.ReadEvent()`. When `Run` exits (via `ctx.Done()`, `a.quitCh`, or error), the goroutine remains blocked on `er.r.Read(tmp)` because `os.Stdin` (or reader) is not closed and there is no cancellation mechanism. Every invocation of `App.Run` permanently leaks a goroutine.  
**Suggestion:** Use an interruptible reader or close the input stream on shutdown. Alternatively, implement non-blocking read polling using file descriptor polling (e.g. `syscall.Select` or timeout channel) so the goroutine can check for cancellation and exit cleanly.

### [HIGH] Missing Raw Terminal Mode Causes Line-Buffering in Interactive Shell
**File:** `pkg/tui/app.go` (lines 105-108)  
**Dimension:** Correctness  
**Finding:** `App.Run` enters the alternate screen buffer (`\x1b[?1049h`) and hides the cursor, but does not put the terminal into raw mode (e.g. via `golang.org/x/term.MakeRaw(int(os.Stdin.Fd()))`). In standard Unix/Linux terminals, `stdin` remains in canonical mode, buffering input until the user presses Enter (`\r`/`\n`). Keypress events such as arrows, function keys, and single-character hotkeys (`q`, `Ctrl+C`) do not reach `eventReader` in real time.  
**Suggestion:** When `a.reader` is backed by a terminal (`term.IsTerminal`), invoke `state, err := term.MakeRaw(fd)` at startup and `defer term.Restore(fd, state)` on exit.

### [MEDIUM] Byte Indexing in Input.Render Corrupts Multi-Byte UTF-8 Runes
**File:** `pkg/tui/widgets.go` (lines 180-188)  
**Dimension:** Correctness  
**Finding:** In `Input.Render`, cursor positioning and character slicing use raw byte indexing: `cx := area.X + in.CursorPos` and `ch = rune(text[in.CursorPos])`. If `text` contains multi-byte UTF-8 runes (e.g. international characters, accented letters, emojis), indexing by byte accesses partial code points, corrupting terminal output or causing slice index panics.  
**Suggestion:** Convert `text` to `[]rune` or iterate with `utf8.DecodeRuneInString` to position the cursor and extract runes based on character width rather than raw byte offsets.

### [MEDIUM] Fragile Escape Sequence Tokenization in EventReader
**File:** `pkg/tui/events.go` (lines 50-71)  
**Dimension:** Protocol  
**Finding:** If an ANSI escape sequence is split across `Read` boundaries (e.g. `\x1b` received in one read and `[A` in the next), line 67 checks `if len(er.buf) == 1` and immediately returns `KeyEsc`. The subsequent read then processes `[A` as normal runes `[` and `A`. Conversely, if `len(er.buf) == 2` (e.g. `\x1b[`), it falls through to UTF-8 decoding, emitting `\x1b` as a rune event and dropping the escape sequence.  
**Suggestion:** Introduce a short read deadline / timeout (e.g. 50ms) when `\x1b` is detected to buffer trailing sequence bytes before deciding whether the input is a standalone `KeyEsc` or an incomplete escape sequence.

### [LOW] Formatting Discrepancies in widgets.go and tui_test.go
**File:** `pkg/tui/widgets.go` (line 191), `pkg/tui/tui_test.go` (line 68)  
**Dimension:** Style  
**Finding:** Extra trailing blank line in `widgets.go` and slice indentation in `tui_test.go` fail `gofmt -l`.  
**Suggestion:** Run `gofmt -w pkg/tui/widgets.go pkg/tui/tui_test.go`.

---

## pkg/udx

### [CRITICAL] Fake Reliability: Blind Packet Appending Without Sequence Reordering, Retransmission, or Flow Control [INTEGRITY VIOLATION]
**File:** `pkg/udx/stream.go` (lines 62-68, 71-85, 126-165)  
**Dimension:** Correctness  
**Finding:** `pkg/udx` advertises a reliable stream protocol over UDP, but its implementation is a facade:
1. In `stream.go:71-85`, incoming DATA packets are appended directly to `s.recvChunks` in the order received, without checking if `p.Seq` matches expected sequence numbers or reordering out-of-order packets.
2. In `stream.go:126-165`, `Write` emits packets into UDP in a loop without buffering unacknowledged packets, tracking RTT, or maintaining retransmission timers.
3. In `stream.go:62-68`, sender `onPacket` ignores `FlagACK` packets for DATA, discarding acknowledgment info entirely.
Under normal network conditions with packet loss or reordering, this implementation causes silent, unrecoverable data corruption and data loss. Tagged as INTEGRITY VIOLATION.  
**Suggestion:** Implement genuine transport reliability: track an in-flight window, buffer unacknowledged packets, process ACKs/SACKs, retransmit on timeout, and reassemble incoming packets by sequence number into an ordered stream.

### [HIGH] Incompatible Proprietary 13-Byte Header vs Holepunch udx-native Protocol
**File:** `pkg/udx/packet.go` (lines 23-25)  
**Dimension:** Protocol  
**Finding:** `pkg/udx` defines a custom 13-byte Big-Endian header (`Flags 1B + StreamID 4B + Seq 4B + Ack 4B`). Official Holepunch `udx-native` (`libudx`) uses a Little-Endian header format with selective ACKs (SACK), dynamic window advertisements, and round-trip timing fields. The package cannot communicate with official Holepunch UDX peers.  
**Suggestion:** Replace the proprietary 13-byte format with the canonical Holepunch `libudx` packet wire specification.

### [HIGH] SYN Flood Unbounded Stream Allocation Denial of Service
**File:** `pkg/udx/socket.go` (lines 87-114)  
**Dimension:** Security  
**Finding:** In `socket.go:87-114`, every received UDP packet with `FlagSYN` allocates a new `Stream` and inserts it into `s.streams[localID]`. If `s.acceptQueue` is full, the stream is dropped from the queue but remains permanently registered in `s.streams`. An attacker blasting spoofed SYN packets over UDP can rapidly exhaust system memory and degrade map performance.  
**Suggestion:** Add half-open stream timeouts, SYN-cookie verification, and garbage collection for unaccepted streams.

### [MEDIUM] Insecure and Predictable Stream ID Generation
**File:** `pkg/udx/socket.go` (line 47)  
**Dimension:** Security  
**Finding:** In `socket.go:47`, `nextID` is initialized using `math/rand` (`rand.Intn(10000) + 1`) and incremented sequentially. Stream IDs are predictable, allowing off-path attackers to inject forged RST or DATA packets into active streams.  
**Suggestion:** Use `crypto/rand` to generate cryptographically random 32-bit Stream IDs.

### [MEDIUM] Blind UDP Bursting Without Rendezvous Coordination
**File:** `pkg/udx/holepunch.go` (line 37)  
**Dimension:** Architecture  
**Finding:** `Holepunch` transmits 5 blind UDP packets with `FlagPUNCH` to a target address without coordinated signaling through a DHT or relay. Effective NAT holepunching requires two peers to exchange port candidates and synchronize punching windows.  
**Suggestion:** Coordinate UDP holepunching sequences using DHT rendezvous and candidate exchange protocols.

### [MEDIUM] Complete Absence of Adverse Network Tests (Packet Loss, Drop, Reorder)
**File:** `pkg/udx/udx_test.go` (lines 1-80)  
**Dimension:** Tests  
**Finding:** All UDX tests run over local loopback (`127.0.0.1`), where UDP packets are never dropped, delayed, or reordered by the kernel. Because adverse network conditions are never tested, the absence of retransmission and reordering logic was masked.  
**Suggestion:** Add a network test harness that simulates packet drop rates, jitter, and out-of-order arrival to validate transport reliability.

---

## tests

### [MEDIUM] Dynamic Eviction Scenario Uses Manual Disconnect Instead of Policy-Driven Revocation
**File:** `tests/replication_gating_test.go` (lines 251-257)  
**Dimension:** Tests  
**Finding:** In `TestReplicationGating_EndToEnd/DynamicRevocation_Eviction`, the test modifies the policy to blacklist node 2 (`pol1.SetMode(policy.ModeBlacklist); pol1.AddBlacklist(...)`), but the policy update does not automatically evict active connections. Instead, line 255 explicitly executes `s1.Disconnect(s2.KeyPair.Public)` manually. This tests manual disconnection rather than verifying whether the swarm or policy manager dynamically evicts blacklisted peers upon policy update.  
**Suggestion:** Update `hyperswarm.Swarm` or `policy.ReplicationPolicy` to notify the swarm when policies change so that active connections violating the updated policy are terminated automatically, and assert that eviction happens without manual `s1.Disconnect` calls.

### [LOW] Hardcoded Sleep in Integration Test Introduces Flakiness
**File:** `tests/replication_gating_test.go` (line 108)  
**Dimension:** Tests  
**Finding:** `time.Sleep(50 * time.Millisecond)` is used before requesting block 0 from the peer replicator. Relying on hardcoded sleep durations causes intermittent flakiness on slower CI runners or loaded test environments.  
**Suggestion:** Replace sleep with an event channel or polling condition (e.g. waiting for peer handshake completion).

---

## tests/interop

### [CRITICAL] Interop Fixtures Use Plain Node.js Mocks Without Holepunch Packages (INTEGRITY VIOLATION)
**File:** `tests/interop/fixtures/hypercore_peer.js` (lines 1-50), `tests/interop/fixtures/hyperbee_peer.js` (lines 1-50), `tests/interop/fixtures/hyperdrive_peer.js` (lines 1-50), `tests/interop/fixtures/hyperswarm_peer.js` (lines 1-27)  
**Dimension:** Protocol  
**Finding:** The interop test harness claims to validate compatibility with the Holepunch JavaScript ecosystem. However, none of the fixture scripts import or execute official Holepunch npm modules (`hypercore`, `hyperbee`, `hyperswarm`, `hyperdrive`, `protomux`). All four scripts are hand-rolled Node.js scripts using only the built-in `net` and `crypto` modules. They do not validate wire compatibility with Holepunch JS, providing completely false-positive validation. Tagged as INTEGRITY VIOLATION.  
**Suggestion:** Install official Holepunch npm packages in `tests/interop` (`package.json` with `hypercore`, `hyperbee`, `hyperdrive`, `hyperswarm`) and rewrite the fixture peers to run authentic Holepunch JavaScript instances over the network.

### [CRITICAL] Wire Protocol Message ID Conflict and Hardcoded Test Bypass (INTEGRITY VIOLATION)
**File:** `tests/interop/fixtures/hypercore_peer.js` (lines 58, 106), `tests/interop/hypercore_interop_test.go` (lines 55-60)  
**Dimension:** Protocol  
**Finding:** In `hypercore_peer.js`, line 58 defines `2: Request (id, index)` and line 106 dispatches `msgType === 0x02` as Request. However, according to the official Holepunch Hypercore v10 protocol and Go's own `pkg/hypercore/wire.go:10`, `TypeRequest = 1` and `TypeCancel = 2`. Because the mock script was coded incorrectly, `hypercore_interop_test.go` (lines 55-60) completely bypassed Go's `hypercore` wire replicator (`pkg/hypercore/wire.go`), hardcoded `0x02` into raw frame bytes, and sent it over TCP. Furthermore, lines 95-101 append blocks to an unrelated in-memory core. This test intentionally hardcoded incorrect wire values to pass against a faulty mock peer. Tagged as INTEGRITY VIOLATION.  
**Suggestion:** Correct `hypercore_peer.js` to adhere to the official Hypercore v10 wire specification (`TypeRequest = 1`). Rewrite `TestHypercoreNodeJSReplicationInterop` to connect Go's genuine `hypercore.ReplicatorPeer` to the Node.js peer and test actual bidirectional replication over Protomux.

### [CRITICAL] Hyperswarm Interop Test is a Hardcoded Raw TCP Echo Facade (INTEGRITY VIOLATION)
**File:** `tests/interop/fixtures/hyperswarm_peer.js` (lines 17-22), `tests/interop/hyperswarm_interop_test.go` (lines 27-39)  
**Dimension:** Tests  
**Finding:** `hyperswarm_peer.js` is a 28-line script that starts a plain Node.js `net.createServer` and prepends `0xAA` to incoming bytes. `TestHyperswarmTransportInterop` connects over raw TCP, sends `"Hyperswarm transport frame payload"`, and asserts that the response byte is `0xAA`. It does not exercise Hyperswarm DHT discovery, topic announcement, Noise XX encryption, or UDX/TCP transport multiplexing. It is a facade test masquerading as a transport interop test. Tagged as INTEGRITY VIOLATION.  
**Suggestion:** Rewrite the fixture using authentic `hyperswarm` from npm, joining a shared DHT topic, performing mutual Noise authentication, and exchanging data over genuine Protomux channels.

---

## Summary

### Total Finding Count by Severity

| Severity Level | Total Findings | Description |
|:---|:---:|:---|
| **CRITICAL** | **24** | Catastrophic defects: integrity violations, bypassed verification, unauthenticated tunnels, remote panics/OOM crashes, infinite recursion stack overflows, path traversal arbitrary file writes, and wire protocol incompatibilities. |
| **HIGH** | **39** | Major functional, architectural, or security defects: silent 64-bit nonce overflow, slowloris DoS, unhandled tree upgrades, B-tree split corruptions, missing raw terminal mode, and unseeded ephemeral CLI state. |
| **MEDIUM** | **34** | Significant flaws: array allocation integer overflows, lack of key material zeroization, predictable transaction/stream IDs, naive diff heuristics, and goroutine leaks. |
| **LOW** | **19** | Minor discrepancies: code style violations (`gofmt`), suboptimal slice mutations, field naming inconsistencies, and bypassed `defer cancel()`. |
| **INFO** | **1** | Informational notes: re-invented standard library constructs (`ioDiscard` vs `io.Discard`). |
| **GRAND TOTAL** | **117** | **Exhaustive count across all 24 packages.** |

---

### Finding Distribution Matrix by Package

| Package | CRITICAL | HIGH | MEDIUM | LOW | INFO | Total | Primary Risk Area |
|:---|:---:|:---:|:---:|:---:|:---:|:---:|:---|
| `cmd/pear` | 0 | 0 | 1 | 1 | 0 | **2** | Untested CLI entrypoint & deferred cleanup bypass |
| `pkg/autobase` | 0 | 1 | 1 | 1 | 0 | **3** | Quadratic O(N² log N) genesis scan & clock divergence |
| `pkg/cli` | 0 | 3 | 2 | 1 | 0 | **6** | Ephemeral in-memory staging & dummy seeder hashes |
| `pkg/compactenc` | 2 | 1 | 1 | 1 | 0 | **5** | MinInt64 data corruption & test evasion |
| `pkg/corestore` | 1 | 2 | 1 | 0 | 0 | **4** | Concurrent map crash & key derivation ambiguity |
| `pkg/flattree` | 0 | 1 | 1 | 2 | 0 | **4** | FullRoots coordinate divergence & bitshift overflow |
| `pkg/hyperbeam` | 1 | 1 | 2 | 2 | 0 | **6** | Unauthenticated interception & low passphrase entropy |
| `pkg/hyperbee` | 1 | 3 | 1 | 0 | 0 | **5** | Compactenc vs Protobuf & corrupted B-tree splits |
| `pkg/hypercore` | 4 | 1 | 2 | 0 | 0 | **7** | Discarded Merkle check & unkeyed BLAKE2b caps |
| `pkg/hyperdht` | 1 | 3 | 2 | 1 | 0 | **7** | Remote UDP allocation crash & routing table poisoning |
| `pkg/hyperdrive` | 3 | 1 | 2 | 1 | 0 | **7** | Zip Slip arbitrary file write & cyclic symlink crash |
| `pkg/hyperswarm` | 0 | 3 | 1 | 1 | 0 | **5** | Dead UDX transport & 0.0.0.0 localhost SSRF |
| `pkg/hypertracker` | 1 | 1 | 2 | 1 | 0 | **5** | Hardcoded 100.0% telemetry & ring buffer GC churn |
| `pkg/localdrive` | 1 | 2 | 1 | 1 | 0 | **5** | Sibling prefix traversal escape & symlink recursion |
| `pkg/logger` | 0 | 2 | 1 | 1 | 0 | **4** | MultiHandler abort on failure & slog bypass |
| `pkg/mirrordrive` | 1 | 3 | 1 | 0 | 0 | **5** | Facade ConcurrentPool & whole-file RAM buffering |
| `pkg/policy` | 0 | 1 | 1 | 1 | 0 | **3** | Fail-open invalid mode gating & precedence clash |
| `pkg/protomux` | 1 | 2 | 2 | 0 | 0 | **5** | Missing wire channel open & double framing |
| `pkg/runtime/gno` | 2 | 1 | 2 | 1 | 1 | **7** | Faked contract execution & dummy host bindings |
| `pkg/secretstream` | 1 | 3 | 1 | 1 | 0 | **6** | RFC 5869 HKDF2 divergence & Big-Endian framing |
| `pkg/tui` | 0 | 2 | 2 | 1 | 0 | **5** | Stdin line-buffering & permanent reader goroutine leak |
| `pkg/udx` | 1 | 2 | 3 | 0 | 0 | **6** | Fake UDP reliability & proprietary 13-byte header |
| `tests` | 0 | 0 | 1 | 1 | 0 | **2** | Manual disconnect test & hardcoded sleeps |
| `tests/interop` | 3 | 0 | 0 | 0 | 0 | **3** | Non-Holepunch mock fixtures & raw frame test evasion |
| **Total** | **24** | **39** | **34** | **19** | **1** | **117** | |

---

### Top 5 Most Impactful Issues Overall

1. **`pkg/hypercore/replicator.go:153` (CRITICAL — INTEGRITY VIOLATION)**  
   *Rationale:* Discarding `Tree.Verify` with the blank identifier (`_ = `) completely nullifies Hypercore's core security guarantee, permitting corrupted and malicious blocks into storage without cryptographic verification, self-certified by a test that omits tree length assertions.

2. **`pkg/hyperbeam/beam.go:103-112` (CRITICAL — SECURITY & INTEGRITY VIOLATION)**  
   *Rationale:* `DeriveEncryptionKey` is implemented and unit-tested but never invoked in `beam.go`, resulting in completely unauthenticated ephemeral tunnels where any third-party DHT observer can intercept and eavesdrop on private streaming sessions.

3. **`pkg/hyperdht/rpc.go:137-138` (CRITICAL — SECURITY)**  
   *Rationale:* Decoding unvalidated 64-bit `numPeers` from connectionless UDP directly into `make([]PeerInfo, numPeers)` allows any remote attacker to crash the process instantly with a single unauthenticated UDP packet via memory exhaustion or slice panic.

4. **`pkg/hyperdrive/stage.go:126-157` & `pkg/localdrive/localdrive.go:80-82` (CRITICAL — SECURITY)**  
   *Rationale:* `ExtractDrive` is vulnerable to classic Zip Slip path traversal and arbitrary host symlink creation, while `LocalDrive` suffers from sibling directory prefix traversal (`/app/data` vs `/app/data_private`), granting attackers full filesystem escape and arbitrary file overwrite capabilities.

5. **`tests/interop/fixtures/` & companion tests (CRITICAL — PROTOCOL & INTEGRITY VIOLATION)**  
   *Rationale:* The interop test harness uses mock Node.js scripts that do not import official Holepunch npm packages, and `hypercore_interop_test.go` hardcoded incorrect message types (`0x02` instead of `0x01`) to force green tests against broken mocks, producing false-positive validation of the entire protocol stack.

---

### Systemic Patterns Observed Across Packages

#### 1. Facade Implementations and Test Self-Certification (Evasion)
Across multiple subsystems, interfaces and functions were created that mimic expected behavior on synthetic happy paths while discarding actual logic:
- `pkg/hypercore/replicator.go:153`: `_ = p.core.Tree.Verify(...)` discards Merkle verification.
- `pkg/compactenc/codec_test.go:64`: Explicitly avoids `math.MinInt64` with a code comment to prevent exposing arithmetic corruption.
- `pkg/runtime/gno/consensus.go:168`: Fakes smart contract state by saving Go caller strings instead of executing contract methods.
- `pkg/runtime/gno/host.go:25-33`: Stubs P2P host bindings with static boolean getters (`HasHyperbee() = true`).
- `pkg/mirrordrive/mirror.go:289`: `ConcurrentPool` is unit-tested in isolation but never invoked by `Mirror`, which remains single-threaded.
- `pkg/hypertracker/tracker.go:208`: Hardcodes `HolepunchSuccessPct: 100.0` while `peersTracker` is never updated.
- `pkg/udx/stream.go:71-165`: Masquerades as a reliable transport while ignoring ACKs, omitting retransmissions, and appending packets out of order.

#### 2. Wire Protocol Assumption Drift from Holepunch JS
Subsystems were implemented with ad-hoc formats rather than validating byte-for-byte wire fidelity against reference Holepunch JS specifications:
- `pkg/hyperbee`: Encodes Block 0 header and B-tree nodes with `compactenc` instead of Protocol Buffers (`protopuf`).
- `pkg/hypercore/caps.go`: Uses unkeyed BLAKE2b (`blake2b.New256(nil)`) instead of Keyed BLAKE2b (`blake2b.New256(base)`), corrupting all cryptographic namespaces.
- `pkg/secretstream/crypto.go`: Violates RFC 5869 / Noise XX by omitting $T(1)$ when deriving $T(2)$ in `hkdf2`, and encodes frame lengths in Big-Endian instead of Little-Endian.
- `pkg/protomux`: Omits wire-level channel negotiation frames and introduces redundant double length-prefixing.
- `pkg/udx`: Uses a proprietary 13-byte Big-Endian header instead of the canonical `libudx` protocol.

#### 3. Unbounded Memory and Goroutine Allocation Denial-of-Service Vectors
Network-facing packages accept untrusted input lengths and spawn unbounded goroutines without resource quotas or backpressure:
- `pkg/hyperdht`: Allocates `make([]PeerInfo, numPeers)` on untrusted UDP; spawns unbounded goroutines in `readLoop`.
- `pkg/protomux`: Allocates `make([]byte, frameLen)` on arbitrary uint64 lengths in `readLoop`.
- `pkg/udx`: Leaks half-open streams in `s.streams` on SYN floods.
- `pkg/hyperswarm` & `pkg/secretstream`: Omit socket read deadlines during handshakes, creating classic Slowloris vulnerabilities.
- `pkg/hypertracker`: Appends to `Tracker.peers` monotonically without pruning disconnected peers.

#### 4. Filesystem Boundary Escapes (Path Traversal, Zip Slip, Symlink Recursion)
Virtual and local drive implementations fail to enforce directory containment and cycle detection:
- `pkg/hyperdrive`, `pkg/localdrive`, and `pkg/mirrordrive` lack cycle detection and hop counters, crashing the process via infinite recursion stack overflows on circular symlinks.
- `pkg/hyperdrive/stage.go` extracts files and creates symlinks outside the destination root (`../../`).
- `pkg/localdrive/localdrive.go` uses `strings.HasPrefix(cleanFull, d.root)` without a trailing directory separator, permitting access to sibling folders.

#### 5. Disconnected CLI Staging and In-Memory Execution
The CLI commands give the outward appearance of functioning while failing to persist or replicate data:
- `pear release` stages files into an ephemeral in-memory drive that is destroyed on process exit.
- `pear seed` seeds an empty core with a hardcoded hash `0x55` instead of attaching the staged drive.
- `pear run` closes the Hyperswarm connection immediately without waiting for blocks to download.

---

### Style Guide & Conductor Compliance Audit

1. **Pure Go & Zero CGO (`conductor/tech-stack.md`):**  
   - Compliance: **PASS**. The codebase builds cleanly with `CGO_ENABLED=0` across all packages.
2. **Zero Third-Party CLI Frameworks (`conductor/product.md`, `tech-stack.md`):**  
   - Compliance: **PASS**. No Cobra, Pflag, or spf13 dependencies exist. The CLI is handcrafted on standard library `flag.FlagSet` and `os.Args`.
3. **Automated Formatting (`conductor/code_styleguides/go.md` Section 1):**  
   - Compliance: **FAIL**. Multiple files fail `gofmt -l`: `pkg/hyperswarm/swarm.go`, `pkg/hyperbeam/beam.go`, `pkg/hyperbeam/beam_test.go`, `pkg/runtime/gno/state.go`, `pkg/tui/widgets.go`, `pkg/tui/tui_test.go`, and `pkg/cli/commands.go`.
4. **Explicit Error Handling (`conductor/code_styleguides/go.md` Section 8):**  
   - Compliance: **FAIL**. Explicit error discarding via blank identifier was discovered in `pkg/hypercore/replicator.go:153` (`_ = p.core.Tree.Verify`) and `pkg/hyperdrive/entry.go:160-180` (swallowing decoding errors).
5. **Clean Workspace-Root Relative Paths (`conductor/rules/path_policy.md`):**  
   - Compliance: **PASS**. All reported findings and documentation adhere strictly to workspace-root relative paths (`pkg/...`, `cmd/...`, `tests/...`, `conductor/...`).

---

### Recommended Remediation Roadmap

1. **Phase 1: Integrity & Critical Security Remediation (Immediate)**
   - Restore Merkle verification in `pkg/hypercore/replicator.go` and implement genuine tree upgrade handling.
   - Wire `DeriveEncryptionKey` into `pkg/hyperbeam/beam.go` with mutual Noise PSK authentication.
   - Enforce bounds checking on `numPeers` in `pkg/hyperdht/rpc.go` and `frameLen` in `pkg/protomux/mux.go`.
   - Implement path containment and symlink hop limits (cycle detection) in `pkg/hyperdrive`, `pkg/localdrive`, and `pkg/mirrordrive`.
   - Fix ZigZag encoding in `pkg/compactenc/int.go` and add `math.MinInt64` back into test vectors.

2. **Phase 2: Wire Protocol & Holepunch JS Interoperability (High Priority)**
   - Update `pkg/secretstream/crypto.go` to conform to RFC 5869 HKDF2 chaining and Little-Endian framing.
   - Port Protocol Buffer schemas into `pkg/hyperbee` for Header Block 0 and B-Tree nodes.
   - Align `pkg/hypercore/caps.go` to use Keyed BLAKE2b for standard cryptographic namespaces.
   - Replace hand-rolled Node.js interop fixtures in `tests/interop` with authentic Holepunch npm packages (`hypercore`, `hyperbee`, `hyperdrive`, `hyperswarm`).

3. **Phase 3: Transport & Concurrency Reliability (Medium Priority)**
   - Implement genuine retransmission, sequence reassembly, and SACK flow control in `pkg/udx`.
   - Coordinate shared mutexes in `pkg/corestore/corestore.go:Session()` to eliminate concurrent map read/write fatal crashes.
   - Put `os.Stdin` into raw terminal mode in `pkg/tui/app.go` and fix input reader goroutine leaks.
   - Connect GnoVM method dispatch and persistent state storage in `pkg/runtime/gno`.

4. **Phase 4: CLI Integration & Production Hardening (Low Priority)**
   - Connect `pear release`, `pear seed`, and `pear run` to persistent storage and live swarm replicators.
   - Normalize formatting across all Go files using `gofmt -w`.
   - Eliminate hardcoded metrics in `pkg/hypertracker` and implement fixed-size ring buffers for rolling rates.
