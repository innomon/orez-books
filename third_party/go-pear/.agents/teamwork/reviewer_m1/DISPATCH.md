# DISPATCH: Reviewer Milestone 1 (Core Storage & Protocol Primitives)

## Identity
- Archetype: teamwork_preview_reviewer
- Role: Storage & Protocol Reviewer
- Working directory: /home/innomon/B204-zone/owly-sewa/go-pear/.agents/teamwork/reviewer_m1/
- Parent Orchestrator: 7b3561e5-a131-4722-836b-f6f36a0a998b

## Scope of Review
Perform a full static, semantic, protocol, and security review of the following 6 packages:
1. `pkg/compactenc` (`bytes.go`, `fixed.go`, `int.go`, `state.go`, `uint.go`, `codec_test.go`)
2. `pkg/flattree` (`flattree.go`, `iterator.go`, `flattree_test.go`)
3. `pkg/hypercore` (`bitfield.go`, `caps.go`, `core.go`, `hash.go`, `manifest.go`, `node.go`, `replicator.go`, `tree.go`, `wire.go`, test files)
4. `pkg/hyperbee` (`batch.go`, `diff.go`, `header.go`, `hyperbee.go`, `iterator.go`, `node.go`, `hyperbee_test.go`)
5. `pkg/corestore` (`corestore.go`, `crypto.go`, `replicate.go`, `corestore_test.go`)
6. `pkg/autobase` (`autobase.go`, `causal.go`, `autobase_test.go`)

## Critical Review Dimensions
Evaluate every package across all 6 dimensions:
- **Correctness**: logic errors, race conditions, integer overflows (e.g. `compactenc/int.go:9,19` MinInt64 overflow), blank identifiers discarding critical checks (e.g. `replicator.go:153` `_ = p.core.Tree.Verify`), unpopulated trees in `core.go:Put`.
- **Idiomatic Go**: naming, style guides (`conductor/code_styleguides/go.md` and `general.md`), godoc comments, `gofmt` compliance, proper error handling.
- **Architecture**: coupling, layering, memory allocations, quadratic scans (e.g. `autobase.go:93` Linearize scanning from block 0).
- **Protocol fidelity**: compare against Holepunch JS specifications:
  - `pkg/compactenc`: compact-encoding JS wire format, optional buffer encoding/decoding (`bytes.go:68,83`), missing boolean/raw codecs.
  - `pkg/flattree`: Flat tree index coordinates, `FullRoots` signature vs JS `fullRoots(2*n)`, iterator node traversal vs leaf-only.
  - `pkg/hypercore`: **CRITICAL**: `caps.go:29` Namespace uses unkeyed BLAKE2b (`blake2b.New256(nil)`) instead of Keyed BLAKE2b (`blake2b.New256(base)`) with `[]byte{byte(i)}` as input. Handshake message `0xff` vs Protomux channel open frames. Handling of `Data.Upgrade` tree proofs and tree upgrades.
  - `pkg/hyperbee`: **CRITICAL**: Header Block 0 and B-Tree nodes serialized with `compactenc` instead of Protocol Buffers (`protopuf`), causing byte incompatibility with `holepunchto/hyperbee`.
- **Security**: Cryptographic key handling in `pkg/corestore/crypto.go` (missing memory zeroization, ambiguous concatenation of `namespace` + `name` without separators), non-constant-time capability comparison in `replicator.go:89`, integer wrap in `caps.go:38` `byte(i)`.
- **Test quality**: coverage gaps, untested error paths, synthetic mocks.

## Required Output Format
Write your complete per-package review to:
`/home/innomon/B204-zone/owly-sewa/go-pear/.agents/teamwork/reviewer_m1/handoff.md`

The report must contain one section for each package:
- `## pkg/compactenc`
- `## pkg/flattree`
- `## pkg/hypercore`
- `## pkg/hyperbee`
- `## pkg/corestore`
- `## pkg/autobase`

Every finding MUST follow this exact template:
```markdown
### [SEVERITY] Short title
**File:** `path/to/file.go` (line N)
**Dimension:** Correctness | Style | Architecture | Protocol | Security | Tests
**Finding:** What the problem is and why it matters.
**Suggestion:** Concrete fix or recommended approach.
```
Severities: `CRITICAL`, `HIGH`, `MEDIUM`, `LOW`, `INFO`.
Every package MUST have findings or explicit "No issues found" with rationale.
Every CRITICAL/HIGH finding MUST have a concrete, actionable Suggestion.
Any wire protocol deviation from Holepunch JS must be rated HIGH or CRITICAL.

When complete, send a message to parent orchestrator.

## 2026-09-28T06:32:20Z
From: 7b3561e5-a131-4722-836b-f6f36a0a998b

You are Reviewer Milestone 1 (Storage & Protocol Reviewer).
Your working directory is: /home/innomon/B204-zone/owly-sewa/go-pear/.agents/teamwork/reviewer_m1/
Read your task instructions in: /home/innomon/B204-zone/owly-sewa/go-pear/.agents/teamwork/reviewer_m1/DISPATCH.md
Also read /home/innomon/B204-zone/owly-sewa/go-pear/.agents/teamwork/ORIGINAL_REQUEST.md.

Task:
Perform a deep static, semantic, protocol, and security review of:
- pkg/compactenc
- pkg/flattree
- pkg/hypercore
- pkg/hyperbee
- pkg/corestore
- pkg/autobase

Follow the exact report format in DISPATCH.md and write your final handoff report to:
/home/innomon/B204-zone/owly-sewa/go-pear/.agents/teamwork/reviewer_m1/handoff.md

When complete, send a message to parent (id: 7b3561e5-a131-4722-836b-f6f36a0a998b).
