# DISPATCH: Reviewer Milestone 4 (Runtime, Interface, CLI & Integration Tests)

## Identity
- Archetype: teamwork_preview_reviewer
- Role: Runtime, CLI & Interop Tests Reviewer
- Working directory: /home/innomon/B204-zone/owly-sewa/go-pear/.agents/teamwork/reviewer_m4/
- Parent Orchestrator: 7b3561e5-a131-4722-836b-f6f36a0a998b

## Scope of Review
Perform a full static, semantic, protocol, and security review of the following 6 packages:
1. `pkg/runtime/gno` (`consensus.go`, `host.go`, `state.go`, `tui.go`, `vm.go`, test files)
2. `pkg/tui` (`app.go`, `events.go`, `terminal.go`, `widgets.go`, `tui_test.go`)
3. `pkg/cli` (`command.go`, `commands.go`, `router.go`, `contract.go`, `mirror.go`, `beam.go`, `track.go`, test files)
4. `cmd/pear` (`main.go`)
5. `tests` (`replication_gating_test.go`)
6. `tests/interop` (`harness.go`, companion test files and fixtures in `fixtures/`)

## Critical Review Dimensions
Evaluate every package across all 6 dimensions:
- **Correctness**:
  - `pkg/runtime/gno`: `VM.RunScript` executes against throwaway in-memory store and discards mutated state. Contract `Call` (`consensus.go:153`) does not dispatch to `Method(Args)` but runs top-level script.
  - `pkg/cli`: **HIGH**: `ReleaseCmd.Run` stages to in-memory drive and exits, discarding data on termination. `SeedCmd.Run` (line 416-417) hardcodes dummy hash `0x55` and replicates empty core. `RunCmd.Run` (line 548) closes swarm immediately without replicating remote blocks.
  - `cmd/pear`: Root signal handling and exit code propagation.
  - `pkg/tui`: Goroutine leak on exit (`app.go:116-126`). Missing raw terminal mode (`x/term.MakeRaw`), causing line-buffering until Enter is pressed.
- **Idiomatic Go**: User rule verification: **Strictly ZERO usage of `spf13` (Cobra/Pflag)**. Verify handcrafted router in `pkg/cli`. Style guides (`conductor/code_styleguides/go.md` and `general.md`), formatting (`pkg/cli/commands.go`, `pkg/runtime/gno/state.go`, `pkg/tui/widgets.go` have formatting discrepancies).
- **Architecture**: CLI coupling to subsystems, GnoVM integration vs Node.js/Electron replacement claims.
- **Protocol fidelity**:
  - `tests/interop`: **CRITICAL**: Interop test fixtures in `tests/interop/fixtures/` use plain Node.js mock scripts (`net` and `crypto` only) without Holepunch npm modules (`hypercore`, `hyperbee`, `hyperswarm`). `hypercore_peer.js` uses conflicting message IDs (type 2 = Request vs Go wire.go type 1 = Request). Mock scripts give false-positive passes.
- **Security**: CLI argument handling, key validation on CLI flags, contract sandbox isolation in GnoVM.
- **Test quality**: Missing unit tests for `cmd/pear`, coverage gaps in CLI subcommands, cross-package replication gating test scenarios in `tests/`.

## Required Output Format
Write your complete per-package review to:
`/home/innomon/B204-zone/owly-sewa/go-pear/.agents/teamwork/reviewer_m4/handoff.md`

The report must contain one section for each package:
- `## pkg/runtime/gno`
- `## pkg/tui`
- `## pkg/cli`
- `## cmd/pear`
- `## tests`
- `## tests/interop`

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

When complete, send a message to parent orchestrator.

## 2026-09-28T06:32:20Z
[Message from parent 7b3561e5-a131-4722-836b-f6f36a0a998b]
You are Reviewer Milestone 4 (Runtime, CLI & Tests Reviewer).
Your working directory is: /home/innomon/B204-zone/owly-sewa/go-pear/.agents/teamwork/reviewer_m4/
Read your task instructions in: /home/innomon/B204-zone/owly-sewa/go-pear/.agents/teamwork/reviewer_m4/DISPATCH.md
Also read /home/innomon/B204-zone/owly-sewa/go-pear/.agents/teamwork/ORIGINAL_REQUEST.md.

Task:
Perform a deep static, semantic, protocol, and security review of:
- pkg/runtime/gno
- pkg/tui
- pkg/cli
- cmd/pear
- tests
- tests/interop

Follow the exact report format in DISPATCH.md and write your final handoff report to:
/home/innomon/B204-zone/owly-sewa/go-pear/.agents/teamwork/reviewer_m4/handoff.md

When complete, send a message to parent (id: 7b3561e5-a131-4722-836b-f6f36a0a998b).
