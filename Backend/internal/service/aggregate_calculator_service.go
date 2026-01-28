package service

import (
	"context"
	"database/sql"
	"fraud-detection-engine/internal/domain"
	"time"

	"go.uber.org/zap"
)

// AggregateCalculatorService runs a background job to calculate transaction aggregates
type AggregateCalculatorService struct {
	txnRepo     domain.TransactionRepository
	accountRepo domain.AccountRepository
	logger      *zap.Logger
	ticker      *time.Ticker
	stopChan    chan struct{}
}

func NewAggregateCalculatorService(
	txnRepo domain.TransactionRepository,
	accountRepo domain.AccountRepository,
	logger *zap.Logger,
) *AggregateCalculatorService {
	return &AggregateCalculatorService{
		txnRepo:     txnRepo,
		accountRepo: accountRepo,
		logger:      logger,
		stopChan:    make(chan struct{}),
	}
}

// Start begins the background job that runs every specified interval
func (s *AggregateCalculatorService) Start(ctx context.Context, interval time.Duration) {
	s.logger.Info("Starting aggregate calculator background job",
		zap.Duration("interval", interval))

	// Run immediately on start
	if err := s.calculateAllAggregates(ctx); err != nil {
		s.logger.Error("Initial aggregate calculation failed", zap.Error(err))
	}

	// Then run periodically
	s.ticker = time.NewTicker(interval)

	go func() {
		for {
			select {
			case <-s.ticker.C:
				s.logger.Info("Running scheduled aggregate calculation")
				if err := s.calculateAllAggregates(ctx); err != nil {
					s.logger.Error("Scheduled aggregate calculation failed", zap.Error(err))
				}
			case <-s.stopChan:
				s.logger.Info("Stopping aggregate calculator background job")
				return
			}
		}
	}()
}

// Stop gracefully stops the background job
func (s *AggregateCalculatorService) Stop() {
	if s.ticker != nil {
		s.ticker.Stop()
	}
	close(s.stopChan)
	s.logger.Info("Aggregate calculator background job stopped")
}

// calculateAllAggregates calculates and updates aggregates for all accounts
func (s *AggregateCalculatorService) calculateAllAggregates(ctx context.Context) error {
	startTime := time.Now()

	// Get all accounts (we need to calculate for each account)
	// Since we don't have a GetAll method, we'll use a different approach
	// We'll query the database directly for unique account IDs from transactions

	accounts, err := s.getAllAccountsWithTransactions(ctx)
	if err != nil {
		s.logger.Error("Failed to get accounts", zap.Error(err))
		return err
	}

	successCount := 0
	failureCount := 0

	for _, accountID := range accounts {
		if err := s.calculateAggregateForAccount(ctx, accountID); err != nil {
			s.logger.Error("Failed to calculate aggregate for account",
				zap.String("account_id", accountID),
				zap.Error(err))
			failureCount++
		} else {
			successCount++
		}
	}

	duration := time.Since(startTime)
	s.logger.Info("Aggregate calculation completed",
		zap.Int("success_count", successCount),
		zap.Int("failure_count", failureCount),
		zap.Duration("duration", duration))

	return nil
}

// getAllAccountsWithTransactions gets all unique account IDs that have transactions
func (s *AggregateCalculatorService) getAllAccountsWithTransactions(ctx context.Context) ([]string, error) {
	accountIDs, err := s.txnRepo.GetAllUniqueAccountIDs(ctx)
	if err != nil {
		s.logger.Error("Failed to get unique account IDs", zap.Error(err))
		return nil, err
	}

	s.logger.Debug("Found accounts with transactions", zap.Int("count", len(accountIDs)))
	return accountIDs, nil
}

// calculateAggregateForAccount calculates the average transaction amount for a specific account
func (s *AggregateCalculatorService) calculateAggregateForAccount(ctx context.Context, accountID string) error {
	// Get all transactions for this account (we'll use a high limit)
	const maxTransactions = 10000 // Get up to 10,000 recent transactions
	transactions, err := s.txnRepo.GetByAccountID(ctx, accountID, maxTransactions)
	if err != nil {
		// If no transactions found, skip
		if err == sql.ErrNoRows {
			s.logger.Debug("No transactions found for account", zap.String("account_id", accountID))
			return nil
		}
		return err
	}

	if len(transactions) == 0 {
		s.logger.Debug("No transactions to aggregate for account", zap.String("account_id", accountID))
		return nil
	}

	// Calculate total amount and count
	var totalAmount int64 = 0
	count := len(transactions)

	for _, txn := range transactions {
		totalAmount += txn.SenderAmount
	}

	// Calculate average
	avgAmount := totalAmount / int64(count)

	// Fetch account to update
	account, err := s.accountRepo.GetByID(ctx, accountID)
	if err != nil {
		return err
	}

	// Update account with aggregate fields
	account.AggAmount = avgAmount
	account.TransactionCount = count
	lastUpdated := time.Now().Unix()
	account.LastUpdated = &lastUpdated

	if err := s.accountRepo.Update(ctx, account); err != nil {
		return err
	}

	s.logger.Debug("Updated aggregate for account",
		zap.String("account_id", accountID),
		zap.Int64("avg_amount", avgAmount),
		zap.Int("transaction_count", count))

	return nil
}

// CalculateForAccount manually triggers aggregate calculation for a specific account
// This can be called after a transaction is evaluated
func (s *AggregateCalculatorService) CalculateForAccount(ctx context.Context, accountID string) error {
	return s.calculateAggregateForAccount(ctx, accountID)
}
