package domain

import (
	"context"
)

// Repository Interfaces

type UserRepository interface {
	Create(ctx context.Context, user *User) error
	GetByID(ctx context.Context, id string) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
	GetAll(ctx context.Context) ([]*User, error)
	Update(ctx context.Context, user *User) error
	Delete(ctx context.Context, id string) error
}

type AccountRepository interface {
	Create(ctx context.Context, account *Account) error
	GetByID(ctx context.Context, id string) (*Account, error)
	GetByAccountNo(ctx context.Context, accountNo string) (*Account, error)
	GetByUserID(ctx context.Context, userID string) ([]*Account, error)
	Update(ctx context.Context, account *Account) error
	UpdateBalance(ctx context.Context, accountID string, newBalance int64) error
}

type TransactionRepository interface {
	Create(ctx context.Context, txn *Transaction) error
	GetByID(ctx context.Context, id string) (*Transaction, error)
	GetByIdempotencyKey(ctx context.Context, key string) (*Transaction, error)
	GetByAccountID(ctx context.Context, accountID string, limit int) ([]*Transaction, error)
	GetAll(ctx context.Context) ([]*Transaction, error)
	GetAllByUserID(ctx context.Context, userID string) ([]*Transaction, error)
	UpdateStatus(ctx context.Context, txnID string, status TransactionStatus) error
	UpdateRiskScore(ctx context.Context, txnID string, riskScore int, decision string) error
	GetRecentTransactions(ctx context.Context, accountID string, minutes int) ([]*Transaction, error)
	GetAllUniqueAccountIDs(ctx context.Context) ([]string, error)
}

type RuleBreakdownRepository interface {
	Create(ctx context.Context, breakdown *RuleBreakdown) error
	CreateBatch(ctx context.Context, breakdowns []*RuleBreakdown) error
	GetByTransactionID(ctx context.Context, transactionID string) ([]*RuleBreakdown, error)
}

type TransactionEventRepository interface {
	Create(ctx context.Context, event *TransactionEvent) error
	GetByTransactionID(ctx context.Context, txnID string) ([]*TransactionEvent, error)
}

type DeviceFingerprintRepository interface {
	Create(ctx context.Context, device *DeviceFingerprint) error
	GetByUserID(ctx context.Context, userID string) ([]*DeviceFingerprint, error)
	GetByFingerprintHash(ctx context.Context, hash string) (*DeviceFingerprint, error)
	UpdateLastUsed(ctx context.Context, id string) error
	MarkAsKnown(ctx context.Context, id string) error
}

type AccountRequestRepository interface {
	Create(ctx context.Context, request *AccountRequest) error
	GetByID(ctx context.Context, id string) (*AccountRequest, error)
	GetByUserID(ctx context.Context, userID string) ([]*AccountRequest, error)
	GetPending(ctx context.Context) ([]*AccountRequest, error)
	UpdateStatus(ctx context.Context, id string, status string, reviewedBy string, rejectionReason *string) error
	Delete(ctx context.Context, id string) error
}

// Service Interfaces

type Rule interface {
	Evaluate(ctx context.Context, txn *Transaction, userContext *UserContext) (*RuleResult, error)
}

type RiskEngine interface {
	EvaluateTransaction(ctx context.Context, txn *Transaction, userContext *UserContext) (int, []RuleResult, string)
	AddRule(rule Rule)
}

// Service Context Types

type UserContext struct {
	RecentTransactions []*Transaction
	KnownDevices       []*DeviceFingerprint
	Account            *Account
	User               *User
}
