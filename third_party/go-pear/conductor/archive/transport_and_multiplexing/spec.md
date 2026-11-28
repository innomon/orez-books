# Specification: Transport & Multiplexing (SecretStream & Protomux)

## 1. Overview
Implement secure authenticated P2P transport and message framing protocols for `go-pear`:
1. `pkg/secretstream`: Encrypted `net.Conn` stream wrapper implementing the Holepunch `Noise_XX_25519_ChaChaPoly_BLAKE2b` handshake and continuous bidirectional AEAD frame encryption.
2. `pkg/protomux`: Protocol stream multiplexer enabling multiple independent protocols to share a single encrypted connection using compact-encoding binary headers.

## 2. Functional Requirements

### 2.1 SecretStream Encrypted Transport (`pkg/secretstream`)
- **Cryptography Primitives:**
  - Curve25519 (`golang.org/x/crypto/curve25519`) for ephemeral and static DH key exchange.
  - ChaCha20-Poly1305 (`golang.org/x/crypto/chacha20poly1305`) for authenticated AEAD packet encryption.
  - BLAKE2b-256 (`golang.org/x/crypto/blake2b`) for Noise Hash (H) and Chaining Key (CK) derivation.
- **Handshake Protocol (Noise XX):**
  - Message 1 (-> e): Initiator sends ephemeral public key e.
  - Message 2 (<- e, ee, s, es): Responder sends ephemeral public key, performs ee DH, encrypts static key s with es DH.
  - Message 3 (-> s, se): Initiator sends static key s encrypted with se DH.
  - Split: Finalizes handshake and derives transmission encryption keys (k_tx, k_rx) and nonces.
- **Stream Framing & Net.Conn Wrapper:**
  - `Conn` struct implementing standard `net.Conn` (`Read`, `Write`, `Close`, `LocalAddr`, `RemoteAddr`, `SetDeadline`).
  - Frame format: 2-byte or compact uint ciphertext length prefix followed by Poly1305 AEAD ciphertext and 16-byte authentication tag.

### 2.2 Protomux Channel Multiplexer (`pkg/protomux`)
- **Wire Message Framing:**
  - `Channel ID`: Compact uint identifying destination protocol channel.
  - `Message Type`: Compact uint indicating protocol opcode.
  - `Payload`: Binary payload slice.
- **Multiplexer Operations:**
  - `NewMultiplexer(conn net.Conn) *Multiplexer`: Start background frame reader/dispatcher.
  - `OpenChannel(protocol string) (*Channel, error)`: Allocate local channel ID and bind protocol callback handler.
  - `Channel.SendMessage(typeID uint64, payload []byte) error`: Encode and transmit frame over multiplexer.
  - `Channel.Close() error`: Gracefully close channel and notify peer.

## 3. Non-Functional Requirements & Constraints
- **Zero CGO:** Pure Go implementation across all platforms.
- **Interoperability:** Conforms to Holepunch JS `@hyperswarm/secret-stream` and `protomux` specifications.
- **Test Coverage:** >= 85% statement coverage with full in-memory and TCP loopback integration tests.
