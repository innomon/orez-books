# Track Specification: SQLite P2P Replication (`sqlite-p2p`)

## Overview
Add peer-to-peer (P2P) SQLite replication support to Orez Books by integrating `https://github.com/innomon/sqlite-p2p`, enabling offline-first multi-device synchronization across the Wails desktop application, MCP server writes, and CLI/config management while preserving Cgo-free builds and accounting data integrity.

## Functional Requirements
1. **Local `sqlite-p2p` Dependency Integration:**
   - Clone/vendor `github.com/innomon/sqlite-p2p` locally and wire it via `go.mod` `replace` (Cgo-free compatible with `modernc.org/sqlite`).
2. **Replication Core (`pkg/replication/` & `pkg/database/`):**
   - Wrap `sqlite-p2p` in a dedicated Go replication service (`pkg/replication/`) integrated with `database.Manager`.
   - Create an automatic SQLite backup before initial peer sync or replicated schema changes.
   - Use deterministic last-write-wins / Hybrid Logical Clock (HLC) resolution from `sqlite-p2p`, paired with post-sync accounting ledger integrity checks (balanced debits/credits, `PRAGMA foreign_keys = ON`).
3. **Wails Desktop Integration (`app.go` & `frontend/`):**
   - Manage the background sync goroutine within the Wails `App` lifecycle (startup/shutdown).
   - Expose typed Wails bindings and runtime events for configuring node identity, adding/removing peers, triggering manual sync, and viewing live sync status in the Vue 3 UI.
4. **MCP Server Integration (`cmd/mcp-server/`):**
   - Ensure MCP write operations (`create_party`, `update_party`, `create_item`, `create_invoice`, `create_payment`, `create_journal_entry`) are tracked for replication to configured peers.
5. **CLI & Config Management:**
   - Extend `pkg/config` (and a handcrafted CLI command/flags without `spf13`) to persist peer endpoints, node identity, and sync settings.

## Non-Functional Requirements
- Maintain Cgo-free builds (`wails build -tags webkit2_41` and `go build ./cmd/mcp-server`).
- Never log PII, financial figures, or peer secrets in structured logs.
- Maintain >80% unit/integration test coverage on `pkg/replication/` and modified `pkg/database/` / `pkg/config/` code.

## Acceptance Criteria
- Two local Orez Books `.books.db` instances replicate writes (parties, invoices, payments) bidirectionally via `sqlite-p2p`.
- Pre-sync backup is created before initial peer sync.
- Post-sync accounting integrity check passes with zero unbalanced ledger entries or foreign-key violations.
- Wails UI displays sync status and allows peer management and manual sync triggers.

## Out of Scope
- Cloud-hosted relay/signaling infrastructure beyond `sqlite-p2p` peer endpoints.
- Multi-tenant authentication/RBAC outside local node identity and peer configuration.
