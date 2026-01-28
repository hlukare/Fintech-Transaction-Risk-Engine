package repository

import (
	"context"
	"fraud-detection-engine/internal/domain"

	"github.com/jmoiron/sqlx"
)

type transactionRepository struct {
	db *sqlx.DB
}

func NewTransactionRepository(db *sqlx.DB) domain.TransactionRepository {
	return &transactionRepository{db: db}
}

func (r *transactionRepository) Create(ctx context.Context, txn *domain.Transaction) error {
	query := `INSERT INTO transactions 
	(id, account_id, sender_amount, currency, recipient_account, status, idempotency_key, device_info, payment_method, transaction_latitude, transaction_longitude, risk_score, decision, created_at)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)`
	_, err := r.db.ExecContext(ctx, query,
		txn.ID, txn.AccountID, txn.SenderAmount, txn.Currency, txn.RecipientAccount,
		txn.Status, txn.IdempotencyKey, txn.DeviceInfo, txn.PaymentMethod, txn.TransactionLatitude, txn.TransactionLongitude, txn.RiskScore, txn.Decision, txn.CreatedAt)
	return err
}

func (r *transactionRepository) GetByID(ctx context.Context, id string) (*domain.Transaction, error) {
	txn := &domain.Transaction{}
	query := `SELECT id, account_id, sender_amount, currency, recipient_account, status, idempotency_key, device_info, payment_method, transaction_latitude, transaction_longitude, risk_score, decision, created_at 
	FROM transactions WHERE id = $1`
	err := r.db.GetContext(ctx, txn, query, id)
	if err != nil {
		return nil, err
	}
	return txn, nil
}

func (r *transactionRepository) GetByIdempotencyKey(ctx context.Context, key string) (*domain.Transaction, error) {
	txn := &domain.Transaction{}
	query := `SELECT id, account_id, sender_amount, currency, recipient_account, status, idempotency_key, device_info, payment_method, transaction_latitude, transaction_longitude, risk_score, decision, created_at 
	FROM transactions WHERE idempotency_key = $1`
	err := r.db.GetContext(ctx, txn, query, key)
	if err != nil {
		return nil, err
	}
	return txn, nil
}

func (r *transactionRepository) GetByAccountID(ctx context.Context, accountID string, limit int) ([]*domain.Transaction, error) {
	var txns []*domain.Transaction
	query := `SELECT id, account_id, sender_amount, currency, recipient_account, status, idempotency_key, device_info, payment_method, transaction_latitude, transaction_longitude, risk_score, decision, created_at 
	FROM transactions WHERE account_id = $1 ORDER BY created_at DESC LIMIT $2`
	err := r.db.SelectContext(ctx, &txns, query, accountID, limit)
	if err != nil {
		return nil, err
	}
	return txns, nil
}

func (r *transactionRepository) UpdateStatus(ctx context.Context, txnID string, status domain.TransactionStatus) error {
	query := `UPDATE transactions SET status=$1 WHERE id=$2`
	_, err := r.db.ExecContext(ctx, query, string(status), txnID)
	return err
}

func (r *transactionRepository) UpdateRiskScore(ctx context.Context, txnID string, riskScore int, decision string) error {
	query := `UPDATE transactions SET risk_score=$1, decision=$2 WHERE id=$3`
	_, err := r.db.ExecContext(ctx, query, riskScore, decision, txnID)
	return err
}

func (r *transactionRepository) GetRecentTransactions(ctx context.Context, accountID string, minutes int) ([]*domain.Transaction, error) {
	var txns []*domain.Transaction
	query := `SELECT id, account_id, sender_amount, currency, recipient_account, status, idempotency_key, device_info, payment_method, transaction_latitude, transaction_longitude, risk_score, decision, created_at 
	FROM transactions WHERE account_id = $1 AND created_at > EXTRACT(EPOCH FROM NOW())::bigint - ($2 * 60) 
	ORDER BY created_at DESC`
	err := r.db.SelectContext(ctx, &txns, query, accountID, minutes)
	if err != nil {
		return nil, err
	}
	return txns, nil
}

func (r *transactionRepository) GetAllUniqueAccountIDs(ctx context.Context) ([]string, error) {
	var accountIDs []string
	query := `SELECT DISTINCT account_id FROM transactions ORDER BY account_id`
	err := r.db.SelectContext(ctx, &accountIDs, query)
	if err != nil {
		return nil, err
	}
	return accountIDs, nil
}

func (r *transactionRepository) GetAll(ctx context.Context) ([]*domain.Transaction, error) {
	var txns []*domain.Transaction
	query := `SELECT id, account_id, sender_amount, currency, recipient_account, 
		status, idempotency_key, device_info, payment_method, transaction_latitude, 
		transaction_longitude, risk_score, decision, created_at 
		FROM transactions
		ORDER BY created_at DESC`
	err := r.db.SelectContext(ctx, &txns, query)
	if err != nil {
		return nil, err
	}
	return txns, nil
}

func (r *transactionRepository) GetAllByUserID(ctx context.Context, userID string) ([]*domain.Transaction, error) {
	var txns []*domain.Transaction
	query := `SELECT t.id, t.account_id, t.sender_amount, t.currency, t.recipient_account, 
		t.status, t.idempotency_key, t.device_info, t.payment_method, t.transaction_latitude, 
		t.transaction_longitude, t.risk_score, t.decision, t.created_at 
		FROM transactions t
		JOIN accounts a ON t.account_id = a.id
		WHERE a.user_id = $1
		ORDER BY t.created_at DESC`
	err := r.db.SelectContext(ctx, &txns, query, userID)
	if err != nil {
		return nil, err
	}
	return txns, nil
}
