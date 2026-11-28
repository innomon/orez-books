# Specification: Replication Gating & Access Control Subsystem

## 1. Overview
This track implements **Replication Gating and Peer Access Control** in `go-pear`. The subsystem enables users and runtime services to restrict peer-to-peer data replication across three operational policy modes:
1. `all`: Baseline permissive mode; all peers discovered via DHT or direct dialing can replicate.
2. `whitelist`: Strict default-deny mode; only explicitly configured peer public keys are allowed to replicate.
3. `blacklist`: Default-allow mode; all peers can replicate except explicitly blacklisted peer public keys.

Enforcement is structured as a **Dual-Stage Layered Policy Engine**:
- **Stage 1 (Swarm Transport Gate):** Fast early drop in `pkg/hyperswarm` on inbound accept and outbound dial suppression.
- **Stage 2 (Corestore Channel Gate):** Secondary verification in `pkg/corestore` for transport-independent defense-in-depth.

---

## 2. Peer Identity Mechanics
- **Identity Source:** Authenticated 32-byte Curve25519 static public key negotiated during mutual Noise XX handshake in `pkg/secretstream` ([/pkg/secretstream/conn.go](/pkg/secretstream/conn.go)).
- **Canonical Wire / Storage Representation:** Raw `[32]byte` for internal zero-allocation set lookups.
- **Configuration & CLI Representation:** 64-character lowercase hex string (`hex.EncodeToString(pk[:])`).

---

## 3. Functional Requirements

### 3.1 Policy Engine (`pkg/policy/`)
1. **Replication Policy Management:**
   - Define policy modes: `all`, `whitelist`, `blacklist`.
   - Provide thread-safe `IsAllowed(nodePK [32]byte) bool`.
   - Support dynamic mutation methods (`SetMode`, `AddWhitelist`, `AddBlacklist`, `RemoveWhitelist`, `RemoveBlacklist`, `Clear`).
2. **Configuration Ingestion:**
   - Parse policy blocks from `pear.json` (`--config <path>`) using standard library `encoding/json`.
   - Parse command-line flag overrides (`--replication-mode`, `--allow-node`, `--deny-node`).
   - Validate 64-char hex strings and return clean error messages on malformed inputs.
   - Resolve conflicts: `whitelist` entries take precedence over `blacklist` entries.

### 3.2 Hyperswarm Transport Hook (`pkg/hyperswarm/`)
1. Extend `SwarmOptions` with an authorizer callback:
   ```go
   Authorizer func(remotePK [32]byte) bool
   ```
2. **Inbound Enforcement:**
   - In `handleInbound()`, evaluate `secConn.RemotePublicKey()` immediately after `secretstream.Upgrade()`.
   - If `Authorizer` rejects the key, close the connection immediately before registering to `s.connections` or dispatching to handlers.
3. **Outbound Enforcement:**
   - In `maybeConnect()` and `ConnectDirect()`, evaluate the peer public key before dialing; suppress outbound dials if rejected.
4. **Active Disconnection:**
   - Provide `Disconnect(remotePK [32]byte) error` on `Swarm` to terminate active peer streams on runtime eviction.

### 3.3 Corestore & Hypercore Replication Gate (`pkg/corestore/`, `pkg/hypercore/`)
1. Extend `Corestore.Attach()` or provide `Corestore.AttachWithPolicy()` accepting the peer's public key and the active `ReplicationPolicy`.
2. Reject replication channel binding if the peer is not authorized.

### 3.4 CLI Subcommands & Runtime Integration (`pkg/cli/`)
1. Wire replication policy flags into `BaseCommand`, `SeedCmd`, and `RunCmd`:
   - `--replication-mode=<all|whitelist|blacklist>`
   - `--allow-node=<hex_pubkey>`
   - `--deny-node=<hex_pubkey>`
2. Load configuration from `pear.json` when `--config` is supplied or present in workspace root.
3. Integrate the policy authorizer when initializing `hyperswarm.New(opts)`.

---

## 4. Architecture & Design Constraints
- **Zero CGO:** Pure Go compiling with `CGO_ENABLED=0`.
- **Zero Third-Party Dependencies:** Rely solely on standard Go library (`flag`, `encoding/json`, `sync`, `net`).
- **Memory & Allocation Efficiency:** Use `[32]byte` keys with Go maps for $O(1)$ evaluation and zero allocations on the hot path.
- **Thread Safety:** Full concurrent read/write safety via `sync.RWMutex` to support dynamic configuration reloads.
- **Reference Document:** [/docs/go-pear-gates.md](/docs/go-pear-gates.md).
