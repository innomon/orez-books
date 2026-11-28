package replication

import (
	"fmt"
	"math"

	"gorm.io/gorm"
)

// IntegrityReport summarizes post-sync accounting and schema integrity checks.
type IntegrityReport struct {
	Valid                bool     `json:"valid"`
	UnbalancedReferences []string `json:"unbalanced_references,omitempty"`
	ForeignKeyViolations int      `json:"foreign_key_violations"`
}

// VerifyAccountingIntegrity checks that all active AccountingLedgerEntry groups
// balance (sum(debit) == sum(credit)) and runs PRAGMA foreign_key_check.
func VerifyAccountingIntegrity(db *gorm.DB) (IntegrityReport, error) {
	if db == nil {
		return IntegrityReport{}, fmt.Errorf("database handle is nil")
	}

	report := IntegrityReport{Valid: true}

	type refBalance struct {
		ReferenceType string  `gorm:"column:referenceType"`
		ReferenceName string  `gorm:"column:referenceName"`
		TotalDebit    float64 `gorm:"column:total_debit"`
		TotalCredit   float64 `gorm:"column:total_credit"`
	}

	var rows []refBalance
	err := db.Table("AccountingLedgerEntry").
		Select("COALESCE(referenceType, '') AS referenceType, COALESCE(referenceName, '') AS referenceName, COALESCE(SUM(debit), 0) AS total_debit, COALESCE(SUM(credit), 0) AS total_credit").
		Where("COALESCE(reverted, 0) = 0").
		Group("referenceType, referenceName").
		Scan(&rows).Error
	if err != nil {
		return IntegrityReport{}, fmt.Errorf("failed to query accounting ledger balances: %w", err)
	}

	for _, r := range rows {
		if math.Abs(r.TotalDebit-r.TotalCredit) > 1e-6 {
			report.Valid = false
			report.UnbalancedReferences = append(report.UnbalancedReferences, fmt.Sprintf("%s:%s", r.ReferenceType, r.ReferenceName))
		}
	}

	var fkViolations []map[string]interface{}
	if err := db.Raw("PRAGMA foreign_key_check").Scan(&fkViolations).Error; err != nil {
		return IntegrityReport{}, fmt.Errorf("failed to run foreign_key_check: %w", err)
	}
	report.ForeignKeyViolations = len(fkViolations)
	if report.ForeignKeyViolations > 0 {
		report.Valid = false
	}

	return report, nil
}

// VerifyIntegrity runs VerifyAccountingIntegrity against the service's database.
func (s *Service) VerifyIntegrity() (IntegrityReport, error) {
	if s.dbManager == nil || s.dbManager.GetDB() == nil {
		return IntegrityReport{}, fmt.Errorf("database manager is not connected")
	}
	return VerifyAccountingIntegrity(s.dbManager.GetDB())
}
