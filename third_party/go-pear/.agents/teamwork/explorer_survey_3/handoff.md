# Survey Report: Security-Critical Packages, Key Material Handling, and Subsystems Inventory

**Author:** Survey Explorer 3  
**Date:** 2026-09-28T06:30:00Z  
**Target:** `go-pear` pure Go Pear Protocol Stack and CLI Runtime  
**Report Location:** `/.agents/teamwork/explorer_survey_3/handoff.md`  

---

## 1. Observation

Direct code inspections, line references, and test executions across all 15 assigned subsystems are detailed below.

### 1.1 Test Suite Baseline
Execution of `go test ./pkg/corestore ./pkg/hypercore ./pkg/hyperbeam ./pkg/secretstream ./pkg/udx ./pkg/hyperdht ./pkg/hyperswarm ./pkg/hyperdrive ./pkg/localdrive ./pkg/mirrordrive ./pkg/autobase ./pkg/hypertracker ./pkg/policy ./pkg/tui ./pkg/runtime/gno ./cmd/pear`:
- All existing package unit tests pass (`ok`, exit code 0).
- `cmd/pear` has no test files (`? go-pear/cmd/pear [no test files]`).
- Existing unit tests test happy paths in isolated synthetic memory configurations, masking protocol vulnerabilities, resource exhaustion vectors, and unhandled edge cases.

---

### 1.2 Cryptographic Key Material Handling

#### A. `pkg/corestore/crypto.go`
- **File & Lines:** `/pkg/corestore/crypto.go:13-17`, `21-41`
- **Code:**
  ```go
  func CreateKeyPair(primaryKey [32]byte, namespace []byte, name string) (*hypercore.KeyPair, error) {
      h, err := blake2b.New256(primaryKey[:])
      if err != nil {
          return nil, err
      }
      if len(namespace) > 0 {
          h.Write(namespace)
      }
      h.Write([]byte(name))

      seed := h.Sum(nil)
      privKey := ed25519.NewKeyFromSeed(seed)
      pubKey := privKey.Public().(ed25519.PublicKey)
      ...
  ```
- **Observations:**
  1. **Missing Memory Zeroization / Wiping:** `primaryKey` (32 bytes), intermediate `seed` (32 bytes), and `privKey` (64 bytes) reside in memory and are never zeroized or wiped upon completion or error. No `memguard` or `clear(seed)` pattern is used.
  2. **Ambiguous Key Derivation Separator (Canonicalization / Collision Risk):** `namespace` and `name` are sequentially appended without length prefixing or separator bytes (`h.Write(namespace)` followed by `h.Write([]byte(name))`). If `namespace = "ab"` and `name = "cd"`, the hasher digests `"abcd"`, identical to `namespace = "a"` and `name = "bcd"`.

#### B. `pkg/hypercore/caps.go`
- **File & Lines:** `/pkg/hypercore/caps.go:29-42`, `46-58`
- **Code:**
  ```go
  func Namespace(name string, count int) [][32]byte {
      hBase, _ := blake2b.New256(nil)
      hBase.Write([]byte(name))
      base := hBase.Sum(nil)

      res := make([][32]byte, count)
      for i := 0; i < count; i++ {
          h, _ := blake2b.New256(nil)
          h.Write(base)
          h.Write([]byte{byte(i)})
          copy(res[i][:], h.Sum(nil))
      }
      return res
  }
  ```
  And in `/pkg/hypercore/replicator.go:88-91`:
  ```go
  expectedCap := ReplicateCapability(!p.isInitiator, p.core.Key, p.handshakeHash)
  if hs.Capability != expectedCap {
      return ErrCapabilityMismatch
  }
  ```
- **Observations:**
  1. **Namespace Integer Truncation:** In `Namespace(name, count)`, the loop index `i` is cast to `byte(i)`. If `count > 256`, `byte(i)` wraps around (e.g. `byte(256) == 0`), producing duplicate namespace keys.
  2. **Timing Attack on Replication Capability Verification:** In `/pkg/hypercore/replicator.go:89`, the peer's provided capability is evaluated against `expectedCap` using Go's value inequality operator `!=`. This comparison is not constant-time (`crypto/subtle.ConstantTimeCompare`), leaking timing information over the wire.

