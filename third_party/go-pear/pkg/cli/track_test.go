package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"
)

func TestTrackCmdExecution(t *testing.T) {
	router := NewRouter()
	RegisterDefaultCommands(router)

	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}

	code := router.Execute(context.Background(), []string{"--json", "track", "--once"}, stdout, stderr)
	if code != 0 {
		t.Fatalf("track command failed with code %d: %s", code, stderr.String())
	}

	var snap map[string]interface{}
	if err := json.Unmarshal(stdout.Bytes(), &snap); err != nil {
		t.Fatalf("failed to decode json snapshot: %v", err)
	}

	if _, ok := snap["timestamp"]; !ok {
		t.Errorf("missing timestamp in snapshot")
	}
}
