# Implementation Plan - Transport & Multiplexing (SecretStream & Protomux)

## Phase 1: Noise XX Handshake & Cryptographic State (`pkg/secretstream`)
- [x] Task: Implement SymmetricState and HandshakeState (Curve25519 DH, ChaCha20-Poly1305, BLAKE2b KDF).
- [x] Task: Implement 3-way Noise XX handshake state machine for initiator and responder.
- [x] Task: Implement continuous frame encryption/decryption with auto-incrementing nonces.
- [x] Task: Implement `net.Conn` stream wrapper with buffered reader/writer.
- [x] Task: Write table-driven unit and loopback tests for `pkg/secretstream`.

## Phase 2: Protomux Protocol Multiplexer (`pkg/protomux`)
- [x] Task: Implement Protomux frame encoding/decoding using `pkg/compactenc`.
- [x] Task: Implement `Channel` struct with message send and async event dispatcher.
- [x] Task: Implement `Multiplexer` struct with thread-safe channel registry and background read loop.
- [x] Task: Write unit tests for multi-channel multiplexing, frame sequencing, and concurrency.

## Phase 3: End-to-End Transport & CLI Verification
- [x] Task: Implement end-to-end loopback integration test combining SecretStream over TCP and Protomux channels.
- [x] Task: Run full test suite with coverage checks (`go test -cover ./...`).
- [x] Task: Verify static binary compilation with `CGO_ENABLED=0 go build -o bin/pear ./cmd/pear`.
