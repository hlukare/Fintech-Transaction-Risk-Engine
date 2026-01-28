package repository

import (
	"context"
	"fraud-detection-engine/internal/domain"

	"github.com/jmoiron/sqlx"
)

type ruleBreakdownRepository struct {
	db *sqlx.DB
}

func NewRuleBreakdownRepository(db *sqlx.DB) domain.RuleBreakdownRepository {
	return &ruleBreakdownRepository{db: db}
}

func (r *ruleBreakdownRepository) Create(ctx context.Context, breakdown *domain.RuleBreakdown) error {
	query := `INSERT INTO rule_breakdown 
	(id, transaction_id, rule_name, raw_score, max_score, triggered, created_at)
	VALUES ($1, $2, $3, $4, $5, $6, $7)`
	_, err := r.db.ExecContext(ctx, query,
		breakdown.ID, breakdown.TransactionID, breakdown.RuleName,
		breakdown.RawScore, breakdown.MaxScore, breakdown.Triggered, breakdown.CreatedAt)
	return err
}

func (r *ruleBreakdownRepository) CreateBatch(ctx context.Context, breakdowns []*domain.RuleBreakdown) error {
	if len(breakdowns) == 0 {
		return nil
	}

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	query := `INSERT INTO rule_breakdown 
	(id, transaction_id, rule_name, raw_score, max_score, triggered, created_at)
	VALUES ($1, $2, $3, $4, $5, $6, $7)`

	for _, breakdown := range breakdowns {
		_, err := tx.ExecContext(ctx, query,
			breakdown.ID, breakdown.TransactionID, breakdown.RuleName,
			breakdown.RawScore, breakdown.MaxScore, breakdown.Triggered, breakdown.CreatedAt)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *ruleBreakdownRepository) GetByTransactionID(ctx context.Context, transactionID string) ([]*domain.RuleBreakdown, error) {
	var breakdowns []*domain.RuleBreakdown
	query := `SELECT id, transaction_id, rule_name, raw_score, max_score, triggered, created_at 
	FROM rule_breakdown WHERE transaction_id = $1 ORDER BY created_at ASC`
	err := r.db.SelectContext(ctx, &breakdowns, query, transactionID)
	if err != nil {
		return nil, err
	}
	return breakdowns, nil
}
