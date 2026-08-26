package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"gobankcli/internal/provider"
	"gobankcli/internal/store"
)

const (
	providerName = "synthetic"
	accountID    = "acct-synthetic-checking"
	connectionID = "conn-synthetic-consent"
)

func main() {
	var dbPath string
	flag.StringVar(&dbPath, "db", "", "SQLite archive path")
	flag.Parse()
	if dbPath == "" {
		fmt.Fprintln(os.Stderr, "seed-gobankcli: --db is required")
		os.Exit(2)
	}
	if err := seed(context.Background(), dbPath); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func seed(ctx context.Context, dbPath string) error {
	s, err := store.Open(ctx, dbPath)
	if err != nil {
		return err
	}
	defer s.Close()

	if _, err := s.UpsertInstitution(ctx, provider.Institution{
		Provider:              providerName,
		ProviderInstitutionID: "SYNTHETIC-COMMUNITY",
		Name:                  "Synthetic Community Bank",
		Country:               "ZZ",
		BIC:                   "SYNTHETIC",
	}); err != nil {
		return err
	}
	now := time.Date(2026, 7, 31, 12, 0, 0, 0, time.UTC)
	if _, err := s.UpsertConnection(ctx, provider.Connection{
		ID:                   connectionID,
		Provider:             providerName,
		ProviderConnectionID: "synthetic-session-001",
		InstitutionID:        "SYNTHETIC-COMMUNITY",
		Status:               "ready",
		CreatedAt:            now.AddDate(0, -1, 0),
		UpdatedAt:            now,
	}); err != nil {
		return err
	}
	if _, err := s.UpsertAccount(ctx, provider.Account{
		ID:                 accountID,
		Provider:           providerName,
		ProviderAccountID:  "synthetic-account-001",
		ProviderResourceID: "synthetic-resource-001",
		InstitutionID:      "SYNTHETIC-COMMUNITY",
		ConnectionID:       connectionID,
		IBAN:               "SYNTHETIC-ACCOUNT-001",
		Name:               "Synthetic checking",
		Currency:           "EUR",
		OwnerName:          "Sample User",
	}); err != nil {
		return err
	}

	transactions := []provider.Transaction{
		{
			ID:                    "tx-synthetic-grocery",
			Provider:              providerName,
			ProviderTransactionID: "synthetic-tx-001",
			AccountID:             accountID,
			BookingDate:           time.Date(2026, 7, 10, 0, 0, 0, 0, time.UTC),
			Amount:                "-42.15",
			Currency:              "EUR",
			CounterpartyName:      "Example Grocer",
			Description:           "Synthetic groceries",
			Reference:             "SYNTH-GROCERY-001",
		},
		{
			ID:                    "tx-synthetic-salary",
			Provider:              providerName,
			ProviderTransactionID: "synthetic-tx-002",
			AccountID:             accountID,
			BookingDate:           time.Date(2026, 7, 12, 0, 0, 0, 0, time.UTC),
			Amount:                "2500.00",
			Currency:              "EUR",
			CounterpartyName:      "Example Employer",
			Description:           "Synthetic salary",
			Reference:             "SYNTH-SALARY-001",
		},
		{
			ID:                    "tx-synthetic-transit",
			Provider:              providerName,
			ProviderTransactionID: "synthetic-tx-003",
			AccountID:             accountID,
			BookingDate:           time.Date(2026, 7, 18, 0, 0, 0, 0, time.UTC),
			Amount:                "-18.90",
			Currency:              "EUR",
			CounterpartyName:      "Example Transit",
			Description:           "Synthetic transit pass",
			Reference:             "SYNTH-TRANSIT-001",
		},
	}
	for _, transaction := range transactions {
		if _, err := s.UpsertTransaction(ctx, transaction); err != nil {
			return err
		}
	}
	finished := now.Add(2 * time.Second)
	if _, err := s.InsertSyncRun(ctx, provider.SyncRun{
		ID:               "sync-synthetic-001",
		Provider:         providerName,
		ConnectionID:     connectionID,
		AccountID:        accountID,
		StartedAt:        now,
		FinishedAt:       &finished,
		Status:           "success",
		TransactionsNew:  3,
		TransactionsSeen: 3,
	}); err != nil {
		return err
	}

	return json.NewEncoder(os.Stdout).Encode(map[string]any{
		"fixture":      "synthetic-local-only-v1",
		"provider":     providerName,
		"account_id":   accountID,
		"transactions": len(transactions),
		"network":      "not used",
	})
}
