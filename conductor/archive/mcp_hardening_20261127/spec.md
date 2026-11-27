# Track Specification: Expand and Harden MCP Server

## Overview
Expand the Orez Books MCP server (`cmd/mcp-server/`) to implement the remaining core tools defined in `MCP_SPECIFICATION.md` (`update_party`, `create_payment`) and harden validation, double-entry accounting invariants, and error reporting across all MCP write operations.

## Functional Requirements
1. **`update_party` Tool:**
   - Update existing Customer or Supplier fields (`email`, `phone`, and related metadata) by `id`/`name`.
   - Validate party existence before updating and return actionable errors if not found or if invalid fields are supplied.
2. **`create_payment` Tool:**
   - Record a payment against an existing Sales or Purchase Invoice (`invoice_id`, `amount`, `date`, `account`).
   - Validate invoice existence, positive payment amount, non-exceeding outstanding balance, and valid payment account (Bank/Cash).
   - Update invoice outstanding/paid status and post balanced double-entry ledger entries inside a single SQLite transaction.
3. **Accounting & Schema Validation Hardening:**
   - Enforce `PRAGMA foreign_keys = ON` and double-entry balance checks (`sum(debit) == sum(credit)`) on journal entries, invoices, and payments.
   - Return clear, structured, actionable error messages so AI agents can self-correct.
4. **Privacy & Observability:**
   - Ensure structured logging (`slog`) never logs PII, customer/supplier details, or sensitive financial figures.

## Non-Functional Requirements
- Maintain >80% test coverage across `cmd/mcp-server/` and affected `pkg/database/` helpers.
- All database write operations must execute within GORM transactions.
- Preserve compatibility with existing Frappe Books `.books.db` schemas.
