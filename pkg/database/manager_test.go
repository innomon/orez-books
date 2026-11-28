package database

import (
	"os"
	"path/filepath"
	"testing"
)

func TestManager_CreateAndConnect(t *testing.T) {
	m := NewManager()
	dbPath := "test_books.db"
	defer os.Remove(dbPath)

	// Test Create
	err := m.CreateNewDatabase(dbPath)
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}

	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		t.Fatalf("Database file was not created")
	}

	// Test Migrate
	err = m.Migrate()
	if err != nil {
		t.Fatalf("Failed to migrate database: %v", err)
	}

	// Test MigrateFromSchemas
	err = m.MigrateFromSchemas("-")
	if err != nil {
		t.Fatalf("Failed to migrate from schemas: %v", err)
	}

	// Verify that a table from schemas exists (e.g., Account)
	var count int64
	err = m.db.Raw("SELECT count(*) FROM sqlite_master WHERE type='table' AND name='Account'").Scan(&count).Error
	if err != nil {
		t.Fatalf("Failed to check for Account table: %v", err)
	}
	if count == 0 {
		t.Errorf("Account table was not created")
	}

	// Test Insert into SingleValue (verify schema exists)
	sv := SingleValue{
		Name:      "test_setting",
		Parent:    "SystemSettings",
		Fieldname: "version",
		Value:     "0.36.0",
	}
	result := m.db.Create(&sv)
	if result.Error != nil {
		t.Fatalf("Failed to insert into SingleValue: %v", result.Error)
	}

	// Test Connect to existing
	err = m.Close()
	if err != nil {
		t.Fatalf("Failed to close database: %v", err)
	}

	err = m.Connect(dbPath)
	if err != nil {
		t.Fatalf("Failed to connect to existing database: %v", err)
	}

	var foundSv SingleValue
	m.db.First(&foundSv, "name = ?", "test_setting")
	if foundSv.Value != "0.36.0" {
		t.Errorf("Expected value 0.36.0, got %s", foundSv.Value)
	}

	m.Close()
}

func TestManager_BackupDatabase_Red(t *testing.T) {
	m := NewManager()

	// Disconnected backup should fail
	if _, err := m.BackupDatabase(""); err == nil {
		t.Fatalf("expected error when backing up disconnected manager")
	}

	dir := t.TempDir()
	dbPath := filepath.Join(dir, "company.books.db")
	if err := m.CreateNewDatabase(dbPath); err != nil {
		t.Fatalf("CreateNewDatabase failed: %v", err)
	}
	defer m.Close()

	if err := m.Migrate(); err != nil {
		t.Fatalf("Migrate failed: %v", err)
	}
	if err := m.db.Create(&SingleValue{Name: "sync_check", Parent: "Sys", Fieldname: "k", Value: "v1"}).Error; err != nil {
		t.Fatalf("Create SingleValue failed: %v", err)
	}

	backupPath, err := m.BackupDatabase("")
	if err != nil {
		t.Fatalf("BackupDatabase failed: %v", err)
	}
	if _, err := os.Stat(backupPath); err != nil {
		t.Fatalf("backup file not found at %s: %v", backupPath, err)
	}

	// Verify backup contains the data
	m2 := NewManager()
	if err := m2.Connect(backupPath); err != nil {
		t.Fatalf("Connect to backup failed: %v", err)
	}
	defer m2.Close()

	var sv SingleValue
	if err := m2.GetDB().First(&sv, "name = ?", "sync_check").Error; err != nil {
		t.Fatalf("expected SingleValue in backup: %v", err)
	}
	if sv.Value != "v1" {
		t.Fatalf("expected v1, got %s", sv.Value)
	}
}
