package logger

import (
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestLogRotatorBasicAndRotation(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "pear-rotator-test-*")
	if err != nil {
		t.Fatalf("MkdirTemp failed: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Rotator with 1KB max size for quick test rotation
	rotator, err := NewLogRotator(tmpDir, "test.log", 1, 2)
	if err != nil {
		t.Fatalf("NewLogRotator failed: %v", err)
	}
	// Override maxSize directly to 100 bytes for rotation testing
	rotator.maxSize = 100

	// Write first batch
	data1 := []byte("first line of log entry that fits in 100 bytes\n")
	n, err := rotator.Write(data1)
	if err != nil || n != len(data1) {
		t.Fatalf("Write 1 failed: %v", err)
	}

	time.Sleep(10 * time.Millisecond)

	// Write second batch triggering rotation
	data2 := []byte("second line of log entry that exceeds the 100 bytes limit and triggers rotate\n")
	n, err = rotator.Write(data2)
	if err != nil || n != len(data2) {
		t.Fatalf("Write 2 failed: %v", err)
	}

	time.Sleep(10 * time.Millisecond)

	// Write third batch triggering another rotation
	data3 := []byte("third line of log entry triggering another rotation\n")
	n, err = rotator.Write(data3)
	if err != nil || n != len(data3) {
		t.Fatalf("Write 3 failed: %v", err)
	}

	_ = rotator.Close()

	// Check files in tmpDir
	entries, err := os.ReadDir(tmpDir)
	if err != nil {
		t.Fatalf("ReadDir failed: %v", err)
	}

	var backupCount int
	var hasMainLog bool
	for _, e := range entries {
		if e.Name() == "test.log" {
			hasMainLog = true
		} else if strings.HasPrefix(e.Name(), "test.") && strings.HasSuffix(e.Name(), ".log") {
			backupCount++
		}
	}

	if !hasMainLog {
		t.Errorf("expected test.log to exist")
	}
	if backupCount > 2 {
		t.Errorf("expected at most 2 backups after pruning, got %d", backupCount)
	}
}

func TestLogRotatorConcurrency(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "pear-rotator-concurrent-*")
	if err != nil {
		t.Fatalf("MkdirTemp failed: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	rotator, err := NewLogRotator(tmpDir, "concurrent.log", 1, 3)
	if err != nil {
		t.Fatalf("NewLogRotator failed: %v", err)
	}
	rotator.maxSize = 500

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				_, _ = rotator.Write([]byte("concurrent log write line with some content\n"))
			}
		}(i)
	}
	wg.Wait()
	_ = rotator.Close()

	entries, err := os.ReadDir(tmpDir)
	if err != nil || len(entries) == 0 {
		t.Fatalf("expected log files created: %v", err)
	}
}
