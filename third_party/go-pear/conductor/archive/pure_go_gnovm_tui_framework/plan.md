# Implementation Plan: Pure Go GnoVM Terminal UI Framework & Runtime

## Phase 1: Pure Go Terminal Engine & ANSI Renderer (`pkg/tui/`)
- [x] Task: Implement raw mode terminal controller and ANSI/VT100 escape code generator.
- [x] Task: Implement double-buffered screen grid and differential cell redraw engine.
- [x] Task: Implement keyboard/mouse input tokenizer and event dispatch queue.
- [x] Task: Implement basic layout widgets (`Box`, `Text`, `List`, `Input`, `Table`, `ProgressBar`).
- [x] Task: Write unit tests for ANSI formatting, widget layout calculations, and input event parsing.

## Phase 2: GnoVM TUI Native Bridge (`pkg/runtime/gno/tui.go`)
- [x] Task: Define `gno.land/p/pear/tui` host package for GnoVM execution context.
- [x] Task: Implement native Go callbacks for UI tree construction and reactive event handlers.
- [x] Task: Connect Hyperbee state mutations to automatic TUI view re-renders.
- [x] Task: Write integration tests executing GnoVM scripts driving TUI component updates.

## Phase 3: CLI Subcommand, Reference Template & Validation
- [x] Task: Integrate `--tui` flag into `pear run` in `pkg/cli/run.go` and `commands.go`.
- [x] Task: Build reference decentralized TUI application in `examples/tui-app/`.
- [x] Task: Verify static binary compilation with `CGO_ENABLED=0 go build -o bin/pear ./cmd/pear`.
