package tui

import (
	"context"
	"fmt"
	"io"
	"os"
	"sync"
	"time"

	"golang.org/x/term"
)

// App coordinates the terminal UI event loop, widget hierarchy, and screen rendering.
type App struct {
	mu         sync.Mutex
	writer     io.Writer
	reader     io.Reader
	width      int
	height     int
	root       Widget
	keyHandler func(event KeyEvent) bool
	quitCh     chan struct{}
	running    bool
}

// NewApp creates a new terminal application runtime.
func NewApp(out io.Writer, in io.Reader) *App {
	if out == nil {
		out = os.Stdout
	}
	if in == nil {
		in = os.Stdin
	}
	return &App{
		writer:  out,
		reader:  in,
		width:   80,
		height:  24,
		quitCh:  make(chan struct{}),
		running: false,
	}
}

// SetSize sets the terminal buffer dimensions.
func (a *App) SetSize(w, h int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if w > 0 {
		a.width = w
	}
	if h > 0 {
		a.height = h
	}
}

// SetRoot assigns the root widget component to be rendered.
func (a *App) SetRoot(widget Widget) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.root = widget
}

// OnKey registers a callback triggered on incoming keypress events.
// If the handler returns true, the app will request a screen redraw.
func (a *App) OnKey(handler func(event KeyEvent) bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.keyHandler = handler
}

// Quit signals the application event loop to terminate gracefully.
func (a *App) Quit() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.running {
		a.running = false
		close(a.quitCh)
	}
}

// Close signals the application event loop to stop and cleans up resources.
func (a *App) Close() error {
	a.Quit()
	return nil
}

// Draw renders the widget hierarchy into a buffer and flushes ANSI escape codes to writer.
func (a *App) Draw() {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.root == nil {
		return
	}

	buf := NewBuffer(a.width, a.height)
	a.root.Render(buf, Rect{X: 0, Y: 0, W: a.width, H: a.height})
	buf.RenderTo(a.writer)
}

// TriggerRedraw requests an immediate screen refresh.
func (a *App) TriggerRedraw() {
	a.Draw()
}

// Run starts the application loop until ctx is cancelled or Quit() is called.
func (a *App) Run(ctx context.Context) error {
	a.mu.Lock()
	a.running = true
	a.mu.Unlock()

	// Switch terminal to raw mode if reader is an interactive terminal
	if f, ok := a.reader.(*os.File); ok && term.IsTerminal(int(f.Fd())) {
		oldState, err := term.MakeRaw(int(f.Fd()))
		if err == nil {
			defer func() {
				_ = term.Restore(int(f.Fd()), oldState)
			}()
		}
	}

	// Switch to alternate screen and hide cursor
	fmt.Fprint(a.writer, EscAltScreen+EscHideCur+EscClear)
	defer fmt.Fprint(a.writer, EscShowCur+EscExitAlt+EscReset)

	// Initial render
	a.Draw()

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	eventReader := NewEventReader(a.reader)
	eventCh := make(chan KeyEvent, 16)
	errCh := make(chan error, 1)

	// Input reading goroutine
	go func() {
		for {
			select {
			case <-runCtx.Done():
				return
			default:
			}

			ev, err := eventReader.ReadEvent()
			if err != nil {
				select {
				case errCh <- err:
				case <-runCtx.Done():
				}
				return
			}
			select {
			case eventCh <- ev:
			case <-runCtx.Done():
				return
			}
		}
	}()

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-runCtx.Done():
			return runCtx.Err()
		case <-a.quitCh:
			return nil
		case err := <-errCh:
			if err == io.EOF {
				return nil
			}
			return err
		case ev := <-eventCh:
			if ev.Type == KeyCtrlC || ev.Type == KeyEsc {
				a.Quit()
				return nil
			}
			a.mu.Lock()
			handler := a.keyHandler
			a.mu.Unlock()

			if handler != nil && handler(ev) {
				a.Draw()
			}
		case <-ticker.C:
			// Redraw for dynamic widgets
			a.Draw()
		}
	}
}
