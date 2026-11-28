# Replication Gating & Node Access Control in `go-pear`

## 1. Executive Summary

This document specifies the architecture and implementation design for restricting data replication in `go-pear` based on configuration.
Currently, `go-pear` operates in an open replication mode: any peer that discovers a topic or Hypercore discovery key over the Holepunch Distributed Hash Table (DHT) or direct TCP/UDX transport can replicate blocks if they perform a valid capability handshake.

To support private swarms, permissioned clusters, and protection against untrusted or malicious nodes, `go-pear` introduces **Replication Gating** with three operational levels:

1. **`all` (Unrestricted / Permissive):** Baseline default behavior. Any node discovering the discovery key can connect and replicate.
2. **`whitelist` (Allow-List / Strict Default-Deny):** Only nodes whose cryptographic public keys are explicitly declared in the configuration can connect and replicate.
3. **`blacklist` (Deny-List / Default-Allow):** All nodes are allowed to replicate except those whose public keys are explicitly blacklisted.

---

## 2. Peer Identity Mechanics in `go-pear`

In distributed peer-to-peer networks, traditional identifiers like IP addresses and port numbers are ephemeral, subject to NAT sharing, and easily spoofed. `go-pear` leverages the cryptographic identity already established in the transport stack.

### 2.1 Cryptographic Identity via Noise XX

All encrypted peer streams in `go-pear` pass through `SecretStream` ([/pkg/secretstream/conn.go](/pkg/secretstream/conn.go)), implementing the Noise XX handshake protocol (`Noise_XX_25519_ChaChaPoly_BLAKE2b`):

* During the mutual Noise handshake, both parties authenticate their 32-byte Curve25519 static public keys.
* A peer cannot impersonate another node without knowledge of that node's private static key.
* The authenticated remote public key is exposed via `secConn.RemotePublicKey()` and tracked on active connections in `hyperswarm.PeerConnection` ([/pkg/hyperswarm/connections.go](/pkg/hyperswarm/connections.go)).

### 2.2 Canonical Node Representation

* **Hex String:** A 64-character lowercase hexadecimal string (`hex.EncodeToString(pk[:])`) is the canonical format for human and configuration interfaces.
* **Byte Array:** Internally represented as `[32]byte` for zero-allocation map lookups and memory efficiency.

---

## 3. Configuration Specification

Per `go-pear` architectural constraints, no external CLI frameworks (such as `spf13/cobra` or `pflag`) or heavy configuration parsers are permitted. Configuration relies strictly on the Go standard library (`encoding/json`, `flag`).

### 3.1 Configuration File (`pear.json` / `--config <path>`)

The configuration file can define replication rules at the root or within a scoped runtime block:

```json
{
  "replication": {
    "mode": "whitelist",
    "whitelist": [
      "9a1f2b3c4d5e6f708192a3b4c5d6e7f80123456789abcdef0123456789abcdef",
      "8d249f3e1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e"
    ],
    "blacklist": [
      "deadbeef0123456789abcdef0123456789abcdef0123456789abcdefdeadbeef"
    ]
  }
}
```

### 3.2 Handcrafted CLI Flags

Subcommands such as `pear seed` and `pear run` in [/pkg/cli/commands.go](/pkg/cli/commands.go) support direct flag overrides:

* `--replication-mode=<all|whitelist|blacklist>`: Sets the gating mode (default: `all`).
* `--allow-node=<hex_pubkey>`: Adds a node key to the whitelist (comma-separated or repeatable).
* `--deny-node=<hex_pubkey>`: Adds a node key to the blacklist (comma-separated or repeatable).

### 3.3 Conflict Resolution & Precedence

* **Precedence:** Explicit CLI flags take precedence over configuration file values.
* **Overlap Handling:** If a node public key is present in both `whitelist` and `blacklist`, `whitelist` membership takes precedence (or the configuration parser returns an explicit validation error during initialization).
* **Empty Whitelist in Whitelist Mode:** Enforces strict default-deny (no external peers are permitted to replicate; prevents accidental data leaks).
* **Empty Blacklist in Blacklist Mode:** Enforces default-allow (identical to `all`).

