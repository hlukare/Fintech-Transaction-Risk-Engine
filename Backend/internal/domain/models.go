package domain

import (
	"time"
)

// User represents a user in the system
type User struct {
	ID                    string   `db:"id" json:"id"`
	Email                 string   `db:"email" json:"email"`
	Name                  string   `db:"name" json:"name"`
	Phone                 string   `db:"phone" json:"phone"`
	Role                  string   `db:"role" json:"role"`       // "admin" or "user"
	PasswordHash          string   `db:"password_hash" json:"-"` // Never expose in JSON
	DeviceInfo            string   `db:"device_info" json:"device_info,omitempty"`
	RegistrationLatitude  *float64 `db:"registration_latitude" json:"registration_latitude,omitempty"`
	RegistrationLongitude *float64 `db:"registration_longitude" json:"registration_longitude,omitempty"`
	CreatedAt             int64    `db:"created_at" json:"created_at"` // Unix epoch timestamp
}

// Account represents a user's financial account (INR only)
type Account struct {
	ID               string `db:"id" json:"id"`
	UserID           string `db:"user_id" json:"user_id"`
	AccountNo        string `db:"account_no" json:"account_no"`
	AccountType      string `db:"account_type" json:"account_type"` // SAVINGS, CURRENT, SALARY
	Balance          int64  `db:"balance" json:"balance"`           // Amount in INR
	Currency         string `db:"currency" json:"currency"`         // Always "INR"
	AggAmount        int64  `db:"agg_amount" json:"agg_amount"`     // Average transaction amount
	TransactionCount int    `db:"transaction_count" json:"transaction_count"`
	LastUpdated      *int64 `db:"last_updated" json:"last_updated,omitempty"`
	CreatedAt        int64  `db:"created_at" json:"created_at"` // Unix epoch timestamp
}

type TransactionStatus string

const (
	TransactionPending      TransactionStatus = "PENDING"
	TransactionApproved     TransactionStatus = "APPROVED"
	TransactionFlagged      TransactionStatus = "FLAGGED"
	TransactionBlocked      TransactionStatus = "BLOCKED"
	TransactionManualReview TransactionStatus = "MANUAL_REVIEW"
	TransactionRejected     TransactionStatus = "REJECTED"
	TransactionVerified     TransactionStatus = "VERIFIED"
)

// Transaction represents a financial transaction (INR only)
type Transaction struct {
	ID                   string            `db:"id" json:"id"`
	AccountID            string            `db:"account_id" json:"account_id"`
	SenderAmount         int64             `db:"sender_amount" json:"sender_amount"` // Amount in INR
	Currency             string            `db:"currency" json:"currency"`           // Always "INR"
	RecipientAccount     string            `db:"recipient_account" json:"recipient_account"`
	Status               TransactionStatus `db:"status" json:"status"`
	IdempotencyKey       string            `db:"idempotency_key" json:"idempotency_key"`
	Note                 string            `db:"note" json:"note,omitempty"`
	DeviceInfo           string            `db:"device_info" json:"device_info,omitempty"`
	PaymentMethod        string            `db:"payment_method" json:"payment_method,omitempty"`
	TransactionLatitude  *float64          `db:"transaction_latitude" json:"transaction_latitude,omitempty"`
	TransactionLongitude *float64          `db:"transaction_longitude" json:"transaction_longitude,omitempty"`
	RiskScore            *int              `db:"risk_score" json:"risk_score,omitempty"` // Merged from fraud_scores
	Decision             *string           `db:"decision" json:"decision,omitempty"`     // Merged from fraud_scores
	CreatedAt            int64             `db:"created_at" json:"created_at"`           // Unix epoch timestamp
}

// RuleBreakdown stores individual rule evaluation results (now references transaction directly)
type RuleBreakdown struct {
	ID            string `db:"id" json:"id"`
	TransactionID string `db:"transaction_id" json:"transaction_id"` // Changed from fraud_score_id
	RuleName      string `db:"rule_name" json:"rule_name"`
	RawScore      int64  `db:"raw_score" json:"raw_score"`
	MaxScore      int64  `db:"max_score" json:"max_score"`
	Triggered     bool   `db:"triggered" json:"triggered"`
	CreatedAt     int64  `db:"created_at" json:"created_at"` // Unix epoch timestamp
}

// TransactionEvent tracks status changes
type TransactionEvent struct {
	ID            string  `db:"id" json:"id"`
	TransactionID string  `db:"transaction_id" json:"transaction_id"`
	EventType     string  `db:"event_type" json:"event_type"`
	OldStatus     *string `db:"old_status" json:"old_status"` // Nullable
	NewStatus     string  `db:"new_status" json:"new_status"`
	CreatedAt     int64   `db:"created_at" json:"created_at"` // Unix epoch timestamp
}

// DeviceFingerprint tracks user devices
type DeviceFingerprint struct {
	ID              string    `db:"id" json:"id"`
	UserID          string    `db:"user_id" json:"user_id"`
	FingerprintHash string    `db:"fingerprint_hash" json:"fingerprint_hash"`
	LastSeenAt      time.Time `db:"last_seen_at" json:"last_seen_at"` // Still uses TIMESTAMP
	CreatedAt       int64     `db:"created_at" json:"created_at"`     // Unix epoch timestamp
}

// AccountRequest represents a user's request to create an additional account
type AccountRequest struct {
	ID                 string  `db:"id" json:"id"`
	UserID             string  `db:"user_id" json:"user_id"`
	RequestedAccountNo string  `db:"requested_account_no" json:"requested_account_no"`
	AccountType        string  `db:"account_type" json:"account_type"` // SAVINGS, CURRENT, SALARY
	InitialBalance     int64   `db:"initial_balance" json:"initial_balance"`
	Currency           string  `db:"currency" json:"currency"`
	Status             string  `db:"status" json:"status"` // pending, approved, rejected
	RequestedAt        int64   `db:"requested_at" json:"requested_at"`
	ReviewedAt         *int64  `db:"reviewed_at" json:"reviewed_at,omitempty"`
	ReviewedBy         *string `db:"reviewed_by" json:"reviewed_by,omitempty"`
	RejectionReason    *string `db:"rejection_reason" json:"rejection_reason,omitempty"`
}

// RuleResult represents the result of a single rule evaluation
type RuleResult struct {
	RuleName  string
	Score     int64
	MaxScore  int
	Triggered bool
	Reason    string
}
