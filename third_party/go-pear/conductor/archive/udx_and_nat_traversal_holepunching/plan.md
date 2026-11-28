# Implementation Plan: UDX Multiplexed Datagram & UDP Holepunching Transport

## Phase 1: UDX Packet Framing & Reliable Sockets (`pkg/udx`)
- [x] Task: Implement UDX binary packet framing, sequence numbers, flags (SYN, ACK, FIN, DATA), and codecs (`pkg/udx/packet.go`).
- [x] Task: Implement `UDXSocket` managing single UDP listener and multiple demultiplexed streams (`pkg/udx/socket.go`).
- [x] Task: Implement `UDXStream` implementing `net.Conn` with sliding window, retransmission, and RTT calculation (`pkg/udx/stream.go`).
- [x] Task: Write table-driven unit tests for packet serialization, packet loss recovery, and throughput over loopback.

## Phase 2: NAT Discovery & Holepunching Protocol (`pkg/udx`, `pkg/hyperdht`)
- [x] Task: Implement NAT mapping prober in HyperDHT to classify NAT type and external address mappings (`pkg/hyperdht/nat.go`).
- [x] Task: Implement DHT holepunch relay exchange RPC messages (`Holepunch` request/response).
- [x] Task: Implement simultaneous UDP punch coordinator with round-trip synchronization (`pkg/udx/holepunch.go`).
- [x] Task: Write integration tests simulating NAT traversal between two simulated firewalled peers.

## Phase 3: Hyperswarm Transport Integration & Verification
- [x] Task: Integrate `UDXSocket` and UDX dialing into `hyperswarm.Swarm` alongside TCP.
- [x] Task: Run full test suite with coverage (`go test -v -cover ./...`).
- [x] Task: Verify static compilation with `CGO_ENABLED=0 go build -o bin/pear ./cmd/pear`.
