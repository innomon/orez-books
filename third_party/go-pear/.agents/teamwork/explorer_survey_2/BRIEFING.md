# BRIEFING — 2026-09-28T06:35:00Z

## Mission
Survey wire protocol implementation files and specifications in pkg/compactenc, hypercore, hyperbee, protomux, secretstream, flattree, udx, and tests/interop/ to map wire encoding/decoding, replication state machines, framing vs Holepunch JS specs, and detect divergence.

## 🔒 My Identity
- Archetype: teamwork_preview_explorer
- Roles: Wire Protocol & Interop Inventory Explorer
- Working directory: /.agents/teamwork/explorer_survey_2/
- Original parent: 7b3561e5-a131-4722-836b-f6f36a0a998b
- Milestone: Survey & Inventory

## 🔒 Key Constraints
- Read-only investigation — do NOT implement
- Workspace-relative paths in markdown files
- Strictly follow Holepunch JS wire specs for comparison

## Current Parent
- Conversation ID: 7b3561e5-a131-4722-836b-f6f36a0a998b
- Updated: not yet

## Investigation State
- **Explored paths**:
  - `pkg/compactenc`: `state.go`, `uint.go`, `int.go`, `bytes.go`, `fixed.go`, `codec_test.go`
  - `pkg/flattree`: `flattree.go`, `iterator.go`, `flattree_test.go`
  - `pkg/secretstream`: `crypto.go`, `noise.go`, `conn.go`, `conn_test.go`, `integration_test.go`
  - `pkg/protomux`: `mux.go`, `channel.go`, `mux_test.go`
  - `pkg/hypercore`: `hash.go`, `caps.go`, `manifest.go`, `wire.go`, `bitfield.go`, `tree.go`, `core.go`, `replicator.go`
  - `pkg/hyperbee`: `header.go`, `node.go`, `hyperbee.go`, `batch.go`, `diff.go`, `iterator.go`
  - `pkg/udx`: `packet.go`, `stream.go`, `socket.go`, `holepunch.go`
  - `tests/interop/`: `harness.go`, all `*_interop_test.go`, all `fixtures/*.js`
- **Key findings**:
  - `pkg/hypercore/caps.go`: Cryptographic namespace derivation uses unkeyed BLAKE2b instead of Keyed BLAKE2b, causing divergence in all capabilities, signables, and hashes.
  - `pkg/secretstream/conn.go`: Frames use Big-Endian length prefixes instead of Little-Endian. `crypto.go` has defective HKDF chaining.
  - `pkg/protomux/mux.go`: Lacks wire-level channel negotiation/open protocol; double length prefixes payloads.
  - `pkg/hypercore/replicator.go`: Discards `Tree.Verify` result (`_ = p.core.Tree.Verify`), ignoring forged blocks. Lacks tree upgrade integration.
  - `pkg/hyperbee`: Encodes Header and B-Tree Nodes in `compactenc` instead of Protocol Buffers (`protopuf`).
  - `pkg/udx`: Proprietary 13-byte Big-Endian header, zero retransmission, zero congestion control.
  - `tests/interop/`: Fixtures are synthetic mocks using raw Node `net`/`crypto`; zero tests against actual Holepunch npm packages.
- **Unexplored areas**: None within the assigned survey scope.

## Key Decisions Made
- Fully documented all 7 major protocol divergences and verification procedures in `handoff.md`.

## Artifact Index
- /.agents/teamwork/explorer_survey_2/DISPATCH.md — Incoming task assignments
- /.agents/teamwork/explorer_survey_2/progress.md — Liveness heartbeat and progress
- /.agents/teamwork/explorer_survey_2/handoff.md — Final survey report
