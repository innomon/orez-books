package logger

import (
	"context"
	"fmt"
	"log/slog"
	"runtime"
	"strings"
	"time"
)

// CustomLogger wraps slog.Logger with dynamic program counter frame traversal.
type CustomLogger struct {
	logger *slog.Logger
	module string
}

// NewCustomLogger creates a caller-preserving logger instance for a given module.
func NewCustomLogger(module string, l *slog.Logger) *CustomLogger {
	if l == nil {
		l = Default()
	}
	if module != "" {
		l = l.With("module", module)
	}
	return &CustomLogger{
		logger: l,
		module: module,
	}
}

func (c *CustomLogger) log(level slog.Level, format string, args ...interface{}) {
	ctx := context.Background()
	if !c.logger.Handler().Enabled(ctx, level) {
		return
	}
	msg := fmt.Sprintf(format, args...)

	// Retrieve calling frame dynamically while bypassing wrapper methods
	var pcs [4]uintptr
	n := runtime.Callers(3, pcs[:])
	var pc uintptr
	if n > 0 {
		frames := runtime.CallersFrames(pcs[:n])
		for {
			frame, more := frames.Next()
			// Exclude wrapper helper functions from tracing
			if !strings.Contains(frame.Function, "CustomLogger") && !strings.Contains(frame.Function, "runtime.") {
				pc = frame.PC
				break
			}
			if !more {
				break
			}
		}
	}

	// Create and write the record using the true call site PC
	r := slog.NewRecord(time.Now(), level, msg, pc)
	_ = c.logger.Handler().Handle(ctx, r)
}

// Debugf logs formatted debug message with true source location.
func (c *CustomLogger) Debugf(format string, args ...interface{}) {
	c.log(slog.LevelDebug, format, args...)
}

// Infof logs formatted info message with true source location.
func (c *CustomLogger) Infof(format string, args ...interface{}) {
	c.log(slog.LevelInfo, format, args...)
}

// Warnf logs formatted warning message with true source location.
func (c *CustomLogger) Warnf(format string, args ...interface{}) {
	c.log(slog.LevelWarn, format, args...)
}

// Errorf logs formatted error message with true source location.
func (c *CustomLogger) Errorf(format string, args ...interface{}) {
	c.log(slog.LevelError, format, args...)
}
