# Implementation Plan: Expand and Harden MCP Server

## Phase 1: Party & Payment MCP Tools [checkpoint: 52218bf]
- [x] Task: Implement `update_party` MCP tool (c15bdcc)
    - [x] Write failing unit and integration tests for `update_party` (valid update, missing party, invalid fields)
    - [x] Define `UpdatePartyArgs` in `cmd/mcp-server/types.go` and register/implement `update_party` in `cmd/mcp-server/mcp_server.go`
- [x] Task: Implement `create_payment` MCP tool (3074abe)
    - [x] Write failing unit and integration tests for `create_payment` (Sales/Purchase invoice payment, overpayment rejection, missing invoice/account)
    - [x] Define `CreatePaymentArgs` in `cmd/mcp-server/types.go` and implement transactional `create_payment` with balanced ledger entries
- [x] Task: Conductor - User Manual Verification 'Phase 1: Party & Payment MCP Tools' (Protocol in workflow.md)

## Phase 2: Accounting Validation & Hardening [checkpoint: 2e715e4]
- [x] Task: Enforce double-entry and foreign-key invariants across MCP writes (49da5b8)
    - [x] Write failing tests for unbalanced journal entries, invalid account types, and foreign-key violations
    - [x] Harden validation helpers in `cmd/mcp-server/` and `pkg/database/` with actionable error messages
- [x] Task: Audit structured logging and verify >80% test coverage (e9b52f6)
    - [x] Write tests verifying no PII or financial figures are emitted in error/log paths
    - [x] Run `go test -cover ./...` and verify >80% coverage on modified packages
- [x] Task: Conductor - User Manual Verification 'Phase 2: Accounting Validation & Hardening' (Protocol in workflow.md)

## Phase: Review Fixes
- [x] Task: Apply review suggestions 401a4f3
