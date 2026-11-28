package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestMirrorCmdIntegration(t *testing.T) {
	srcDir, err := os.MkdirTemp("", "cli-mirror-src-*")
	if err != nil {
		t.Fatalf("failed to create src dir: %v", err)
	}
	defer os.RemoveAll(srcDir)

	dstDir, err := os.MkdirTemp("", "cli-mirror-dst-*")
	if err != nil {
		t.Fatalf("failed to create dst dir: %v", err)
	}
	defer os.RemoveAll(dstDir)

	// Create files in srcDir
	_ = os.WriteFile(filepath.Join(srcDir, "hello.txt"), []byte("world"), 0644)
	_ = os.MkdirAll(filepath.Join(srcDir, "sub"), 0755)
	_ = os.WriteFile(filepath.Join(srcDir, "sub", "app.js"), []byte("console.log('hi')"), 0755)

	router := NewRouter()
	RegisterDefaultCommands(router)

	// 1. Test Dry Run with --json
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	code := router.Execute(context.Background(), []string{"--json", "mirror", "--dry-run", srcDir, dstDir}, stdout, stderr)
	if code != 0 {
		t.Fatalf("mirror dry-run failed with code %d: %s", code, stderr.String())
	}

	var dryResult map[string]interface{}
	if err := json.Unmarshal(stdout.Bytes(), &dryResult); err != nil {
		t.Fatalf("failed to parse json output: %v", err)
	}
	if dryResult["action"] != "mirror" || dryResult["dry_run"] != true {
		t.Errorf("unexpected dry result: %+v", dryResult)
	}

	// 2. Test Actual Mirror
	stdout.Reset()
	stderr.Reset()
	code = router.Execute(context.Background(), []string{"--json", "mirror", srcDir, dstDir}, stdout, stderr)
	if code != 0 {
		t.Fatalf("mirror run failed with code %d: %s", code, stderr.String())
	}

	// Verify dstDir has the mirrored files
	data, err := os.ReadFile(filepath.Join(dstDir, "hello.txt"))
	if err != nil || string(data) != "world" {
		t.Errorf("mirrored file mismatch: %s", string(data))
	}

	subData, err := os.ReadFile(filepath.Join(dstDir, "sub", "app.js"))
	if err != nil || string(subData) != "console.log('hi')" {
		t.Errorf("mirrored sub file mismatch: %s", string(subData))
	}
}
