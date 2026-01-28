package repository

import (
	"context"
	"fraud-detection-engine/internal/domain"

	"github.com/jmoiron/sqlx"
)

type accountRepository struct {
	db *sqlx.DB
}

func NewAccountRepository(db *sqlx.DB) domain.AccountRepository {
	return &accountRepository{db: db}
}

func (r *accountRepository) Create(ctx context.Context, account *domain.Account) error {
	query := `INSERT INTO accounts (id, user_id, account_no, account_type, balance, currency, agg_amount, transaction_count, last_updated, created_at)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`
	_, err := r.db.ExecContext(ctx, query,
		account.ID, account.UserID, account.AccountNo, account.AccountType, account.Balance, account.Currency, account.AggAmount, account.TransactionCount, account.LastUpdated, account.CreatedAt)
	return err
}

func (r *accountRepository) GetByID(ctx context.Context, id string) (*domain.Account, error) {
	account := &domain.Account{}
	query := `SELECT id, user_id, account_no, account_type, balance, currency, agg_amount, transaction_count, last_updated, created_at 
	FROM accounts WHERE id = $1`
	err := r.db.GetContext(ctx, account, query, id)
	if err != nil {
		return nil, err
	}
	return account, nil
}

func (r *accountRepository) GetByAccountNo(ctx context.Context, accountNo string) (*domain.Account, error) {
	account := &domain.Account{}
	query := `SELECT id, user_id, account_no, account_type, balance, currency, agg_amount, transaction_count, last_updated, created_at 
	FROM accounts WHERE account_no = $1`
	err := r.db.GetContext(ctx, account, query, accountNo)
	if err != nil {
		return nil, err
	}
	return account, nil
}

func (r *accountRepository) GetByUserID(ctx context.Context, userID string) ([]*domain.Account, error) {
	var accounts []*domain.Account
	query := `SELECT id, user_id, account_no, account_type, balance, currency, agg_amount, transaction_count, last_updated, created_at 
	FROM accounts WHERE user_id = $1`
	err := r.db.SelectContext(ctx, &accounts, query, userID)
	if err != nil {
		return nil, err
	}
	return accounts, nil
}

func (r *accountRepository) Update(ctx context.Context, account *domain.Account) error {
	query := `UPDATE accounts SET user_id=$1, account_no=$2, account_type=$3, balance=$4, currency=$5, agg_amount=$6, transaction_count=$7, last_updated=$8 WHERE id=$9`
	_, err := r.db.ExecContext(ctx, query,
		account.UserID, account.AccountNo, account.AccountType, account.Balance, account.Currency, account.AggAmount, account.TransactionCount, account.LastUpdated, account.ID)
	return err
}

func (r *accountRepository) UpdateBalance(ctx context.Context, accountID string, newBalance int64) error {
	query := `UPDATE accounts SET balance=$1 WHERE id=$2`
	_, err := r.db.ExecContext(ctx, query, newBalance, accountID)
	return err
}
