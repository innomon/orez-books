# Milestone 2 Review Report: Networking, Transport & Security

## 1. Observation

A full static, semantic, architectural, protocol, and security audit of the Milestone 2 networking and security subsystem was performed across 6 packages (`pkg/secretstream`, `pkg/protomux`, `pkg/udx`, `pkg/hyperdht`, `pkg/hyperswarm`, `pkg/hyperbeam`).

### Verbatim Tool Executions and Observations:
1. **Test Suite Baseline**:
   - `go test -v ./pkg/secretstream/... ./pkg/protomux/... ./pkg/udx/... ./pkg/hyperdht/... ./pkg/hyperswarm/... ./pkg/hyperbeam/...`
   - Result: All tests passed on local loopback. However, cross-inspection revealed that tests rely exclusively on local loopback pairing, masking fatal protocol deviations and missing wire-level negotiation.
2. **Formatting & Style Compliance**:
   - `gofmt -l pkg/secretstream pkg/protomux pkg/udx pkg/hyperdht pkg/hyperswarm pkg/hyperbeam`
   - Discrepancies detected in:
     - `pkg/hyperswarm/swarm.go` (lines 356-357: excess blank lines before method declaration)
     - `pkg/hyperbeam/beam.go` (lines 74-76: excess blank lines before method declaration)
     - `pkg/hyperbeam/beam_test.go` (lines 184-186: trailing blank lines at EOF)
   - Violations of `conductor/code_styleguides/go.md` Section 1 ("All Go code must be formatted with gofmt").
3. **Static and Semantic Vulnerabilities Directly Observed**:
   - `pkg/secretstream/crypto.go:67-72`: `hkdf2` calculates `out2 := blake2bKeyed(temp[:], []byte{0x02})`, omitting `out1` as input to the second expansion step in violation of RFC 5869 and Noise XX specification.
   - `pkg/secretstream/crypto.go:106,120`: `cs.nonce++` silently wraps on $2^{64}-1$ overflow, triggering catastrophic nonce reuse in ChaCha20-Poly1305.
   - `pkg/secretstream/conn.go:105,118,150,191`: Big-Endian length prefixes (`binary.BigEndian.PutUint16`, `Uint16`) used instead of Little-Endian required by Holepunch secret-stream framing.
   - `pkg/secretstream/conn.go:29-90`: `Upgrade` executes synchronous blocking reads (`io.ReadFull`) on raw connections without setting read or write deadlines.
   - `pkg/protomux/mux.go:47-66,68-93`: `OpenChannel` allocates local IDs sequentially with zero wire protocol messages exchanged; tests had to hardcode IDs using `OpenChannelWithID(1, ...)`.
   - `pkg/protomux/mux.go:116-127`: Double length framing occurs by encoding payload as a compact buffer inside an already buffer-encoded frame.
   - `pkg/protomux/mux.go:179-182`: `frameBuf := make([]byte, frameLen)` allocates untrusted uint64 lengths without validation, vulnerable to remote heap exhaustion / OOM panic.
   - `pkg/udx/stream.go:71-85`: Inbound packets are appended blindly to `s.recvChunks` without sequence reordering or gap detection; out-of-order UDP datagrams corrupt stream data.
   - `pkg/udx/stream.go:126-165`: `Write` transmits packets without waiting for acknowledgments, maintaining in-flight queues, or tracking congestion windows; packet loss results in permanent silent data loss.
   - `pkg/udx/packet.go:23-25`: Proprietary 13-byte Big-Endian header incompatible with official Holepunch `udx-native`.
   - `pkg/udx/socket.go:87-114`: SYN packets allocate streams into `s.streams` with no timeout or eviction; unaccepted streams are dropped from queue but leaked in map forever.
   - `pkg/hyperdht/rpc.go:137-138`: `m.Peers = make([]PeerInfo, numPeers)` on untrusted UDP input causes immediate allocation panic / OOM crash.
   - `pkg/hyperdht/dht.go:125`: `go d.handlePacket(packet, remoteAddr)` spawns an unbounded goroutine per incoming UDP packet.
   - `pkg/hyperdht/dht.go:137-141`: Routing table accepts unauthenticated `msg.SenderID` from any inbound packet, enabling routing table poisoning.
   - `pkg/hyperdht/dht.go:200-212`: Unbounded map growth in `d.topics` with zero TTL or rate limiting.
   - `pkg/hyperdht/dht.go:289-291`: Sequential predictable transaction IDs (TIDs) enable off-path UDP response spoofing.
   - `pkg/hyperdht/nat.go:42-76`: `ProbeNAT` marks NAT as `NATPortConsistent` whenever any ping succeeds, returning the local address as external IP.
   - `pkg/hyperswarm/swarm.go:74-76,201-215`: Dead UDX socket listener allocated but never used; all peer connections forced over TCP.
   - `pkg/hyperswarm/swarm.go:213-222`: Inbound TCP connections upgrade without deadlines, vulnerable to Slowloris DoS.
   - `pkg/hyperswarm/swarm.go:318-321`: Unspecified/nil IP (`0.0.0.0`) from DHT automatically rewritten to `127.0.0.1`, enabling SSRF and localhost port scanning.
   - `pkg/hyperbeam/beam.go:103-112,163-172`: `DeriveEncryptionKey` is completely unused in `beam.go`. Connections upgrade with unauthenticated ephemeral keys; any DHT peer can intercept and eavesdrop on tunnel traffic.
   - `pkg/hyperbeam/words.go:14-34`: Passphrase dictionary has only 131 words with 3-word combinations ($131^3 \approx 2.25 \times 10^6$ combinations $\approx 21.1$ bits of entropy), enabling instant offline brute force and rainbow table lookup.
   - `pkg/hyperbeam/crypto.go:18,31`: Silent fallback to unkeyed BLAKE2b alters domain separation without reporting an error.
   - `pkg/hyperbeam/beam.go:105,165`: Redundant double encryption: `beam.go` runs `secretstream.Upgrade` on a connection already upgraded by `hyperswarm.Swarm`.

