package replication

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"orez-books/pkg/config"
	"orez-books/pkg/database"
)

func TestReplicationService_TwoNodeSync(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	tmpDir := t.TempDir()
	dbAPath := filepath.Join(tmpDir, "nodeA", "company.books.db")
	dbBPath := filepath.Join(tmpDir, "nodeB", "company.books.db")

	mgrA := database.NewManager()
	if err := mgrA.CreateNewDatabase(dbAPath); err != nil {
		t.Fatalf("CreateNewDatabase A failed: %v", err)
	}
	defer mgrA.Close()
	if err := mgrA.MigrateFromSchemas("-"); err != nil {
		t.Fatalf("MigrateFromSchemas A failed: %v", err)
	}

	mgrB := database.NewManager()
	if err := mgrB.CreateNewDatabase(dbBPath); err != nil {
		t.Fatalf("CreateNewDatabase B failed: %v", err)
	}
	defer mgrB.Close()
	if err := mgrB.MigrateFromSchemas("-"); err != nil {
		t.Fatalf("MigrateFromSchemas B failed: %v", err)
	}

	now := time.Now().Format("2006-01-02 15:04:05")
	if err := mgrA.GetDB().Table("Party").Create(map[string]interface{}{
		"name":       "Acme Corp",
		"role":       "Customer",
		"email":      "billing@acme.example",
		"created":    now,
		"modified":   now,
		"createdBy":  "test",
		"modifiedBy": "test",
	}).Error; err != nil {
		t.Fatalf("seed Party on A failed: %v", err)
	}

	svcA := NewService(mgrA, Options{
		Config: config.ReplicationConfig{
			Enabled:       true,
			NodeID:        "node-A",
			SwarmTopic:    "orez-books-test-topic",
			CrossLANMode:  "none",
			CDCIntervalMs: 40,
		},
		PreSyncBackup: true,
	})
	if err := svcA.Start(ctx); err != nil {
		t.Fatalf("svcA.Start failed: %v", err)
	}
	defer svcA.Stop()

	if svcA.Status().BackupPath == "" {
		t.Fatalf("expected non-empty pre-sync BackupPath on svcA")
	}
	if _, err := os.Stat(svcA.Status().BackupPath); err != nil {
		t.Fatalf("expected pre-sync backup file to exist: %v", err)
	}

	svcB := NewService(mgrB, Options{
		Config: config.ReplicationConfig{
			Enabled:       true,
			NodeID:        "node-B",
			SwarmTopic:    "orez-books-test-topic",
			CrossLANMode:  "none",
			CDCIntervalMs: 40,
		},
		PreSyncBackup: true,
	})
	if err := svcB.Start(ctx); err != nil {
		t.Fatalf("svcB.Start failed: %v", err)
	}
	defer svcB.Stop()

	if err := svcB.ConnectEndpoint(svcA.LocalEndpoint()); err != nil {
		t.Fatalf("svcB.ConnectEndpoint failed: %v", err)
	}

	if _, err := svcA.SyncNow(ctx); err != nil {
		t.Fatalf("svcA.SyncNow failed: %v", err)
	}

	deadline := time.Now().Add(10 * time.Second)
	var count int64
	for time.Now().Before(deadline) {
		mgrB.GetDB().Table("Party").Where("name = ?", "Acme Corp").Count(&count)
		if count == 1 {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if count != 1 {
		t.Fatalf("expected Party 'Acme Corp' to replicate to Node B, got count=%d", count)
	}

	st := svcB.Status()
	if !st.Running || st.PeerCount < 1 || st.NodeID != "node-B" {
		t.Fatalf("unexpected svcB status: %+v", st)
	}
}
