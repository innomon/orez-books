package cli

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"
)

func TestBeamCmdFlagParsing(t *testing.T) {
	router := NewRouter()
	RegisterDefaultCommands(router)

	cmd := NewBeamCmd(router)
	err := cmd.ParseFlags([]string{"--words", "4", "--timeout", "10s", "amber-falcon-ocean-summit"})
	if err != nil {
		t.Fatalf("ParseFlags failed: %v", err)
	}

	if cmd.Words != 4 {
		t.Errorf("expected 4 words, got %d", cmd.Words)
	}
	if cmd.Timeout != 10*time.Second {
		t.Errorf("expected 10s timeout, got %v", cmd.Timeout)
	}
	if cmd.Phrase != "amber-falcon-ocean-summit" {
		t.Errorf("expected phrase amber-falcon-ocean-summit, got %s", cmd.Phrase)
	}
}

func TestBeamCmdTimeout(t *testing.T) {
	router := NewRouter()
	RegisterDefaultCommands(router)

	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	code := router.Execute(ctx, []string{"beam", "--timeout", "100ms"}, stdout, stderr)
	if code == 0 {
		t.Errorf("expected non-zero exit code on timeout, got %d", code)
	}
	if !strings.Contains(stderr.String(), "Pear Beam Tunnel") {
		t.Errorf("expected beam banner in output: %s", stderr.String())
	}
}
