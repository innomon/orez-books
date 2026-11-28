# Specification: Pure Go GnoVM Terminal UI Framework & Runtime

## 1. Overview
This track delivers the **Pure Go Terminal User Interface (TUI) Framework** as outlined in [docs/pear-stack.md](/docs/pear-stack.md) ("TUI Notes"). In the JavaScript Pear stack, desktop terminal applications are built with Bare JS and the `qvac` TUI template ([holepunchto/hello-pear-qvac-tui](https://github.com/holepunchto/hello-pear-qvac-tui)). In `go-pear`, we replace Bare JS with **GnoVM**, enabling developers to author deterministic, decentralized terminal applications directly in Gno/Go with native P2P state reactivity.

---

## 2. Functional Requirements

### 2.1 Pure Go TUI Engine (`pkg/tui/`)
1. **Zero-CGO Terminal Control**:
   - Direct raw terminal mode control via standard syscalls (`/pkg/tui/terminal.go`).
   - VT100 / ANSI escape sequence generation (cursor movement, 24-bit TrueColor/ANSI-256 color styling, text attributes, screen buffer swapping).
2. **Component & Layout Tree**:
   - Declarative/composable component hierarchy (`Box`, `Text`, `Table`, `List`, `TextInput`, `ProgressBar`, `SplitPane`).
   - Flexbox-like constraint solver (proportional widths, vertical/horizontal stacking, borders, margins, padding).
3. **Event Loop & Input Dispatcher**:
   - Non-blocking stdin parser decoding keyboard events, arrow keys, function keys, mouse clicks, and terminal resize signals (`SIGWINCH`).
   - Double-buffered differential screen rendering (only repaints modified terminal cells).

### 2.2 GnoVM Native TUI Host Bindings (`pkg/runtime/gno/tui.go`)
1. **Host Bridge (`gno.land/p/pear/tui`)**:
   - Expose TUI component creation and event subscription to GnoVM contracts and scripts.
   - Native bindings: `tui.NewWindow()`, `tui.Box()`, `tui.Text()`, `tui.Input()`, `tui.Render()`, `tui.OnKey()`.
2. **State-Driven Reactivity**:
   - Automatically re-render TUI components when underlying Hyperbee state store values change.

### 2.3 CLI Subcommand & App Template (`pkg/cli/tui.go`)
- Handcrafted subcommands / flags:
  - `pear run <app.gno|dir> --tui`: Launches the application in interactive TUI mode.
  - `examples/tui-app/`: A reference decentralized chat / file browser TUI app running on GnoVM and Hypercore.

---

## 3. Architecture & Constraints
- **Zero CGO**: Pure Go compiling with `CGO_ENABLED=0` across Linux, macOS, and Windows.
- **Zero Third-Party GUI/TUI Frameworks**: Handcrafted pure Go terminal engine avoiding heavy C/external bindings.
- **Deterministic GnoVM Integration**: GnoVM execution produces predictable, reproducible UI state representations.
