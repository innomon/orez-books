package tui

import (
	"fmt"
	"io"
)

// ANSI escape sequences
const (
	EscReset     = "\x1b[0m"
	EscClear     = "\x1b[2J"
	EscClearLine = "\x1b[2K"
	EscHideCur   = "\x1b[?25l"
	EscShowCur   = "\x1b[?25h"
	EscAltScreen = "\x1b[?1049h"
	EscExitAlt   = "\x1b[?1049l"
)

// Color represents ANSI 16/256/RGB colors.
type Color struct {
	Code string
}

var (
	ColorReset   = Color{Code: "\x1b[0m"}
	ColorBlack   = Color{Code: "\x1b[30m"}
	ColorRed     = Color{Code: "\x1b[31m"}
	ColorGreen   = Color{Code: "\x1b[32m"}
	ColorYellow  = Color{Code: "\x1b[33m"}
	ColorBlue    = Color{Code: "\x1b[34m"}
	ColorMagenta = Color{Code: "\x1b[35m"}
	ColorCyan    = Color{Code: "\x1b[36m"}
	ColorWhite   = Color{Code: "\x1b[37m"}
	ColorGray    = Color{Code: "\x1b[90m"}
	ColorBold    = Color{Code: "\x1b[1m"}
	ColorDim     = Color{Code: "\x1b[2m"}
	ColorReverse = Color{Code: "\x1b[7m"}
)

// Style defines text rendering styling.
type Style struct {
	Fg      Color
	Bg      Color
	Bold    bool
	Dim     bool
	Reverse bool
}

// Cell represents a single terminal display character.
type Cell struct {
	Rune  rune
	Style Style
}

// Rect defines a 2D bounding area on screen.
type Rect struct {
	X int
	Y int
	W int
	H int
}

// Buffer holds a 2D grid of screen cells.
type Buffer struct {
	Width  int
	Height int
	Cells  [][]Cell
}

// NewBuffer creates an empty Buffer of specified dimensions.
func NewBuffer(w, h int) *Buffer {
	if w <= 0 {
		w = 80
	}
	if h <= 0 {
		h = 24
	}

	cells := make([][]Cell, h)
	for y := 0; y < h; y++ {
		cells[y] = make([]Cell, w)
		for x := 0; x < w; x++ {
			cells[y][x] = Cell{Rune: ' '}
		}
	}

	return &Buffer{
		Width:  w,
		Height: h,
		Cells:  cells,
	}
}

// SetCell assigns a character and style at coordinate (x, y).
func (b *Buffer) SetCell(x, y int, r rune, style Style) {
	if x < 0 || x >= b.Width || y < 0 || y >= b.Height {
		return
	}
	b.Cells[y][x] = Cell{Rune: r, Style: style}
}

// SetString writes a string horizontally starting at (x, y).
func (b *Buffer) SetString(x, y int, str string, style Style) {
	currX := x
	for _, r := range str {
		if currX >= b.Width {
			break
		}
		b.SetCell(currX, y, r, style)
		currX++
	}
}

// RenderTo outputs buffer content with differential ANSI sequences to writer.
func (b *Buffer) RenderTo(w io.Writer) {
	for y := 0; y < b.Height; y++ {
		fmt.Fprintf(w, "\x1b[%d;1H", y+1)
		var lastStyle Style
		for x := 0; x < b.Width; x++ {
			c := b.Cells[y][x]
			if c.Style != lastStyle {
				if c.Style.Fg.Code != "" {
					fmt.Fprint(w, c.Style.Fg.Code)
				}
				if c.Style.Bg.Code != "" {
					fmt.Fprint(w, c.Style.Bg.Code)
				}
				if c.Style.Bold {
					fmt.Fprint(w, ColorBold.Code)
				}
				if c.Style.Reverse {
					fmt.Fprint(w, ColorReverse.Code)
				}
				lastStyle = c.Style
			}
			r := c.Rune
			if r == 0 {
				r = ' '
			}
			fmt.Fprintf(w, "%c", r)
		}
		fmt.Fprint(w, EscReset)
	}
}
