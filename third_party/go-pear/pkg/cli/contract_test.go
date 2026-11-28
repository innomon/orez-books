package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestContractCLICommands(t *testing.T) {
	tempDir := t.TempDir()
	storeDir := filepath.Join(tempDir, "store")

	contractFile := filepath.Join(tempDir, "sample.gno")
	contractCode := `package main

import "gno.land/p/pear"

func main() {
	println("Hello from CLI deployed contract on", pear.Version())
}
`
	if err := os.WriteFile(contractFile, []byte(contractCode), 0644); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	r := NewRouter()
	RegisterDefaultCommands(r)

	// 1. Deploy
	var stdout, stderr bytes.Buffer
	exitCode := r.Execute(context.Background(), []string{"contract", "--store=" + storeDir, "deploy", contractFile}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("pear contract deploy failed with code %d, stderr: %s", exitCode, stderr.String())
	}
	if !strings.Contains(stdout.String(), "Contract Deployed Successfully") {
		t.Errorf("expected deploy success output, got: %s", stdout.String())
	}

	// 2. Call
	stdout.Reset()
	stderr.Reset()
	exitCode = r.Execute(context.Background(), []string{"contract", "--store=" + storeDir, "call", "sample", "transfer", "alice", "100"}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("pear contract call failed with code %d, stderr: %s", exitCode, stderr.String())
	}
	if !strings.Contains(stdout.String(), "Contract Transaction Executed") {
		t.Errorf("expected call success output, got: %s", stdout.String())
	}

	// 3. Query
	stdout.Reset()
	stderr.Reset()
	exitCode = r.Execute(context.Background(), []string{"contract", "--store=" + storeDir, "query", "sample", "transfer"}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("pear contract query failed with code %d, stderr: %s", exitCode, stderr.String())
	}
	if !strings.Contains(stdout.String(), "caller=pear-user") {
		t.Errorf("expected state value in query output, got: %s", stdout.String())
	}

	// 4. JSON Output
	stdout.Reset()
	stderr.Reset()
	exitCode = r.Execute(context.Background(), []string{"--json", "contract", "--store=" + storeDir, "query", "sample", "transfer"}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("pear contract query --json failed with code %d, stderr: %s", exitCode, stderr.String())
	}
	if !strings.Contains(stdout.String(), `"contract":"sample"`) {
		t.Errorf("expected JSON output, got: %s", stdout.String())
	}
}