#### C. `pkg/hyperbeam/crypto.go`
- **File & Lines:** `/pkg/hyperbeam/crypto.go:14-25`, `28-38`
- **Code:**
  ```go
  func DeriveTopic(passphrase string) [32]byte {
      norm := NormalizePassphrase(passphrase)
      h, err := blake2b.New256(TopicDomain)
      if err != nil {
          // Fallback to unkeyed hash in the impossible case of initialization failure
          return blake2b.Sum256([]byte(norm))
      }
      h.Write([]byte(norm))
      var topic [32]byte
      copy(topic[:], h.Sum(nil))
      return topic
  }

  func DeriveEncryptionKey(passphrase string) [32]byte {
      norm := NormalizePassphrase(passphrase)
      h, err := blake2b.New256(KeyDomain)
      if err != nil {
          return blake2b.Sum256([]byte(norm))
      }
      h.Write([]byte(norm))
      var key [32]byte
      copy(key[:], h.Sum(nil))
      return key
  }
  ```
- **Observations:**
  1. **Silent Fallback to Unkeyed Hashing:** If `blake2b.New256` encounters an error, the code silently falls back to an unkeyed `blake2b.Sum256`. An unkeyed hash produces an entirely different and unnamespaced topic/key.
  2. **Low-Entropy Key Derivation:** Word passphrases (`/pkg/hyperbeam/words.go:14-34`, 131 words, default 3 words) carry only ~21 bits of entropy. A single unsalted/un-stretched BLAKE2b hash allows trivial offline brute-force cracking (< 2 million hashes).
  3. **Completely Unused `DeriveEncryptionKey` (CRITICAL Flaw):** Searching the entire codebase reveals `DeriveEncryptionKey` is tested in `/pkg/hyperbeam/beam_test.go:46` but **never called anywhere in `pkg/hyperbeam/beam.go`**.

---

### 1.3 Network-Facing Attack Surfaces

#### A. `pkg/secretstream`
- **File & Lines:** `/pkg/secretstream/crypto.go:41-50`, `93-97`, `106`, `120`; `/pkg/secretstream/conn.go:29-90`, `145-166`
- **Observations:**
  1. **Handshake Slowloris / Indefinite Thread Blocking DoS:**
     In `/pkg/secretstream/conn.go:29-90` (`Upgrade`), frames are read via `readHandshakeFrame(raw)` (`io.ReadFull(r, lenBuf[:])` and `io.ReadFull(r, buf)`). No read or write deadlines are ever set on `raw`. Any remote peer connecting to TCP or UDX and pausing mid-handshake freezes the servicing goroutine forever.
  2. **Lack of Nonce Overflow Guard:**
     In `/pkg/secretstream/crypto.go:106` and `120`, `cs.nonce++` runs after every frame. If `cs.nonce` overflows `uint64` (after $2^{64}-1$ frames), it silently wraps to `0`, violating AEAD nonce uniqueness and allowing plaintext recovery and key forgery in ChaCha20-Poly1305.
  3. **Ephemeral Private Key Retained in Heap:**
     In `/pkg/secretstream/crypto.go:41-50` (`GenerateKeyPair`), private Curve25519 scalars are heap-allocated into `KeyPair{Private: priv}` and never cleared after handshake finalization.

