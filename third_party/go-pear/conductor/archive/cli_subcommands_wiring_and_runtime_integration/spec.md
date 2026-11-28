# Specification: CLI Sub-commands Wiring & Runtime Integration

## 1. Overview
Wire the complete suite of `go-pear` CLI subcommands (`stage`, `run`, `seed`, `release`, `info`) to the underlying core engines (`pkg/hyperdrive`, `pkg/secretstream`, `pkg/protomux`, `pkg/hypercore`, `pkg/compactenc`).

## 2. Functional Requirements

### 2.1 Subcommand Implementations
- **`pear stage <dir>`:**
  - Recursively stages files from `<dir>` into a local Hyperdrive.
  - Computes content blocks, leaf/parent hashes, and metadata index.
  - Outputs summary: drive public key (hex), discovery key, file count, and byte size.
  - Supports `--json` for machine automation.
- **`pear info <key|dir>`:**
  - Inspects a local directory or `pear://` drive key.
  - Prints drive key, discovery key, metadata version, and directory tree with file sizes.
  - Supports `--json` for detailed structured metadata.
- **`pear seed [--port <port>] <dir>`:**
  - Stages or loads drive from `<dir>`.
  - Spawns a background TCP server listening on specified port (or auto-assigned).
  - Accepts connections, performs Noise XX handshake with `pkg/secretstream`, and handles `hyperdrive` channel queries via `pkg/protomux`.
  - Gracefully terminates on `SIGINT` / `SIGTERM` / context cancellation.
- **`pear run [--detach] [--store <path>] <key|dir>`:**
  - For local directory: validates manifest, prepares execution environment, and launches app.
  - For remote `pear://` key: connects to seed peer, downloads drive files into `--store`, and runs.
- **`pear release <dir>`:**
  - Stages directory, computes final root hashes, and produces release manifest.

### 2.2 Formatting & UX Standards
- Structured JSON output when `--json` is supplied on stdout; diagnostics on stderr.
- Human-friendly tabular formatting when running interactively.
- Deterministic exit codes (`0` on success, `1` on error).

## 3. Non-Functional Requirements & Constraints
- **Zero CGO:** Single statically compiled pure Go binary (`CGO_ENABLED=0`).
- **No Third-Party CLI Frameworks:** Built strictly with `pkg/cli` router on `flag.FlagSet`.
- **Test Coverage:** >= 85% overall repository statement coverage with integration tests.
