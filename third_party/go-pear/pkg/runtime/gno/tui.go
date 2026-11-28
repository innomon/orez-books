package gno

import (
	"context"
	"fmt"
	"io"
	"time"

	"go-pear/pkg/tui"
)

const tuiPkgSource = `package tui

// Style represents ANSI visual styles.
type Style struct {
	Color string
	Bold  bool
}

// Element represents a TUI component.
type Element struct {
	Type     string
	Title    string
	Content  string
	Progress float64
	Label    string
}

// App represents a declarative TUI application state.
type App struct {
	Title    string
	Elements []Element
}

// New creates a new TUI App instance.
func New(title string) *App {
	return &App{
		Title:    title,
		Elements: make([]Element, 0),
	}
}

// AddText adds a text block to the application.
func (a *App) AddText(content string) {
	a.Elements = append(a.Elements, Element{
		Type:    "text",
		Content: content,
	})
}

// AddProgress adds a progress bar to the application.
func (a *App) AddProgress(label string, progress float64) {
	a.Elements = append(a.Elements, Element{
		Type:     "progress",
		Label:    label,
		Progress: progress,
	})
}

// Render generates formatted text representation of the UI.
func (a *App) Render() string {
	res := "┌─ " + a.Title + " ─┐\n"
	for _, el := range a.Elements {
		if el.Type == "text" {
			res += "│ " + el.Content + "\n"
		} else if el.Type == "progress" {
			res += "│ [" + el.Label + "]\n"
		}
	}
	res += "└───────────────┘\n"
	return res
}
`

// TUIRunner manages interactive execution of GnoVM TUI applications.
type TUIRunner struct {
	vm     *VM
	app    *tui.App
	out    io.Writer
	in     io.Reader
	redraw chan struct{}
}

// NewTUIRunner initializes a TUIRunner over given VM and I/O streams.
func NewTUIRunner(vm *VM, out io.Writer, in io.Reader) *TUIRunner {
	tuiApp := tui.NewApp(out, in)
	return &TUIRunner{
		vm:     vm,
		app:    tuiApp,
		out:    out,
		in:     in,
		redraw: make(chan struct{}, 1),
	}
}

// RunReactiveLoop executes GnoVM script and binds state changes to TUI updates.
func (r *TUIRunner) RunReactiveLoop(ctx context.Context, script string, store *StateStore) error {
	r.app.SetSize(80, 24)

	box := &tui.Box{Title: "Pear GnoVM Dynamic TUI", Style: tui.Style{Fg: tui.ColorCyan}}
	txt := &tui.Text{Content: "Executing GnoVM decentralized application...", Style: tui.Style{Fg: tui.ColorWhite}}
	pb := &tui.ProgressBar{Progress: 0.0, Label: "Initializing"}

	r.app.SetRoot(box)

	// Background worker for script execution & state observer
	go func() {
		defer r.app.Quit()

		_ = r.vm.RunScript(ctx, "app.gno", script)

		// Poll / observe state updates if StateStore is active
		if store != nil {
			for i := 1; i <= 5; i++ {
				select {
				case <-ctx.Done():
					return
				case <-time.After(200 * time.Millisecond):
					pb.Progress = float64(i) * 0.2
					pb.Label = fmt.Sprintf("Synced block %d", i)
					txt.Content = fmt.Sprintf("Hyperbee State Version: %d", store.Version())
					r.app.TriggerRedraw()
				}
			}
		}
	}()

	return r.app.Run(ctx)
}