#### B. `pkg/udx`
- **File & Lines:** `/pkg/udx/socket.go:87-114`; `/pkg/udx/stream.go:71-85`, `140-165`
- **Observations:**
  1. **Unauthenticated UDP SYN Flood / Unbounded Memory DoS:**
     In `/pkg/udx/socket.go:87-114` (`handlePacket`), every received datagram with `FlagSYN` allocates a new `Stream` and inserts it into `s.streams[localID]`. `acceptQueue` has a buffer of only 64 (`make(chan *Stream, 64)`). If `acceptQueue` is full, incoming streams are discarded from the queue but **permanently retained in `s.streams`**. There is no timeout, garbage collection, or IP rate-limiting, allowing remote attackers to exhaust memory with spoofed UDP SYN packets.
  2. **Missing Packet Reordering & Deduplication (Corruption Hazard):**
     In `/pkg/udx/stream.go:71-85` (`onPacket`), upon receiving `FlagDATA`, the payload is unconditionally appended:
     ```go
     payloadCopy := append([]byte(nil), p.Payload...)
     s.recvChunks = append(s.recvChunks, payloadCopy)
     s.recvSeq = p.Seq
     s.cond.Broadcast()
     ```
     Out-of-order UDP datagrams are stored in the order received, and retransmitted duplicate datagrams are appended duplicate times, corrupting the byte stream.
  3. **Missing Congestion Control, Sliding Window & ACK Verification on `Write`:**
     In `/pkg/udx/stream.go:140-165` (`Write`), packets are emitted sequentially into UDP via `s.socket.sendPacket(p, remoteAddr)` without waiting for ACKs or tracking an in-flight congestion window. Any packet dropped by network routing is permanently lost.
  4. **Unbounded Receive Buffer Memory Allocation:**
     `s.recvChunks` in `/pkg/udx/stream.go` has no upper byte cap or backpressure signaling. An external peer can flood DATA packets until the host runs out of memory.

#### C. `pkg/hyperdht`
- **File & Lines:** `/pkg/hyperdht/rpc.go:137-138`; `/pkg/hyperdht/dht.go:111-127`, `137-141`, `200-213`, `289-291`; `/pkg/hyperdht/nat.go:61-75`
- **Observations:**
  1. **Remote Memory Allocation Panic / DoS via `numPeers`:**
     In `/pkg/hyperdht/rpc.go:137-138` (`DecodeRPCMessage`):
     ```go
     numPeers, err := compactenc.DecodeUint(s)
     ...
     m.Peers = make([]PeerInfo, numPeers)
     ```
     `numPeers` is read directly from untrusted incoming UDP datagrams. A malicious peer sending a compact-encoded `uint` value such as `100_000_000` triggers an immediate multi-gigabyte allocation or causes the Go runtime to panic (`runtime: out of memory`). The length is not checked against the actual remaining buffer size.
  2. **Unbounded Goroutine Spawn per Datagram:**
     In `/pkg/hyperdht/dht.go:125` (`readLoop`):
     ```go
     go d.handlePacket(packet, remoteAddr)
     ```
     Every incoming UDP packet triggers a new goroutine without worker pools, semaphore throttling, or rate limits.
  3. **Routing Table Poisoning & Sybil Attacks:**
     In `/pkg/hyperdht/dht.go:137-141`:
     ```go
     d.table.Add(&PeerEndpoint{
         ID: msg.SenderID,
         Addr: remoteAddr,
         LastSeen: time.Now(),
     })
     ```
     The routing table unconditionally adds any sender ID from any inbound UDP message without challenge-response ping verification or cryptographic node ID signatures.
  4. **Unbounded Topic Storage / Memory Exhaustion:**
     In `/pkg/hyperdht/dht.go:200-213` (`TypeAnnounce`), announce records are stored in `d.topics[msg.Target][msg.SenderID]`. There is no limit on total topics, no limit on announcements per topic, no expiration TTL, and no garbage collection routine.
  5. **Predictable Sequential Transaction IDs (TID):**
     In `/pkg/hyperdht/dht.go:289-291`, `d.nextTID` increments sequentially from 1. Off-path UDP spoofing can easily forge RPC response messages with matching TIDs.
  6. **Mock NAT Probing:**
     In `/pkg/hyperdht/nat.go:61-75` (`ProbeNAT`), `d.Ping` responses only return `SenderID`, never the observed external IP or port. `ProbeNAT` hardcodes `profile.Type = NATPortConsistent` whenever pings succeed.