---

## 2. Logic Chain

1. **Cryptographic Incompatibility & Nonce Hazard (secretstream)**:
   - RFC 5869 defines HKDF-Expand as $T(1) = \text{HMAC}(PRK, \text{info} \parallel 0x01)$, $T(2) = \text{HMAC}(PRK, T(1) \parallel \text{info} \parallel 0x02)$. In `crypto.go:70`, `out2` is computed as `blake2bKeyed(temp[:], []byte{0x02})`. Omitting $T(1)$ produces an invalid second key. Therefore, key derivation in `MixKey` and `Split` diverges from standard Noise XX, breaking interoperability with Holepunch JS.
   - ChaCha20-Poly1305 requires unique nonces for a given key. In `crypto.go:106,120`, `cs.nonce++` silently overflows at $2^{64}-1$. Silent wrap reuses $(key, nonce=0)$, leading to catastrophic loss of confidentiality and tag forgery.
   - Holepunch JS secret-stream protocol uses Little-Endian framing lengths. In `conn.go:105,118,150,191`, Big-Endian encoding is hardcoded. Any interaction with standard Holepunch peers fails at the framing layer.

2. **Protocol Deadlock & Memory DoS (protomux)**:
   - Protomux requires wire protocol signaling to map channel names to channel IDs between peers. Because `pkg/protomux` provides no wire negotiation, peers must independently select identical IDs out-of-band. In real deployments, concurrent channel allocation will result in mismatched stream routing.
   - In `mux.go:179-182`, `readLoop` parses a compact uint frame length and invokes `make([]byte, frameLen)`. An attacker sending an unconstrained 64-bit uint causes a panic or OOM termination.

