# Specification: HyperBeam P2P Streaming Tunnel Subsystem

## 1. Overview
This track implements **HyperBeam** ([holepunchto/hyperbeam](https://github.com/holepunchto/hyperbeam)) in pure Go. HyperBeam is a 1-to-1 end-to-end encrypted ephemeral P2P streaming pipe / tunnel over HyperDHT, allowing two computers to stream standard input/output or arbitrary files directly through firewalls and NATs using a human-memorable passphrase.

---

## 2. Functional Requirements

### 2.1 HyperBeam Tunnel Protocol (`pkg/hyperbeam/`)
1. **Passphrase Derivation & Discovery**:
   - Wordlist dictionary generator creating 2 to 3 word memorable beam phrases (e.g. `pear-blue-falcon`).
   - Derive 32-byte HyperDHT topic and SecretStream shared key:
     $$\text{Topic} = \text{BLAKE2b-256}(\text{key}=\texttt{"hyperbeam"}, \text{input}=\text{phrase})$$
2. **Ephemeral Rendezvous & Transport**:
   - Listen / announce ephemeral topic on HyperDHT (`pkg/hyperdht/`) or Hyperswarm (`pkg/hyperswarm/`).
   - Authenticate remote peer via SecretStream (Noise XX) or PSK-derived handshake.
   - Establish reliable duplex I/O pipe with multiplexed stream framing (`io.Reader` / `io.Writer`).
   - Automatic termination upon stream EOF or timeout.

### 2.2 CLI Integration (`pkg/cli/beam.go`)
- Handcrafted `pear beam` subcommand:
  - `pear beam` (Initiator mode): Generates beam passphrase, waits for peer connection, pipes `stdin` to peer, prints received bytes to `stdout`.
  - `pear beam <passphrase>` (Receiver mode): Connects to the active beam topic using passphrase, duplex streams data.
  - Flags: `--words <count>`, `--timeout <duration>`, `--port <int>`, `--json`.

---

## 3. Architecture & Constraints
- **Zero CGO**: Pure Go compiling with `CGO_ENABLED=0`.
- **Zero External CLI Libs**: Handcrafted argument parsing conforming to `pkg/cli/router.go`.
- **Holepunch Wire Interoperability**: Protocol compatibility with Node.js `hyperbeam`.