---

## 4. Architectural Design Options

Three architectural approaches were evaluated:

### Option 1: Swarm Transport-Level Gate (`pkg/hyperswarm`)

Filter connections directly within the Hyperswarm connection manager ([/pkg/hyperswarm/swarm.go](/pkg/hyperswarm/swarm.go)).

* **Inbound:** In `s.handleInbound()`, inspect `secConn.RemotePublicKey()` immediately after `secretstream.Upgrade()`. If disallowed by policy, terminate the connection immediately before adding to `s.connections` or triggering `connHandlers`.
* **Outbound:** In `s.maybeConnect()` and `s.ConnectDirect()`, consult the policy prior to dialing. Disallowed peers are never dialed.
* **Tradeoffs:**
  * *Pros:* Maximum resource and bandwidth savings; unauthorized peers are rejected before Protomux multiplexer channels or buffers are allocated.
  * *Cons:* Blocks all peer-to-peer traffic between the nodes, preventing non-replication features (e.g. DHT routing or Hyperbeam tunnels) if shared across the same swarm.

### Option 2: Protomux Channel Gate (`pkg/hypercore` / `pkg/corestore`)

Filter at the channel attachment layer when the `hypercore/alpha` Protomux channel is opened.

* In `corestore.Attach()` or `hypercore.AttachReplicator()`, inspect the remote node's public key. If disallowed, reject opening the channel or fail the capability handshake.
* **Tradeoffs:**
  * *Pros:* Precise control over Hypercore replication without affecting other protocols; transport-agnostic.
  * *Cons:* Incurs TCP and Noise handshake overhead for disallowed nodes; does not prevent repeated reconnection spam from denied nodes.

### Option 3: Dual-Stage Layered Policy Engine (Recommended Best Design)

A decoupled policy module ([/pkg/policy](/pkg/policy)) with two complementary enforcement gates:

1. **Primary Transport Gate (Fast Drop):** An authorizer hook in Hyperswarm drops unauthorized inbound connections and cancels outbound dials.
2. **Secondary Corestore Gate (Defense-in-Depth):** Corestore and Hypercore verify peer keys upon replication channel binding, ensuring access control even if replication connections arrive via custom non-swarm transports (e.g., IPC, direct TCP, mock streams).
3. **Active Connection Eviction:** When configuration is updated or reloaded at runtime, any existing connections violating the new policy are terminated immediately.

---

## 5. Comparison Matrix

| Evaluation Dimension | Option 1: Swarm Gate Only | Option 2: Channel Gate Only | Option 3: Dual-Stage Policy Engine (Recommended) |
| :--- | :--- | :--- | :--- |
| **Bandwidth & CPU Conservation** | High (early drop) | Low (after full handshake) | **Highest** (drops early + eliminates wasted cycles) |
| **Non-Replication Protocol Isolation** | Low (blocks all swarm protocols) | High (only blocks replication) | **Configurable** (can isolate swarm or channel) |
| **Transport Independence** | Low (tied to Hyperswarm) | High (covers any `net.Conn`) | **High** (safeguards swarm and arbitrary conns) |
| **Dynamic Eviction on Policy Change** | Manual connection termination | Manual channel teardown | **Built-in** (evicts connection and replicator session) |
| **Architectural Modularity** | Couples Hyperswarm to config | Couples Hypercore to config | **High** (clean, zero-dependency `pkg/policy`) |

---

## 6. Implementation Architecture

### 6.1 Policy Engine Interface (`pkg/policy`)

