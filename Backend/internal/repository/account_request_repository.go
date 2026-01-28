package repository

import (
	"context"
	"fraud-detection-engine/internal/domain"

	"github.com/jmoiron/sqlx"
)

type accountRequestRepository struct {
	db *sqlx.DB
}

func NewAccountRequestRepository(db *sqlx.DB) domain.AccountRequestRepository {
	return &accountRequestRepository{db: db}
}

func (r *accountRequestRepository) Create(ctx context.Context, request *domain.AccountRequest) error {
	query := `
		INSERT INTO account_requests (id, user_id, requested_account_no, account_type, initial_balance, currency, status, requested_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err := r.db.ExecContext(ctx, query,
		request.ID,
		request.UserID,
		request.RequestedAccountNo,
		request.AccountType,
		request.InitialBalance,
		request.Currency,
		request.Status,
		request.RequestedAt,
	)
	return err
}

func (r *accountRequestRepository) GetByID(ctx context.Context, id string) (*domain.AccountRequest, error) {
	request := &domain.AccountRequest{}
	query := `
		SELECT id, user_id, requested_account_no, account_type, initial_balance, currency, status, 
		       requested_at, reviewed_at, reviewed_by, rejection_reason
		FROM account_requests
		WHERE id = $1
	`
	err := r.db.GetContext(ctx, request, query, id)
	if err != nil {
		return nil, err
	}
	return request, nil
}

func (r *accountRequestRepository) GetByUserID(ctx context.Context, userID string) ([]*domain.AccountRequest, error) {
	var requests []*domain.AccountRequest
	query := `
		SELECT id, user_id, requested_account_no, account_type, initial_balance, currency, status, 
		       requested_at, reviewed_at, reviewed_by, rejection_reason
		FROM account_requests
		WHERE user_id = $1
		ORDER BY requested_at DESC
	`
	err := r.db.SelectContext(ctx, &requests, query, userID)
	if err != nil {
		return nil, err
	}
	return requests, nil
}

func (r *accountRequestRepository) GetPending(ctx context.Context) ([]*domain.AccountRequest, error) {
	var requests []*domain.AccountRequest
	query := `
		SELECT id, user_id, requested_account_no, account_type, initial_balance, currency, status, 
		       requested_at, reviewed_at, reviewed_by, rejection_reason
		FROM account_requests
		WHERE status = 'pending'
		ORDER BY requested_at ASC
	`
	err := r.db.SelectContext(ctx, &requests, query)
	if err != nil {
		return nil, err
	}
	return requests, nil
}

func (r *accountRequestRepository) UpdateStatus(ctx context.Context, id string, status string, reviewedBy string, rejectionReason *string) error {
	query := `
		UPDATE account_requests
		SET status = $1, reviewed_at = $2, reviewed_by = $3, rejection_reason = $4
		WHERE id = $5
	`
	now := int64(0)
	if status != "pending" {
		now = 0 // Will be set by trigger or application
	}
	_, err := r.db.ExecContext(ctx, query, status, now, reviewedBy, rejectionReason, id)
	return err
}

func (r *accountRequestRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM account_requests WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}