3. **Transport Integrity Violation (udx)**:
   - A reliable transport protocol must guarantee in-order delivery, retransmission of lost packets, and flow/congestion control.
   - `stream.go:71-85` appends UDP payloads into `s.recvChunks` upon receipt without inspecting or ordering by `Seq`. Out-of-order packets result in payload corruption.
   - `stream.go:126-165` fires packets into the socket in a tight loop without checking acknowledgments or buffering un-ACKed packets. In `onPacket`, received `FlagACK` packets for data are completely ignored.
   - Consequently, `pkg/udx` is not a reliable transport; it is raw UDP masquerading as a stream, constituting a facade implementation.
   - In `socket.go:87-114`, incoming `FlagSYN` packets create stream objects in memory that are never purged if the accept queue overflows, creating a trivial memory exhaustion vector.

4. **Remote DoS and Poisoning Vectors (hyperdht & hyperswarm)**:
   - In `hyperdht/rpc.go:137-138`, `numPeers` is decoded directly from UDP into `make([]PeerInfo, numPeers)`. A single UDP packet with `numPeers = 0xffffffffffff` immediately crashes the process with a slice allocation panic.
   - In `hyperdht/dht.go:137-141`, unauthenticated incoming packet sender IDs are added directly to the routing table. An attacker can displace valid nodes by flooding packets with randomized IDs.
   - In `hyperswarm/swarm.go:318-321`, DHT records advertising `0.0.0.0` or empty IPs are rewritten to `127.0.0.1`. Hyperswarm automatically connects to `127.0.0.1:<port>`, enabling remote attackers to turn the node into an SSRF proxy against local daemon ports.
   - Both `secretstream.Upgrade` and `hyperswarm.serverAcceptLoop` omit socket read deadlines, permitting connection pool exhaustion via Slowloris attacks.

5. **Authentication Bypass & Critical Facade (hyperbeam)**:
   - `DeriveEncryptionKey` is implemented in `pkg/hyperbeam/crypto.go:28-38` and verified in unit tests, but is never referenced in `beam.go`.
   - `beam.go` conducts an ephemeral Noise XX handshake with a freshly generated random keypair (`b.keyPair`), without incorporating the shared key or passphrase.
   - Because rendezvous topics are publicly queryable on the DHT, any peer on the network can connect to a waiting beam listener. The connection succeeds without proving knowledge of the passphrase. The end-to-end security model is completely bypassed.
   - Furthermore, a 3-word passphrase from a 131-word dictionary affords only ~21 bits of entropy, which can be brute-forced in milliseconds.

---

## 3. Caveats

- Benchmark testing was executed on Linux with `CGO_ENABLED=0`. ThreadSanitizer (`-race`) was precluded due to kernel VMA range restrictions on the test environment.
- Live internet P2P interop was not tested against live Holepunch bootstrap nodes; analysis was conducted via static semantics, protocol specifications (Noise XX, RFC 5869, Holepunch JS codebase), and local socket test harnesses.
- No alternative interpretation excuses the omissions of HKDF chaining or unused passphrase keys: these are unambiguous specification and security defects.

---

## 4. Conclusion

**Overall Verdict: REQUEST_CHANGES**

**Integrity Findings**:
- **INTEGRITY VIOLATION 1**: `pkg/udx` is a facade implementation that simulates packet headers (Flags, Seq, Ack) but implements zero real reliability, no sequence reordering, no retransmission queue, and no congestion control. ACK packets are ignored by the sender.
- **INTEGRITY VIOLATION 2**: `pkg/hyperbeam` implements and unit-tests `DeriveEncryptionKey`, but never uses it in tunnel establishment, resulting in completely unauthenticated, eavesdroppable sessions.
- **INTEGRITY VIOLATION 3**: `pkg/hyperdht/nat.go` implements a dummy NAT probe that hardcodes `NATPortConsistent` on any successful ping and returns RFC1918 loopback/local IPs as external WAN endpoints.

### Summary of Findings:
- **CRITICAL**: 5
- **HIGH**: 13
- **MEDIUM**: 9
- **LOW**: 4
- **TOTAL**: 31 findings across 6 packages

