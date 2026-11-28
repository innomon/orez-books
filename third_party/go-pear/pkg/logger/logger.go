package logger

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
	"sync"
)

// MultiHandler multiplexes log records across multiple slog.Handler instances.
type MultiHandler struct {
	handlers []slog.Handler
}

// NewMultiHandler creates a new MultiHandler.
func NewMultiHandler(handlers ...slog.Handler) *MultiHandler {
	return &MultiHandler{handlers: handlers}
}

func (m *MultiHandler) Enabled(ctx context.Context, level slog.Level) bool {
	for _, h := range m.handlers {
		if h.Enabled(ctx, level) {
			return true
		}
	}
	return false
}

func (m *MultiHandler) Handle(ctx context.Context, record slog.Record) error {
	var errs []error
	for _, h := range m.handlers {
		if h.Enabled(ctx, record.Level) {
			if err := h.Handle(ctx, record); err != nil {
				errs = append(errs, err)
			}
		}
	}
	return errors.Join(errs...)
}

func (m *MultiHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	next := make([]slog.Handler, len(m.handlers))
	for i, h := range m.handlers {
		next[i] = h.WithAttrs(attrs)
	}
	return &MultiHandler{handlers: next}
}

func (m *MultiHandler) WithGroup(name string) slog.Handler {
	next := make([]slog.Handler, len(m.handlers))
	for i, h := range m.handlers {
		next[i] = h.WithGroup(name)
	}
	return &MultiHandler{handlers: next}
}

// Config specifies logger initialization options.
type Config struct {
	Level          string
	ConsoleEnabled bool
	FileEnabled    bool
	Dir            string
	FileName       string
	MaxSizeMB      int
	MaxBackups     int
	ConsoleWriter  io.Writer
}

var (
	globalMu  sync.RWMutex
	globalLog *slog.Logger = slog.Default()
)

// Default returns the active global structured logger.
func Default() *slog.Logger {
	globalMu.RLock()
	defer globalMu.RUnlock()
	return globalLog
}

// Init configures and sets the global structured logger.
func Init(cfg Config) (*slog.Logger, error) {
	var level slog.Level
	switch strings.ToUpper(strings.TrimSpace(cfg.Level)) {
	case "DEBUG":
		level = slog.LevelDebug
	case "WARN", "WARNING":
		level = slog.LevelWarn
	case "ERROR":
		level = slog.LevelError
	default:
		level = slog.LevelInfo
	}

	opts := &slog.HandlerOptions{
		Level:     level,
		AddSource: true,
	}

	var handlers []slog.Handler

	consoleOut := cfg.ConsoleWriter
	if consoleOut == nil {
		consoleOut = os.Stderr
	}

	if cfg.ConsoleEnabled {
		handlers = append(handlers, slog.NewTextHandler(consoleOut, &slog.HandlerOptions{
			Level: level,
		}))
	}

	if cfg.FileEnabled {
		if cfg.Dir == "" {
			cfg.Dir = "./logs"
		}
		if cfg.FileName == "" {
			cfg.FileName = "pear.log"
		}
		rotator, err := NewLogRotator(cfg.Dir, cfg.FileName, cfg.MaxSizeMB, cfg.MaxBackups)
		if err != nil {
			return nil, fmt.Errorf("failed to init rotator: %w", err)
		}
		handlers = append(handlers, slog.NewJSONHandler(rotator, opts))
	}

	if len(handlers) == 0 {
		handlers = append(handlers, slog.NewTextHandler(consoleOut, &slog.HandlerOptions{Level: slog.LevelError}))
	}

	l := slog.New(NewMultiHandler(handlers...))

	globalMu.Lock()
	globalLog = l
	slog.SetDefault(l)
	globalMu.Unlock()

	return l, nil
}
