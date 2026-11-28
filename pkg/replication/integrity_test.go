package replication

import (
	"path/filepath"
	"testing"
	"time"

	"orez-books/pkg/database"
)

func TestVerifyAccountingIntegrity_Red(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "integrity.books.db")
	mgr := database.NewManager()
	if err := mgr.CreateNewDatabase(dbPath); err != nil {
		t.Fatalf("CreateNewDatabase failed: %v", err)
	}
	defer mgr.Close()
	if err := mgr.MigrateFromSchemas("-"); err != nil {
		t.Fatalf("MigrateFromSchemas failed: %v", err)
	}

	db := mgr.GetDB()
	now := time.Now().Format("2006-01-02 15:04:05")

	// 1. Seed balanced ledger entries
	for _, row := range []map[string]interface{}{
		{"name": "ALE-1", "date": "2026-11-28", "account": "Cash", "debit": 100.0, "credit": 0.0, "referenceType": "Payment", "referenceName": "PAY-OK", "reverted": 0, "created": now, "modified": now, "createdBy": "test", "modifiedBy": "test"},
		{"name": "ALE-2", "date": "2026-11-28", "account": "Debtors", "debit": 0.0, "credit": 100.0, "referenceType": "Payment", "referenceName": "PAY-OK", "reverted": 0, "created": now, "modified": now, "createdBy": "test", "modifiedBy": "test"},
	} {
		if err := db.Table("AccountingLedgerEntry").Create(row).Error; err != nil {
			t.Fatalf("seed ALE failed: %v", err)
		}
	}

	report, err := VerifyAccountingIntegrity(db)
	if err != nil {
		t.Fatalf("VerifyAccountingIntegrity failed: %v", err)
	}
	if !report.Valid || len(report.UnbalancedReferences) != 0 || report.ForeignKeyViolations != 0 {
		t.Fatalf("expected valid integrity report, got %+v", report)
	}

	// 2. Introduce an unbalanced entry
	if err := db.Table("AccountingLedgerEntry").Create(map[string]interface{}{
		"name": "ALE-3", "date": "2026-11-28", "account": "Cash", "debit": 75.0, "credit": 0.0,
		"referenceType": "Payment", "referenceName": "PAY-BAD", "reverted": 0,
		"created": now, "modified": now, "createdBy": "test", "modifiedBy": "test",
	}).Error; err != nil {
		t.Fatalf("seed unbalanced ALE failed: %v", err)
	}

	report, err = VerifyAccountingIntegrity(db)
	if err != nil {
		t.Fatalf("VerifyAccountingIntegrity failed: %v", err)
	}
	if report.Valid || len(report.UnbalancedReferences) != 1 || report.UnbalancedReferences[0] != "Payment:PAY-BAD" {
		t.Fatalf("expected PAY-BAD unbalanced, got %+v", report)
	}
}
