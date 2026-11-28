# Specification: UDX Multiplexed Datagram & UDP Holepunching Transport

## 1. Overview
This track delivers the **UDX (Universal Datagram eXtension)** protocol and **NAT Traversal / UDP Holepunching** subsystem for Holepunch in pure Go (`pkg/udx` and `pkg/hyperdht/holepunch.go`).

It enables direct P2P connections between nodes situated behind symmetric/asymmetric NATs and firewalls by exchanging external mapping coordinates over the HyperDHT network and executing coordinated simultaneous UDP holepunching sequences.

---

## 2. Functional Requirements

### 2.1 UDX Reliable Transport Engine (`pkg/udx`)
- **Reliable Packet Framing**: Sequence numbers, ACK/NACK acknowledgments, selective ACKs (SACK), and payload framing.
- **Congestion & Flow Control**: BBR / cubic-style rate limiting and adaptive RTT / RTO estimation.
- **Stream Multiplexing**: `UDXSocket` wrapping multiple concurrent `UDXStream` duplex virtual connections over a single UDP socket port.
- **Interoperability with `net.Conn`**: Seamlessly implements `net.Conn` interface for direct compatibility with SecretStream Noise XX and Protomux.

### 2.2 NAT Traversal & Holepunching (`pkg/udx`, `pkg/hyperdht`)
- **NAT Mapping Detection**: Probes multiple DHT nodes to classify local NAT behavior (Full Cone, Restricted Cone, Port-Restricted Cone, Symmetric).
- **Coordinate Exchange Protocol**: Relays candidate endpoints (Local IP/Port, Public IP/Port, NAT Type) through intermediate DHT rendezvous nodes.
- **Simultaneous UDP Holepunching**: Coordinates synchronous burst probing between two firewalled peers to open bidirectional NAT state table entries.

---

## 3. Architecture & Constraints
- **Zero CGO**: Pure Go implementation compiling with `CGO_ENABLED=0`.
- **Holepunch UDX Interoperability**: Compatible with `holepunchto/udx-native` and `holepunchto/hyperswarm` holepunching flow.
