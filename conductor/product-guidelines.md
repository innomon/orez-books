# Product Guidelines: Orez Books

## 1. UI & UX Principles
- **Frappe Books Visual & Workflow Parity:** Preserve the visual design, layout, and accounting workflows of the original Frappe Books Vue 3 interface.
- **Native OS Integration:** Use Wails Runtime APIs for native menus, file pickers, and message dialogs instead of web-based substitutes.
- **Frontend Purity:** Keep the Vue 3 frontend strictly focused on UI rendering and user interaction; delegate all business logic, persistence, and system operations to the Go backend via typed Wails bindings.

## 2. Data Safety & Privacy Standards
- **Pre-Operation Backups:** Always create a verified SQLite backup before running schema migrations or any destructive database operation.
- **Strict Input & Schema Validation:** Validate all inputs from Wails bindings and MCP tool calls in Go before executing SQLite queries, enforcing foreign-key constraints (`PRAGMA foreign_keys`).
- **PII & Financial Data Protection:** Never emit sensitive financial figures, customer/supplier PII, or credentials into structured logs (`slog`) or error traces.

## 3. MCP & AI Agent Interaction Principles
- **Actionable Validation Errors:** Return clear, structured, actionable error messages from MCP tools so AI agents can self-correct invalid parameters or missing references.
- **Double-Entry Accounting Invariants:** Enforce balanced debits/credits, valid account types, and referential integrity on all MCP write operations (invoices, payments, journal entries, COA updates).
- **Local-First Transport Security:** Support `stdio` for local desktop agents and `sse`/`streamable-http` for remote access, inheriting local filesystem permissions and avoiding hardcoded secrets.

## 4. Documentation & Tone
- **Architectural Specification Style:** Write documentation, specs, and user-facing technical guidance in a detailed architectural specification style with explicit invariants, constraints, and verification criteria.
- **Attribution:** Maintain clear AGPL-3.0 licensing and Frappe Books attribution (`NOTICE.md`).