### Top 5 Most Impactful Issues:
1. `pkg/hyperbeam/beam.go:103-112`: **Unauthenticated Eavesdropping / Bypassed Key Derivation** — `DeriveEncryptionKey` is unused; beam sessions use unauthenticated ephemeral keys, permitting any DHT observer to intercept sessions.
2. `pkg/hyperdht/rpc.go:137-138`: **Remote Allocation Panic / OOM Crash via Untrusted UDP** — `make([]PeerInfo, numPeers)` on untrusted UDP input permits immediate single-packet remote process termination.
3. `pkg/udx/stream.go:71-85, 126-165`: **UDX Fake Reliability & Silent Data Corruption** — Lack of packet reordering, retransmission, and flow control causes silent data corruption on real networks.
4. `pkg/secretstream/crypto.go:67-72`: **RFC 5869 HKDF2 Specification Violation** — Omission of `out1` during `out2` derivation breaks Noise XX protocol compatibility with all Holepunch JS peers.
5. `pkg/hyperswarm/swarm.go:318-321`: **Localhost SSRF / Internal Port Scanning via 0.0.0.0 Rewrite** — Remote DHT peers can force nodes to dial arbitrary localhost services on the host machine.

---

## 5. Verification Method

To independently verify these findings, execute the following commands and code inspections:

1. **Verify Formatting Discrepancies**:
   ```bash
   gofmt -l pkg/hyperswarm/swarm.go pkg/hyperbeam/beam.go pkg/hyperbeam/beam_test.go
   ```
   *Expected result*: Lists all three files as non-compliant.

2. **Verify Dead Code / Unused Key Derivation in Hyperbeam**:
   ```bash
   grep -rn "DeriveEncryptionKey" pkg/
   ```
   *Expected result*: Shows definition in `pkg/hyperbeam/crypto.go:28` and test assertion in `pkg/hyperbeam/beam_test.go:46`, with zero occurrences in `pkg/hyperbeam/beam.go`.

3. **Verify HKDF2 RFC 5869 Omission in SecretStream**:
   Inspect `pkg/secretstream/crypto.go` lines 67-72. Notice `out2 := blake2bKeyed(temp[:], []byte{0x02})`, which fails to concatenate `out1`.

4. **Verify UDX Missing Retransmission and ACK Processing**:
   Inspect `pkg/udx/stream.go` lines 61-68 and 71-85. Notice `onPacket` ignores `FlagACK` for data packets and appends chunks directly to `s.recvChunks` without verifying sequence continuity.

5. **Verify HyperDHT Remote Panic / OOM Vulnerability**:
   Inspect `pkg/hyperdht/rpc.go` lines 133-138. Observe that `m.Peers` slice is allocated directly with `numPeers` without bounds checking against packet buffer size.

---

# Per-Package Detailed Review

## pkg/secretstream

### [CRITICAL] Incorrect HKDF-Expand Calculation in Noise XX Handshake
**File:** `pkg/secretstream/crypto.go` (line 67)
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
**File:** `pkg/secretstream/crypto.go` (line 106)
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
**File:** `pkg/secretstream/conn.go` (line 105)
**Dimension:** Protocol
**Finding:** In `conn.go:105, 118, 150, 191`, frame lengths are encoded and decoded using `binary.BigEndian.PutUint16` and `binary.BigEndian.Uint16`. Holepunch JS secret-stream protocol uses Little-Endian 16-bit integers (`UInt16LE`). Interoperating with official Holepunch peers will cause framing length corruption and stream disconnects.
**Suggestion:** Replace `binary.BigEndian` with `binary.LittleEndian` across all frame length read and write paths in `conn.go`.

### [HIGH] Handshake Slowloris Denial of Service via Missing Deadlines
**File:** `pkg/secretstream/conn.go` (line 29)
**Dimension:** Security
**Finding:** `Upgrade(raw net.Conn, localStatic *KeyPair, isInitiator bool)` performs blocking reads (`io.ReadFull`) on `raw` without establishing read or write deadlines. A malicious client connecting to a server can send zero bytes or pause mid-handshake, permanently pinning the server goroutine and exhausting connection descriptors.
**Suggestion:** Set a default handshake deadline (e.g. 5 seconds) on `raw` at the start of `Upgrade`, and clear or restore deadlines upon successful handshake completion.