#### D. `pkg/hyperswarm`
- **File & Lines:** `/pkg/hyperswarm/swarm.go:74-80`, `201-222`, `318-321`
- **Observations:**
  1. **TCP Accept Handshake Slowloris:**
     In `/pkg/hyperswarm/swarm.go:213-222`, `serverAcceptLoop` accepts inbound TCP connections and runs `go s.handleInbound(rawConn)`. `handleInbound` calls `secretstream.Upgrade(raw, ...)` with no deadline. An attacker establishing numerous idle TCP connections exhausts server socket descriptors and worker memory.
  2. **SSRF / Localhost Scanning via Unspecified IP Fallback:**
     In `/pkg/hyperswarm/swarm.go:318-321` (`maybeConnect`):
     ```go
     ipStr := peer.Addr.IP.String()
     if peer.Addr.IP == nil || peer.Addr.IP.IsUnspecified() {
         ipStr = "127.0.0.1"
     }
     ```
     If a malicious peer on the DHT announces `0.0.0.0`, the local node dials `127.0.0.1` at the peer's specified port, turning peer discovery into a local network port prober.
  3. **UDX Integration Dead Code:**
     In `/pkg/hyperswarm/swarm.go:75`, `udxSock, _ := udx.Listen("0.0.0.0:0")` is created, but Hyperswarm connects and listens solely via standard `net.Listen("tcp", ...)` and `net.DialTimeout("tcp", ...)`. UDX is never used for peer transport.

#### E. `pkg/hyperbeam`
- **File & Lines:** `/pkg/hyperbeam/beam.go:54-64`, `103-112`, `163-172`
- **Observations:**
  1. **Unauthenticated Peer Connection (CRITICAL Security Vulnerability):**
     In `/pkg/hyperbeam/beam.go`:
     - `Beam.New` creates a random Curve25519 static keypair `secretstream.GenerateKeyPair()`.
     - In `Beam.Listen` (line 105) and `Beam.Connect` (line 165), connections are upgraded via `secretstream.Upgrade(rawConn, b.keyPair, ...)`.
     - **Neither side verifies `RemotePublicKey()` against the shared passphrase or derived key!**
     - Because `DeriveTopic(norm)` derives a publicly discoverable DHT topic, **anyone observing or guessing the topic can connect to the listener**. The listener immediately accepts the connection, and all piped plaintext data is delivered to the unauthorized third party!

---

### 1.4 Subsystems Inventory

#### A. `pkg/hyperdrive`
- **File & Lines:** `/pkg/hyperdrive/drive.go:260-263`; `/pkg/hyperdrive/stage.go:126-157`
- **Observations:**
  1. **Unbounded Recursive Symlink Resolution (Stack Overflow Denial of Service):**
     In `/pkg/hyperdrive/drive.go:260-263` (`Get`):
     ```go
     if entry.LinkName != "" {
         return d.Get(entry.LinkName)
     }
     ```
     There is no cycle detection or maximum depth limit. Circular symlinks (`a -> b` and `b -> a`, or self-referential `a -> a`) trigger infinite recursion, crashing the process with `fatal error: stack overflow`.
  2. **Arbitrary File Overwrite / Path Traversal (Zip Slip) in `ExtractDrive`:**
     In `/pkg/hyperdrive/stage.go:126-157` (`ExtractDrive`):
     ```go
     relPath := strings.TrimPrefix(entry.Path, "/")
     targetPath := filepath.Join(cleanDest, filepath.FromSlash(relPath))
     ...
     os.WriteFile(targetPath, data, perm)
     ```
     `entry.Path` values containing relative directory traversals (such as `/../../etc/cron.d/evil`) traverse outside `cleanDest`. No check `strings.HasPrefix(targetPath, cleanDest + string(filepath.Separator))` exists. Furthermore, `os.Symlink(entry.LinkName, targetPath)` unpacks arbitrary symlink targets without validation.

