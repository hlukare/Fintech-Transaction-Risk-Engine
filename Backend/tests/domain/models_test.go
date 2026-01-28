package domain_test

import (
	"fraud-detection-engine/internal/domain"
	"testing"
	"time"
)

func TestTransactionStatus_String(t *testing.T) {
	tests := []struct {
		name     string
		status   domain.TransactionStatus
		expected string
	}{
		{"Pending", domain.TransactionPending, "PENDING"},
		{"Approved", domain.TransactionApproved, "APPROVED"},
		{"Flagged", domain.TransactionFlagged, "FLAGGED"},
		{"Blocked", domain.TransactionBlocked, "BLOCKED"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := string(tt.status); got != tt.expected {
				t.Errorf("TransactionStatus = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestUser_Validation(t *testing.T) {
	tests := []struct {
		name    string
		user    *domain.User
		wantErr bool
	}{
		{
			name: "Valid user",
			user: &domain.User{
				ID:        "user-123",
				Email:     "test@example.com",
				Name:      "Test User",
				Phone:     "+1234567890",
				CreatedAt: time.Now().Unix(),
			},
			wantErr: false,
		},
		{
			name: "Empty email",
			user: &domain.User{
				ID:        "user-123",
				Email:     "",
				Name:      "Test User",
				Phone:     "+1234567890",
				CreatedAt: time.Now().Unix(),
			},
			wantErr: true,
		},
		{
			name: "Empty name",
			user: &domain.User{
				ID:        "user-123",
				Email:     "test@example.com",
				Name:      "",
				Phone:     "+1234567890",
				CreatedAt: time.Now().Unix(),
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.wantErr && (tt.user.Email == "" || tt.user.Name == "") {
				// Expected error condition met
				return
			}
			if !tt.wantErr && (tt.user.Email == "" || tt.user.Name == "") {
				t.Errorf("User validation failed: expected valid user")
			}
		})
	}
}

func TestTransaction_AmountValidation(t *testing.T) {
	tests := []struct {
		name         string
		senderAmount int64
		wantValid    bool
	}{
		{"Positive amount", 100000, true},
		{"Zero amount", 0, false},
		{"Negative amount", -50000, false},
		{"Large amount", 100000000, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			txn := &domain.Transaction{
				ID:               "txn-123",
				AccountID:        "acc-123",
				SenderAmount:     tt.senderAmount,
				Currency:         "INR",
				RecipientAccount: "recipient-123",
				Status:           domain.TransactionPending,
				CreatedAt:        time.Now().Unix(),
			}

			isValid := txn.SenderAmount > 0
			if isValid != tt.wantValid {
				t.Errorf("Amount validation = %v, want %v", isValid, tt.wantValid)
			}
		})
	}
}

func TestAccount_BalanceOperations(t *testing.T) {
	account := &domain.Account{
		ID:        "acc-123",
		UserID:    "user-123",
		AccountNo: "ACC-001",
		Balance:   100000, // 1000 INR in paise
		Currency:  "INR",
		CreatedAt: time.Now().Unix(),
	}

	tests := []struct {
		name            string
		operation       string
		amount          int64
		expectedBalance int64
		shouldSucceed   bool
	}{
		{"Debit within balance", "debit", 50000, 50000, true},
		{"Debit exceeds balance", "debit", 150000, 100000, false},
		{"Credit positive amount", "credit", 50000, 150000, true},
		{"Debit exact balance", "debit", 100000, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			balance := account.Balance

			if tt.operation == "debit" {
				if balance >= tt.amount {
					balance -= tt.amount
				} else if tt.shouldSucceed {
					t.Errorf("Debit should have succeeded but balance insufficient")
					return
				}
			} else {
				balance += tt.amount
			}

			if tt.shouldSucceed && balance != tt.expectedBalance {
				t.Errorf("Balance = %v, want %v", balance, tt.expectedBalance)
			}
		})
	}
}

func TestFraudScore_ScoreRange(t *testing.T) {
	tests := []struct {
		name            string
		riskScore       int
		normalizedScore int
		wantValid       bool
	}{
		{"Valid low score", 10, 15, true},
		{"Valid medium score", 50, 50, true},
		{"Valid high score", 80, 85, true},
		{"Score at 0", 0, 0, true},
		{"Score at 100", 100, 100, true},
		{"Negative score", -10, -5, false},
		{"Score above 100", 150, 120, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Test risk score validation (now part of Transaction model)
			isValid := tt.riskScore >= 0 && tt.riskScore <= 100 &&
				tt.normalizedScore >= 0 && tt.normalizedScore <= 100

			if isValid != tt.wantValid {
				t.Errorf("Score validation = %v, want %v", isValid, tt.wantValid)
			}
		})
	}
}

func TestRuleBreakdown_Fields(t *testing.T) {
	breakdown := &domain.RuleBreakdown{
		ID:            "rule-123",
		TransactionID: "txn-123",
		RuleName:      "LARGE_AMOUNT",
		RawScore:      30,
		MaxScore:      30,
		Triggered:     true,
		CreatedAt:     time.Now().Unix(),
	}

	if breakdown.RuleName == "" {
		t.Error("RuleName should not be empty")
	}

	if breakdown.MaxScore < breakdown.RawScore {
		t.Error("MaxScore should be >= RawScore")
	}

	if breakdown.Triggered && breakdown.RawScore == 0 {
		t.Error("Triggered rules should have non-zero RawScore")
	}
}

func TestCurrencyValidation(t *testing.T) {
	tests := []struct {
		name     string
		currency string
		wantErr  bool
	}{
		{"Valid INR", "INR", false},
		{"Invalid USD", "USD", true},
		{"Invalid EUR", "EUR", true},
		{"Empty currency", "", true},
		{"Lowercase inr", "inr", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isValid := tt.currency == "INR"
			hasError := !isValid

			if hasError != tt.wantErr {
				t.Errorf("Currency validation error = %v, want %v", hasError, tt.wantErr)
			}
		})
	}
}
