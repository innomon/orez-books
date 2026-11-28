package tui

import (
	"fmt"
	"strings"
)

// Widget represents a visual component that can be rendered into a Buffer area.
type Widget interface {
	Render(buf *Buffer, area Rect)
}

// Box renders a bordered container with an optional title.
type Box struct {
	Title string
	Style Style
}

func (b *Box) Render(buf *Buffer, area Rect) {
	if area.W < 2 || area.H < 2 {
		return
	}

	// Draw Corners
	buf.SetCell(area.X, area.Y, '┌', b.Style)
	buf.SetCell(area.X+area.W-1, area.Y, '┐', b.Style)
	buf.SetCell(area.X, area.Y+area.H-1, '└', b.Style)
	buf.SetCell(area.X+area.W-1, area.Y+area.H-1, '┘', b.Style)

	// Horizontal lines
	for x := area.X + 1; x < area.X+area.W-1; x++ {
		buf.SetCell(x, area.Y, '─', b.Style)
		buf.SetCell(x, area.Y+area.H-1, '─', b.Style)
	}

	// Vertical lines
	for y := area.Y + 1; y < area.Y+area.H-1; y++ {
		buf.SetCell(area.X, y, '│', b.Style)
		buf.SetCell(area.X+area.W-1, y, '│', b.Style)
	}

	// Draw Title
	if b.Title != "" {
		titleText := fmt.Sprintf(" %s ", b.Title)
		buf.SetString(area.X+2, area.Y, titleText, Style{Fg: b.Style.Fg, Bold: true})
	}
}

// Text renders formatted or multi-line text inside an area.
type Text struct {
	Content string
	Style   Style
	Center  bool
}

func (t *Text) Render(buf *Buffer, area Rect) {
	lines := strings.Split(t.Content, "\n")
	for idx, line := range lines {
		if idx >= area.H {
			break
		}
		startX := area.X
		if t.Center && len(line) < area.W {
			startX = area.X + (area.W-len(line))/2
		}
		buf.SetString(startX, area.Y+idx, line, t.Style)
	}
}

// List renders a selectable list of strings.
type List struct {
	Items    []string
	Selected int
	Style    Style
}

func (l *List) Render(buf *Buffer, area Rect) {
	for idx, item := range l.Items {
		if idx >= area.H {
			break
		}
		prefix := "  "
		itemStyle := l.Style
		if idx == l.Selected {
			prefix = "▶ "
			itemStyle.Bold = true
			itemStyle.Fg = ColorCyan
		}
		buf.SetString(area.X, area.Y+idx, prefix+item, itemStyle)
	}
}

// ProgressBar renders a visual percentage gauge.
type ProgressBar struct {
	Progress float64 // 0.0 to 1.0
	Label    string
	Style    Style
}

func (pb *ProgressBar) Render(buf *Buffer, area Rect) {
	if area.W < 4 || area.H < 1 {
		return
	}

	totalWidth := area.W - 2
	pct := pb.Progress
	if pct < 0 {
		pct = 0
	}
	if pct > 1.0 {
		pct = 1.0
	}

	filled := int(float64(totalWidth) * pct)
	bar := "[" + strings.Repeat("█", filled) + strings.Repeat("░", totalWidth-filled) + "]"

	buf.SetString(area.X, area.Y, bar, pb.Style)

	if pb.Label != "" {
		lbl := fmt.Sprintf(" %s (%.0f%%) ", pb.Label, pct*100)
		buf.SetString(area.X+2, area.Y, lbl, Style{Bold: true})
	}
}

// Table renders tabular columns and rows.
type Table struct {
	Headers []string
	Rows    [][]string
	Style   Style
}

func (tb *Table) Render(buf *Buffer, area Rect) {
	if area.H < 2 || len(tb.Headers) == 0 {
		return
	}

	colWidth := area.W / len(tb.Headers)
	if colWidth < 4 {
		colWidth = 4
	}

	// Render header
	for i, h := range tb.Headers {
		buf.SetString(area.X+i*colWidth, area.Y, h, Style{Bold: true, Fg: ColorYellow})
	}

	// Render rows
	for rIdx, row := range tb.Rows {
		if rIdx+1 >= area.H {
			break
		}
		for cIdx, cell := range row {
			if cIdx >= len(tb.Headers) {
				break
			}
			buf.SetString(area.X+cIdx*colWidth, area.Y+rIdx+1, cell, tb.Style)
		}
	}
}

// Input renders a text input field with placeholder and cursor.
type Input struct {
	Value       string
	Placeholder string
	CursorPos   int
	Style       Style
	Focused     bool
}

func (in *Input) Render(buf *Buffer, area Rect) {
	if area.W < 1 || area.H < 1 {
		return
	}
	text := in.Value
	if text == "" && in.Placeholder != "" && !in.Focused {
		buf.SetString(area.X, area.Y, in.Placeholder, Style{Fg: ColorGray})
		return
	}
	buf.SetString(area.X, area.Y, text, in.Style)
	runes := []rune(text)
	if in.Focused && in.CursorPos <= len(runes) {
		cx := area.X + in.CursorPos
		if cx < area.X+area.W {
			ch := ' '
			if in.CursorPos < len(runes) {
				ch = runes[in.CursorPos]
			}
			buf.SetCell(cx, area.Y, ch, Style{Reverse: true})
		}
	}
}
