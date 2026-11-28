package localdrive

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"go-pear/pkg/hyperdrive"
)

func TestLocalDriveOperations(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "localdrive-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	drive, err := New(tempDir)
	if err != nil {
		t.Fatalf("failed to create LocalDrive: %v", err)
	}

	// Test Put & Get
	entry, err := drive.Put("/app/index.js", []byte("console.log('hello')"), true)
	if err != nil {
		t.Fatalf("Put failed: %v", err)
	}
	if entry.Path != "/app/index.js" || !entry.Executable {
		t.Errorf("unexpected entry metadata: %+v", entry)
	}

	data, gotEntry, err := drive.Get("/app/index.js")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if string(data) != "console.log('hello')" {
		t.Errorf("unexpected content: %s", string(data))
	}
	if gotEntry.Size != uint64(len("console.log('hello')")) {
		t.Errorf("unexpected size: %d", gotEntry.Size)
	}

	// Test Stat
	statEntry, err := drive.Stat("/app/index.js")
	if err != nil {
		t.Fatalf("Stat failed: %v", err)
	}
	if statEntry.Path != "/app/index.js" || !statEntry.Executable {
		t.Errorf("Stat mismatch: %+v", statEntry)
	}

	// Test Streaming Write
	ws, err := drive.CreateWriteStream("/data/file.bin", &hyperdrive.FileOptions{Executable: false})
	if err != nil {
		t.Fatalf("CreateWriteStream failed: %v", err)
	}
	_, _ = ws.Write([]byte("chunk1-"))
	_, _ = ws.Write([]byte("chunk2"))
	if err := ws.Close(); err != nil {
		t.Fatalf("Close stream failed: %v", err)
	}

	// Test Streaming Read
	rs, streamEntry, err := drive.CreateReadStream("/data/file.bin")
	if err != nil {
		t.Fatalf("CreateReadStream failed: %v", err)
	}
	defer rs.Close()
	readBuf, err := io.ReadAll(rs)
	if err != nil {
		t.Fatalf("ReadAll stream failed: %v", err)
	}
	if string(readBuf) != "chunk1-chunk2" {
		t.Errorf("stream read content mismatch: %s", string(readBuf))
	}
	if streamEntry.Size != uint64(len("chunk1-chunk2")) {
		t.Errorf("stream entry size mismatch: %d", streamEntry.Size)
	}

	// Test Symlink
	_, err = drive.Symlink("/symlink.js", "/app/index.js")
	if err != nil {
		t.Fatalf("Symlink failed: %v", err)
	}
	symData, symEntry, err := drive.Get("/symlink.js")
	if err != nil {
		t.Fatalf("Get on symlink failed: %v", err)
	}
	if string(symData) != "console.log('hello')" {
		t.Errorf("symlink content mismatch: %s", string(symData))
	}
	_ = symEntry

	// Test List
	entries, err := drive.List("/")
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	if len(entries) < 3 {
		t.Errorf("expected at least 3 entries, got %d", len(entries))
	}

	// Test ReadDir
	rootDirs, err := drive.ReadDir("/")
	if err != nil {
		t.Fatalf("ReadDir root failed: %v", err)
	}
	if len(rootDirs) < 2 {
		t.Errorf("expected at least 2 root items, got %d", len(rootDirs))
	}

	// Test Del
	if err := drive.Del("/data/file.bin"); err != nil {
		t.Fatalf("Del failed: %v", err)
	}
	_, _, err = drive.Get("/data/file.bin")
	if err != ErrFileNotFound {
		t.Errorf("expected ErrFileNotFound, got %v", err)
	}
}

func TestLocalDriveWatch(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "localdrive-watch-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	drive, err := New(tempDir)
	if err != nil {
		t.Fatalf("failed to create LocalDrive: %v", err)
	}

	events := drive.Watch()

	// Perform Put
	_, err = drive.Put("/test.txt", []byte("hello"), false)
	if err != nil {
		t.Fatalf("Put failed: %v", err)
	}

	select {
	case ev := <-events:
		if ev.Type != WatchEventPut || ev.Path != "/test.txt" {
			t.Errorf("unexpected watch event: %+v", ev)
		}
	case <-time.After(1 * time.Second):
		t.Fatalf("timed out waiting for put event")
	}

	// Perform Del
	_ = drive.Del("/test.txt")
	select {
	case ev := <-events:
		if ev.Type != WatchEventDel || ev.Path != "/test.txt" {
			t.Errorf("unexpected watch del event: %+v", ev)
		}
	case <-time.After(1 * time.Second):
		t.Fatalf("timed out waiting for del event")
	}
}

func TestLocalDriveEscapeRoot(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "localdrive-escape-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	drive, err := New(tempDir)
	if err != nil {
		t.Fatalf("failed to create LocalDrive: %v", err)
	}

	_, err = drive.resolveDiskPath("/../../etc/passwd")
	// NormalizePath normalizes "/../../etc/passwd" to "/etc/passwd", which resolves inside tempDir/etc/passwd
	// So let's verify resolveDiskPath creates inside root
	p, err := drive.resolveDiskPath("/../../etc/passwd")
	if err != nil {
		t.Fatalf("resolve failed: %v", err)
	}
	if !bytes.HasPrefix([]byte(p), []byte(filepath.Clean(tempDir))) {
		t.Errorf("path escaped root: %s", p)
	}
}