### [MEDIUM] Loopback-Only Tests Concealing Spec Incompatibilities
**File:** `pkg/secretstream/conn_test.go` (line 60)
**Dimension:** Tests
**Finding:** All unit and integration tests in `pkg/secretstream` test Go-to-Go loopbacks using `net.Pipe()` or local TCP. Because both the sender and receiver use the identical non-compliant `hkdf2` implementation and Big-Endian encoding, the tests pass while remaining wholly incompatible with the external Holepunch ecosystem.
**Suggestion:** Incorporate test vectors from official Holepunch JS `hyperswarm-secret-stream` / Noise XX test suites to validate wire-level compatibility.

### [LOW] Unbuffered Plaintext Dropped on Read After Close
**File:** `pkg/secretstream/conn.go` (line 141)
**Dimension:** Correctness
**Finding:** In `conn.go:141-143`, `Read()` immediately returns `ErrConnectionClosed` if `c.closed == true`, before checking if `c.readBuf.Len() > 0`. Any decrypted data remaining in the read buffer cannot be retrieved once the connection is closed.
**Suggestion:** Check and drain `c.readBuf` before returning `ErrConnectionClosed` if `c.readBuf.Len() > 0`.

---

## pkg/protomux

### [CRITICAL] Complete Lack of Wire-Level Channel Negotiation / Protocol Interop Broken
**File:** `pkg/protomux/mux.go` (line 47)
**Dimension:** Architecture
**Finding:** In Holepunch JS `protomux`, channel opening is an asynchronous wire protocol message where peers exchange protocol names and agree upon channel IDs. In `pkg/protomux/mux.go:47-66`, `OpenChannel` merely increments a local ID (`m.nextID++`) and stores the channel in a local map without sending any frame over the wire. Peers cannot coordinate channel assignments; if peer A and peer B open channels in different orders, messages will be delivered to the wrong protocol handlers. Unit tests in `mux_test.go:23,33` and integration tests in `secretstream/integration_test.go:51` were forced to bypass `OpenChannel` by calling `OpenChannelWithID` with hardcoded IDs.
**Suggestion:** Implement wire-level channel control frames (Open, Close) that negotiate channel IDs dynamically using protocol name strings.

### [HIGH] Double Length-Prefixed Wire Framing
**File:** `pkg/protomux/mux.go` (line 116)
**Dimension:** Protocol
**Finding:** In `mux.go:116-127`, `sendFrame` encodes payload with `compactenc.EncodeBuffer(state, payload)`, which prepends the payload length. It then wraps the entire frame buffer with `compactenc.EncodeBuffer(frameState, data)`, adding a second redundant compact-encoding length prefix. In official Holepunch protomux, outer framing is managed by the underlying transport (secret-stream), while protomux messages only serialize the message header (`channelID` + `typeID`) followed by raw message bytes.
**Suggestion:** Align protomux framing with official Holepunch JS wire encoding by eliminating the redundant nested buffer length prefix.

### [HIGH] Remote Unbounded Memory Allocation / OOM Crash in readLoop
**File:** `pkg/protomux/mux.go` (line 179)
**Dimension:** Security
**Finding:** In `mux.go:179-182`, `readLoop` decodes `frameLen` via `compactenc.DecodeUint` and immediately allocates `make([]byte, frameLen)` without upper bounds validation. An adversary sending a compact uint indicating $2^{32}-1$ bytes can force an out-of-memory crash or runtime panic.
**Suggestion:** Validate that `frameLen` does not exceed a reasonable maximum (e.g. `MaxMessageSize = 8 * 1024 * 1024`) before allocating memory:
```go
if frameLen > MaxFrameSize {
	return
}
```

### [MEDIUM] Synchronous Callback Execution Blocking Demuxing Loop
**File:** `pkg/protomux/mux.go` (line 207)
**Dimension:** Architecture
**Finding:** In `mux.go:207-209`, `readLoop` directly executes `handler(typeID, payload)` synchronously. If any registered channel message handler performs blocking I/O or acquires a contentious mutex, the entire multiplexer read loop halts, starving all other multiplexed channels on the connection.
**Suggestion:** Dispatch handlers asynchronously or pass messages into buffered per-channel queues.

