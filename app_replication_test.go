package main

import (
	"context"
	"path/filepath"
	"testing"

	"orez-books/pkg/config"
)

func TestApp_ReplicationLifecycle_Red(t *testing.T) {
	app := NewApp()
	app.startup(context.Background())
	defer app.shutdown(context.Background())

	dbPath := filepath.Join(t.TempDir(), "app_repl.books.db")
	if err := app.DbCreate(dbPath, "-"); err != nil {
		t.Fatalf("DbCreate failed: %v", err)
	}
	defer app.DbClose()

	// Configure replication and peers
	rc := app.GetReplicationConfig()
	rc.Enabled = true
	rc.NodeID = "wails-test-node"
	rc.SwarmTopic = "orez-books-wails-test"
	rc.CrossLANMode = "none"
	if err := app.SaveReplicationConfig(rc); err != nil {
		t.Fatalf("SaveReplicationConfig failed: %v", err)
	}
	if err := app.AddReplicationPeer(config.PeerConfig{ID: "p1", Endpoint: "127.0.0.1:49999", Label: "Peer 1"}); err != nil {
		t.Fatalf("AddReplicationPeer failed: %v", err)
	}
	if len(app.GetReplicationConfig().Peers) != 1 {
		t.Fatalf("expected 1 peer after AddReplicationPeer")
	}
	if err := app.RemoveReplicationPeer("p1"); err != nil {
		t.Fatalf("RemoveReplicationPeer failed: %v", err)
	}
	if len(app.GetReplicationConfig().Peers) != 0 {
		t.Fatalf("expected 0 peers after RemoveReplicationPeer")
	}

	// Start, sync, verify integrity, and stop
	if err := app.StartReplication(); err != nil {
		t.Fatalf("StartReplication failed: %v", err)
	}
	st := app.GetReplicationStatus()
	if !st.Running || st.NodeID != "wails-test-node" {
		t.Fatalf("unexpected replication status: %+v", st)
	}
	if _, err := app.TriggerReplicationSync(); err != nil {
		t.Fatalf("TriggerReplicationSync failed: %v", err)
	}
	report, err := app.VerifyReplicationIntegrity()
	if err != nil || !report.Valid {
		t.Fatalf("VerifyReplicationIntegrity failed: err=%v report=%+v", err, report)
	}
	if err := app.StopReplication(); err != nil {
		t.Fatalf("StopReplication failed: %v", err)
	}
	if app.GetReplicationStatus().Running {
		t.Fatalf("expected replication stopped")
	}
}
