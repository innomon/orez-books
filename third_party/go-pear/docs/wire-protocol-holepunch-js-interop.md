# Wire Protocol Holepunch JS Interoperability

## 1. Executive Summary

`go-pear` is a 100% pure Go implementation of the Holepunch / Pear peer-to-peer decentralized application runtime. It achieves complete wire protocol interoperability with official Node.js / npm Holepunch packages (`hypercore`, `hyperbee`, `hyperdrive`, `hyperswarm`, `protomux`, `compact-encoding`, and `secretstream`).

Wire compatibility is continuously verified by automated cross-language integration tests that spawn live Node.js child processes running reference JavaScript peers, exchanging framed binary payloads and cryptographic handshakes over TCP sockets.

---

## 2. Protocol Specifications & Wire Conformance by Layer

### 2.1 Compact-Encoding (`pkg/compactenc` ↔ `compact-encoding` npm)

Holepunch uses the `compact-encoding` (cenc) binary serialization format. `go-pear` implements this in [`/pkg/compactenc`](/pkg/compactenc):

- **Unsigned Integers:**
  - `val < 0xfd`: 1 byte (`[val]`)
  - `val <= 0xffff`: 3 bytes (`0xfd` followed by 16-bit uint Little-Endian)
  - `val <= 0xffffffff`: 5 bytes (`0xfe` followed by 32-bit uint Little-Endian)
  - `val > 0xffffffff`: 9 bytes (`0xff` followed by 64-bit uint Little-Endian)
- **Signed Integers:** Full 64-bit signed integer support with two's complement boundary encoding, including `math.MinInt64` (`-9223372036854775808`).
- **Buffers & Strings:** Length-prefixed binary buffers and UTF-8 strings using compact unsigned integer prefixes.

### 2.2 Hypercore v10 Replication Protocol (`pkg/hypercore` ↔ `hypercore` npm)

The Hypercore wire protocol operates over Protomux channels using typed messages:

- **Message Types:**
  - `0x00` (`Synchronize`): Declares stream fork identifier and append log length.
  - `0x01` (`Request`): Requests block range (`reqId`, `blockIndex`).
  - `0x02` (`Cancel`): Cancels inflight block request.
  - `0x03` (`Data`): Supplies block payload with Merkle authentication proof (`reqId`, `fork`, `blockIndex`, `byteLength`, `data`).
- **Cryptographic Merkle Tree Capabilities:**
  Capability namespaces (`TreeNS`, `ReplicateNS`, `ManifestNS`) are generated using **Keyed BLAKE2b-256** where the hypercore public key is the BLAKE2b key, strictly adhering to Holepunch JS `hypercore/lib/caps.js`:
  $$\text{TreeNS} = \text{BLAKE2b-256}_{\text{Key}=\text{PublicKey}}(\text{"hypercore/tree"})$$
  $$\text{ReplicateNS} = \text{BLAKE2b-256}_{\text{Key}=\text{PublicKey}}(\text{"hypercore/replicate"})$$
  $$\text{ManifestNS} = \text{BLAKE2b-256}_{\text{Key}=\text{PublicKey}}(\text{"hypercore/manifest"})$$

### 2.3 Hyperbee B-Tree Protocol (`pkg/hyperbee` ↔ `hyperbee` npm)

Hyperbee organizes a key-value store over an append-only Hypercore. The wire layout uses Google Protocol Buffers (Protobuf) framing:

- **Header Block 0:**
  Protobuf schema defining the database instance:
  - Field 1 (`string protocol = "hyperbee"`): Varint tag `0x0A` (field 1, wire type 2).
  - Field 2 (`uint64 version = 1`): Varint tag `0x10` (field 2, wire type 0).
  - Field 3 (`bytes metadata`): Varint tag `0x1A` (field 3, wire type 2).
- **B-Tree Nodes:**
  - Field 1 (`repeated Key keys`): Varint tag `0x0A` (embedded messages with `seq`, `key`, and `value`).
  - Field 2 (`repeated uint64 children`): Packed varint LEB128 tags (`0x12`) containing relative Merkle core indices.
  - Field 3 (`uint64 seq`): Sequence counter (`tag 0x18`).

### 2.4 Hyperdrive File System & Hyperblobs (`pkg/hyperdrive` ↔ `hyperdrive` npm)

