# Wire Protocol & Interop Inventory Survey Report

## 1. Observation

A systematic static and semantic code survey was conducted across all wire protocol and transport packages in `go-pear` alongside cross-language test harnesses:
- `pkg/compactenc` (`state.go`, `uint.go`, `int.go`, `bytes.go`, `fixed.go`, `codec_test.go`)
- `pkg/flattree` (`flattree.go`, `iterator.go`, `flattree_test.go`)
- `pkg/secretstream` (`noise.go`, `crypto.go`, `conn.go`, `conn_test.go`, `integration_test.go`)
- `pkg/protomux` (`mux.go`, `channel.go`, `mux_test.go`)
- `pkg/hypercore` (`hash.go`, `caps.go`, `manifest.go`, `wire.go`, `bitfield.go`, `tree.go`, `core.go`, `replicator.go`, test files)
- `pkg/hyperbee` (`header.go`, `node.go`, `hyperbee.go`, `batch.go`, `diff.go`, `iterator.go`, `hyperbee_test.go`)
- `pkg/udx` (`packet.go`, `stream.go`, `socket.go`, `holepunch.go`, `udx_test.go`)
- `tests/interop/` (`harness.go`, `hypercore_interop_test.go`, `hyperbee_interop_test.go`, `hyperdrive_interop_test.go`, `hyperswarm_interop_test.go`, and fixtures)

All package unit tests pass (`go test ./pkg/...`, `go test ./tests/interop/...`). However, deep comparative analysis against the official Holepunch reference specifications (`holepunchto/compact-encoding`, `holepunchto/flat-tree`, `holepunchto/hypercore` v10, `holepunchto/hyperbee` v2, `holepunchto/protomux`, `hyperswarm/secret-stream`, `holepunchto/udx-native`) revealed severe wire protocol discrepancies, architectural deviations, cryptographic bugs, and synthetic mock testing.

### Key Concrete Observations by Package

#### 1. `pkg/compactenc`
- **File & Lines**: `pkg/compactenc/int.go:9,19`
  ```go
  if val >= 0 {
      u = uint64(val) * 2
  } else {
      u = uint64(-val)*2 - 1
  }
  ```
  `codec_test.go:64` explicitly avoids testing `math.MinInt64`:
  ```go
  math.MinInt64 + 1, // Avoid math.MinInt64 overflow on neg
  ```
  In two's complement integer arithmetic, `-math.MinInt64` overflows `int64` and remains `math.MinInt64`.
- **File & Lines**: `pkg/compactenc/bytes.go:68-72, 83-85`
  `EncodeOptionalBuffer` encodes `nil` as compact uint `0`. An empty byte slice `[]byte{}` is also encoded as compact uint `0`. On decode, `DecodeOptionalBuffer` treats any length `0` as `nil`, destroying the semantic distinction between an empty buffer and a missing optional buffer.
- **File & Lines**: Missing standard codecs. No `c.bool` (`EncodeBool`/`DecodeBool`), `c.raw` (non-length-prefixed buffer slice), or fixed float/int codecs.

#### 2. `pkg/flattree`
- **File & Lines**: `pkg/flattree/flattree.go:100`
  ```go
  func FullRoots(blockCount uint64) []uint64
  ```
  In Holepunch JS `flat-tree`, `fullRoots(index)` takes the 1D flat tree index ($2 \times \text{blockCount}$). While `go-pear`'s algorithm produces the correct flat indices, the API signature differs.
- **File & Lines**: `pkg/flattree/iterator.go:91, 102`
  `Iterator` only provides `NextLeaf()` and `PrevLeaf()`. In Holepunch `flat-tree`, `iterator.next()` and `iterator.prev()` iterate through all tree nodes (both internal parent nodes and leaves in in-order sequence).

#### 3. `pkg/secretstream`
- **File & Lines**: `pkg/secretstream/conn.go:104, 118, 147, 191`
  ```go
  binary.BigEndian.PutUint16(lenBuf[:], uint16(len(payload)))
  frameLen := binary.BigEndian.Uint16(lenBuf[:])
  ```
  The SecretStream frame length header is encoded in **Big-Endian** (`binary.BigEndian`). Holepunch protocols and secret-stream specifications use Little-Endian.