#### B. `pkg/localdrive`
- **File & Lines:** `/pkg/localdrive/localdrive.go:80-82`, `147-150`, `234-237`
- **Observations:**
  1. **Flawed Path Traversal Check (Common Prefix Bypass):**
     In `/pkg/localdrive/localdrive.go:80-82` (`resolveDiskPath`):
     ```go
     if !strings.HasPrefix(cleanFull, d.root) {
         return "", ErrPathEscapesRoot
     }
     ```
     If `d.root` is `/app/data`, paths resolving to `/app/data_private/secret.txt` satisfy `strings.HasPrefix`, escaping the directory boundary into sibling directories.
  2. **Unchecked Host Symlinks:**
     In `/pkg/localdrive/localdrive.go:234-237` (`Symlink`), `os.Symlink(targetPath, diskLink)` allows creating arbitrary symlinks pointing anywhere on the host filesystem (e.g. `/etc/passwd`).

#### C. `pkg/mirrordrive`
- **File & Lines:** `/pkg/mirrordrive/mirror.go:94-114`, `189-198`
- **Observations:**
  1. **Symlink Flattening & Cycle Panics:** `mirrordrive.Mirror` converts symlink entries into regular files by calling `src.Get(item.Path)`. If `src` contains a cyclic symlink, `src.Get` triggers a stack overflow crash during the mirror operation.
  2. **Heuristic Diff without Cryptographic Content Integrity:** In line 189, diff decisions rely solely on size, mtime, and executable flag.

#### D. `pkg/autobase`
- **File & Lines:** `/pkg/autobase/autobase.go:93-112`; `/pkg/autobase/causal.go:103-114`
- **Observations:**
  1. **Quadratic History Rescan on `Linearize()`:**
     In `/pkg/autobase/autobase.go:93-112` (`Linearize`), every invocation iterates over all writers and reads every block from index 0 to `lenW - 1`, sorting the entire slice with `sort.SliceStable`. There are no checkpoints, DAG frontiers, or incremental linearizations.
  2. **Unvalidated Slice Allocation in `DecodeCausalNode`:**
     In `/pkg/autobase/causal.go:103`, `clock := make(ClockVector, clockLen)` uses untrusted decoded `clockLen` without verifying remaining buffer size.

#### E. `pkg/hypertracker`
- **File & Lines:** `/pkg/hypertracker/rolling.go:34-40`, `55-79`
- **Observations:**
  1. **High Allocation Churn:** `RollingRate.Add` appends to `r.samples` and re-slices. Under high-throughput packet arrival rates, this produces heavy GC pressure compared to a fixed circular ring buffer.

#### F. `pkg/policy`
- **File & Lines:** `/pkg/policy/policy.go:71-87`; `/pkg/policy/config.go:117-122`
- **Observations:**
  1. Clean, thread-safe implementation with `sync.RWMutex`.
  2. Whitelist takes precedence over blacklist when a key appears in both.
  3. Gating is applied in `Hyperswarm` and `Corestore`, but DHT topic announcements have no policy checks.

#### G. `pkg/tui`
- **File & Lines:** `/pkg/tui/app.go:116-126`; `/pkg/tui/terminal.go:1-145`
- **Observations:**
  1. **Goroutine Leak on Exit:** In `App.Run`, the background goroutine reading `eventReader.ReadEvent()` blocks on `os.Stdin` and is never terminated when `Run()` exits.
  2. **Missing Terminal Raw Mode:** `tui` does not place the terminal into raw mode (`golang.org/x/term.MakeRaw`), meaning keystrokes remain line-buffered by the OS terminal driver until Enter is pressed.

#### H. `pkg/runtime/gno`
- **File & Lines:** `/pkg/runtime/gno/vm.go:59-99`; `/pkg/runtime/gno/consensus.go:153-181`
- **Observations:**
  1. **Ephemeral Execution Store / Discarded State:**
     In `VM.RunScript`, `_, gnoStore := test.ProdStore("", output, nil)` is created afresh on every run and discarded on completion. Variables mutated in GnoVM are never written to `StateStore`.
  2. **Mock Contract Method Invocation:**
     In `/pkg/runtime/gno/consensus.go:153`, `Call` executes the entire script from the top (`RunScript`) instead of dispatching to `tx.Method(tx.Args)`. It writes a mock string (`caller=...;args=...`) to `StateStore`.

