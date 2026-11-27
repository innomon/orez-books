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

func TestCreatePayment_Red(t *testing.T) {
	srv, dbManager := setupTestMCPServer(t)
	db := dbManager.GetDB()
	now := time.Now().Format("2006-01-02 15:04:05")

	// Seed party, accounts, and an unpaid SalesInvoice
	db.Table("Party").Create(map[string]interface{}{
		"name": "Acme Corp", "role": "Customer", "created": now, "modified": now, "createdBy": "test", "modifiedBy": "test",
	})
	for _, acc := range []map[string]interface{}{
		{"name": "Debtors", "rootType": "Asset", "accountType": "Receivable", "isGroup": 0, "lft": 1, "rgt": 2, "created": now, "modified": now, "createdBy": "test", "modifiedBy": "test"},
		{"name": "Cash", "rootType": "Asset", "accountType": "Cash", "isGroup": 0, "lft": 3, "rgt": 4, "created": now, "modified": now, "createdBy": "test", "modifiedBy": "test"},
	} {
		db.Table("Account").Create(acc)
	}
	db.Table("SalesInvoice").Create(map[string]interface{}{
		"name": "SINV-001", "party": "Acme Corp", "date": "2026-11-27", "account": "Debtors",
		"netTotal": 100.0, "grandTotal": 100.0, "outstandingAmount": 100.0,
		"submitted": 1, "cancelled": 0, "created": now, "modified": now, "createdBy": "test", "modifiedBy": "test",
	})

	ctx := context.Background()

	// 1. Valid partial payment
	res, out, err := srv.createPayment(ctx, nil, CreatePaymentArgs{
		InvoiceID: "SINV-001",
		Amount:    50.0,
		Date:      "2026-11-27",
		Account:   "Cash",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.IsError || !out.Success || out.Name == "" {
		t.Fatalf("expected payment success, got IsError=%v out=%+v", res.IsError, out)
	}

	var outstanding float64
	db.Table("SalesInvoice").Where("name = ?", "SINV-001").Select("outstandingAmount").Scan(&outstanding)
	if outstanding != 50.0 {
		t.Fatalf("expected outstandingAmount=50.0, got %.2f", outstanding)
	}

	var debitSum, creditSum float64
	db.Table("AccountingLedgerEntry").Where("referenceName = ?", out.Name).Select("COALESCE(SUM(debit), 0)").Scan(&debitSum)
	db.Table("AccountingLedgerEntry").Where("referenceName = ?", out.Name).Select("COALESCE(SUM(credit), 0)").Scan(&creditSum)
	if debitSum != 50.0 || creditSum != 50.0 {
		t.Fatalf("expected balanced ledger entries of 50.0, got debit=%.2f credit=%.2f", debitSum, creditSum)
	}

	// 2. Overpayment rejected
	res, out, err = srv.createPayment(ctx, nil, CreatePaymentArgs{
		InvoiceID: "SINV-001",
		Amount:    60.0,
		Date:      "2026-11-27",
		Account:   "Cash",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.IsError || out.Success {
		t.Fatalf("expected overpayment error, got IsError=%v out=%+v", res.IsError, out)
	}

	// 3. Non-positive amount rejected
	res, out, err = srv.createPayment(ctx, nil, CreatePaymentArgs{
		InvoiceID: "SINV-001",
		Amount:    0,
		Date:      "2026-11-27",
		Account:   "Cash",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.IsError || out.Success {
		t.Fatalf("expected zero-amount error, got IsError=%v out=%+v", res.IsError, out)
	}

	// 4. Missing invoice rejected
	res, out, err = srv.createPayment(ctx, nil, CreatePaymentArgs{
		InvoiceID: "SINV-999",
		Amount:    10.0,
		Date:      "2026-11-27",
		Account:   "Cash",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.IsError || out.Success {
		t.Fatalf("expected missing invoice error, got IsError=%v out=%+v", res.IsError, out)
	}
}

func TestAccountingValidation_Red(t *testing.T) {
	srv, dbManager := setupTestMCPServer(t)
	db := dbManager.GetDB()
	now := time.Now().Format("2006-01-02 15:04:05")

	// Verify PRAGMA foreign_keys is enabled
	var fkEnabled int
	if err := db.Raw("PRAGMA foreign_keys").Scan(&fkEnabled).Error; err != nil {
		t.Fatalf("failed to query PRAGMA foreign_keys: %v", err)
	}
	if fkEnabled != 1 {
		t.Fatalf("expected PRAGMA foreign_keys=1, got %d", fkEnabled)
	}

	// Seed valid accounts
	db.Table("Account").Create(map[string]interface{}{
		"name": "Cash", "rootType": "Asset", "accountType": "Cash", "isGroup": 0, "lft": 1, "rgt": 2, "created": now, "modified": now, "createdBy": "test", "modifiedBy": "test",
	})
	db.Table("Account").Create(map[string]interface{}{
		"name": "AssetsGroup", "rootType": "Asset", "accountType": "", "isGroup": 1, "lft": 3, "rgt": 4, "created": now, "modified": now, "createdBy": "test", "modifiedBy": "test",
	})

	ctx := context.Background()

	// 1. Journal Entry with negative amount rejected
	res, _, err := srv.createJournalEntry(ctx, nil, CreateJournalEntryArgs{
		EntryType: "Journal Entry",
		Date:      "2026-11-27",
		Accounts: []JournalAccountInput{
			{Account: "Cash", Debit: -10, Credit: 0},
			{Account: "Cash", Debit: 0, Credit: -10},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.IsError {
		t.Fatalf("expected error for negative journal entry amounts")
	}

	// 2. Journal Entry referencing non-existent account rejected
	res, _, err = srv.createJournalEntry(ctx, nil, CreateJournalEntryArgs{
		EntryType: "Journal Entry",
		Date:      "2026-11-27",
		Accounts: []JournalAccountInput{
			{Account: "Cash", Debit: 50, Credit: 0},
			{Account: "MissingAccount", Debit: 0, Credit: 50},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.IsError {
		t.Fatalf("expected error for missing account in journal entry")
	}

	// 3. Journal Entry referencing group account rejected
	res, _, err = srv.createJournalEntry(ctx, nil, CreateJournalEntryArgs{
		EntryType: "Journal Entry",
		Date:      "2026-11-27",
		Accounts: []JournalAccountInput{
			{Account: "Cash", Debit: 50, Credit: 0},
			{Account: "AssetsGroup", Debit: 0, Credit: 50},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.IsError {
		t.Fatalf("expected error for group account in journal entry")
	}

	// 4. CreateInvoice referencing missing party rejected
	resInv, outInv, err := srv.createInvoice(ctx, nil, CreateInvoiceArgs{
		Type:    "Sales",
		Party:   "NonExistentParty",
		Date:    "2026-11-27",
		Account: "Cash",
		Items:   []InvoiceItemInput{{Item: "Widget", Quantity: 1, Rate: 10}},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !resInv.IsError || outInv.Success {
		t.Fatalf("expected error for missing party in createInvoice")
	}
}
