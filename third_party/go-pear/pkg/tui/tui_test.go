package tui

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"
)

func TestBufferAndWidgets(t *testing.T) {
	buf := NewBuffer(40, 15)

	box := &Box{Title: "Pear TUI", Style: Style{Fg: ColorGreen}}
	box.Render(buf, Rect{X: 0, Y: 0, W: 40, H: 14})

	txt := &Text{Content: "Decentralized P2P App", Center: true}
	txt.Render(buf, Rect{X: 2, Y: 2, W: 36, H: 2})

	list := &List{
		Items:    []string{"Cores", "Swarm", "Settings"},
		Selected: 1,
	}
	list.Render(buf, Rect{X: 2, Y: 4, W: 36, H: 3})

	pb := &ProgressBar{Progress: 0.75, Label: "Syncing"}
	pb.Render(buf, Rect{X: 2, Y: 7, W: 36, H: 1})

	tbl := &Table{
		Headers: []string{"Peer", "Speed"},
		Rows:    [][]string{{"node-1", "1.2 MB/s"}},
	}
	tbl.Render(buf, Rect{X: 2, Y: 9, W: 36, H: 2})

	in := &Input{Value: "search query", Focused: true, CursorPos: 6}
	in.Render(buf, Rect{X: 2, Y: 12, W: 36, H: 1})

	out := &bytes.Buffer{}
	buf.RenderTo(out)

	rendered := out.String()
	if !strings.Contains(rendered, "Pear TUI") {
		t.Errorf("rendered output missing box title")
	}
	if !strings.Contains(rendered, "Decentralized P2P App") {
		t.Errorf("rendered output missing text content")
	}
	if !strings.Contains(rendered, "Swarm") {
		t.Errorf("rendered output missing list item")
	}
	if !strings.Contains(rendered, "Syncing") {
		t.Errorf("rendered output missing progress bar label")
	}
	if !strings.Contains(rendered, "Peer") || !strings.Contains(rendered, "node-1") {
		t.Errorf("rendered output missing table contents")
	}
	if !strings.Contains(rendered, "search") || !strings.Contains(rendered, "query") {
		t.Errorf("rendered output missing input text")
	}
}

func TestEventReader(t *testing.T) {
	input := bytes.NewReader([]byte{
		'a',
		'\r',
		'\t',
		127,
		3,            // Ctrl+C
		27, '[', 'A', // Up arrow
		27, '[', 'B', // Down arrow
	})

	er := NewEventReader(input)

	ev, _ := er.ReadEvent()
	if ev.Type != KeyRune || ev.Rune != 'a' {
		t.Errorf("expected rune 'a', got %+v", ev)
	}

	ev, _ = er.ReadEvent()
	if ev.Type != KeyEnter {
		t.Errorf("expected enter, got %+v", ev)
	}

	ev, _ = er.ReadEvent()
	if ev.Type != KeyTab {
		t.Errorf("expected tab, got %+v", ev)
	}

	ev, _ = er.ReadEvent()
	if ev.Type != KeyBackspace {
		t.Errorf("expected backspace, got %+v", ev)
	}

	ev, _ = er.ReadEvent()
	if ev.Type != KeyCtrlC {
		t.Errorf("expected ctrl_c, got %+v", ev)
	}

	ev, _ = er.ReadEvent()
	if ev.Type != KeyUp {
		t.Errorf("expected up arrow, got %+v", ev)
	}

	ev, _ = er.ReadEvent()
	if ev.Type != KeyDown {
		t.Errorf("expected down arrow, got %+v", ev)
	}
}

func TestAppLifecycle(t *testing.T) {
	out := &bytes.Buffer{}
	in := bytes.NewReader([]byte{'q', 3}) // 'q' then Ctrl+C

	app := NewApp(out, in)
	app.SetSize(40, 10)
	app.SetRoot(&Box{Title: "Test Window"})

	app.OnKey(func(ev KeyEvent) bool {
		if ev.Rune == 'q' {
			app.Quit()
		}
		return true
	})

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	err := app.Run(ctx)
	if err != nil {
		t.Fatalf("app.Run failed: %v", err)
	}

	if !strings.Contains(out.String(), "Test Window") {
		t.Errorf("app did not render root widget: %s", out.String())
	}
}