#### I. `cmd/pear` and `pkg/cli`
- **File & Lines:** `/cmd/pear/main.go:1-22`; `/pkg/cli/commands.go:300-337`, `415-427`, `548-562`
- **Observations:**
  1. **Compliance with User Rule:** No `spf13/cobra` or `pflag` is imported; command routing is cleanly handcrafted using `flag.FlagSet` and `os.Args`.
  2. **Ephemeral `pear release`:** `ReleaseCmd.Run` stages into an in-memory `hyperdrive.NewDrive()` and exits immediately, destroying all data and keys upon process termination.
  3. **Broken `pear seed` Replicator:** In `SeedCmd.Run`, line 417 hardcodes a dummy handshake hash `var handshakeHash [32]byte; handshakeHash[0] = 0x55`, and line 416 creates an empty `core := hypercore.New(kp, nil)` with 0 blocks rather than attaching the staged drive's metadata/content cores.
  4. **Non-Functional `pear run pear://<key>`:** In `RunCmd.Run`, running a remote `pear://` link dials the DHT discovery topic, flushes, closes the swarm immediately, and queries candidate entrypoints on an empty local drive without replicating any blocks.

---

## 2. Logic Chain

1. **Premise 1 (Cryptographic Key Lifecycle):**
   Secure key handling requires constant-time comparison of authenticators, complete sanitization (zeroization) of secret keys upon disposal, domain separation without concatenation ambiguities, and cryptographically sound key derivation.
   - *Evidence:* `/pkg/corestore/crypto.go:21` omits separators in `namespace || name`; `/pkg/hypercore/replicator.go:89` compares capabilities with non-constant-time `!=`; `/pkg/hyperbeam/crypto.go:28` uses BLAKE2b over 3-word passphrases with no salt or memory-hardness; `/pkg/secretstream/crypto.go:41` does not zero Curve25519 private keys.
   - *Inference:* These practices expose the system to derivation collisions, side-channel timing leaks, rapid passphrase brute-forcing, and heap-inspection attacks.

2. **Premise 2 (Network Boundary Resilience):**
   Public P2P networks (UDP and TCP) must enforce strict input bounds, timeouts, flow control, and authentication before committing heap allocations or goroutine lifecycles.
   - *Evidence:* `/pkg/hyperdht/rpc.go:137` allocates `make([]PeerInfo, numPeers)` on untrusted UDP numbers; `/pkg/hyperdht/dht.go:125` spawns unbounded goroutines; `/pkg/secretstream/conn.go:29` blocks indefinitely on incomplete handshakes; `/pkg/udx/socket.go:87` retains unacknowledged SYN streams indefinitely.
   - *Inference:* Any unauthenticated external entity on the internet can cause out-of-memory crashes, thread starvation, and complete denial of service across DHT, UDX, and Hyperswarm nodes.

3. **Premise 3 (Hyperbeam End-to-End Security Failure):**
   Hyperbeam's purpose is to establish an authenticated, encrypted 1-to-1 streaming tunnel between two peers sharing a secret passphrase.
   - *Evidence:* `/pkg/hyperbeam/beam.go:105` and `165` execute standard `secretstream.Upgrade` with ephemeral random keypairs, while `DeriveEncryptionKey` is never invoked in `beam.go`.
   - *Inference:* The connection is encrypted on the wire, but **unauthenticated**. Any DHT node observing the announced topic can connect to the listener and capture the data stream.

4. **Premise 4 (Filesystem & Path Traversal Boundaries):**
   Virtual filesystems that bridge remote datasets to local disks must strictly confine all write and symlink operations to designated parent directories.
   - *Evidence:* `/pkg/hyperdrive/stage.go:127` uses `filepath.Join` on path strings with only leading slash stripped, ignoring relative traversal elements (`../`); `/pkg/localdrive/localdrive.go:80` uses `strings.HasPrefix(cleanFull, d.root)` without checking for trailing path separators; `/pkg/hyperdrive/drive.go:260` resolves symlinks recursively without cycle tracking.
   - *Inference:* Malicious Hyperdrive archives can overwrite arbitrary files on disk (Zip Slip), escape local drive roots into sibling directories, and cause unrecoverable stack overflow panics.

