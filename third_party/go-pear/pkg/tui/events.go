package tui

import (
	"io"
	"unicode/utf8"
)

// KeyType identifies standard keyboard keys.
type KeyType string

const (
	KeyRune      KeyType = "rune"
	KeyUp        KeyType = "up"
	KeyDown      KeyType = "down"
	KeyLeft      KeyType = "left"
	KeyRight     KeyType = "right"
	KeyEnter     KeyType = "enter"
	KeyBackspace KeyType = "backspace"
	KeyTab       KeyType = "tab"
	KeyEsc       KeyType = "esc"
	KeyCtrlC     KeyType = "ctrl_c"
	KeyCtrlD     KeyType = "ctrl_d"
)

// KeyEvent represents a user key press.
type KeyEvent struct {
	Type KeyType
	Rune rune
}

// EventReader reads and tokenizes key events from an input stream.
type EventReader struct {
	r   io.Reader
	buf []byte
}

// NewEventReader creates an EventReader over an io.Reader.
func NewEventReader(r io.Reader) *EventReader {
	return &EventReader{
		r:   r,
		buf: make([]byte, 0, 128),
	}
}

// ReadEvent reads the next key event.
func (er *EventReader) ReadEvent() (KeyEvent, error) {
	for {
		if len(er.buf) > 0 {
			// Check escape sequences
			if er.buf[0] == 27 {
				if len(er.buf) >= 3 && er.buf[1] == '[' {
					switch er.buf[2] {
					case 'A':
						er.buf = er.buf[3:]
						return KeyEvent{Type: KeyUp}, nil
					case 'B':
						er.buf = er.buf[3:]
						return KeyEvent{Type: KeyDown}, nil
					case 'C':
						er.buf = er.buf[3:]
						return KeyEvent{Type: KeyRight}, nil
					case 'D':
						er.buf = er.buf[3:]
						return KeyEvent{Type: KeyLeft}, nil
					}
				}
				if len(er.buf) == 1 {
					er.buf = er.buf[1:]
					return KeyEvent{Type: KeyEsc}, nil
				}
			}

			b := er.buf[0]
			if b == 3 {
				er.buf = er.buf[1:]
				return KeyEvent{Type: KeyCtrlC}, nil
			}
			if b == 4 {
				er.buf = er.buf[1:]
				return KeyEvent{Type: KeyCtrlD}, nil
			}
			if b == '\r' || b == '\n' {
				er.buf = er.buf[1:]
				return KeyEvent{Type: KeyEnter}, nil
			}
			if b == '\t' {
				er.buf = er.buf[1:]
				return KeyEvent{Type: KeyTab}, nil
			}
			if b == 127 || b == 8 {
				er.buf = er.buf[1:]
				return KeyEvent{Type: KeyBackspace}, nil
			}

			// UTF-8 Rune decoding
			r, size := utf8.DecodeRune(er.buf)
			er.buf = er.buf[size:]
			return KeyEvent{Type: KeyRune, Rune: r}, nil
		}

		tmp := make([]byte, 64)
		n, err := er.r.Read(tmp)
		if n > 0 {
			er.buf = append(er.buf, tmp[:n]...)
		}
		if err != nil {
			if len(er.buf) == 0 {
				return KeyEvent{}, err
			}
		}
	}
}
