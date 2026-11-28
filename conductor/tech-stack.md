# Tech Stack: Orez Books

## Backend & Desktop Shell
- **Language:** Go (`go 1.24.0` in `go.mod`, built with `go1.25.6`)
- **Desktop Framework:** Wails v2 (`github.com/wailsapp/wails/v2 v2.11.0`)
  - Linux WebKitGTK build tag: `-tags webkit2_41` (for `webkit2gtk-4.1`)
- **MCP Server SDK:** `github.com/modelcontextprotocol/go-sdk v1.4.0` (`cmd/mcp-server/`)
- **CLI Convention:** Handcrafted command registry (no `spf13/cobra` or `pflag`)

## Database & Persistence
- **Engine:** SQLite (local-first `.books.db` files)
- **Driver:** `modernc.org/sqlite v1.59.0` (Cgo-free, unified across GORM via `third_party/glebarez-sqlite` and `sqlite-p2p`)
- **ORM:** `gorm.io/gorm v1.31.1`
- **P2P Replication:** `sqlite-p2p` + `go-pear` (vendored under `third_party/`, wired via `go.mod` `replace`, `pkg/replication/`)

## Frontend
- **Framework:** Vue.js 3 (`^3.2.40`) with Composition API (`<script setup>`)
- **Language:** TypeScript (`^4.6.2`)
- **Routing:** `vue-router` (`^4.0.12`)
- **Styling:** Tailwind CSS (`npm:@tailwindcss/postcss7-compat`), PostCSS (`^8`), Autoprefixer (`^9`), `tailwindcss-rtl`
- **Build Tool:** Vite (`^5.4.21`) + `@vitejs/plugin-vue` (`^4.2.3`)
- **Key Frontend Libraries:** `pesa` (accounting/money), `luxon` (dates), `codemirror` v6, `feather-icons`, `lodash`
- **Backend Bridge:** Wails auto-generated JS/TS bindings (`frontend/src/wailsjs/go`)

## Build & Tooling
- **Desktop Build:** `wails build -tags webkit2_41` -> `build/bin/orez-books`
- **MCP Server Build:** `go build -o build/bin/orez-books-mcp ./cmd/mcp-server`
- **Package Managers:** Go Modules (`go.mod`), npm (`frontend/package.json`)
