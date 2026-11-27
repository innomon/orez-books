package main

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"orez-books/pkg/database"
)

func setupTestMCPServer(t *testing.T) (*MCPServer, *database.Manager) {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "test_books.db")
	dbManager := database.NewManager()
	if err := dbManager.CreateNewDatabase(dbPath); err != nil {
		t.Fatalf("CreateNewDatabase failed: %v", err)
	}
	if err := dbManager.MigrateFromSchemas("-"); err != nil {
		t.Fatalf("MigrateFromSchemas failed: %v", err)
	}
	t.Cleanup(func() {
		dbManager.Close()
	})
	return NewMCPServer(dbManager), dbManager
}

func TestUpdateParty_Red(t *testing.T) {
	srv, dbManager := setupTestMCPServer(t)
	db := dbManager.GetDB()
	now := time.Now().Format("2006-01-02 15:04:05")

	// Seed a party
	if err := db.Table("Party").Create(map[string]interface{}{
		"name":       "Acme Corp",
		"role":       "Customer",
		"email":      "old@acme.com",
		"phone":      "111-2222",
		"created":    now,
		"modified":   now,
		"createdBy":  "test",
		"modifiedBy": "test",
	}).Error; err != nil {
		t.Fatalf("failed to seed party: %v", err)
	}

	ctx := context.Background()

	// 1. Valid update
	res, out, err := srv.updateParty(ctx, nil, UpdatePartyArgs{
		Name:  "Acme Corp",
		Email: "new@acme.com",
		Phone: "999-8888",
		Role:  "Both",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.IsError || !out.Success {
		t.Fatalf("expected success, got IsError=%v out=%+v", res.IsError, out)
	}

	var updated struct {
		Email string
		Phone string
		Role  string
	}
	if err := db.Table("Party").Where("name = ?", "Acme Corp").Select("email, phone, role").Scan(&updated).Error; err != nil {
		t.Fatalf("failed to query updated party: %v", err)
	}
	if updated.Email != "new@acme.com" || updated.Phone != "999-8888" || updated.Role != "Both" {
		t.Fatalf("unexpected updated fields: %+v", updated)
	}

	// 2. Missing party
	res, out, err = srv.updateParty(ctx, nil, UpdatePartyArgs{
		Name:  "NonExistent",
		Email: "x@y.com",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.IsError || out.Success {
		t.Fatalf("expected error for missing party, got IsError=%v out=%+v", res.IsError, out)
	}

	// 3. Invalid role
	res, out, err = srv.updateParty(ctx, nil, UpdatePartyArgs{
		Name: "Acme Corp",
		Role: "InvalidRole",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.IsError || out.Success {
		t.Fatalf("expected error for invalid role, got IsError=%v out=%+v", res.IsError, out)
	}

	// 4. No fields to update
	res, out, err = srv.updateParty(ctx, nil, UpdatePartyArgs{
		Name: "Acme Corp",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.IsError || out.Success {
		t.Fatalf("expected error when no fields provided, got IsError=%v out=%+v", res.IsError, out)
	}
}