```go
package policy

import (
    "encoding/hex"
    "errors"
    "fmt"
    "sync"
)

type Mode string

const (
    ModeAllAllowed Mode = "all"
    ModeWhitelist  Mode = "whitelist"
    ModeBlacklist  Mode = "blacklist"
)

type ReplicationPolicy struct {
    mu        sync.RWMutex
    mode      Mode
    whitelist map[[32]byte]struct{}
    blacklist map[[32]byte]struct{}
}

func New(mode Mode) *ReplicationPolicy {
    return &ReplicationPolicy{
        mode:      mode,
        whitelist: make(map[[32]byte]struct{}),
        blacklist: make(map[[32]byte]struct{}),
    }
}

func (p *ReplicationPolicy) IsAllowed(nodePK [32]byte) bool {
    p.mu.RLock()
    defer p.mu.RUnlock()

    switch p.mode {
    case ModeWhitelist:
        _, ok := p.whitelist[nodePK]
        return ok
    case ModeBlacklist:
        _, blocked := p.blacklist[nodePK]
        return !blocked
    case ModeAllAllowed:
        fallthrough
    default:
        return true
    }
}

func (p *ReplicationPolicy) SetMode(m Mode) {
    p.mu.Lock()
    defer p.mu.Unlock()
    p.mode = m
}

func (p *ReplicationPolicy) AddWhitelist(key [32]byte) {
    p.mu.Lock()
    defer p.mu.Unlock()
    p.whitelist[key] = struct{}{}
}

func (p *ReplicationPolicy) AddBlacklist(key [32]byte) {
    p.mu.Lock()
    defer p.mu.Unlock()
    p.blacklist[key] = struct{}{}
}
```

### 6.2 Hyperswarm Integration Hook

In [/pkg/hyperswarm/swarm.go](/pkg/hyperswarm/swarm.go):

```go
// SwarmOptions configuration extension
type SwarmOptions struct {
    KeyPair    *secretstream.KeyPair
    Port       int
    Bootstrap  []string
    Authorizer func(remotePK [32]byte) bool // Optional policy gate
}

// In handleInbound() after secretstream upgrade:
peerPK := secConn.RemotePublicKey()
if s.authorizer != nil && !s.authorizer(peerPK) {
    _ = secConn.Close()
    return
}

// In maybeConnect() before dialing:
if s.authorizer != nil && !s.authorizer(peer.PublicKey) {
    return
}
```

### 6.3 Corestore Integration

In [/pkg/corestore/replicate.go](/pkg/corestore/replicate.go):

```go
func (cs *Corestore) AttachWithPolicy(mux *protomux.Multiplexer, isInitiator bool, handshakeHash [32]byte, remotePK [32]byte, pol *policy.ReplicationPolicy) (*ReplicationSession, error) {
    if pol != nil && !pol.IsAllowed(remotePK) {
        return nil, errors.New("replication: peer blocked by policy")
    }
    return cs.Attach(mux, isInitiator, handshakeHash)
}
```

---

## 7. Dynamic Reload & Eviction Workflow

When operating a persistent daemon or seeder (`pear seed`):

1. **Reload Trigger:** The node receives a reload signal (e.g. SIGHUP or an admin API/TUI action) or configuration file change.
2. **Atomic Update:** The `ReplicationPolicy` acquires a write lock and swaps the whitelist/blacklist mappings.
3. **Active Connection Sweep:**
   * Iterate over `swarm.Connections()`.
   * For each active `PeerConnection`, evaluate `policy.IsAllowed(peer.RemotePublicKey)`.
   * If a currently active peer is no longer permitted, close its connection immediately (`peer.Conn.Close()`).
4. **State Consistency:** Protomux channels attached to that connection automatically terminate upon stream closure, stopping block replication cleanly without Merkle tree corruption.

---

## 8. Verification & Testing Strategy

1. **Unit Tests (`pkg/policy`):**
   * Mode transitions (`all` -> `whitelist` -> `blacklist`).
   * Hex encoding/decoding and error handling on malformed keys.
   * Concurrent read/write stress tests for thread safety.
2. **Swarm Integration Tests (`pkg/hyperswarm`):**
   * Assert blacklisted peer cannot establish a connection on inbound dial.
   * Assert whitelisted peer connects successfully while non-whitelisted peer is rejected.
3. **Replication End-to-End Tests (`tests/`):**
   * Two Hypercore nodes running over Hyperswarm.
   * Verify block downloads succeed under `all` and valid `whitelist`.
   * Verify block downloads fail or disconnect immediately when the leeching node is blacklisted.
