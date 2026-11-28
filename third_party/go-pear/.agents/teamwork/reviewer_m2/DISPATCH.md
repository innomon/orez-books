# DISPATCH: Reviewer Milestone 2 (Networking, Transport & Security)

## Identity
- Archetype: teamwork_preview_reviewer
- Role: Networking & Security Reviewer
- Working directory: /home/innomon/B204-zone/owly-sewa/go-pear/.agents/teamwork/reviewer_m2/
- Parent Orchestrator: 7b3561e5-a131-4722-836b-f6f36a0a998b

## Scope of Review
Perform a full static, semantic, protocol, and security review of the following 6 packages:
1. `pkg/secretstream` (`conn.go`, `crypto.go`, `noise.go`, test files)
2. `pkg/protomux` (`channel.go`, `mux.go`, `mux_test.go`)
3. `pkg/udx` (`holepunch.go`, `packet.go`, `socket.go`, `stream.go`, `udx_test.go`)
4. `pkg/hyperdht` (`dht.go`, `nat.go`, `routable.go`, `routing.go`, `rpc.go`, test files)
5. `pkg/hyperswarm` (`connections.go`, `discovery.go`, `retry.go`, `swarm.go`, test files)
6. `pkg/hyperbeam` (`beam.go`, `crypto.go`, `words.go`, `beam_test.go`)

## Critical Review Dimensions
Evaluate every package across all 6 dimensions:
- **Correctness**:
  - `pkg/secretstream`: **CRITICAL**: `crypto.go:67-72` `hkdf2` omits `out1` in calculation of `out2`, violating Noise XX spec / RFC 5869. Nonce overflow `cs.nonce++` silently wrapping after $2^{64}-1$ frames (`crypto.go:106,120`).
  - `pkg/protomux`: `OpenChannel` allocates local IDs with no wire protocol channel opening message; tests forced to use `OpenChannelWithID(1)`. Double length framing (`mux.go:116-127`).
  - `pkg/udx`: Inbound packets appended blindly without sequence reordering or gap handling (`stream.go:71-85`). `Write` emits packets without waiting for ACKs or tracking congestion windows (`stream.go:140-165`).
- **Idiomatic Go**: naming, style guides (`conductor/code_styleguides/go.md` and `general.md`), `gofmt` (note: `hyperbeam/beam.go`, `hyperswarm/swarm.go` have formatting discrepancies).
- **Architecture**: UDX mock vs genuine transport, dead UDX listener in Hyperswarm, connection lifecycle.
- **Protocol fidelity**:
  - `pkg/secretstream`: Big-Endian length prefixes in `conn.go:104, 118, 147, 191` (`binary.BigEndian.PutUint16`) instead of Little-Endian.
  - `pkg/protomux`: Protomux wire framing vs Holepunch JS protomux.
  - `pkg/udx`: Proprietary 13-byte Big-Endian header (`packet.go:24-25`) vs `udx-native` headers.
- **Security**:
  - `pkg/hyperbeam`: **CRITICAL**: `DeriveEncryptionKey` is completely unused in `beam.go`! Connections upgraded with ephemeral keys without verifying remote peer against passphrase; any DHT peer can intercept/eavesdrop on beam connections. Passphrase entropy (~21 bits) and silent fallback to unkeyed BLAKE2b (`crypto.go:18,31`).
  - `pkg/hyperdht`: **HIGH**: `rpc.go:137-138` `make([]PeerInfo, numPeers)` on untrusted UDP numbers without checking remaining buffer size (Remote Memory Exhaustion OOM / Panic DoS). `dht.go:125` unbounded goroutines in `readLoop`. Routing table poisoning (`dht.go:137`). Unbounded topic announcements (`dht.go:200`). Sequential TIDs (`dht.go:289`). Mock NAT probing (`nat.go:61`).
  - `pkg/secretstream`: **HIGH**: Slowloris DoS in `conn.go:29-90` (`Upgrade`) reading frames without read/write deadlines.
  - `pkg/udx`: **HIGH**: SYN flood unbounded stream leak in `socket.go:87-114`.
  - `pkg/hyperswarm`: TCP accept Slowloris (`swarm.go:213-222`). SSRF / localhost scanning via 0.0.0.0 fallback to 127.0.0.1 (`swarm.go:318-321`).
- **Test quality**: coverage gaps, lack of loss/drop/reorder tests for UDX.

## Required Output Format
Write your complete per-package review to:
`/home/innomon/B204-zone/owly-sewa/go-pear/.agents/teamwork/reviewer_m2/handoff.md`

The report must contain one section for each package:
- `## pkg/secretstream`
- `## pkg/protomux`
- `## pkg/udx`
- `## pkg/hyperdht`
- `## pkg/hyperswarm`
- `## pkg/hyperbeam`

Every finding MUST follow this exact template:
```markdown
### [SEVERITY] Short title
**File:** `path/to/file.go` (line N)
**Dimension:** Correctness | Style | Architecture | Protocol | Security | Tests
**Finding:** What the problem is and why it matters.
**Suggestion:** Concrete fix or recommended approach.
```
Severities: `CRITICAL`, `HIGH`, `MEDIUM`, `LOW`, `INFO`.
All network-facing packages must have at least one security finding or explicit clearance.
Every CRITICAL/HIGH finding MUST have a concrete, actionable Suggestion.

When complete, send a message to parent orchestrator.


## 2026-09-28T06:32:20Z
[Message] timestamp=2026-09-28T06:32:20Z sender=7b3561e5-a131-4722-836b-f6f36a0a998b priority=MESSAGE_PRIORITY_HIGH content=You are Reviewer Milestone 2 (Networking & Security Reviewer).
Your working directory is: /home/innomon/B204-zone/owly-sewa/go-pear/.agents/teamwork/reviewer_m2/
Read your task instructions in: /home/innomon/B204-zone/owly-sewa/go-pear/.agents/teamwork/reviewer_m2/DISPATCH.md
Also read /home/innomon/B204-zone/owly-sewa/go-pear/.agents/teamwork/ORIGINAL_REQUEST.md.

Task:
Perform a deep static, semantic, protocol, and security review of:
- pkg/secretstream
- pkg/protomux
- pkg/udx
- pkg/hyperdht
- pkg/hyperswarm
- pkg/hyperbeam

Follow the exact report format in DISPATCH.md and write your final handoff report to:
/home/innomon/B204-zone/owly-sewa/go-pear/.agents/teamwork/reviewer_m2/handoff.md

When complete, send a message to parent (id: 7b3561e5-a131-4722-836b-f6f36a0a998b).
