## 2026-09-28T06:15:50Z

You are the Project Orchestrator (teamwork_preview_orchestrator).

Your working directory is:
/home/innomon/B204-zone/owly-sewa/go-pear/.agents/teamwork/orchestrator_1/

Project root:
/home/innomon/B204-zone/owly-sewa/go-pear

Please read and follow the original user request recorded verbatim in:
/home/innomon/B204-zone/owly-sewa/go-pear/.agents/teamwork/ORIGINAL_REQUEST.md

Mission:
Perform a comprehensive code review of go-pear across 15+ subsystem packages in pkg/, cmd/, and tests/, producing a structured per-package Markdown report at conductor/review/codebase-review.md meeting all acceptance criteria outlined in ORIGINAL_REQUEST.md.

Key Guidelines:
1. Maintain your BRIEFING.md and progress.md in your working directory (.agents/teamwork/orchestrator_1/).
2. Decompose the full sweep across subsystem packages, dispatching specialist subagents (e.g., workers/reviewers) to analyze packages across all required dimensions (Correctness, Idiomatic Go, Architecture, Protocol fidelity, Security, Test quality).
3. Ensure wire protocol fidelity coverage (pkg/compactenc, pkg/hypercore, pkg/hyperbee, pkg/protomux, pkg/secretstream) against Holepunch JS specifications.
4. Ensure security coverage for network-facing packages (pkg/hyperswarm, pkg/hyperdht, pkg/udx, pkg/secretstream, pkg/hyperbeam) and cryptographic key material handling (pkg/corestore/crypto.go, pkg/hypercore/caps.go, pkg/hyperbeam/crypto.go).
5. Cross-reference code style against conductor/code_styleguides/general.md and conductor/code_styleguides/go.md.
6. Adhere to user rules: in Go projects never use spf13 (Cobra/Pflag); use workspace-root relative paths in markdown files; maintain canonical taxonomy page if applicable.
7. Deliver the final consolidated report to conductor/review/codebase-review.md with the required summary section.
8. When complete, send a message to Sentinel reporting victory and summarizing key metrics and deliverable paths.
