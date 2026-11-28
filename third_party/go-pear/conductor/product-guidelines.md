# Product Guidelines - go-pear

## Design & CLI Principles
1. **Zero External Frameworks for CLI:** All CLI interfaces must rely exclusively on Go standard library (`os.Args`, `flag.FlagSet`) with modular command routing. Never introduce Cobra or Pflag.
2. **Deterministic Output & Machine Readability:**
   - Standard output (`stdout`) is reserved for primary command results (e.g. key hashes, JSON streams, drive listings).
   - Diagnostic and progress logging must go to standard error (`stderr`).
   - When `--json` is specified, output strictly formatted, parsable JSON to `stdout` with no extraneous log lines.
3. **Graceful Degradation & Context Cancellation:**
   - Every long-running process (seeding, streaming, network polling) must respect `context.Context` and handle OS signals (`SIGINT`, `SIGTERM`) cleanly without leaving orphaned locks or corrupted store files.

## Code Quality & Engineering Standards
1. **CGO-Free Guarantee:** Strictly maintain `CGO_ENABLED=0` compatibility across all packages. Avoid any dependencies that require platform C bindings.
2. **Minimal Dependency Footprint:**
   - Core packages (`pkg/flattree`, `pkg/compactenc`, `pkg/hypercore`, `pkg/cli`) must only depend on the Go standard library and approved crypto libraries (`golang.org/x/crypto`).
   - Do not pull in heavy logging or utility libraries.
3. **Workspace-Relative Path Policy:**
   - All documentation, script references, and test fixtures must use workspace-relative paths.

## Error Handling & Diagnostics
1. **Actionable Errors:** Error messages must provide clear operational context (e.g., failed block index, unparseable compact encoding offset) rather than raw panic traces.
2. **Exit Codes:**
   - Exit code `0` on successful completion.
   - Non-zero deterministic exit codes for syntax errors, network timeouts, or cryptographic validation failures.
