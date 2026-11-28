# Specification: Structured Logging & Zero-Dependency Log Rotation Subsystem

## 1. Overview
Implement a clean, dependency-free structured logging and log rotation engine in `pkg/logger` following the design pattern specified in `structured_logging_pattern.md`:
1. **`LogRotator` (`io.Writer`):** Thread-safe file writer with automatic size-based rotation and chronological backup pruning.
2. **`MultiHandler` (`slog.Handler`):** Multiplexes plain text logs to terminal console (`stderr`) and JSON Lines (JSONL) to the rotated log file.
3. **`CustomLogger` (Caller-Preserving Wrapper):** Intercepts program counters with `runtime.Callers` so emitted source files/lines accurately point to call sites instead of logging wrappers.
4. **Global CLI Integration:** Configures and initializes logging during `pear` CLI bootstrap based on `--verbose`, `--json`, and environment options.

## 2. Functional Requirements

### 2.1 Log Rotator (`pkg/logger/rotator.go`)
- `NewLogRotator(dir, filename string, maxSizeMB int, maxBackups int) (*LogRotator, error)`
- Thread-safe `Write(p []byte) (n int, err error)` with automatic file rollover when `size + len(p) > maxSize`.
- Automatic backup file renaming with timestamp format (`<base>.YYYYMMDD-HHMMSS.<ext>`).
- Backup pruning keeping at most `maxBackups` newest archive files.
- Graceful `Close()` to flush and close open file handles.

### 2.2 MultiHandler & Logger Initializer (`pkg/logger/logger.go`)
- `MultiHandler`: Implements `slog.Handler` multiplexing `Enabled`, `Handle`, `WithAttrs`, `WithGroup` to multiple downstream handlers.
- `Init(cfg Config) (*slog.Logger, error)`:
  - Supports configurable log levels (`DEBUG`, `INFO`, `WARN`, `ERROR`).
  - Sets `slog.SetDefault(logger)`.
  - Attaches `slog.HandlerOptions{AddSource: true}` for JSONL file output.

### 2.3 Caller-Preserving Wrapper (`pkg/logger/custom.go`)
- `NewCustomLogger(module string, logger *slog.Logger) *CustomLogger`
- `Debugf`, `Infof`, `Warnf`, `Errorf` methods traversing runtime frames with `runtime.Callers` to capture genuine call-site PC.

### 2.4 CLI Integration
- Initializes `logger` in `cmd/pear/main.go` and `pkg/cli/router.go`.

## 3. Non-Functional Requirements & Constraints
- **Zero External Dependencies:** Built strictly with standard Go libraries (`log/slog`, `sync`, `os`, `path/filepath`, `runtime`).
- **Test Coverage:** >= 85% statement coverage with concurrent writing and rotation tests.
