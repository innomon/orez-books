package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfig(t *testing.T) {
	appName := "OrezBooksTest"
	c, err := NewConfig(appName)
	if err != nil {
		t.Fatalf("Failed to create config: %v", err)
	}
	defer os.RemoveAll(filepath.Dir(c.filePath))

	// Test Set and Get
	err = c.Set("theme", "dark")
	if err != nil {
		t.Fatalf("Failed to set config: %v", err)
	}

	// Ensure file was created
	if _, err := os.Stat(c.filePath); os.IsNotExist(err) {
		t.Fatalf("Config file was not created at %s", c.filePath)
	}

	val := c.Get("theme")
	if val != "dark" {
		t.Errorf("Expected dark, got %v", val)
	}

	// Test Persistence
	c2, err := NewConfig(appName)
	if err != nil {
		t.Fatalf("Failed to reload config: %v", err)
	}

	val2 := c2.Get("theme")
	if val2 != "dark" {
		t.Errorf("Expected persistent value dark, got %v", val2)
	}

	// Test Delete
	err = c.Delete("theme")
	if err != nil {
		t.Fatalf("Failed to delete config: %v", err)
	}

	if c.Get("theme") != nil {
		t.Errorf("Expected nil after delete, got %v", c.Get("theme"))
	}
}

func TestReplicationConfig_Red(t *testing.T) {
	appName := "OrezBooksReplicationTest"
	c, err := NewConfig(appName)
	if err != nil {
		t.Fatalf("Failed to create config: %v", err)
	}
	defer os.RemoveAll(filepath.Dir(c.filePath))

	// Default replication config should have a generated or empty NodeID and empty peers
	rc := c.GetReplicationConfig()
	if rc.Enabled {
		t.Errorf("expected replication disabled by default")
	}

	// Set node identity and topic, add peers, and persist
	rc.Enabled = true
	rc.NodeID = "node-rpi5-01"
	rc.SwarmTopic = "orez-books-demo-topic"
	rc.CrossLANMode = "both"
	if err := c.SaveReplicationConfig(rc); err != nil {
		t.Fatalf("SaveReplicationConfig failed: %v", err)
	}

	if err := c.AddPeer(PeerConfig{ID: "peer-1", Endpoint: "192.168.1.50:49736", Label: "Laptop"}); err != nil {
		t.Fatalf("AddPeer failed: %v", err)
	}
	// Adding duplicate peer ID should update rather than duplicate
	if err := c.AddPeer(PeerConfig{ID: "peer-1", Endpoint: "192.168.1.51:49736", Label: "Laptop Updated"}); err != nil {
		t.Fatalf("AddPeer update failed: %v", err)
	}

	// Reload from disk and verify persistence
	c2, err := NewConfig(appName)
	if err != nil {
		t.Fatalf("Failed to reload config: %v", err)
	}
	rc2 := c2.GetReplicationConfig()
	if !rc2.Enabled || rc2.NodeID != "node-rpi5-01" || rc2.SwarmTopic != "orez-books-demo-topic" {
		t.Fatalf("unexpected reloaded replication config: %+v", rc2)
	}
	if len(rc2.Peers) != 1 || rc2.Peers[0].Endpoint != "192.168.1.51:49736" {
		t.Fatalf("unexpected reloaded peers: %+v", rc2.Peers)
	}

	// Remove peer
	if err := c2.RemovePeer("peer-1"); err != nil {
		t.Fatalf("RemovePeer failed: %v", err)
	}
	if len(c2.GetReplicationConfig().Peers) != 0 {
		t.Fatalf("expected 0 peers after RemovePeer")
	}

	// Test handcrafted CLI command registry
	reg := NewReplicationCommandRegistry(c2)
	if out, err := reg.Dispatch([]string{"node-id", "node-cli-01"}); err != nil || out != "node_id=node-cli-01" {
		t.Fatalf("cli node-id failed: out=%q err=%v", out, err)
	}
	if out, err := reg.Dispatch([]string{"topic", "cli-topic"}); err != nil || out != "swarm_topic=cli-topic" {
		t.Fatalf("cli topic failed: out=%q err=%v", out, err)
	}
	if _, err := reg.Dispatch([]string{"enable"}); err != nil {
		t.Fatalf("cli enable failed: %v", err)
	}
	if _, err := reg.Dispatch([]string{"peer-add", "p2", "10.0.0.2:49736", "Desktop"}); err != nil {
		t.Fatalf("cli peer-add failed: %v", err)
	}
	if out, err := reg.Dispatch([]string{"peer-list"}); err != nil || out == "[]" {
		t.Fatalf("cli peer-list failed: out=%q err=%v", out, err)
	}
	if _, err := reg.Dispatch([]string{"peer-remove", "p2"}); err != nil {
		t.Fatalf("cli peer-remove failed: %v", err)
	}
	if _, err := reg.Dispatch([]string{"unknown"}); err == nil {
		t.Fatalf("expected error for unknown CLI command")
	}
}
