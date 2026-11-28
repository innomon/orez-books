# DISPATCH: Worker Refinement

## Identity
- Archetype: teamwork_preview_worker
- Role: Codebase Review Report Refiner
- Working directory: /home/innomon/B204-zone/owly-sewa/go-pear/.agents/teamwork/worker_refinement/
- Target Deliverable: /home/innomon/B204-zone/owly-sewa/go-pear/conductor/review/codebase-review.md

## Mandatory Integrity Warning
DO NOT CHEAT. All implementations must be genuine. DO NOT hardcode test results, create dummy/facade implementations, or circumvent the intended task. A teamwork_preview_auditor will independently verify your work. Integrity violations WILL be detected and your work WILL be rejected.

## Task Instructions
Apply the following 4 targeted precision fixes to `/home/innomon/B204-zone/owly-sewa/go-pear/conductor/review/codebase-review.md` to address the findings from Gate Challenger 1:

1. **Non-Existent File Reference in Finding #16 (`pkg/compactenc`)**:
   - Location: around Line 224
   - Find: `**File:** `pkg/compactenc/codec.go` (lines 1-50)`
   - Replace with: `**File:** `pkg/compactenc/state.go` (lines 1-70)` (or `pkg/compactenc/` (package-level))
2. **Disambiguate Duplicate Finding Title between `pkg/hyperdrive` and `pkg/localdrive`**:
   - In `## pkg/hyperdrive` (around Line 564):
     Change `### [CRITICAL] Infinite recursion and stack overflow crash on cyclic symlinks`
     To: `### [CRITICAL] Infinite recursion and stack overflow crash on cyclic symlinks in Hyperdrive`
   - In `## pkg/localdrive` (around Line 733):
     Change `### [CRITICAL] Infinite recursion and stack overflow crash on cyclic symlinks`
     To: `### [CRITICAL] Infinite recursion and stack overflow crash on cyclic symlinks in LocalDrive`
   - Also update any references to these titles in the Summary section (e.g. Top 5 issues) if they reference that specific title string.
3. **Correct Out-of-Bounds Line Number in `pkg/tui`**:
   - Location: around Line 1084
   - Find: `**File:** `pkg/tui/widgets.go` (line 192), `pkg/tui/tui_test.go` (line 68)`
   - Replace with: `**File:** `pkg/tui/widgets.go` (line 191), `pkg/tui/tui_test.go` (line 68)`
4. **Correct Out-of-Bounds Line Range in `tests/interop`**:
   - Location: around Line 1154
   - Find: `tests/interop/fixtures/hyperswarm_peer.js (lines 1-50)`
   - Replace with: `tests/interop/fixtures/hyperswarm_peer.js (lines 1-27)`

Verify with python script that:
- 0 duplicate titles exist in `codebase-review.md`.
- 100% of referenced files exist.
- 0 line numbers are out of bounds.

Write your handoff report to:
`/home/innomon/B204-zone/owly-sewa/go-pear/.agents/teamwork/worker_refinement/handoff.md`

When done, message parent orchestrator (id: 7b3561e5-a131-4722-836b-f6f36a0a998b).


## 2026-09-28T07:01:32Z
You are Worker Refinement.
Your working directory is: /home/innomon/B204-zone/owly-sewa/go-pear/.agents/teamwork/worker_refinement/
Read your task instructions in: /home/innomon/B204-zone/owly-sewa/go-pear/.agents/teamwork/worker_refinement/DISPATCH.md
Also read /home/innomon/B204-zone/owly-sewa/go-pear/.agents/teamwork/ORIGINAL_REQUEST.md.

MANDATORY INTEGRITY WARNING:
DO NOT CHEAT. All implementations must be genuine. DO NOT hardcode test results, create dummy/facade implementations, or circumvent the intended task. A teamwork_preview_auditor will independently verify your work. Integrity violations WILL be detected and your work WILL be rejected.

Task:
Apply the 4 specific fixes in DISPATCH.md to /home/innomon/B204-zone/owly-sewa/go-pear/conductor/review/codebase-review.md.
Verify with python script that all files exist, no line numbers are out of bounds, and no duplicate titles exist.
Write your handoff report to /home/innomon/B204-zone/owly-sewa/go-pear/.agents/teamwork/worker_refinement/handoff.md.
When done, message parent (id: 7b3561e5-a131-4722-836b-f6f36a0a998b).