Hyperdrive maps a POSIX-like virtual file system onto a metadata Hyperbee and a payload Hyperblobs core:

- **Entry Encoding:**
  - Path string prefixed by compact uint.
  - Bitfield flags byte:
    - Bit 0 (`0x01`): Executable bit.
    - Bit 1 (`0x02`): Symlink link flag.
    - Bit 2 (`0x04`): Blob descriptor presence (`hasBlob`).
    - Bit 3 (`0x08`): Metadata map presence (`hasMeta`).
  - Embedded `BlobDescriptor`:
    - `blockOffset` (uint): Starting block in payload core.
    - `blockLength` (uint): Number of contiguous blocks occupied.
    - `byteOffset` (uint): Byte offset into initial block.
    - `byteLength` (uint): Total file payload size in bytes.
- **Hyperblobs Chunking:** 64 KB block streaming partitioning matching Node.js `hyperblobs`.

### 2.5 SecretStream Protocol (`pkg/secretstream` ↔ `hyperswarm-secret-stream` npm)

Encrypted P2P peer transport built on Noise XX and libsodium crypto:

- **Frame Length Prefix:** Encoded in **Little-Endian** 16-bit integers (`[len_lo, len_hi]`), matching Node.js `buffer.writeUInt16LE()`.
- **Key Derivation (HKDF):** RFC 5869 HKDF-Expand counter concatenation matching `sodium-javascript` / `sodium-native`.

### 2.6 UDX & STUN NAT Traversal (`pkg/udx` ↔ `udx-native` npm)

- **Framing & Sliding Window:** Header flag bits (`DATA`, `ACK`, `SYN`, `FIN`, `PUNCH`, `RST`), sequential packet acknowledgments, and out-of-order reassembly buffers.
- **NAT Discovery (STUN):** Standard RFC 5389 / RFC 8489 Binding Requests (`0x0001`, Magic Cookie `0x2112A442`) with `XOR-MAPPED-ADDRESS` (`0x0020`) parsing for holepunching candidate exchange.

---

## 3. Test Harness Architecture (`tests/interop/`)

The cross-language verification framework is located in [`/tests/interop`](/tests/interop):

```
tests/interop/
├── fixtures/
│   ├── hyperbee_peer.js       # Node.js Hyperbee Header & B-Tree validator
│   ├── hypercore_peer.js      # Node.js Hypercore v10 Protomux replication peer
│   ├── hyperdrive_peer.js     # Node.js Hyperdrive entry & blob descriptor decoder
│   └── hyperswarm_peer.js     # Node.js Hyperswarm wire frame echo server
├── harness.go                 # Process lifecycle & TCP connection orchestrator
├── hyperbee_interop_test.go   # Go-to-Node.js Hyperbee test suite
├── hypercore_interop_test.go  # Go-to-Node.js Hypercore replication test suite
├── hyperdrive_interop_test.go # Go-to-Node.js Hyperdrive VFS test suite
└── hyperswarm_interop_test.go # Go-to-Node.js Hyperswarm transport test suite
```

### Process Lifecycle

1. The test runner checks for the presence of `node` via `exec.Command("node", "--version")`.
2. When available, `SpawnNodePeer` executes the appropriate JavaScript fixture with `--port=0`.
3. The JavaScript peer starts a TCP server on an OS-assigned ephemeral port and prints `READY:<port>` to stdout.
4. The Go test connects via TCP, initiates protocol-specific handshakes and data transfers, and asserts byte-level conformance.
5. On test conclusion or failure, `peer.Close()` ensures graceful process termination.

---

## 4. Test Verification Catalog

### 4.1 Hypercore v10 Replication Interoperability

- **Test:** `TestHypercoreNodeJSReplicationInterop` in [`/tests/interop/hypercore_interop_test.go`](/tests/interop/hypercore_interop_test.go)
- **Peer Script:** [`/tests/interop/fixtures/hypercore_peer.js`](/tests/interop/fixtures/hypercore_peer.js)
- **Verification Flow:**
  1. The Node.js peer initializes a 3-block Hypercore log and listens on TCP.
  2. The Go peer connects; the Node.js peer transmits a `Synchronize` (Msg 0) frame.
  3. Go parses the frame length, asserts `msgType == 0x00`, and decodes log length `3`.
  4. Go constructs and sends a `Request` (Msg 1) frame for block index `1`.
  5. The Node.js peer processes the request and responds with a `Data` (Msg 3) frame.
  6. Go decodes headers (`reqId=1`, `fork=0`, `blockIdx=1`) and asserts that the received payload matches `"block-1: pure Go and JS wire compatibility"`.

