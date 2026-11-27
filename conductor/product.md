# Product Guide: Orez Books

## Vision
Orez Books is a lightweight, offline-first desktop accounting application built by re-architecting Frappe Books from Electron/Node.js to Wails and Go. It preserves the familiar Vue.js 3 accounting interface while delivering native performance, Cgo-free SQLite persistence, and a built-in Model Context Protocol (MCP) server for AI-assisted bookkeeping.

## Target Users
- **Freelancers & Small Business Owners:** Seeking fast, offline-first accounting without cloud lock-in.
- **Bookkeepers & Accountants:** Managing multiple local company `.books.db` databases with strict data integrity.
- **Developers & AI-First Users:** Automating bookkeeping, invoicing, and financial reporting through the MCP server.

## Primary Focus
- **MCP Server Expansion & Hardening:** Broaden and harden MCP tools (master data, invoices, payments, journal entries, Chart of Accounts, Profit & Loss, and Balance Sheet) with strict schema and foreign-key validation.
- **Wails/Go Desktop Parity:** Continue porting remaining Electron/Node.js business logic, native dialogs, and database operations into clean Go services.

## Non-Negotiable Guarantees
- **Offline-First Local SQLite:** All financial data lives locally in SQLite with zero cloud dependency.
- **Frappe Books Compatibility:** Full schema and migration compatibility with existing `.books.db` files.
- **Lightweight Cgo-Free Native Builds:** Sub-25MB native binaries using `modernc.org/sqlite` via GORM, with no Node.js runtime in production.

## Target Platforms
- **Linux** (`arm64` / `x86_64` desktop and Raspberry Pi)
- **macOS** (Universal / Apple Silicon)
- **Windows** (`x64`)
