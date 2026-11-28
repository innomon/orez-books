# Implementation Plan: Hyperswarm & HyperDHT P2P Networking Subsystem

## Phase 1: HyperDHT Routing Table & Core Primitives (`pkg/hyperdht`)
- [x] Task: Implement Kademlia XOR distance metric and 256 k-bucket routing table (`pkg/hyperdht/routing.go`).
- [x] Task: Implement DHT node representation (`Node`, `PeerEndpoint`) and candidate sorting.
- [x] Task: Implement compact-encoding serializers for DHT RPC messages (`Ping`, `FindNode`, `Announce`, `Lookup`).
- [x] Task: Write table-driven unit tests for routing table operations, bucket splitting, and XOR distances.

## Phase 2: HyperDHT Network Server & RPC Protocol (`pkg/hyperdht`)
- [x] Task: Implement UDP socket listener and RPC message dispatcher (`pkg/hyperdht/dht.go`).
- [x] Task: Implement `Announce` and `Lookup` handlers with in-memory topic indexing.
- [x] Task: Implement bootstrap node querying and network bootstrapping.
- [x] Task: Write integration tests with in-memory / loopback multi-node DHT clusters.

## Phase 3: Hyperswarm Core & Peer Discovery Engine (`pkg/hyperswarm`)
- [x] Task: Implement `Swarm` struct with keypair management and lifecycle (`pkg/hyperswarm/swarm.go`).
- [x] Task: Implement `PeerDiscovery` sessions managing background announce and lookup loops (`pkg/hyperswarm/discovery.go`).
- [x] Task: Implement `ConnectionSet` and peer deduplication tracking active duplex streams (`pkg/hyperswarm/connections.go`).
- [x] Task: Implement `RetryTimer` with exponential backoff and jitter for resilient reconnection (`pkg/hyperswarm/retry.go`).
- [x] Task: Write unit tests for swarm lifecycle, topic join/leave, connection deduplication, and retry backoffs.

## Phase 2: Transport Upgrade & Protomux Replication Wiring
- [x] Task: Connect Hyperswarm peer streams to `pkg/secretstream` Noise XX encryption.
- [x] Task: Implement automatic binding between incoming/outgoing swarm sockets and `hypercore.Hypercore` / `hyperdrive.Drive` Protomux replication channels.
- [x] Task: Write end-to-end integration tests transferring Hypercore blocks between two swarmed nodes across topics.

## Phase 5: CLI Sub-commands Integration & Verification
- [x] Task: Wire `pear seed` to initialize Hyperswarm, join topic on `DiscoveryKey`, and seed to remote peers.
- [x] Task: Wire `pear run pear://<key>` to resolve remote seeders from DHT, stream Hyperdrive files into local store, and launch GnoVM.
- [x] Task: Run full test suite with coverage (`go test -v -cover ./...`).
- [x] Task: Verify static compilation with `CGO_ENABLED=0 go build -o bin/pear ./cmd/pear`.
