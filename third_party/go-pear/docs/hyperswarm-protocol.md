# Hyperswarm & HyperDHT Protocol Specification & Architecture

This document provides a comprehensive technical overview of the **Hyperswarm & HyperDHT Networking Subsystem**, its architectural design, Kademlia routing algorithms, binary RPC message specifications, and the exact functionality mapping between the reference JavaScript implementations ([holepunchto/hyperswarm](https://github.com/holepunchto/hyperswarm), [holepunchto/hyperdht](https://github.com/holepunchto/hyperdht)) and this pure Go implementation ([go-pear](/pkg/hyperswarm/), [/pkg/hyperdht/](/pkg/hyperdht/)).

---

## 1. What is Hyperswarm and Why is it Needed?

### 1.1 Overview
**Hyperswarm** is the peer-to-peer networking, swarm discovery, and encrypted connection orchestration layer for the Holepunch ecosystem. It connects distributed nodes across public and private networks using a Kademlia-based Distributed Hash Table (**HyperDHT**).

Hyperswarm enables nodes to find each other using 32-byte **topics** (typically the `DiscoveryKey` of a Hypercore or Hyperdrive) without central servers, trackers, or static IP registries. Once discovered, peers automatically establish end-to-end encrypted [SecretStream](/pkg/secretstream/) (Noise XX) sessions and multiplex protocol channels with [Protomux](/pkg/protomux/).

```
┌─────────────────────────────────────────────────────────────┐
│                      Application Layer                      │
│                  (Pear Apps, GnoVM, CLI)                    │
├─────────────────────────────────────────────────────────────┤
│                    Hyperswarm Swarm Engine                  │
│       (/pkg/hyperswarm/swarm.go, discovery.go, retry.go)    │
├──────────────────────────────┬──────────────────────────────┤
│    Encrypted Connection Pool │          HyperDHT            │
│  (/pkg/hyperswarm/connections)│  (/pkg/hyperdht/dht.go)     │
├──────────────────────────────┼──────────────────────────────┤
│   SecretStream (Noise XX)    │   Kademlia XOR Routing Table │
│  (/pkg/secretstream/noise.go)│  (/pkg/hyperdht/routing.go)  │
├──────────────────────────────┼──────────────────────────────┤
│         TCP Transport        │        UDP Transport         │
│     (Peer-to-Peer Data)      │     (DHT Discovery & RPC)    │
└──────────────────────────────┴──────────────────────────────┘
```

### 1.2 Why Hyperswarm is Needed
1. **Decentralized Topic Discovery:** Peers announce and query 32-byte topics on a distributed DHT instead of relying on centralized rendezvous servers or DNS seeds.
2. **End-to-End Authenticated Encryption:** Every connection is immediately upgraded to a Noise XX stream, ensuring mutual authentication via Curve25519 static public keys, PFS (Perfect Forward Secrecy), and ChaCha20-Poly1305 payload encryption.
3. **Connection Pooling & Deduplication:** Prevents redundant connections between nodes announcing multiple shared topics.
4. **Resilient Reconnection:** Employs exponential backoff with randomized jitter to manage network partitions and ephemeral peer lifecycles.
5. **Direct Integration with Hypercore & Hyperdrive:** Bridges network sockets directly into Protomux replication channels without manual socket glue.

---

## 2. Core Features

- **Kademlia XOR Metric Routing:** 256 $k$-buckets with bucket size $k=20$, standard XOR distance metric calculation, and closest-node candidate sorting.
- **Binary Compact-Encoding RPC:** Zero-JSON binary protocol for DHT control messages (`Ping`, `FindNode`, `Announce`, `Unannounce`, `Lookup`).
- **Topic Announcements & Lookups:** Supports simultaneous server (announcing) and client (searching) discovery sessions per topic.
- **Peer Deduplication & In-Flight Dial Protection:** Prevents duplicate duplex connections between identical public keys and eliminates race conditions during concurrent lookup sweeps.
- **Noise XX SecretStream Transport:** Mutual public key authentication and wire encryption.
- **Multiplexed Replication:** Seamlessly attaches `hypercore.Hypercore` and `hyperdrive.Drive` instances onto established swarms over Protomux.
- **Zero CGO Pure Go:** 100% CGO-free, cross-compilable, and statically linkable.

---

## 3. HyperDHT Protocol & Specifications

### 3.1 Kademlia XOR Metric & Routing Table
Nodes and topics are identified by 32-byte binary keys ($256$ bits).

#### Distance Metric
The distance $d(x, y)$ between two 32-byte identifiers $x$ and $y$ is computed as their bitwise XOR:
$$d(x, y) = x \oplus y$$

#### Bucket Index
For a local node ID $L$ and remote ID $R$:
$$\text{BucketIndex}(L, R) = 255 - \text{LeadingZeros}(L \oplus R)$$
Nodes sharing a longer common bit prefix fall into higher-indexed buckets.

#### Table Sizing
- **Number of Buckets:** 256
- **Bucket Capacity ($k$):** 20 nodes per bucket
- **Replacement Policy:** Least Recently Used (LRU) eviction

---

### 3.2 HyperDHT Binary RPC Message Formats

DHT RPC packets are transmitted over UDP and encoded using Holepunch Compact-Encoding (`/pkg/compactenc/`).

```
┌──────────────┬──────────────────┬────────────────────────────┐
│ Type (1 Byte)│ TransID (8 Bytes)│    Payload (Var-Length)    │
└──────────────┴──────────────────┴────────────────────────────┘
```

#### Message Types
| Type ID | Message Name | Direction | Description |
|---|---|---|---|
| `0x00` | `Ping` | Request / Response | Heartbeat and round-trip latency check |
| `0x01` | `FindNode` | Request / Response | Queries $k$ closest nodes to a 32-byte target ID |
| `0x02` | `Announce` | Request / Response | Announces a server peer endpoint for a 32-byte topic |
| `0x03` | `Unannounce` | Request / Response | Removes a server peer endpoint from a topic |
| `0x04` | `Lookup` | Request / Response | Queries all active peer endpoints registered for a topic |

#### Payload Schemas

##### 1. Ping (`0x00`)
```
Request:  [Type: 0x00] [TransID: uint64] [SenderID: 32B]
Response: [Type: 0x00] [TransID: uint64] [SenderID: 32B]
```

##### 2. FindNode (`0x01`)
```
Request:  [Type: 0x01] [TransID: uint64] [SenderID: 32B] [TargetID: 32B]
Response: [Type: 0x01] [TransID: uint64] [SenderID: 32B] [NodesCount: cenc_uint]
          ↳ Repeated [NodeID: 32B] [IP: 4B or 16B] [Port: uint16]
```

##### 3. Announce (`0x02`)
```
Request:  [Type: 0x02] [TransID: uint64] [SenderID: 32B] [Topic: 32B] [Port: uint16]
Response: [Type: 0x02] [TransID: uint64] [SenderID: 32B] [Success: 1B]
```

##### 4. Unannounce (`0x03`)
```
Request:  [Type: 0x03] [TransID: uint64] [SenderID: 32B] [Topic: 32B]
Response: [Type: 0x03] [TransID: uint64] [SenderID: 32B] [Success: 1B]
```

##### 5. Lookup (`0x04`)
```
Request:  [Type: 0x04] [TransID: uint64] [SenderID: 32B] [Topic: 32B]
Response: [Type: 0x04] [TransID: uint64] [SenderID: 32B] [PeersCount: cenc_uint]
          ↳ Repeated [PeerID: 32B] [PublicKey: 32B] [IP: 4B or 16B] [Port: uint16]
```

---

## 4. Hyperswarm Swarm Orchestration

### 4.1 Discovery & Connection Flow

```mermaid
sequenceDiagram
    autonumber
    actor Alice as Seeder (Alice)
    participant DHT as HyperDHT Network
    actor Bob as Leecher (Bob)

    Note over Alice,Bob: Topic = Hypercore / Drive DiscoveryKey (32 Bytes)

    Alice->>DHT: Announce(Topic, AliceTCPPort)
    DHT-->>Alice: Announce Response (OK)

    Bob->>DHT: Lookup(Topic)
    DHT-->>Bob: Peers: [Alice Endpoint (IP, Port, PublicKey)]

    Bob->>Alice: TCP Dial (AliceIP:AlicePort)
    Note over Bob,Alice: SecretStream Noise_XX Handshake
    Bob->>Alice: Handshake Step 1 (Ephemeral ->)
    Alice->>Bob: Handshake Step 2 (<- Ephemeral, Static, Payload)
    Bob->>Alice: Handshake Step 3 (Static, Payload ->)

    Note over Alice,Bob: Connection Upgraded & Authenticated
    Bob->>Alice: Protomux Channel ("hypercore/alpha") Open & Handshake
    Alice-->>Bob: Protomux Channel Open & Sync
    Bob->>Alice: Request Blocks / Drive Metadata
    Alice-->>Bob: Stream Block Data
```

### 4.2 Connection Deduplication & In-Flight Protection
- **Remote Public Key Canonical ID:** Once Noise XX completes, the remote peer's verified Curve25519 static public key is used as the unique identifier in `ConnectionSet`.
- **Duplicate Connection Drop:** If an incoming connection matches an existing active session, the new connection is gracefully closed.
- **In-Flight Dial Locks:** `pendingDials[[32]byte]bool` prevents multiple concurrent goroutines from initiating simultaneous TCP connections to the same target endpoint during discovery sweeps.

### 4.3 Exponential Retry & Jitter
- **Backoff Formula:** $\text{Delay} = \min(\text{Initial} \times 2^{\text{retries}}, \text{Max})$
- **Parameters:**
  - $\text{Initial Backoff} = 250\text{ ms}$
  - $\text{Max Backoff} = 8\text{ s}$
  - $\text{Jitter} = \pm 20\%$ randomization to prevent thundering herd problems.

---

## 5. Functionality Mapping: Go (`go-pear`) vs Reference JS

| Functionality / Component | JavaScript Reference (`holepunchto`) | Pure Go Implementation (`go-pear`) | Status |
|---|---|---|---|
| **Kademlia XOR Metric** | `k-bucket`, `hyperdht/lib/routing-table.js` | [`pkg/hyperdht/routing.go`](/pkg/hyperdht/routing.go) | ✅ Fully Interoperable |
| **K-Bucket Table ($k=20$)** | `k-bucket` | [`pkg/hyperdht/routing.go:RoutingTable`](/pkg/hyperdht/routing.go#L50-L150) | ✅ Fully Interoperable |
| **DHT Binary RPC Protocol** | `hyperdht/lib/rpc.js`, `compact-encoding` | [`pkg/hyperdht/rpc.go`](/pkg/hyperdht/rpc.go) | ✅ Fully Interoperable |
| **DHT Server & UDP Multiplexer**| `hyperdht/lib/dht.js` | [`pkg/hyperdht/dht.go:DHT`](/pkg/hyperdht/dht.go#L40-L120) | ✅ Fully Interoperable |
| **Topic Announce & Lookup** | `hyperdht/lib/announcer.js`, `lookup.js` | [`pkg/hyperdht/dht.go:Announce,Lookup`](/pkg/hyperdht/dht.go#L200-L310) | ✅ Fully Interoperable |
| **Swarm Orchestrator** | `hyperswarm/index.js` | [`pkg/hyperswarm/swarm.go:Swarm`](/pkg/hyperswarm/swarm.go#L20-L80) | ✅ Fully Interoperable |
| **Discovery Sessions** | `hyperswarm/lib/peer-discovery.js` | [`pkg/hyperswarm/discovery.go:PeerDiscovery`](/pkg/hyperswarm/discovery.go#L15-L85) | ✅ Fully Interoperable |
| **Connection Pool & Dedup** | `hyperswarm/lib/connection-pool.js` | [`pkg/hyperswarm/connections.go:ConnectionSet`](/pkg/hyperswarm/connections.go#L15-L75) | ✅ Fully Interoperable |
| **Exponential Retry & Jitter**| `hyperswarm/lib/retry-timer.js` | [`pkg/hyperswarm/retry.go:RetryTimer`](/pkg/hyperswarm/retry.go#L15-L65) | ✅ Fully Interoperable |
| **Noise XX Transport Upgrade**| `@hyperswarm/secret-stream` | [`pkg/secretstream/noise.go:Upgrade`](/pkg/secretstream/noise.go) | ✅ Fully Interoperable |
| **Hypercore Auto-Replication** | `hypercore/lib/replicator.js` | [`pkg/hypercore/replicator.go`](/pkg/hypercore/replicator.go), [`pkg/hyperswarm/replicate_test.go`](/pkg/hyperswarm/replicate_test.go) | ✅ Fully Interoperable |

---

## 6. Usage Examples

### 6.1 Programmatic Swarm Setup in Go

```go
package main

import (
    "context"
    "fmt"
    "net"

    "go-pear/pkg/hypercore"
    "go-pear/pkg/hyperswarm"
    "go-pear/pkg/protomux"
)

func main() {
    // 1. Initialize a Hypercore
    core := hypercore.New(nil, nil)
    topic := core.DiscoveryKey

    // 2. Start Hyperswarm instance
    swarm, err := hyperswarm.New(hyperswarm.SwarmOptions{Port: 0})
    if err != nil {
        panic(err)
    }
    defer swarm.Close()

    var handshakeHash [32]byte
    handshakeHash[0] = 0x42

    // 3. Register connection handler
    swarm.OnConnection(func(conn net.Conn, peer *hyperswarm.PeerConnection) {
        mux := protomux.NewMultiplexer(conn)
        _, _ = core.AttachReplicator(mux, peer.IsInitiator, handshakeHash)
    })

    // 4. Join topic as server & client
    _, _ = swarm.Join(topic, hyperswarm.DiscoveryOptions{
        Server: true,
        Client: true,
    })
    _ = swarm.Flush()

    fmt.Printf("Seeding Hypercore pear://%x on port %d\n", core.Key, swarm.Port())
}
```

### 6.2 CLI Usage

#### Seeding a Drive or Directory
```bash
# Seed local application directory to Hyperswarm P2P network
pear seed ./my-app --port 49999

# Seed existing Pear link
pear seed pear://0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef
```

#### Running a Remote Pear Application
```bash
# Discover remote seeders via HyperDHT, sync files, and execute in GnoVM runtime
pear run pear://0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef
```
