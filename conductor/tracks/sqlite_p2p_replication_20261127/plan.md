# Implementation Plan: SQLite P2P Replication (`sqlite-p2p`)

## Phase 1: Dependency Setup, Config & Pre-Sync Backup [checkpoint: 5572c15]
- [x] Task: Clone/vendor `sqlite-p2p` and wire `go.mod` replace (79c47bc)
    - [x] Clone `https://github.com/innomon/sqlite-p2p` locally and configure `go.mod` `replace`
    - [x] Verify Cgo-free compilation (`go build ./...` and `wails build -tags webkit2_41`)
- [x] Task: Extend `pkg/config` and handcrafted CLI for peer & node identity management (b2befca)
    - [x] Write failing tests for peer list, node identity, and sync config persistence in `pkg/config/config_test.go`
    - [x] Implement peer/node identity config structs and handcrafted CLI commands/flags (no `spf13`)
- [x] Task: Implement pre-sync SQLite backup helper in `pkg/database` (8806487)
    - [x] Write failing tests for automatic pre-sync backup creation in `pkg/database/manager_test.go`
    - [x] Implement `BackupDatabase` helper in `pkg/database/manager.go`
- [x] Task: Conductor - User Manual Verification 'Phase 1: Dependency Setup, Config & Pre-Sync Backup' (Protocol in workflow.md)

## Phase 2: Replication Service & Accounting Integrity [checkpoint: 6942385]
- [x] Task: Implement `pkg/replication` wrapping `sqlite-p2p` (f786af9)
    - [x] Write failing unit and two-node replication tests in `pkg/replication/replication_test.go`
    - [x] Implement `pkg/replication/` service with HLC/LWW conflict resolution and `database.Manager` integration
- [x] Task: Implement post-sync accounting ledger & foreign-key integrity checks (dfcd5c8)
    - [x] Write failing tests for unbalanced ledger detection and foreign-key verification after sync
    - [x] Implement post-sync integrity validator in `pkg/replication/`
- [x] Task: Integrate replication tracking with `cmd/mcp-server` (ec43bb1)
    - [x] Write failing tests verifying MCP writes replicate to a peer node
    - [x] Wire replication hooks/change tracking into `cmd/mcp-server` without logging PII
- [x] Task: Conductor - User Manual Verification 'Phase 2: Replication Service & Accounting Integrity' (Protocol in workflow.md)

## Phase 3: Wails Lifecycle & Frontend Sync UI [checkpoint: 5e85896]
- [x] Task: Integrate background sync lifecycle and Wails bindings in `app.go` (4d03d98)
    - [x] Write failing Go tests for `App` sync start/stop, peer CRUD, and manual sync methods
    - [x] Implement `App` startup/shutdown sync goroutine, Wails bindings, and runtime status events
- [x] Task: Add Vue 3 sync status and peer management UI (9886b4a)
    - [x] Regenerate Wails JS/TS bindings and add frontend sync controls (`<script setup>` + TypeScript)
    - [x] Verify production build (`wails build -tags webkit2_41`) and full test suite (`CI=true go test -cover ./...`)
- [x] Task: Conductor - User Manual Verification 'Phase 3: Wails Lifecycle & Frontend Sync UI' (Protocol in workflow.md)

## Phase: Review Fixes
- [x] Task: Apply review suggestions f3c76ff
