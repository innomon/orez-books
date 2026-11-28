package mirrordrive

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"go-pear/pkg/hyperdrive"
	"go-pear/pkg/localdrive"
)

func TestMirrorLocalToHyperdrive(t *testing.T) {
	tempSrc, err := os.MkdirTemp("", "mirror-src-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempSrc)

	srcDrive, err := localdrive.New(tempSrc)
	if err != nil {
		t.Fatalf("failed to init local src: %v", err)
	}

	dstDrive, err := hyperdrive.NewDrive()
	if err != nil {
		t.Fatalf("failed to init hyperdrive dst: %v", err)
	}

	// Populate src
	_, _ = srcDrive.Put("/index.html", []byte("<h1>Hello</h1>"), false)
	_, _ = srcDrive.Put("/app.js", []byte("console.log(1)"), true)
	_, _ = srcDrive.Put("/assets/logo.png", []byte("image-data"), false)

	ctx := context.Background()

	// 1. Dry run
	plan, stats, err := Diff(ctx, srcDrive, dstDrive, &Options{DryRun: true})
	if err != nil {
		t.Fatalf("Diff failed: %v", err)
	}
	if len(plan) != 3 || stats.Added != 3 {
		t.Errorf("expected 3 additions in dry run, got %d", len(plan))
	}

	// 2. Perform Mirror
	stats, err = Mirror(ctx, srcDrive, dstDrive, nil)
	if err != nil {
		t.Fatalf("Mirror failed: %v", err)
	}
	if stats.Added != 3 {
		t.Errorf("expected 3 files added, got %d", stats.Added)
	}

	// Verify in hyperdrive
	data, entry, err := dstDrive.Get("/index.html")
	if err != nil {
		t.Fatalf("failed to get from dst: %v", err)
	}
	if string(data) != "<h1>Hello</h1>" {
		t.Errorf("dst data mismatch: %s", string(data))
	}
	if entry.Executable {
		t.Errorf("expected non-executable for html")
	}

	jsData, jsEntry, err := dstDrive.Get("/app.js")
	if err != nil {
		t.Fatalf("failed to get app.js from dst: %v", err)
	}
	if string(jsData) != "console.log(1)" || !jsEntry.Executable {
		t.Errorf("app.js executable mismatch")
	}

	// 3. Second Mirror should skip all unchanged files
	stats, err = Mirror(ctx, srcDrive, dstDrive, nil)
	if err != nil {
		t.Fatalf("second mirror failed: %v", err)
	}
	if stats.Skipped != 3 || stats.Added != 0 || stats.Updated != 0 {
		t.Errorf("expected 3 skipped, got %+v", stats)
	}

	// 4. Update one file and test update diff
	_, _ = srcDrive.Put("/index.html", []byte("<h1>Updated</h1>"), false)
	stats, err = Mirror(ctx, srcDrive, dstDrive, nil)
	if err != nil {
		t.Fatalf("update mirror failed: %v", err)
	}
	if stats.Updated != 1 || stats.Skipped != 2 {
		t.Errorf("expected 1 updated and 2 skipped, got %+v", stats)
	}

	upData, _, _ := dstDrive.Get("/index.html")
	if string(upData) != "<h1>Updated</h1>" {
		t.Errorf("expected updated content in dst")
	}
}

func TestMirrorHyperdriveToLocalWithPrune(t *testing.T) {
	tempDst, err := os.MkdirTemp("", "mirror-dst-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDst)

	srcDrive, err := hyperdrive.NewDrive()
	if err != nil {
		t.Fatalf("failed to init hyperdrive src: %v", err)
	}

	dstDrive, err := localdrive.New(tempDst)
	if err != nil {
		t.Fatalf("failed to init localdrive dst: %v", err)
	}

	// Seed source
	_, _ = srcDrive.Put("/a.txt", []byte("a"), false)
	_, _ = srcDrive.Put("/b.txt", []byte("b"), false)

	// Seed destination with an extra file
	_, _ = dstDrive.Put("/c.txt", []byte("c"), false)

	ctx := context.Background()

	// Mirror with Prune
	stats, err := Mirror(ctx, srcDrive, dstDrive, &Options{Prune: true})
	if err != nil {
		t.Fatalf("mirror with prune failed: %v", err)
	}
	if stats.Added != 2 || stats.Deleted != 1 {
		t.Errorf("expected 2 added and 1 deleted, got %+v", stats)
	}

	// Verify /c.txt is deleted
	_, _, err = dstDrive.Get("/c.txt")
	if err != localdrive.ErrFileNotFound {
		t.Errorf("expected /c.txt to be pruned, got %v", err)
	}
}

func TestMirrorFiltering(t *testing.T) {
	tempSrc, _ := os.MkdirTemp("", "filter-src-*")
	defer os.RemoveAll(tempSrc)

	srcDrive, _ := localdrive.New(tempSrc)
	dstDrive, _ := hyperdrive.NewDrive()

	_, _ = srcDrive.Put("/public/index.html", []byte("html"), false)
	_, _ = srcDrive.Put("/secret/passwords.txt", []byte("pass"), false)

	ctx := context.Background()
	opts := &Options{
		Filter: func(p string) bool {
			return !strings.HasPrefix(p, "/secret")
		},
	}

	stats, err := Mirror(ctx, srcDrive, dstDrive, opts)
	if err != nil {
		t.Fatalf("filtered mirror failed: %v", err)
	}
	if stats.Added != 1 {
		t.Errorf("expected 1 added file, got %d", stats.Added)
	}

	_, _, err = dstDrive.Get("/secret/passwords.txt")
	if err != hyperdrive.ErrFileNotFound {
		t.Errorf("secret file should not have been mirrored")
	}
}

func TestMirrorLive(t *testing.T) {
	tempSrc, _ := os.MkdirTemp("", "live-src-*")
	defer os.RemoveAll(tempSrc)

	srcDrive, _ := localdrive.New(tempSrc)
	dstDrive, _ := hyperdrive.NewDrive()

	_, _ = srcDrive.Put("/init.txt", []byte("init"), false)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	errCh := make(chan error, 1)
	go func() {
		errCh <- Live(ctx, srcDrive, dstDrive, nil)
	}()

	// Give Live a moment to perform initial sync and enter watch loop
	time.Sleep(50 * time.Millisecond)

	// Verify initial sync
	data, _, err := dstDrive.Get("/init.txt")
	if err != nil || string(data) != "init" {
		t.Fatalf("initial sync failed in live: %v", err)
	}

	// Trigger live put
	_, _ = srcDrive.Put("/dynamic.txt", []byte("dynamic-content"), false)
	time.Sleep(50 * time.Millisecond)

	data, _, err = dstDrive.Get("/dynamic.txt")
	if err != nil || string(data) != "dynamic-content" {
		t.Fatalf("live put sync failed: %v", err)
	}

	// Trigger live del
	_ = srcDrive.Del("/init.txt")
	time.Sleep(50 * time.Millisecond)

	_, _, err = dstDrive.Get("/init.txt")
	if err != hyperdrive.ErrFileNotFound {
		t.Fatalf("live del sync failed, expected file not found")
	}

	cancel()
	select {
	case err := <-errCh:
		if err != context.Canceled {
			t.Errorf("expected context.Canceled, got %v", err)
		}
	case <-time.After(1 * time.Second):
		t.Fatalf("timed out waiting for live routine to stop")
	}
}

func TestConcurrentPool(t *testing.T) {
	pool := NewConcurrentPool(4)
	sum := 0
	var mu sync.Mutex

	for i := 0; i < 20; i++ {
		val := i
		pool.Submit(func() {
			mu.Lock()
			sum += val
			mu.Unlock()
		})
	}
	pool.Close()

	expected := 19 * 20 / 2
	if sum != expected {
		t.Errorf("expected sum %d, got %d", expected, sum)
	}
}

func TestMirrorConcurrentTransfer(t *testing.T) {
	srcDrive, err := hyperdrive.NewDrive()
	if err != nil {
		t.Fatalf("failed to create srcDrive: %v", err)
	}
	dstDrive, err := hyperdrive.NewDrive()
	if err != nil {
		t.Fatalf("failed to create dstDrive: %v", err)
	}

	numFiles := 20
	for i := 0; i < numFiles; i++ {
		path := fmt.Sprintf("/file_%02d.txt", i)
		content := []byte(fmt.Sprintf("content_%02d", i))
		if _, err := srcDrive.Put(path, content, false); err != nil {
			t.Fatalf("srcDrive.Put failed: %v", err)
		}
	}

	opts := &Options{
		Concurrency: 4,
	}

	stats, err := Mirror(context.Background(), srcDrive, dstDrive, opts)
	if err != nil {
		t.Fatalf("Mirror failed: %v", err)
	}
	if stats.Added != numFiles {
		t.Errorf("expected %d files added, got %d", numFiles, stats.Added)
	}

	for i := 0; i < numFiles; i++ {
		path := fmt.Sprintf("/file_%02d.txt", i)
		data, _, err := dstDrive.Get(path)
		if err != nil {
			t.Errorf("failed to get %s from dstDrive: %v", path, err)
		}
		expected := fmt.Sprintf("content_%02d", i)
		if string(data) != expected {
			t.Errorf("content mismatch for %s: got %s, want %s", path, string(data), expected)
		}
	}
}
