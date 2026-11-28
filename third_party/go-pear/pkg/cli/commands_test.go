package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDefaultCommandsExecutionWithEngines(t *testing.T) {
	// Create sample app directory for testing
	tmpDir, err := os.MkdirTemp("", "pear-cli-test-*")
	if err != nil {
		t.Fatalf("MkdirTemp failed: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	_ = os.WriteFile(filepath.Join(tmpDir, "index.html"), []byte("<h1>CLI App</h1>"), 0644)
	_ = os.WriteFile(filepath.Join(tmpDir, "main.js"), []byte("console.log(1)"), 0755)

	r := NewRouter()
	RegisterDefaultCommands(r)

	// 1. Test 'stage' text & JSON
	var stdout, stderr bytes.Buffer
	code := r.Execute(context.Background(), []string{"stage", tmpDir}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("stage failed: %d, stderr: %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "Pear Staging Summary") || !strings.Contains(stdout.String(), "Files Staged:    2") {
		t.Errorf("unexpected stage output: %s", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = r.Execute(context.Background(), []string{"--json", "stage", tmpDir}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("stage JSON failed: %d", code)
	}
	if !strings.Contains(stdout.String(), `"action":"stage"`) || !strings.Contains(stdout.String(), `"files_staged":2`) {
		t.Errorf("unexpected stage json: %s", stdout.String())
	}

	// 2. Test 'info' text & JSON
	stdout.Reset()
	stderr.Reset()
	code = r.Execute(context.Background(), []string{"info", tmpDir}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("info failed: %d", code)
	}
	if !strings.Contains(stdout.String(), "Pear Drive Information") || !strings.Contains(stdout.String(), "Total Files:     2") {
		t.Errorf("unexpected info output: %s", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = r.Execute(context.Background(), []string{"--json", "info", tmpDir}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("info JSON failed: %d", code)
	}
	if !strings.Contains(stdout.String(), `"action":"info"`) || !strings.Contains(stdout.String(), `"entries_count":2`) {
		t.Errorf("unexpected info JSON: %s", stdout.String())
	}

	// 3. Test 'release' text & JSON
	stdout.Reset()
	stderr.Reset()
	code = r.Execute(context.Background(), []string{"release", tmpDir}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("release failed: %d", code)
	}
	if !strings.Contains(stdout.String(), "Pear Release Published") {
		t.Errorf("unexpected release output: %s", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = r.Execute(context.Background(), []string{"--json", "release", tmpDir}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("release JSON failed: %d", code)
	}
	if !strings.Contains(stdout.String(), `"action":"release"`) {
		t.Errorf("unexpected release json: %s", stdout.String())
	}

	// 4. Test 'run' text & JSON
	stdout.Reset()
	stderr.Reset()
	code = r.Execute(context.Background(), []string{"run", tmpDir}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run failed: %d", code)
	}
	if !strings.Contains(stdout.String(), "Starting Pear Application") {
		t.Errorf("unexpected run output: %s", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = r.Execute(context.Background(), []string{"--json", "run", "--detach", tmpDir}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run JSON failed: %d", code)
	}
	if !strings.Contains(stdout.String(), `"action":"run"`) || !strings.Contains(stdout.String(), `"detach":true`) {
		t.Errorf("unexpected run json: %s", stdout.String())
	}

	// 5. Test 'seed' with context timeout
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	stdout.Reset()
	stderr.Reset()
	code = r.Execute(ctx, []string{"seed", "--port", "0", tmpDir}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("seed failed: %d, stderr: %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "Pear Hyperswarm Seeder Running") {
		t.Errorf("unexpected seed output: %s", stdout.String())
	}

	// Test 'seed' JSON with timeout
	ctxJSON, cancelJSON := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancelJSON()

	stdout.Reset()
	stderr.Reset()
	code = r.Execute(ctxJSON, []string{"--json", "seed", "--port", "0", tmpDir}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("seed JSON failed: %d", code)
	}
	if !strings.Contains(stdout.String(), `"action":"seed"`) {
		t.Errorf("unexpected seed JSON: %s", stdout.String())
	}
}

func TestGnoAppExecutionViaRunCmd(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "pear-gno-run-*")
	if err != nil {
		t.Fatalf("MkdirTemp failed: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	gnoCode := `package main

import (
	"gno.land/p/pear"
)

func main() {
	println("🍐 Welcome to Pear App running on GnoVM!")
	println("Runtime:", pear.RuntimeName())
	println("Engine Version:", pear.Version())
}
`
	if err := os.WriteFile(filepath.Join(tmpDir, "main.gno"), []byte(gnoCode), 0644); err != nil {
		t.Fatalf("WriteFile main.gno failed: %v", err)
	}

	r := NewRouter()
	RegisterDefaultCommands(r)

	var stdout, stderr bytes.Buffer
	code := r.Execute(context.Background(), []string{"run", tmpDir}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run %s failed: code %d, stderr: %s", tmpDir, code, stderr.String())
	}

	out := stdout.String()
	if !strings.Contains(out, "Welcome to Pear App running on GnoVM!") ||
		!strings.Contains(out, "Runtime: GnoVM Deterministic Virtual Machine") {
		t.Errorf("unexpected Gno output from pear run: %q", out)
	}
}

func TestTUIRunCmd(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "pear-tui-run-*")
	if err != nil {
		t.Fatalf("MkdirTemp failed: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	gnoCode := `package main

import (
	"gno.land/p/pear/tui"
)

func main() {
	app := tui.New("Interactive P2P Node")
	app.AddText("Ready")
	println(app.Render())
}
`
	if err := os.WriteFile(filepath.Join(tmpDir, "main.gno"), []byte(gnoCode), 0644); err != nil {
		t.Fatalf("WriteFile main.gno failed: %v", err)
	}

	r := NewRouter()
	RegisterDefaultCommands(r)

	// Test JSON flag parsing
	var stdout, stderr bytes.Buffer
	code := r.Execute(context.Background(), []string{"--json", "run", "--tui", tmpDir}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run --json --tui failed: code %d, stderr: %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), `"tui":true`) {
		t.Errorf("expected tui:true in json output, got: %s", stdout.String())
	}

	// Test TUI reactive execution with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	stdout.Reset()
	stderr.Reset()
	_ = r.Execute(ctx, []string{"run", "--tui", tmpDir}, &stdout, &stderr)
	if !strings.Contains(stdout.String(), "Pear GnoVM Dynamic TUI") {
		t.Errorf("expected TUI rendered title in output, got: %s", stdout.String())
	}
}

func TestReplicationFlagsInSeedAndRun(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "pear-cli-repl-*")
	if err != nil {
		t.Fatalf("MkdirTemp failed: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	_ = os.WriteFile(filepath.Join(tmpDir, "index.html"), []byte("<h1>App</h1>"), 0644)

	r := NewRouter()
	RegisterDefaultCommands(r)

	nodeKey := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

	// 1. Test 'seed' with whitelist flags
	ctxSeed, cancelSeed := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancelSeed()

	var stdout, stderr bytes.Buffer
	code := r.Execute(ctxSeed, []string{
		"--json", "seed",
		"--port", "0",
		"--replication-mode", "whitelist",
		"--allow-node", nodeKey,
		tmpDir,
	}, &stdout, &stderr)

	if code != 0 {
		t.Fatalf("seed failed: %d, stderr: %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), `"replication_mode":"whitelist"`) {
		t.Errorf("expected replication_mode:whitelist in JSON, got: %s", stdout.String())
	}

	// 2. Test 'run' with blacklist flags
	stdout.Reset()
	stderr.Reset()
	code = r.Execute(context.Background(), []string{
		"--json", "run",
		"--replication-mode", "blacklist",
		"--deny-node", nodeKey,
		tmpDir,
	}, &stdout, &stderr)

	if code != 0 {
		t.Fatalf("run failed: %d, stderr: %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), `"replication_mode":"blacklist"`) {
		t.Errorf("expected replication_mode:blacklist in JSON, got: %s", stdout.String())
	}

	// 3. Test invalid hex node key handling
	stdout.Reset()
	stderr.Reset()
	code = r.Execute(context.Background(), []string{
		"run",
		"--replication-mode", "whitelist",
		"--allow-node", "invalid-key",
		tmpDir,
	}, &stdout, &stderr)

	if code == 0 {
		t.Errorf("expected error with invalid hex public key, got exit code 0")
	}
}

func TestReleaseAndSeedPersistentStorage(t *testing.T) {
	appDir, err := os.MkdirTemp("", "pear-app-*")
	if err != nil {
		t.Fatalf("MkdirTemp failed: %v", err)
	}
	defer os.RemoveAll(appDir)

	storeDir, err := os.MkdirTemp("", "pear-store-*")
	if err != nil {
		t.Fatalf("MkdirTemp failed: %v", err)
	}
	defer os.RemoveAll(storeDir)

	_ = os.WriteFile(filepath.Join(appDir, "index.html"), []byte("<h1>Persistent App</h1>"), 0644)

	r := NewRouter()
	RegisterDefaultCommands(r)

	// 1. Release with persistent store
	var stdout, stderr bytes.Buffer
	code := r.Execute(context.Background(), []string{
		"--json", "release",
		"--store", storeDir,
		appDir,
	}, &stdout, &stderr)

	if code != 0 {
		t.Fatalf("release failed: %d, stderr: %s", code, stderr.String())
	}

	var relResp map[string]interface{}
	if err := json.Unmarshal(stdout.Bytes(), &relResp); err != nil {
		t.Fatalf("failed to decode release JSON: %v", err)
	}
	driveKey, ok := relResp["key"].(string)
	if !ok || len(driveKey) != 64 {
		t.Fatalf("invalid drive key in release response: %v", relResp["key"])
	}

	// Verify that storage directory contains core data files
	entries, err := os.ReadDir(storeDir)
	if err != nil || len(entries) == 0 {
		t.Fatalf("expected persistent storage directory to contain files, got %v", entries)
	}

	// 2. Seed with the persistent store and key
	ctxSeed, cancelSeed := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancelSeed()

	stdout.Reset()
	stderr.Reset()
	code = r.Execute(ctxSeed, []string{
		"--json", "seed",
		"--store", storeDir,
		driveKey,
	}, &stdout, &stderr)

	if code != 0 {
		t.Fatalf("seed with persistent drive failed: %d, stderr: %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), `"status":"seeding"`) {
		t.Errorf("expected status:seeding in JSON, got: %s", stdout.String())
	}
}