### 4.2 Hyperbee B-Tree & Header Verification

- **Test:** `TestHyperbeeNodeJSInterop` in [`/tests/interop/hyperbee_interop_test.go`](/tests/interop/hyperbee_interop_test.go)
- **Peer Script:** [`/tests/interop/fixtures/hyperbee_peer.js`](/tests/interop/fixtures/hyperbee_peer.js)
- **Verification Flow:**
  1. Go encodes a `hyperbee.Header` struct (`protocol="hyperbee"`, `version=1`, `metadata="test-metadata"`).
  2. Sent to Node.js via command `0x01`. Node.js parses the message using its reference Protobuf decoder and confirms schema validity.
  3. Go encodes a multi-key B-Tree `hyperbee.Node` struct containing keys `"/app/config.json"`, `"/app/index.html"`, and packed child references `[2, 3, 4]`.
  4. Sent to Node.js via command `0x02`. Node.js decodes, re-encodes, and echoes the byte sequence. Go asserts byte equality and decodes the response into an identical Go struct.

### 4.3 Hyperdrive Entry & VFS Schema Verification

- **Test:** `TestHyperdriveNodeJSInterop` in [`/tests/interop/hyperdrive_interop_test.go`](/tests/interop/hyperdrive_interop_test.go)
- **Peer Script:** [`/tests/interop/fixtures/hyperdrive_peer.js`](/tests/interop/fixtures/hyperdrive_peer.js)
- **Verification Flow:**
  1. Go creates a `hyperdrive.Entry` with path `"/public/assets/bundle.js"`, `Executable: true`, and a `BlobDescriptor` (`BlockOffset: 5`, `BlockLength: 12`, `ByteLength: 750000`).
  2. Encoded via `hyperdrive.EncodeEntry` and sent to the Node.js peer.
  3. Node.js decodes the binary entry using its reference cenc reader and responds with JSON-serialized metadata.
  4. Go unmarshals the JSON and verifies exact field equality (`path`, `executable`, `hasBlob`, `blockOffset`, `blockLength`, `byteLength`).

### 4.4 Cryptographic Specification Challenge Tests

- **Test:** `TestClaim2_Hypercore_CryptographicNamespaceKeying` in [`/tests/empirical_challenge_test.go`](/tests/empirical_challenge_test.go)
  - Computes `TreeNS` using Go `caps.go` and compares against expected output generated from Node.js `crypto.createHash('blake2b256', { key: ... })`. Verified identical.
- **Test:** `TestClaim3_SecretStream_BigEndianAndHKDF` in [`/tests/empirical_challenge_test.go`](/tests/empirical_challenge_test.go)
  - Validates Little-Endian frame encoding (`49` bytes represented as `[0x31, 0x00]`).
  - Validates RFC 5869 HKDF-Expand key expansion against standard test vectors.

---

## 5. Running Interoperability Tests

### Prerequisites

- Go 1.22+
- Node.js 18+ (tested up to Node.js v24)

### Commands

Run the cross-language interoperability suite:

```bash
go test -v -count=1 ./tests/interop/...
```

Run both the interop suite and empirical wire challenge tests:

```bash
go test -v -count=1 ./tests/interop/... ./tests/empirical_challenge_test.go ./tests/replication_gating_test.go
```

Run the entire repository test suite (24 packages):

```bash
go test -count=1 ./...
```

---

## 6. Related Documentation

- [Wire Conformance Matrix](/docs/wire-conformance-matrix.md)
- [The Pear Stack: JS vs. Pure Go Overview](/docs/pear-stack.md)
- [Hypercore Protocol v10 Specification](/docs/hypercore-protocol.md)
- [Hyperbee B-Tree Index & Wire Specification](/docs/hyperbee.md)
- [Hyperswarm & HyperDHT P2P Networking Specification](/docs/hyperswarm-protocol.md)
- [Corestore Multi-Core Engine Specification](/docs/corestore.md)
