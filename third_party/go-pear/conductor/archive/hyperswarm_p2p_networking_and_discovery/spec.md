# Specification: Hyperswarm & HyperDHT P2P Networking Subsystem

## 1. Overview
The goal of this track is to implement the pure Go **Hyperswarm** and **HyperDHT** networking subsystems in `go-pear`, establishing full peer discovery, topic announcement, NAT holepunching, and connection pooling interoperable with the official Holepunch reference implementation ([holepunchto/hyperswarm](https://github.com/holepunchto/hyperswarm) and [holepunchto/hyperdht](https://github.com/holepunchto/hyperdht)).

---

## 2. Gap Analysis vs. Reference JavaScript

| Component / Subsystem | Reference JS (`holepunchto/hyperswarm` & `hyperdht`) | Current `go-pear` Status | Impact / Gap |
| :--- | :--- | :--- | :--- |
| **Hyperswarm Subsystem** | `Hyperswarm` class with `join(topic, opts)`, `leave(topic)`, `connections`, `flush()`, and event emitters | Not implemented | Cannot manage P2P swarms or coordinate discovery sessions. |
| **Peer Discovery Session** | `lib/peer-discovery.js` managing server announcements and client lookups per 32-byte topic | Not implemented | Cannot announce or query topics (such as Hypercore/Hyperdrive discovery keys). |
| **Connection Pooling & Deduplication** | `lib/connection-set.js`, `lib/peer-info.js`, `lib/retry-timer.js` | Not implemented | Inbound and outbound connections are unmanaged without deduplication or retry backoffs. |
| **HyperDHT Kademlia Routing** | `hyperdht` routing table, k-buckets, XOR distance metric, node store | Not implemented | No decentralized network layer for topic routing. |
| **DHT RPC Protocol** | Binary RPC messages over UDP (`ping`, `findNode`, `announce`, `unannounce`, `lookup`) encoded with compact-encoding | Not implemented | Cannot interact with bootstrap nodes or peers on the Holepunch DHT. |
| **UDP Holepunching** | NAT type detection, candidate probing, rendezvous relays, direct UDP stream upgrade | Not implemented | Peers behind symmetric/cone NATs cannot establish direct P2P connections. |
| **CLI Remote Resolution (`pear seed` & `pear run`)** | `pear seed` announces to DHT; `pear run pear://<key>` queries DHT, fetches remote blocks, and launches app | Only local TCP loopback in `pkg/cli` | Cannot resolve remote `pear://` URLs or seed to the public P2P swarm. |

---

## 3. Architecture & Functional Requirements

```
┌────────────────────────────────────────────────────────┐
│                   CLI / Pear Runtime                   │
│          (pear run pear://<key>, pear seed <dir>)      │
└───────────────────────────┬────────────────────────────┘
                            │
┌───────────────────────────▼────────────────────────────┐
│                  Hyperswarm Subsystem                  │
│  ┌──────────────────────────────────────────────────┐  │
│  │ Swarm Manager (pkg/hyperswarm)                   │  │
│  │ (Join, Leave, Flush, Connections, Events)        │  │
│  ├──────────────────────────────────────────────────┤  │
│  │ Peer Discovery & Connection Pool                 │  │
│  │ (PeerDiscovery, ConnectionSet, RetryTimer)       │  │
│  └────────────────────────┬─────────────────────────┘  │
└───────────────────────────┼────────────────────────────┘
                            │
┌───────────────────────────▼────────────────────────────┐
│                  HyperDHT Subsystem                    │
│  ┌──────────────────────────────────────────────────┐  │
│  │ Topic Announcements & Lookups (pkg/hyperdht)     │  │
│  ├──────────────────────────────────────────────────┤  │
│  │ Kademlia Routing Table (k-buckets, XOR distance) │  │
│  ├──────────────────────────────────────────────────┤  │
│  │ DHT RPC Engine & UDP Socket Multiplexer          │  │
│  ├──────────────────────────────────────────────────┤  │
│  │ NAT Traversal & Holepunching Engine              │  │
│  └──────────────────────────────────────────────────┘  │
└───────────────────────────┬────────────────────────────┘
                            │
┌───────────────────────────▼────────────────────────────┐
│      Encrypted Transport & Channel Multiplexing        │
│      (pkg/secretstream Noise XX & pkg/protomux)        │
└────────────────────────────────────────────────────────┘
```

### 3.1 HyperDHT Subsystem (`pkg/hyperdht`)
- **Routing Table:** Kademlia routing tree with 256 k-buckets (bucket size $k=20$), node eviction, ping checks, and XOR metric distance calculations.
- **RPC Protocol:** Binary RPC message framing over UDP using Compact Encoding:
  - `Ping`: Liveness check and external IP reflection.
  - `FindNode`: Returns $k$ closest nodes to a target 32-byte key.
  - `Announce`: Announces peer endpoint for a 32-byte topic key.
  - `Unannounce`: Removes peer endpoint announcement.
  - `Lookup`: Finds announcing peers for a 32-byte topic key.
- **Bootstrap Nodes:** Support connecting to configurable bootstrap addresses (e.g. `dht.holepunch.to:49737` or local test bootstraps).

### 3.2 UDP Holepunching & Direct Connection (`pkg/hyperdht/holepunch`)
- **NAT Traversal:** Address probing with rendezvous relays.
- **Direct UDP Stream:** Upgraded with `pkg/secretstream` (Noise_XX_25519_ChaChaPoly_BLAKE2b) to provide encrypted duplex `net.Conn`.

### 3.3 Hyperswarm Engine (`pkg/hyperswarm`)
- **`Swarm` Core:**
  - `New(opts SwarmOptions) (*Swarm, error)`
  - `Join(topic [32]byte, opts DiscoveryOptions) (*PeerDiscovery, error)`
  - `Leave(topic [32]byte) error`
  - `Flush() error` (waits for all active discovery sessions to settle)
  - `Connections() []*PeerConnection`
- **`PeerDiscovery` Session:**
  - Manages background announce and lookup intervals on HyperDHT.
  - Emits discovered peer candidates to the connection pool.
- **`ConnectionSet` & Deduplication:**
  - Tracks active connections by peer public key (preventing duplicate connections between same peers).
  - Implements `RetryTimer` with exponential backoff and jitter for resilient reconnections.

### 3.4 CLI Sub-command Integration (`pkg/cli`)
- **`pear seed <link|dir>`:** Stages directory, initializes Hyperswarm, joins topic on `drive.DiscoveryKey()`, announces as server, listens for remote peers, and serves Hyperdrive blocks.
- **`pear run <link>`:** Parses `pear://<key>`, derives `discoveryKey`, joins Hyperswarm as client, queries DHT for seeders, streams blocks over Protomux into local cache, and executes the app via GnoVM runtime.

---

## 4. Non-Functional Requirements & Quality Gates
1. **Zero CGO:** Statically linkable pure Go across Linux, macOS, and Windows.
2. **Standard Library First:** Direct use of standard library `net` UDP/TCP sockets and `golang.org/x/crypto`.
3. **High Statement Coverage:** >= 85% test coverage across `pkg/hyperdht` and `pkg/hyperswarm` with simulated multi-node network tests.