- **File & Lines**: `pkg/secretstream/crypto.go:67-72`
  ```go
  func hkdf2(ck [32]byte, ikm []byte) ([32]byte, [32]byte) {
      temp := blake2bKeyed(ck[:], ikm)
      out1 := blake2bKeyed(temp[:], []byte{0x01})
      out2 := blake2bKeyed(temp[:], []byte{0x02})
      return out1, out2
  }
  ```
  In RFC 5869 HKDF-Expand and Noise Protocol specification Section 5.2, $T(2) = \text{HMAC/Hash}(PRK, T(1) \parallel \text{info} \parallel 0x02)$. `crypto.go` computes `out2` solely from `temp` and `0x02`, omitting $T(1)$ (`out1`). Any compliant Noise XX peer evaluating message 2 or message 3 split keys will derive a different reception key.

#### 4. `pkg/protomux`
- **File & Lines**: `pkg/protomux/mux.go:47-66, 103-129`
  `OpenChannel(protocol string, handler MessageHandler)` allocates a local incremental channel ID (`nextID++`) and assigns it directly to `m.channels[id]`.
  It does **not** transmit a channel allocation or protocol opening message over the network.
  In `mux_test.go:23, 33` and `pkg/secretstream/integration_test.go:51`, tests are forced to invoke `OpenChannelWithID(1, ...)` on the remote peer to manually synchronize channel IDs out-of-band.
- **File & Lines**: `pkg/protomux/mux.go:116-127`
  ```go
  _ = compactenc.EncodeUint(state, channelID)
  _ = compactenc.EncodeUint(state, typeID)
  _ = compactenc.EncodeBuffer(state, payload)
  data := state.Bytes()
  frameState := compactenc.NewAllocatedState(compactenc.PreencodeBuffer(data))
  _ = compactenc.EncodeBuffer(frameState, data)
  ```
  The payload is serialized with `EncodeBuffer` (which prepends length), and then the outer `data` frame is serialized with `EncodeBuffer` (prepending another length). This creates double length-prefixing contradictory to Holepunch `protomux` framing.

#### 5. `pkg/hypercore`
- **File & Lines**: `pkg/hypercore/caps.go:29-42`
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
  In Holepunch JS `hypercore-crypto` (`index.js`), `namespace(name, count)` is implemented as:
  `crypto_generichash(out, b4a.from([i]), base)`
  where `base` is used as the **Key** in a Keyed BLAKE2b hash (`crypto_generichash(out, in, key)`).
  In `go-pear`, unkeyed BLAKE2b is used: `blake2b(base || byte(i))`.
  Because `TreeNS`, `ReplicateInitiatorNS`, `ReplicateResponderNS`, `ManifestNS`, and `DefaultNamespace` are all derived via `Namespace`, **every single cryptographic namespace in `go-pear` diverges from official Hypercore v10**.
- **File & Lines**: `pkg/hypercore/replicator.go:153`
  ```go
  _ = p.core.Tree.Verify(leafNode, converted)
  p.core.Put(dataMsg.Block.Index, dataMsg.Block.Value)
  ```
  The return value of `Tree.Verify` is explicitly discarded with the blank identifier (`_ =`). Corrupted or forged blocks received from remote peers are blindly stored into `p.core.Put`.
- **File & Lines**: `pkg/hypercore/replicator.go:62, 83`
  Handshake is sent as in-band message type `0xff`. In Holepunch Hypercore v10, handshake capabilities are negotiated within Protomux channel open frames.
- **File & Lines**: `pkg/hypercore/replicator.go:137-170`
  `onMessage` contains no handling for `TypeData` upgrades (`dataMsg.Upgrade`). Incoming upgrade signatures are not verified against manifest quorums, and Merkle tree peak roots are never upgraded on replication peers.
- **File & Lines**: `pkg/hypercore/core.go:178-184`
  `Put(index uint64, data []byte)` saves block bytes and sets the bitfield, but does not append nodes into `h.Tree`. A replica's Merkle tree remains unpopulated (length 0).

#### 6. `pkg/hyperbee`
- **File & Lines**: `pkg/hyperbee/header.go:37-41`, `pkg/hyperbee/node.go:77-96`
  `Header` Block 0 and B-Tree `Node` serialization are implemented using `compactenc` (compact-encoding).
  In the official Holepunch reference implementation (`holepunchto/hyperbee` v1/v2), Header Block 0 and B-Tree nodes are serialized using **Protocol Buffers** (`protopuf`).

