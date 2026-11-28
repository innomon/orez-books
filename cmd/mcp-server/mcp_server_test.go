package main

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"orez-books/pkg/config"
	"orez-books/pkg/database"
	"orez-books/pkg/replication"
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

func TestMCPTools_EndToEndAndCoverage(t *testing.T) {
	srv, dbManager := setupTestMCPServer(t)
	db := dbManager.GetDB()
	now := time.Now().Format("2006-01-02 15:04:05")
	ctx := context.Background()

	// Seed root group accounts
	for _, acc := range []map[string]interface{}{
		{"name": "Assets", "rootType": "Asset", "accountType": "", "isGroup": 1, "lft": 1, "rgt": 10, "created": now, "modified": now, "createdBy": "test", "modifiedBy": "test"},
		{"name": "Income", "rootType": "Income", "accountType": "", "isGroup": 1, "lft": 11, "rgt": 20, "created": now, "modified": now, "createdBy": "test", "modifiedBy": "test"},
		{"name": "Expenses", "rootType": "Expense", "accountType": "", "isGroup": 1, "lft": 21, "rgt": 30, "created": now, "modified": now, "createdBy": "test", "modifiedBy": "test"},
	} {
		db.Table("Account").Create(acc)
	}

	// 1. createAccount & updateAccount & listAccounts
	for _, a := range []CreateAccountArgs{
		{Name: "Bank", RootType: "Asset", AccountType: "Bank", ParentAccount: "Assets"},
		{Name: "Debtors", RootType: "Asset", AccountType: "Receivable", ParentAccount: "Assets"},
		{Name: "Sales", RootType: "Income", AccountType: "Income Account", ParentAccount: "Income"},
		{Name: "COGS", RootType: "Expense", AccountType: "Expense Account", ParentAccount: "Expenses"},
	} {
		res, _, err := srv.createAccount(ctx, nil, a)
		if err != nil || res.IsError {
			t.Fatalf("createAccount %s failed: err=%v res=%+v", a.Name, err, res)
		}
	}
	resUpdAcc, _, err := srv.updateAccount(ctx, nil, UpdateAccountArgs{
		Name:    "Bank",
		Updates: map[string]interface{}{"accountType": "Cash"},
	})
	if err != nil || resUpdAcc.IsError {
		t.Fatalf("updateAccount failed: err=%v res=%+v", err, resUpdAcc)
	}
	_, accList, err := srv.listAccounts(ctx, nil, ListAccountsArgs{RootType: "Asset"})
	if err != nil || len(accList.Accounts) < 3 {
		t.Fatalf("listAccounts unexpected: err=%v count=%d", err, len(accList.Accounts))
	}

	// 2. createParty & listParties
	resParty, outParty, err := srv.createParty(ctx, nil, CreatePartyArgs{
		Name: "Beta LLC", Role: "Customer", Email: "beta@example.com", Phone: "555-0100",
	})
	if err != nil || resParty.IsError || !outParty.Success {
		t.Fatalf("createParty failed: err=%v res=%+v", err, resParty)
	}
	_, parties, err := srv.listParties(ctx, nil, ListPartiesArgs{Type: "Customer", Limit: 10})
	if err != nil || parties.Count != 1 {
		t.Fatalf("listParties unexpected: err=%v count=%d", err, parties.Count)
	}

	// 3. createItem
	resItem, outItem, err := srv.createItem(ctx, nil, CreateItemArgs{
		Name: "Consulting", ItemType: "Service", Rate: 150, IncomeAccount: "Sales", ExpenseAccount: "COGS",
	})
	if err != nil || resItem.IsError || !outItem.Success {
		t.Fatalf("createItem failed: err=%v res=%+v", err, resItem)
	}

	// 4. createInvoice, listInvoices, getInvoiceDetails
	resInv, outInv, err := srv.createInvoice(ctx, nil, CreateInvoiceArgs{
		Type: "Sales", Party: "Beta LLC", Date: "2026-11-27", Account: "Debtors",
		Items: []InvoiceItemInput{{Item: "Consulting", Quantity: 2}},
	})
	if err != nil || resInv.IsError || !outInv.Success {
		t.Fatalf("createInvoice failed: err=%v res=%+v", err, resInv)
	}
	_, invList, err := srv.listInvoices(ctx, nil, ListInvoicesArgs{Type: "Sales", Limit: 10})
	if err != nil || invList.Count != 1 {
		t.Fatalf("listInvoices unexpected: err=%v count=%d", err, invList.Count)
	}
	_, invDet, err := srv.getInvoiceDetails(ctx, nil, GetInvoiceDetailsArgs{Name: outInv.Name})
	if err != nil || invDet.Invoice["name"] != outInv.Name {
		t.Fatalf("getInvoiceDetails failed: err=%v inv=%+v", err, invDet.Invoice)
	}

	// 5. createJournalEntry (balanced)
	resJV, _, err := srv.createJournalEntry(ctx, nil, CreateJournalEntryArgs{
		EntryType: "Journal Entry",
		Date:      "2026-11-27",
		Accounts: []JournalAccountInput{
			{Account: "Bank", Debit: 300},
			{Account: "Sales", Credit: 300},
		},
		Remark: "Direct deposit",
	})
	if err != nil || resJV.IsError {
		t.Fatalf("createJournalEntry failed: err=%v res=%+v", err, resJV)
	}

	// 6. Pay the invoice so AccountingLedgerEntry rows exist, then check reporting tools
	resPay, _, err := srv.createPayment(ctx, nil, CreatePaymentArgs{
		InvoiceID: outInv.Name,
		Amount:    100.0,
		Date:      "2026-11-27",
		Account:   "Bank",
	})
	if err != nil || resPay.IsError {
		t.Fatalf("createPayment in e2e failed: err=%v res=%+v", err, resPay)
	}
	if _, bal, err := srv.getAccountBalances(ctx, nil, GetAccountBalancesArgs{AccountType: "Cash"}); err != nil || len(bal.Balances) == 0 {
		t.Fatalf("getAccountBalances failed: err=%v bal=%+v", err, bal)
	}
	if _, pnl, err := srv.getPnL(ctx, nil, GetPnLArgs{StartDate: "2026-01-01", EndDate: "2026-12-31"}); err != nil {
		t.Fatalf("getPnL failed: err=%v", err)
	} else if pnl.NetProfit != pnl.TotalIncome-pnl.TotalExpense {
		t.Fatalf("unexpected PnL net profit: %+v", pnl)
	}
	if _, bs, err := srv.getBalanceSheet(ctx, nil, GetBalanceSheetArgs{AsOfDate: "2026-12-31"}); err != nil || bs.Items == nil {
		t.Fatalf("getBalanceSheet failed: err=%v", err)
	}

	// 7. Error-path coverage for read/update tools
	if res, _, _ := srv.getInvoiceDetails(ctx, nil, GetInvoiceDetailsArgs{Name: "NOPE"}); !res.IsError {
		t.Fatalf("expected error for missing invoice details")
	}
	if res, _, _ := srv.createAccount(ctx, nil, CreateAccountArgs{Name: "BadAcc", RootType: "Asset", ParentAccount: "MissingParent"}); !res.IsError {
		t.Fatalf("expected error for missing parent account")
	}
	if res, _, _ := srv.updateAccount(ctx, nil, UpdateAccountArgs{Name: "Bank", Updates: map[string]interface{}{"parent_account": "MissingParent"}}); !res.IsError {
		t.Fatalf("expected error for invalid parent_account in updateAccount")
	}
	if _, allParties, err := srv.listParties(ctx, nil, ListPartiesArgs{}); err != nil || allParties.Count == 0 {
		t.Fatalf("listParties all failed: err=%v count=%d", err, allParties.Count)
	}

	// 8. Purchase invoice + payment flow
	if _, _, err := srv.createAccount(ctx, nil, CreateAccountArgs{Name: "Creditors", RootType: "Liability", AccountType: "Payable"}); err != nil {
		t.Fatalf("createAccount Creditors failed: %v", err)
	}
	resPI, outPI, err := srv.createInvoice(ctx, nil, CreateInvoiceArgs{
		Type: "Purchase", Party: "Beta LLC", Date: "2026-11-27", Account: "Creditors",
		Items: []InvoiceItemInput{{Item: "Consulting", Quantity: 1, Rate: 50}},
	})
	if err != nil || resPI.IsError || !outPI.Success {
		t.Fatalf("createInvoice Purchase failed: err=%v res=%+v", err, resPI)
	}
	if _, piList, err := srv.listInvoices(ctx, nil, ListInvoicesArgs{Type: "Purchase", Limit: 5}); err != nil || piList.Count != 1 {
		t.Fatalf("listInvoices Purchase failed: err=%v count=%d", err, piList.Count)
	}
	if _, piDet, err := srv.getInvoiceDetails(ctx, nil, GetInvoiceDetailsArgs{Name: outPI.Name}); err != nil || piDet.Invoice["name"] != outPI.Name {
		t.Fatalf("getInvoiceDetails Purchase failed: err=%v", err)
	}
	if resPayPI, _, err := srv.createPayment(ctx, nil, CreatePaymentArgs{InvoiceID: outPI.Name, Amount: 50, Date: "2026-11-27", Account: "Bank"}); err != nil || resPayPI.IsError {
		t.Fatalf("createPayment Purchase failed: err=%v res=%+v", err, resPayPI)
	}
}