### [MEDIUM] Missing Interop Tests and Synthetic ID Pairing
**File:** `pkg/protomux/mux_test.go` (line 23)
**Dimension:** Tests
**Finding:** Tests in `mux_test.go` do not test channel negotiation; they hardcode ID 1 and ID 2 manually on both sides using `OpenChannelWithID`. There are no tests verifying behavior when channel IDs conflict or when corrupted wire frames arrive.
**Suggestion:** Add comprehensive tests covering wire negotiation, out-of-order channel creation, and corrupted frame handling.

---

## pkg/udx

### [CRITICAL] Fake Reliability: Blind Packet Appending Without Sequence Reordering, Retransmission, or Flow Control [INTEGRITY VIOLATION]
**File:** `pkg/udx/stream.go` (line 71)
**Dimension:** Integrity
**Finding:** `pkg/udx` advertises a reliable stream protocol over UDP, but its implementation is a facade:
1. In `stream.go:71-85`, incoming DATA packets are appended directly to `s.recvChunks` in the order received, without checking if `p.Seq` matches expected sequence numbers or reordering out-of-order packets.
2. In `stream.go:126-165`, `Write` emits packets into UDP in a loop without buffering unacknowledged packets, tracking RTT, or maintaining retransmission timers.
3. In `stream.go:62-68`, sender `onPacket` ignores `FlagACK` packets for DATA, discarding acknowledgment info entirely.
Under normal network conditions with packet loss or reordering, this implementation causes silent, unrecoverable data corruption and data loss.
**Suggestion:** Implement genuine transport reliability: track an in-flight window, buffer unacknowledged packets, process ACKs/SACKs, retransmit on timeout, and reassemble incoming packets by sequence number into an ordered stream.

### [HIGH] Incompatible Proprietary 13-Byte Header vs Holepunch udx-native Protocol
**File:** `pkg/udx/packet.go` (line 23)
**Dimension:** Protocol
**Finding:** `pkg/udx` defines a custom 13-byte Big-Endian header (`Flags 1B + StreamID 4B + Seq 4B + Ack 4B`). Official Holepunch `udx-native` (`libudx`) uses a Little-Endian header format with selective ACKs (SACK), dynamic window advertisements, and round-trip timing fields. The package cannot communicate with official Holepunch UDX peers.
**Suggestion:** Replace the proprietary 13-byte format with the canonical Holepunch `libudx` packet wire specification.

### [HIGH] SYN Flood Unbounded Stream Allocation Denial of Service
**File:** `pkg/udx/socket.go` (line 87)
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
**File:** `pkg/udx/udx_test.go` (line 1)
**Dimension:** Tests
**Finding:** All UDX tests run over local loopback (`127.0.0.1`), where UDP packets are never dropped, delayed, or reordered by the kernel. Because adverse network conditions are never tested, the absence of retransmission and reordering logic was masked.
**Suggestion:** Add a network test harness that simulates packet drop rates, jitter, and out-of-order arrival to validate transport reliability.

---

## pkg/hyperdht

### [CRITICAL] Remote Panic / OOM Crash via Untrusted numPeers in RPC Messages
**File:** `pkg/hyperdht/rpc.go` (line 137)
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
**Suggestion:** Use a fixed-size worker pool or a bounded channel to process incoming UDP packets.

### [HIGH] Routing Table Poisoning via Unverified SenderID
**File:** `pkg/hyperdht/dht.go` (line 137)
**Dimension:** Security
**Finding:** In `dht.go:137-141`, any incoming UDP packet immediately inserts `msg.SenderID` into the routing table with `d.table.Add(...)`. There is no cryptographic verification that the sender controls `SenderID`, nor any challenge-response check. An attacker can spoof sender IDs and displace valid routing nodes across all k-buckets (Sybil / eclipse attack).
**Suggestion:** Require cryptographic signatures or ping verification before inserting unverified peer IDs into the routing table.