#### 7. `pkg/udx`
- **File & Lines**: `pkg/udx/packet.go:24-25, 52-57`
  ```go
  HeaderSize = 13
  buf[0] = p.Flags
  binary.BigEndian.PutUint32(buf[1:5], p.StreamID)
  binary.BigEndian.PutUint32(buf[5:9], p.Seq)
  binary.BigEndian.PutUint32(buf[9:13], p.Ack)
  ```
  `pkg/udx` implements a proprietary 13-byte Big-Endian header. Holepunch `udx-native` uses a different packet header containing socket IDs, SACK bitmasks, and flow-control window fields.
- **File & Lines**: `pkg/udx/stream.go:125-166`
  `Stream.Write` transmits UDP datagrams without waiting for ACKs, keeping no retransmission buffer, maintaining no RTO timer, and performing no congestion control (no BBR/Cubic).
- **File & Lines**: `pkg/udx/stream.go:71-76`
  Inbound packets are appended blindly to `recvChunks` without sequence reordering or gap detection.

#### 8. `tests/interop/`
- **File & Lines**: `tests/interop/fixtures/` (`hypercore_peer.js`, `hyperbee_peer.js`, `hyperdrive_peer.js`, `hyperswarm_peer.js`)
  - No `package.json` exists in the repository.
  - Fixtures import only Node standard modules `net` and `crypto`. None of them import or test against `hypercore`, `hyperbee`, `hyperdrive`, `hyperswarm`, or `udx-native`.
  - `hyperswarm_peer.js` is merely a raw TCP server that echoes bytes prefixed with `0xAA`.
  - `hypercore_peer.js:56-60` defines an ad-hoc protocol with Msg 0 (`Sync`), Msg 2 (`Request`), and Msg 3 (`Data`), which conflicts with `pkg/hypercore/wire.go` (where Msg 1 is `Request` and Msg 2 is `Cancel`).
  - `hyperbee_peer.js:61-68, 83-106` handcrafts a compact-encoding mock rather than using protobuf.

---

## 2. Logic Chain

```
Observation: Namespace() uses unkeyed blake2b(base || byte(i))
   ├── Observation: TreeNS, ReplicateInitiatorNS, ManifestNS derived from Namespace()
   └── Deduction: All capability hashes and signable buffers differ from JS Hypercore v10
          └── CONCLUSION: go-pear Hypercore nodes cannot authenticate with official Holepunch peers.

Observation: conn.go uses binary.BigEndian for SecretStream frame lengths
   ├── Observation: Holepunch protocol ecosystem standardizes on Little-Endian
   └── Deduction: Reading Big-Endian length against Little-Endian peer swaps high/low bytes
          └── CONCLUSION: Immediate frame corruption or EOF during handshake with official peers.

Observation: crypto.go hkdf2 omits T(1) when computing T(2)
   ├── Deduction: Diverges from RFC 5869 / Noise Protocol Specification Section 5.2
   └── Deduction: Responder transmission / initiator reception keys diverge
          └── CONCLUSION: Noise XX handshake cannot establish session with standard Noise peers.

Observation: OpenChannel() does not transmit channel open or protocol metadata over wire
   ├── Observation: Tests require hardcoding OpenChannelWithID(1, ...)
   └── Deduction: Multiplexers cannot dynamically negotiate or pair channels by protocol/ID
          └── CONCLUSION: Protomux cannot multiplex dynamically or interoperate with Holepunch protomux.

Observation: replicator.go discards Tree.Verify result (_ = p.core.Tree.Verify)
   └── Deduction: Unverified blocks are committed to storage
          └── CONCLUSION: Severe security vulnerability (forged/corrupted block acceptance).

Observation: Hyperbee Header and Nodes encoded using compactenc instead of Protobuf
   ├── Observation: holepunchto/hyperbee specification uses protopuf (Protocol Buffers)
   └── Deduction: Wire serialization schemas do not match
          └── CONCLUSION: Byte-level incompatibility between go-pear and Holepunch Hyperbee databases.

Observation: UDX packet header is 13B Big-Endian; no retransmission or congestion control
   └── Deduction: Incompatible with udx-native; drops packets on lossy networks
          └── CONCLUSION: UDX is an unreliable UDP mock incapable of real-world or interop operation.

Observation: tests/interop/fixtures are mock scripts without Holepunch npm modules
   └── Deduction: Passing test results only validate go-pear against its own mirror mocks
          └── CONCLUSION: Cross-language interop suite produces false-positive compatibility claims.
```

---

## 3. Caveats

