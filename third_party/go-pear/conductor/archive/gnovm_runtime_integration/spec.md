# Specification: GnoVM Runtime Integration (Replacing Bare JS Engine)

## 1. Overview
In the JavaScript Holepunch/Pear ecosystem, `pear` embeds `Bare` (a minimalist JS engine). In `go-pear`, we replace `Bare` with **GnoVM** (`github.com/gnolang/gno/gnovm`) — a lightweight, deterministic, pure-Go interpreted language environment.

This track introduces `pkg/runtime/gno`:
1. **GnoVM Virtual Machine Harness:** Embedding GnoVM interpreter to parse, typecheck, and execute Gno (`.gno`) applications loaded from local disk or staged `Hyperdrive` archives.
2. **Native Host Package (`gno.land/p/pear`):** Exposes native `go-pear` primitives to Gno scripts:
   - `Hyperdrive`: `Get`, `Put`, `List`, `Stat`.
   - `Crypto`: `Blake2b256`, `GenerateKeyPair`, `Sign`, `Verify`.
   - `P2P / SecretStream`: Connect, Listen, and send multiplexed channel messages.
3. **CLI Execution Engine:** Updates `pear run <key|dir>` to automatically detect `main.gno` / `app.gno` entrypoint, configure standard I/O pipes, and execute within an isolated GnoVM machine context.

## 2. Functional Requirements

### 2.1 GnoVM Machine & Package Loader (`pkg/runtime/gno`)
- **`VM` Instance Manager:**
  - Initializes GnoVM `Machine` and `Store` with preloaded standard libraries.
  - Supports memory limits and execution timeout constraints.
  - Intercepts `println` and standard output to route directly to user's terminal/stdout.
- **Virtual File System Package Resolver:**
  - Loads Gno source files (`.gno`) directly from `hyperdrive.Drive` entries without writing unencrypted temporary files to disk.

### 2.2 Host Package: `gno.land/p/pear`
- Implements native Go bridge functions registered into GnoVM package table:
  - `pear.Version() string`
  - `pear.ReadFile(path string) ([]byte, error)`
  - `pear.WriteFile(path string, data []byte) error`
  - `pear.Hash(data []byte) [32]byte`
  - `pear.DiscoveryKey(key [32]byte) [32]byte`

### 2.3 CLI Integration
- **`pear run <dir|key>`:**
  - Scans target drive for `main.gno` or `app.gno`.
  - When detected, invokes `gno.RunApp(ctx, drive, stdout, stderr)`.
  - Seamlessly runs sample Gno Pear applications.

## 3. Non-Functional Requirements & Constraints
- **Zero CGO:** Pure Go interpreter execution (`CGO_ENABLED=0`).
- **Deterministic & Sandboxed:** Host access is strictly controlled through the `gno.land/p/pear` bridge.
- **Coverage:** >= 85% test statement coverage for GnoVM bridge and runner.
