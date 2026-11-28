package logger

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestStructuredLoggerInitAndMultiplexing(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "pear-logger-test-*")
	if err != nil {
		t.Fatalf("MkdirTemp failed: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	var consoleBuf bytes.Buffer
	l, err := Init(Config{
		Level:          "DEBUG",
		ConsoleEnabled: true,
		FileEnabled:    true,
		Dir:            tmpDir,
		FileName:       "app.log",
		ConsoleWriter:  &consoleBuf,
	})
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	custom := NewCustomLogger("network", l)
	custom.Infof("peer connected: %s", "127.0.0.1:9000")
	custom.Debugf("detailed packet dump: %d bytes", 128)
	custom.Warnf("latency warning: %d ms", 450)
	custom.Errorf("transport failure: %s", "timeout")

	// Verify console text output
	consoleOut := consoleBuf.String()
	if !strings.Contains(consoleOut, "peer connected") || !strings.Contains(consoleOut, "transport failure") {
		t.Errorf("console output missing expected messages: %q", consoleOut)
	}

	// Verify JSON file output
	logFilePath := filepath.Join(tmpDir, "app.log")
	data, err := os.ReadFile(logFilePath)
	if err != nil {
		t.Fatalf("ReadFile log failed: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 4 {
		t.Fatalf("expected 4 JSON lines, got %d", len(lines))
	}

	var record map[string]interface{}
	if err := json.Unmarshal([]byte(lines[0]), &record); err != nil {
		t.Fatalf("Unmarshal JSON log line failed: %v", err)
	}

	if record["msg"] != "peer connected: 127.0.0.1:9000" {
		t.Errorf("unexpected record msg: %v", record["msg"])
	}
	if record["module"] != "network" {
		t.Errorf("unexpected module attribute: %v", record["module"])
	}
	// Verify source was included
	if _, ok := record["source"]; !ok {
		t.Errorf("expected source attribute in JSON log")
	}
}

func TestMultiHandlerWithAttrsAndGroup(t *testing.T) {
	var buf bytes.Buffer
	h := slog.NewJSONHandler(&buf, nil)
	mh := NewMultiHandler(h)

	mhWithGroup := mh.WithGroup("meta")
	mhWithAttr := mhWithGroup.WithAttrs([]slog.Attr{slog.String("key", "val")})

	if !mhWithAttr.Enabled(nil, slog.LevelInfo) {
		t.Errorf("expected handler enabled")
	}

	// Test Default()
	defLog := Default()
	if defLog == nil {
		t.Errorf("expected non-nil default logger")
	}

	// Test Init with different log levels
	_, _ = Init(Config{Level: "WARN", ConsoleEnabled: true})
	_, _ = Init(Config{Level: "ERROR", ConsoleEnabled: true})
	_, _ = Init(Config{Level: "UNKNOWN", ConsoleEnabled: false, FileEnabled: false})

	// Test NewCustomLogger with nil parent logger
	cl := NewCustomLogger("", nil)
	cl.Infof("test message")
}

type failingHandler struct {
	err error
}

func (f *failingHandler) Enabled(context.Context, slog.Level) bool  { return true }
func (f *failingHandler) Handle(context.Context, slog.Record) error { return f.err }
func (f *failingHandler) WithAttrs([]slog.Attr) slog.Handler        { return f }
func (f *failingHandler) WithGroup(string) slog.Handler             { return f }

func TestMultiHandlerPartialFailure(t *testing.T) {
	failErr := errors.New("simulated disk write failure")
	failH := &failingHandler{err: failErr}

	var buf bytes.Buffer
	okH := slog.NewTextHandler(&buf, nil)

	mh := NewMultiHandler(failH, okH)
	log := slog.New(mh)

	log.Info("important message that must reach okH")

	// Ensure error from failH is returned if called directly or handled
	rec := slog.NewRecord(time.Now(), slog.LevelInfo, "test msg", 0)
	err := mh.Handle(context.Background(), rec)
	if err == nil || !strings.Contains(err.Error(), "simulated disk write failure") {
		t.Errorf("expected aggregated failure from failH, got %v", err)
	}

	// Verify that okH still received and wrote the message despite failH error!
	if !strings.Contains(buf.String(), "important message that must reach okH") {
		t.Errorf("expected okH to receive message, got %q", buf.String())
	}
}