func TestMCP_ReplicationSync_Red(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	srvA, mgrA := setupTestMCPServer(t)
	_, mgrB := setupTestMCPServer(t)

	svcA := replication.NewService(mgrA, replication.Options{
		Config: config.ReplicationConfig{
			Enabled:       true,
			NodeID:        "mcp-node-a",
			SwarmTopic:    "orez-books-mcp-repl-test",
			CrossLANMode:  "none",
			CDCIntervalMs: 40,
		},
	})
	if err := svcA.Start(ctx); err != nil {
		t.Fatalf("svcA.Start failed: %v", err)
	}
	defer svcA.Stop()

	svcB := replication.NewService(mgrB, replication.Options{
		Config: config.ReplicationConfig{
			Enabled:       true,
			NodeID:        "mcp-node-b",
			SwarmTopic:    "orez-books-mcp-repl-test",
			CrossLANMode:  "none",
			CDCIntervalMs: 40,
		},
	})
	if err := svcB.Start(ctx); err != nil {
		t.Fatalf("svcB.Start failed: %v", err)
	}
	defer svcB.Stop()

	if err := svcB.ConnectEndpoint(svcA.LocalEndpoint()); err != nil {
		t.Fatalf("ConnectEndpoint failed: %v", err)
	}

	srvA.SetReplicationService(svcA)

	res, out, err := srvA.createParty(ctx, nil, CreatePartyArgs{
		Name: "MCP Replicated Co",
		Role: "Customer",
	})
	if err != nil || res.IsError || !out.Success {
		t.Fatalf("createParty failed: err=%v res=%+v", err, res)
	}

	deadline := time.Now().Add(10 * time.Second)
	var count int64
	for time.Now().Before(deadline) {
		mgrB.GetDB().Table("Party").Where("name = ?", "MCP Replicated Co").Count(&count)
		if count == 1 {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if count != 1 {
		t.Fatalf("expected MCP write 'MCP Replicated Co' to replicate to Node B, got count=%d", count)
	}
}
