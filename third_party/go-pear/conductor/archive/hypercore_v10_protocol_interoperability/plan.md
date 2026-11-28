# Implementation Plan: Hypercore v10 Protocol Interoperability & Wire Engine

## Phase 1: Cryptographic Engine Alignment & Capability Primitives
- [x] Task: Fix `LeafHash` to include 8-byte LE `uint64` byteLength prefix (`0x00 || uint64_le(len(data)) || data`).
- [x] Task: Fix `ParentHash` to use 8-byte LE `uint64` size encoding (`0x01 || uint64_le(size) || left || right`).
- [x] Task: Implement `TreeHash(roots []*Node) [32]byte` peak roots hash calculation according to Hypercore v10.
- [x] Task: Implement `DiscoveryKey(key [32]byte) [32]byte` using BLAKE2b keyed hash with key `"hypercore"`.
- [x] Task: Implement `caps.go` with namespace generator, `ReplicateCapability` generation/verification, and `TreeSignable` buffer construction (112 bytes).
- [x] Task: Update and expand unit tests in `pkg/hypercore` against official JavaScript test vectors.

## Phase 2: Compact Encoding Enhancements (`pkg/compactenc`)
- [x] Task: Implement `EncodeFixedUint64LE` / `DecodeFixedUint64LE` and preencode helpers.
- [x] Task: Implement `EncodeUint32Array` / `DecodeUint32Array` for bitfield serialization.
- [x] Task: Implement `EncodeFixed32Array` / `DecodeFixed32Array` for linked manifest roots.
- [x] Task: Implement `OptionalBuffer` and slice codec helpers.
- [x] Task: Write comprehensive round-trip tests in `pkg/compactenc/codec_test.go`.

## Phase 3: Manifest & Multisig Subsystem (`pkg/hypercore/manifest`)
- [x] Task: Implement `Manifest`, `Signer`, and `Prologue` structs for v0 and v1 formats.
- [x] Task: Implement compact-encoding serializers and deserializers for Manifests.
- [x] Task: Implement signer validation and Ed25519 signature verification against `TreeSignable`.
- [x] Task: Write unit tests verifying manifest encoding/decoding and multisig validation.

## Phase 4: Wire Protocol Codecs (`pkg/hypercore/wire`)
- [x] Task: Implement `Handshake` message codec (`{seeks, capability}`).
- [x] Task: Implement `Sync` message codec (Type 0).
- [x] Task: Implement `Request` message codec (Type 1).
- [x] Task: Implement `Cancel` message codec (Type 2).
- [x] Task: Implement `Data` message codec (Type 3) with block, hash, seek, upgrade, and manifest payloads.
- [x] Task: Implement `NoData` message codec (Type 4).
- [x] Task: Implement `Want` and `Unwant` message codecs (Types 5 and 6).
- [x] Task: Implement `Bitfield` message codec (Type 7).
- [x] Task: Implement `Range` message codec (Type 8).
- [x] Task: Implement `Extension` message codec (Type 9).
- [x] Task: Write exhaustive round-trip unit tests for all wire message codecs.

## Phase 5: Bitfield Storage & Remote Tracking (`pkg/hypercore/bitfield`)
- [x] Task: Implement local Bitfield with page-based allocation (3328 bytes / page) and bit manipulation operations (`Get`, `Set`, `SetRange`, `LastIndex`).
- [x] Task: Implement contiguous length tracking and sparse range calculations.
- [x] Task: Implement `RemoteBitfield` to track peer availability bitfields and range updates.
- [x] Task: Write unit tests for bitfield operations and range calculations.

## Phase 6: Hypercore Replication Engine (`pkg/hypercore/replicator`)
- [x] Task: Implement Protomux channel binding on protocol `"hypercore/alpha"` (alias `"hypercore"`) using `DiscoveryKey`.
- [x] Task: Implement replication peer handshake lifecycle and capability verification.
- [x] Task: Implement inbound wire message dispatcher (Sync, Request, Cancel, Data, NoData, Want, Unwant, Bitfield, Range, Extension).
- [x] Task: Implement block & Merkle proof request generator (`_makeRequest`, `dataUpgrade`, `dataBlock`).
- [x] Task: Implement block serving logic responding to incoming peer requests.
- [x] Task: Write integration tests simulating end-to-end peer replication over a mocked Protomux duplex stream.

## Phase 7: Verification & Acceptance
- [x] Task: Verify cross-platform static compilation (`CGO_ENABLED=0 go build ./...`).
- [x] Task: Ensure overall test suite passes with >= 90% coverage on new modules (`go test -v -cover ./pkg/hypercore/... ./pkg/compactenc/...`).
- [x] Task: Document wire protocol architecture and compatibility guidelines.