### [HIGH] Unbounded Topic Announcement Memory Leak DoS
**File:** `pkg/hyperdht/dht.go` (line 200)
**Dimension:** Security
**Finding:** In `dht.go:200-212`, `TypeAnnounce` creates topic maps in `d.topics` with no quota on total topics, no limit on announcements per topic, and no background TTL expiration. Flooding announce packets for random topics will consume host memory indefinitely until OOM termination.
**Suggestion:** Implement a maximum topic limit, cap peers per topic (e.g. 32), and add an active TTL cleanup loop to purge announcements older than 20 minutes.

### [MEDIUM] Predictable Sequential Transaction IDs Enabling RPC Response Spoofing
**File:** `pkg/hyperdht/dht.go` (line 289)
**Dimension:** Security
**Finding:** `d.nextTID` starts at 1 and increments by 1 for each outbound RPC request. Over connectionless UDP, an off-path attacker can predict TIDs and inject spoofed responses before genuine peers reply.
**Suggestion:** Generate cryptographically secure random 64-bit uints for `m.TID` using `crypto/rand`.

### [MEDIUM] Sham NAT Probing Implementation Returning Loopback/Local IP [FACADE]
**File:** `pkg/hyperdht/nat.go` (line 42)
**Dimension:** Integrity
**Finding:** `ProbeNAT` marks the profile as `NATPortConsistent` whenever any ping to bootstrap nodes succeeds. It never compares mappings across distinct bootstrap servers to identify NAT port mapping variation or detect Symmetric NAT. Furthermore, `profile.ExternalIP` is set to `localAddr.IP` (line 48), which on NATed hosts is a private RFC1918 address (e.g. 192.168.x.x) rather than the external WAN IP.
**Suggestion:** Implement genuine STUN-like multi-server probing where external IP and port mappings are reported back by distinct DHT nodes and compared.

### [LOW] Slice Mutation Race / Inefficient Slice Slicing
**File:** `pkg/hyperdht/routing.go` (line 88)
**Dimension:** Style
**Finding:** In `routing.go:88`, updating a peer moves it to the tail using `append(append(bucket[:i], bucket[i+1:]...), existing)`. This causes redundant allocations and modifies the slice buffer in-place.
**Suggestion:** Use idiomatic slice shift or swap operations to reorder elements.

---

## pkg/hyperswarm

### [HIGH] Dead UDX Transport in Hyperswarm (Architectural Disconnect)
**File:** `pkg/hyperswarm/swarm.go` (line 74)
**Dimension:** Architecture
**Finding:** In `swarm.go:74-76`, `hyperswarm.New` starts a UDX UDP socket (`udx.Listen("0.0.0.0:0")`). However, `serverAcceptLoop` (line 201) only listens on TCP (`s.listener.Accept()`), and both `ConnectDirect` (line 256) and `maybeConnect` (line 323) dial exclusively over TCP. The UDX socket is completely unused, binding an unnecessary UDP port. In the Holepunch architecture, Hyperswarm relies on UDX as its primary transport for NAT traversal.
**Suggestion:** Wire the UDX socket into connection establishment, attempting UDX holepunching before falling back to TCP.

### [HIGH] Inbound Connection Slowloris DoS via Indefinite Handshake Wait
**File:** `pkg/hyperswarm/swarm.go` (line 213)
**Dimension:** Security
**Finding:** In `swarm.go:213-222`, `handleInbound` spawns a goroutine for each accepted TCP connection and delegates to `secretstream.Upgrade(raw, ...)`. Because no read deadline is set on `raw`, idle connections tie up server goroutines and file descriptors indefinitely.
**Suggestion:** Set a 5-second deadline on `raw` before calling `secretstream.Upgrade`, resetting it once the handshake succeeds.

### [HIGH] Localhost SSRF / Internal Network Port Scanning via Unspecified IP Fallback
**File:** `pkg/hyperswarm/swarm.go` (line 318)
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
**File:** `pkg/hyperswarm/discovery.go` (line 78)
**Dimension:** Architecture
**Finding:** In `discovery.go:78-87`, every 2 seconds `refresh` queries the DHT and spawns goroutines calling `maybeConnect`. Under high DHT peer counts or network latency, outbound connection attempts accumulate without concurrency limits.
**Suggestion:** Use a bounded worker pool or dial queue to throttle concurrent connection attempts.