5. **Premise 5 (CLI & Subsystem Integration Fidelity):**
   The CLI layer claims to provide functional P2P distribution commands (`release`, `seed`, `run`), but relies on disconnected in-memory mocks.
   - *Evidence:* `/pkg/cli/commands.go:301` (`release`) discards drives on exit; line 416 (`seed`) serves an empty 0-block core with hardcoded dummy hash `0x55`; line 548 (`run`) never replicates remote blocks from the swarm; `/pkg/runtime/gno/consensus.go:153` runs contracts in throwaway test stores.
   - *Inference:* The CLI commands present a functional interface in unit tests and help messages, but are completely decoupled from actual network synchronization and state persistence.

---

## 3. Caveats

1. **Network Environment Scope:** Local loopback testing succeeded for all unit tests because test harnesses do not inject packet drops, out-of-order delivery, or hostile Slowloris connections.
2. **GnoVM Host Bridge Integration:** GnoVM execution relies on `github.com/gnolang/gno/gnovm`. The evaluation focused on `go-pear`'s integration harness (`pkg/runtime/gno`), not the internal bytecode interpreter of GnoVM itself.
3. **No Dynamic Exploit Weaponization:** Consistent with read-only investigation rules, no weaponized exploit payloads were written to disk or executed against live targets.

---

## 4. Conclusion

The survey identifies serious architectural disconnects, critical security vulnerabilities, and DoS vectors across `go-pear`. The table below summarizes the findings by severity:

| Severity | Package | File & Line | Summary Description |
|---|---|---|---|
| **CRITICAL** | `pkg/hyperbeam` | `/pkg/hyperbeam/beam.go:105, 165` | **Unauthenticated Tunnel:** `DeriveEncryptionKey` is completely unused; any DHT peer can intercept/eavesdrop on beam connections. |
| **CRITICAL** | `pkg/hyperdrive` | `/pkg/hyperdrive/stage.go:127-157` | **Path Traversal (Zip Slip):** `ExtractDrive` writes files outside destination root using `entry.Path` with `../`. |
| **HIGH** | `pkg/hyperdht` | `/pkg/hyperdht/rpc.go:137-138` | **Remote UDP OOM / Panic DoS:** `make([]PeerInfo, numPeers)` allocates untrusted array size on inbound UDP packet. |
| **HIGH** | `pkg/hyperdht` | `/pkg/hyperdht/dht.go:125` | **Goroutine Bomb:** `readLoop` spawns unbounded goroutines for every received UDP packet without rate-limiting. |
| **HIGH** | `pkg/secretstream` | `/pkg/secretstream/conn.go:29-90` | **Slowloris DoS:** `Upgrade` handshake reads without deadlines, permanently blocking connection worker goroutines. |
| **HIGH** | `pkg/udx` | `/pkg/udx/socket.go:87-114` | **SYN Flood Resource Exhaustion:** Inbound SYN datagrams permanently leak allocated streams in `s.streams`. |
| **HIGH** | `pkg/udx` | `/pkg/udx/stream.go:71-85` | **Data Corruption / Lack of Sequencing:** DATA packets lack sequence reordering and deduplication; packet drops on `Write` are unhandled. |
| **HIGH** | `pkg/hyperdrive` | `/pkg/hyperdrive/drive.go:260-263` | **Stack Overflow Crash:** Recursive symlink resolution in `Get()` lacks cycle detection or depth counter. |
| **HIGH** | `pkg/localdrive` | `/pkg/localdrive/localdrive.go:80-82` | **Directory Traversal / Prefix Bypass:** `resolveDiskPath` permits escaping to sibling directories sharing common prefix. |
| **HIGH** | `cmd/pear` / `pkg/cli` | `/pkg/cli/commands.go:300-337, 415-427, 548-562` | **Disconnected CLI Architecture:** `release` discards data on exit; `seed` serves empty core with dummy hash `0x55`; `run` fails to replicate remote drives. |
| **MEDIUM** | `pkg/corestore` | `/pkg/corestore/crypto.go:21-30` | **Derivation Collision:** Concatenating `namespace` and `name` without length prefixes allows derivation collisions. |
| **MEDIUM** | `pkg/hypercore` | `/pkg/hypercore/replicator.go:89` | **Timing Attack:** Non-constant-time capability comparison (`!=`) leaks timing information. |
| **MEDIUM** | `pkg/hypercore` | `/pkg/hypercore/caps.go:38` | **Namespace Wrap:** Integer truncation `byte(i)` duplicates namespace keys when count > 256. |
| **MEDIUM** | `pkg/hyperbeam` | `/pkg/hyperbeam/crypto.go:18, 31` | **Silent Degradation:** Fallback to unkeyed BLAKE2b on error; low-entropy passphrase KDF without memory hardness. |
| **MEDIUM** | `pkg/hyperswarm` | `/pkg/hyperswarm/swarm.go:318-321` | **SSRF Risk:** Dials localhost (`127.0.0.1`) when peer advertises unspecified or nil IP. |
| **MEDIUM** | `pkg/autobase` | `/pkg/autobase/autobase.go:93-112` | **Quadratic Rescan:** `Linearize` scans full history from block 0 on every call without caching or checkpoints. |
| **MEDIUM** | `pkg/runtime/gno` | `/pkg/runtime/gno/consensus.go:153-171` | **Mock Contract Execution:** GnoVM state is executed in ephemeral memory and discarded; methods/args are not dispatched. |
| **LOW** | `pkg/tui` | `/pkg/tui/app.go:116-126` | **Goroutine Leak:** Input reading goroutine is never canceled or unblocked on application exit. |
| **LOW** | `pkg/tui` | `/pkg/tui/terminal.go:1-145` | **Missing Raw Mode:** Lacks `x/term.MakeRaw`, resulting in line-buffered terminal input. |