1. **Protocol Buffer Schema Availability**: The exact `.proto` schema used by `holepunchto/hyperbee` needs to be imported or mirrored in Go using pure Go protobuf code generation without introducing CGO or heavy dependencies.
2. **Holepunch Protomux Versioning**: Protomux v1 vs v2 protocol negotiation differences exist in Holepunch. The exact version targeted (`protomux` v2 / v3) should be fixed as part of the architecture decision.
3. **UDX Complexity**: Full UDX reliable stream transport with BBR congestion control and SACK is a substantial protocol subsystem. If holepunching is handled via standard TCP relay or relay proxies in early releases, UDX may need a phased delivery roadmap.

---

## 4. Conclusion

The `go-pear` wire protocol stack has substantial structural and functional foundations (complete wire message struct definitions, fast Merkle tree arithmetic, full bitfield paging, clean pure Go implementations), but suffers from **7 critical protocol divergence and cryptographic fidelity issues** that prevent interoperation with genuine Holepunch peers:

1. **Cryptographic Namespace Keying Bug (`pkg/hypercore/caps.go:29-42`)**: `Namespace` must use Keyed BLAKE2b (`blake2b.New256(base)`) with `[]byte{byte(i)}` as input, rather than unkeyed BLAKE2b.
2. **Noise HKDF-Chaining Bug (`pkg/secretstream/crypto.go:67-72`)**: `hkdf2` must chain `out1` into the calculation of `out2` per RFC 5869 / Noise spec.
3. **SecretStream Big-Endian Framing Bug (`pkg/secretstream/conn.go:104, 118, 147, 191`)**: Must switch to Little-Endian 2-byte or compact uint framing to align with Holepunch transport.
4. **Protomux Wire Negotiation Absence (`pkg/protomux/mux.go`)**: Must implement protocol open/pair messages and remove double length-prefixing.
5. **Hyperbee Wire Serialization Mismatch (`pkg/hyperbee`)**: Header Block 0 and B-Tree nodes must use Protocol Buffers to match `holepunchto/hyperbee`.
6. **Replicator Security & Tree Upgrades (`pkg/hypercore/replicator.go`)**: Must enforce `Tree.Verify` assertions, handle `Data.Upgrade` tree root proofs and signatures, and update the Merkle tree on block ingest.
7. **Interop Test Suite Authenticity (`tests/interop/`)**: Must replace standalone mock scripts with real Node.js scripts importing official Holepunch npm modules (`hypercore`, `hyperbee`, `hyperswarm`).

---

## 5. Verification Method

### Step 1: Verify Unit Test Baseline
Execute existing package tests to confirm current local state:
```bash
go test -v ./pkg/compactenc ./pkg/flattree ./pkg/secretstream ./pkg/protomux ./pkg/hypercore ./pkg/hyperbee ./pkg/udx
go test -v ./tests/interop/...
```

### Step 2: Verify Cryptographic Divergence in `caps.go`
Run Node.js one-liner to generate reference Hypercore namespaces:
```bash
node -e "
const crypto = require('crypto');
const h = crypto.createHash('blake2b512', { key: Buffer.alloc(0) }); // or blake2b256
console.log('Use sodium-native to verify keyed vs unkeyed namespace');
"
```
Inspect `pkg/hypercore/caps.go:29` and verify that `blake2b.New256(nil)` is called instead of `blake2b.New256(base)`.

### Step 3: Verify Big-Endian in `secretstream/conn.go`
Inspect `pkg/secretstream/conn.go:105, 149, 192` and verify the verbatim usage of `binary.BigEndian.PutUint16` and `binary.BigEndian.Uint16`.

### Step 4: Verify Blank Identifier in `replicator.go`
Inspect `pkg/hypercore/replicator.go:153`:
```bash
grep -n "p.core.Tree.Verify" pkg/hypercore/replicator.go
```
Verify that line 153 discards the result: `_ = p.core.Tree.Verify(leafNode, converted)`.

### Step 5: Verify Interop Test Mocking
Inspect `tests/interop/fixtures/hyperswarm_peer.js`:
Verify that it contains only an echo server prepending `0xAA` without any Hyperswarm or DHT dependency.
Inspect `tests/interop/fixtures/hypercore_peer.js:56-60`:
Verify that message type `0x02` is treated as `Request`, while `pkg/hypercore/wire.go:10` defines `TypeRequest = 1` and `TypeCancel = 2`.
