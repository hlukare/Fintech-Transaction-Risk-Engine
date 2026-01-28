package repository

import (
	"context"
	"fraud-detection-engine/internal/domain"
	"github.com/jmoiron/sqlx"
)

type transactionEventRepository struct {
	db *sqlx.DB
}

func NewTransactionEventRepository(db *sqlx.DB) domain.TransactionEventRepository {
	return &transactionEventRepository{db: db}
}

func (r *transactionEventRepository) Create(ctx context.Context, event *domain.TransactionEvent) error {
	query := `INSERT INTO transaction_events 
	(id, transaction_id, event_type, old_status, new_status, created_at)
	VALUES ($1, $2, $3, $4, $5, $6)`
	_, err := r.db.ExecContext(ctx, query,
		event.ID, event.TransactionID, event.EventType, event.OldStatus, event.NewStatus, event.CreatedAt)
	return err
}

func (r *transactionEventRepository) GetByTransactionID(ctx context.Context, txnID string) ([]*domain.TransactionEvent, error) {
	var events []*domain.TransactionEvent
	query := `SELECT id, transaction_id, event_type, old_status, new_status, created_at 
	FROM transaction_events WHERE transaction_id = $1 ORDER BY created_at DESC`
	err := r.db.SelectContext(ctx, &events, query, txnID)
	if err != nil {
		return nil, err
	}
	return events, nil
}