---

## 5. Verification Method

To independently verify these observations:

1. **Inspect Target Files and Line Locations:**
   - Inspect `/pkg/hyperbeam/beam.go:105` and `/pkg/hyperbeam/crypto.go:28` to verify `DeriveEncryptionKey` is completely absent from the network handshake.
   - Inspect `/pkg/hyperdrive/stage.go:127` to confirm `ExtractDrive` uses `filepath.Join` without validating target prefix containment.
   - Inspect `/pkg/hyperdrive/drive.go:260-263` to confirm `Get` resolves `entry.LinkName` recursively without depth limits.
   - Inspect `/pkg/hyperdht/rpc.go:137` to verify `make([]PeerInfo, numPeers)` allocates without checking available bytes.
   - Inspect `/pkg/udx/stream.go:71-85` to verify lack of sequence reordering on inbound DATA packets.
   - Inspect `/pkg/cli/commands.go:415-427` to confirm hardcoded `handshakeHash[0] = 0x55` and replication of an empty dummy core.

2. **Run Package Tests:**
   ```bash
   go test -v ./pkg/corestore ./pkg/hypercore ./pkg/hyperbeam ./pkg/secretstream ./pkg/udx ./pkg/hyperdht ./pkg/hyperswarm ./pkg/hyperdrive ./pkg/localdrive ./pkg/mirrordrive ./pkg/autobase ./pkg/hypertracker ./pkg/policy ./pkg/tui ./pkg/runtime/gno ./cmd/pear
   ```

3. **Check for Prohibited Dependencies (Code Style / Project Constraint):**
   ```bash
   go list -m all | grep -E "cobra|pflag"
   ```
   (Must output nothing, confirming handcrafted CLI architecture).

4. **Conditions Invalidating this Report:**
   - If `hyperbeam.Beam` is updated to incorporate pre-shared key authentication into the `secretstream` handshake.
   - If `hyperdrive.ExtractDrive` implements canonical path prefix boundary validation.
   - If `hyperdrive.Drive.Get` implements a maximum symlink traversal depth (e.g. limit 32).
   - If `hyperdht.DecodeRPCMessage` validates `numPeers` against remaining buffer size before allocation.