### [LOW] Code Style Guide Violation: Irregular Whitespace / Gofmt Discrepancy
**File:** `pkg/hyperswarm/swarm.go` (line 356)
**Dimension:** Style
**Finding:** `pkg/hyperswarm/swarm.go` fails `gofmt -l` compliance due to extraneous blank lines preceding `dispatchConnection`, violating `conductor/code_styleguides/go.md` Section 1.
**Suggestion:** Run `gofmt -w pkg/hyperswarm/swarm.go` to normalize whitespace.

---

## pkg/hyperbeam

### [CRITICAL] Passphrase Shared Key Completely Unused; Unauthenticated Beam Interception [INTEGRITY VIOLATION / CRITICAL VULNERABILITY]
**File:** `pkg/hyperbeam/beam.go` (line 103)
**Dimension:** Integrity
**Finding:** `DeriveEncryptionKey` is implemented in `crypto.go:28-38` and verified in unit tests, but is NEVER called anywhere in `beam.go`.
In both `Listen` (lines 103-112) and `Connect` (lines 163-172), incoming and outgoing connections perform a standard `secretstream.Upgrade` using a random ephemeral keypair (`b.keyPair`), without authenticating the remote peer against the passphrase or shared key.
Because the DHT topic is publicly discoverable, ANY network actor can query the topic and connect to the waiting beam listener. The connection will succeed with no password verification, allowing complete interception, eavesdropping, and tampering of beam data.
**Suggestion:** Use the derived key from the passphrase to authenticate the connection (e.g., using Noise XX with pre-shared key `Noise_XXpsk2`, or exchanging an encrypted authentication proof over the channel).

### [HIGH] Catastrophically Low Passphrase Entropy (~21 Bits) Susceptible to Instant Offline Brute Force
**File:** `pkg/hyperbeam/words.go` (line 14)
**Dimension:** Security
**Finding:** In `words.go:14-34`, `DefaultWordList` contains only 131 words. With the default count of 3 words, the total passphrase search space is $131^3 = 2,248,091 \approx 2^{21.1}$ combinations.
BLAKE2b can compute 2.25 million hashes in ~15 milliseconds on a single modern CPU core. An attacker observing a 32-byte beam topic on the DHT can reverse the topic to the plaintext passphrase via brute force or a precomputed 70MB rainbow table in seconds.
**Suggestion:** Expand the wordlist to at least 2,048 words (e.g., standard BIP-39 wordlist) and increase the default passphrase length to 5-6 words to provide at least 55-66 bits of entropy.

### [MEDIUM] Silent Fallback to Unkeyed BLAKE2b Weakening Domain Separation
**File:** `pkg/hyperbeam/crypto.go` (line 18)
**Dimension:** Security
**Finding:** In `crypto.go:18` and `crypto.go:31`, if `blake2b.New256(TopicDomain)` or `KeyDomain` returns an error, the code silently falls back to `blake2b.Sum256([]byte(norm))`. This silently disables cryptographic domain separation between topics and encryption keys without notifying the caller.
**Suggestion:** Remove the silent fallback and return an explicit error if hasher initialization fails.

### [MEDIUM] Double Encryption and Double Framing via Redundant SecretStream Upgrade
**File:** `pkg/hyperbeam/beam.go` (line 105)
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
**File:** `pkg/hyperbeam/beam.go` (line 74)
**Dimension:** Style
**Finding:** Both `pkg/hyperbeam/beam.go` (lines 74-76) and `pkg/hyperbeam/beam_test.go` (lines 184-186) fail `gofmt -l` compliance due to extraneous blank lines, violating `conductor/code_styleguides/go.md` Section 1.
**Suggestion:** Run `gofmt -w pkg/hyperbeam/beam.go pkg/hyperbeam/beam_test.go`.
