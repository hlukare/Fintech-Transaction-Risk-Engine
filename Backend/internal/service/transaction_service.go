package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"fraud-detection-engine/internal/domain"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type TransactionService struct {
	txnRepo           domain.TransactionRepository
	accountRepo       domain.AccountRepository
	userRepo          domain.UserRepository
	ruleBreakdownRepo domain.RuleBreakdownRepository
	eventRepo         domain.TransactionEventRepository
	deviceRepo        domain.DeviceFingerprintRepository
	emailService      *EmailService
	riskEngine        domain.RiskEngine
	aggregateCalc     *AggregateCalculatorService
	logger            *zap.Logger
	hmacSecret        string
	frontendBaseURL   string
}

func NewTransactionService(
	txnRepo domain.TransactionRepository,
	accountRepo domain.AccountRepository,
	userRepo domain.UserRepository,
	ruleBreakdownRepo domain.RuleBreakdownRepository,
	eventRepo domain.TransactionEventRepository,
	deviceRepo domain.DeviceFingerprintRepository,
	emailService *EmailService,
	riskEngine domain.RiskEngine,
	aggregateCalc *AggregateCalculatorService,
	logger *zap.Logger,
	hmacSecret string,
	frontendBaseURL string,
) *TransactionService {
	return &TransactionService{
		txnRepo:           txnRepo,
		accountRepo:       accountRepo,
		userRepo:          userRepo,
		ruleBreakdownRepo: ruleBreakdownRepo,
		eventRepo:         eventRepo,
		deviceRepo:        deviceRepo,
		emailService:      emailService,
		riskEngine:        riskEngine,
		aggregateCalc:     aggregateCalc,
		logger:            logger,
		hmacSecret:        hmacSecret,
		frontendBaseURL:   frontendBaseURL,
	}
}

type CreateTransactionRequest struct {
	UserID               string   `json:"user_id,omitempty"`    // Optional: will auto-fetch user's account
	AccountID            string   `json:"account_id,omitempty"` // Optional if UserID is provided
	SenderAmount         int64    `json:"sender_amount"`        // Amount in INR
	Currency             string   `json:"currency"`             // Must be "INR"
	RecipientAccount     string   `json:"recipient_account"`
	IdempotencyKey       string   `json:"idempotency_key"`
	DeviceInfo           string   `json:"device_info,omitempty"`
	PaymentMethod        string   `json:"payment_method,omitempty"`
	TransactionLatitude  *float64 `json:"transaction_latitude,omitempty"`
	TransactionLongitude *float64 `json:"transaction_longitude,omitempty"`
}

type TransactionResponse struct {
	ID                    string   `json:"id"`
	Status                string   `json:"status"`
	RiskScore             int      `json:"risk_score,omitempty"`
	Decision              string   `json:"decision,omitempty"`
	VerificationRequired  bool     `json:"verification_required,omitempty"`
	VerificationToken     string   `json:"verification_token,omitempty"`
	VerificationLink      string   `json:"verification_link,omitempty"`
	EmailNotificationSent bool     `json:"email_notification_sent,omitempty"`
	BlockReasons          []string `json:"block_reasons,omitempty"`
	InsufficientBalance   bool     `json:"insufficient_balance,omitempty"`
	CurrentBalance        *int64   `json:"current_balance,omitempty"`
	RequiredAmount        *int64   `json:"required_amount,omitempty"`
	CreatedAt             int64    `json:"created_at"`
}

func (s *TransactionService) CreateTransaction(ctx context.Context, req *CreateTransactionRequest) (*TransactionResponse, error) {
	if req.IdempotencyKey != "" {
		existingTxn, err := s.txnRepo.GetByIdempotencyKey(ctx, req.IdempotencyKey)
		if err == nil && existingTxn != nil {
			s.logger.Info("Transaction already exists with idempotency key", zap.String("key", req.IdempotencyKey))
			return &TransactionResponse{
				ID:        existingTxn.ID,
				Status:    string(existingTxn.Status),
				CreatedAt: existingTxn.CreatedAt,
			}, nil
		}
	}

	// Enforce INR currency
	if req.Currency == "" {
		req.Currency = "INR"
	} else if req.Currency != "INR" {
		return nil, fmt.Errorf("only INR currency is supported")
	}

	// If UserID is provided but AccountID is not, fetch user's primary account
	if req.UserID != "" && req.AccountID == "" {
		accounts, err := s.accountRepo.GetByUserID(ctx, req.UserID)
		if err != nil || len(accounts) == 0 {
			s.logger.Warn("Failed to auto-fetch user accounts", zap.String("user_id", req.UserID), zap.Error(err))
			return nil, fmt.Errorf("no account found for this user. Please provide account_id or create an account first")
		}
		// Use the first account as primary
		req.AccountID = accounts[0].ID
		s.logger.Info("Auto-selected user account",
			zap.String("user_id", req.UserID),
			zap.String("account_id", req.AccountID),
			zap.String("account_no", accounts[0].AccountNo))
	}

	// Require either UserID or AccountID
	if req.AccountID == "" {
		return nil, fmt.Errorf("account_id is required")
	}

	// Check account balance before creating transaction
	account, err := s.accountRepo.GetByID(ctx, req.AccountID)
	if err != nil {
		// Try fetching by account number if UUID lookup fails
		account, err = s.accountRepo.GetByAccountNo(ctx, req.AccountID)
		if err != nil {
			s.logger.Error("Failed to fetch account", zap.String("account_id", req.AccountID), zap.Error(err))
			return nil, fmt.Errorf("account not found: %w", err)
		}
	}

	// Validate recipient account exists
	recipientAccount, err := s.accountRepo.GetByAccountNo(ctx, req.RecipientAccount)
	if err != nil || recipientAccount == nil {
		s.logger.Warn("Recipient account not found",
			zap.String("recipient_account", req.RecipientAccount),
			zap.Error(err))

		// Create transaction record with REJECTED status
		now := time.Now().Unix()
		txn := &domain.Transaction{
			ID:                   uuid.New().String(),
			AccountID:            account.ID,
			SenderAmount:         req.SenderAmount,
			Currency:             "INR",
			RecipientAccount:     req.RecipientAccount,
			Status:               domain.TransactionRejected,
			IdempotencyKey:       req.IdempotencyKey,
			Note:                 "Recipient account does not exist",
			DeviceInfo:           req.DeviceInfo,
			PaymentMethod:        req.PaymentMethod,
			TransactionLatitude:  req.TransactionLatitude,
			TransactionLongitude: req.TransactionLongitude,
			CreatedAt:            now,
		}

		// Save the rejected transaction
		if err := s.txnRepo.Create(ctx, txn); err != nil {
			s.logger.Error("Failed to save rejected transaction", zap.Error(err))
		}

		// Create audit event for invalid recipient
		event := &domain.TransactionEvent{
			ID:            uuid.New().String(),
			TransactionID: txn.ID,
			EventType:     "INVALID_RECIPIENT_ACCOUNT",
			OldStatus:     nil,
			NewStatus:     string(domain.TransactionRejected),
			CreatedAt:     now,
		}
		if err := s.eventRepo.Create(ctx, event); err != nil {
			s.logger.Error("Failed to create audit event", zap.Error(err))
		}

		return nil, fmt.Errorf("recipient account '%s' does not exist. Please verify the account number", req.RecipientAccount)
	}

	// Check if account has sufficient balance
	if account.Balance < req.SenderAmount {
		s.logger.Warn("Insufficient account balance",
			zap.String("account_id", account.ID),
			zap.Int64("current_balance", account.Balance),
			zap.Int64("required_amount", req.SenderAmount))

		// Create transaction record with REJECTED status
		now := time.Now().Unix()
		txn := &domain.Transaction{
			ID:                   uuid.New().String(),
			AccountID:            account.ID,
			SenderAmount:         req.SenderAmount,
			Currency:             "INR",
			RecipientAccount:     req.RecipientAccount,
			Status:               domain.TransactionRejected,
			IdempotencyKey:       req.IdempotencyKey,
			DeviceInfo:           req.DeviceInfo,
			PaymentMethod:        req.PaymentMethod,
			TransactionLatitude:  req.TransactionLatitude,
			TransactionLongitude: req.TransactionLongitude,
			CreatedAt:            now,
		}

		// Save the rejected transaction
		if err := s.txnRepo.Create(ctx, txn); err != nil {
			s.logger.Error("Failed to save rejected transaction", zap.Error(err))
		}

		// Create audit event for insufficient balance
		event := &domain.TransactionEvent{
			ID:            uuid.New().String(),
			TransactionID: txn.ID,
			EventType:     "INSUFFICIENT_BALANCE",
			OldStatus:     nil,
			NewStatus:     string(domain.TransactionRejected),
			CreatedAt:     now,
		}
		if err := s.eventRepo.Create(ctx, event); err != nil {
			s.logger.Error("Failed to create audit event", zap.Error(err))
		}

		// Fetch user to send email notification
		user, err := s.userRepo.GetByID(ctx, account.UserID)
		if err == nil {
			// Send email alert for insufficient balance
			err = s.emailService.SendInsufficientBalanceAlert(user.Email, account.Balance, req.SenderAmount)
			if err != nil {
				s.logger.Error("Failed to send insufficient balance email", zap.Error(err))
			}
		}

		// Return response indicating insufficient balance
		return &TransactionResponse{
			ID:                    txn.ID,
			Status:                "REJECTED",
			InsufficientBalance:   true,
			CurrentBalance:        &account.Balance,
			RequiredAmount:        &req.SenderAmount,
			EmailNotificationSent: err == nil,
			CreatedAt:             now,
		}, nil
	}

	now := time.Now().Unix() // Unix epoch timestamp

	txn := &domain.Transaction{
		ID:                   uuid.New().String(),
		AccountID:            req.AccountID,
		SenderAmount:         req.SenderAmount,
		Currency:             "INR",
		RecipientAccount:     req.RecipientAccount,
		Status:               domain.TransactionPending,
		IdempotencyKey:       req.IdempotencyKey,
		DeviceInfo:           req.DeviceInfo,
		PaymentMethod:        req.PaymentMethod,
		TransactionLatitude:  req.TransactionLatitude,
		TransactionLongitude: req.TransactionLongitude,
		CreatedAt:            now,
	}

	if err := s.txnRepo.Create(ctx, txn); err != nil {
		s.logger.Error("Failed to create transaction", zap.Error(err))
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}

	// Deduct transaction amount from sender account balance
	newSenderBalance := account.Balance - req.SenderAmount
	if err := s.accountRepo.UpdateBalance(ctx, account.ID, newSenderBalance); err != nil {
		s.logger.Error("Failed to update sender account balance", zap.Error(err))
		// Note: Transaction is already created, but balance update failed
		// In production, this should be handled with database transactions
		return nil, fmt.Errorf("failed to update sender account balance: %w", err)
	}

	s.logger.Info("Sender account balance updated",
		zap.String("account_id", account.ID),
		zap.Int64("previous_balance", account.Balance),
		zap.Int64("new_balance", newSenderBalance),
		zap.Int64("deducted_amount", req.SenderAmount))

	// Credit the recipient account (already validated above)
	// Credit recipient account
	newRecipientBalance := recipientAccount.Balance + req.SenderAmount
	if err := s.accountRepo.UpdateBalance(ctx, recipientAccount.ID, newRecipientBalance); err != nil {
		s.logger.Error("Failed to credit recipient account", zap.Error(err))
		// Continue - deducted from sender but couldn't credit recipient
	} else {
		s.logger.Info("Recipient account balance updated",
			zap.String("recipient_account_id", recipientAccount.ID),
			zap.String("recipient_account_no", recipientAccount.AccountNo),
			zap.Int64("previous_balance", recipientAccount.Balance),
			zap.Int64("new_balance", newRecipientBalance),
			zap.Int64("credited_amount", req.SenderAmount))
	}

	// Handle device fingerprint if device info is provided
	if req.DeviceInfo != "" {
		s.handleDeviceFingerprint(ctx, account.UserID, req.DeviceInfo)
	}

	s.logger.Info("Transaction created", zap.String("id", txn.ID), zap.Int64("sender_amount", txn.SenderAmount))

	// Automatically evaluate the transaction for risk scoring
	evaluatedTxn, err := s.EvaluateTransaction(ctx, txn.ID)
	if err != nil {
		s.logger.Error("Failed to auto-evaluate transaction", zap.String("txn_id", txn.ID), zap.Error(err))
		// Return original transaction even if evaluation fails
		return &TransactionResponse{
			ID:        txn.ID,
			Status:    string(txn.Status),
			CreatedAt: txn.CreatedAt,
		}, nil
	}

	// Return evaluated transaction details
	response := &TransactionResponse{
		ID:        evaluatedTxn.ID,
		Status:    string(evaluatedTxn.Status),
		CreatedAt: evaluatedTxn.CreatedAt,
	}

	if evaluatedTxn.RiskScore != nil {
		response.RiskScore = *evaluatedTxn.RiskScore
	}

	if evaluatedTxn.Decision != nil {
		response.Decision = *evaluatedTxn.Decision
	}

	return response, nil
}

func (s *TransactionService) EvaluateTransaction(ctx context.Context, txnID string) (*domain.Transaction, error) {
	// Fetch transaction
	txn, err := s.txnRepo.GetByID(ctx, txnID)
	if err != nil {
		s.logger.Error("Failed to fetch transaction", zap.String("txn_id", txnID), zap.Error(err))
		return nil, fmt.Errorf("transaction not found: %w", err)
	}

	// Check if transaction already has risk_score (already evaluated)
	if txn.RiskScore != nil {
		s.logger.Info("Transaction already evaluated", zap.String("txn_id", txnID), zap.Int("risk_score", *txn.RiskScore))
		return txn, nil
	}

	// Check if transaction is already APPROVED
	if txn.Status == domain.TransactionApproved {
		s.logger.Info("Transaction already approved", zap.String("txn_id", txnID))
		zeroScore := 0
		approvedDecision := "APPROVED"
		txn.RiskScore = &zeroScore
		txn.Decision = &approvedDecision
		return txn, nil
	}

	// Log TRANSACTION_CREATED audit event
	s.CreateAuditEvent(ctx, txnID, "TRANSACTION_CREATED", nil, string(txn.Status))

	// Fetch account
	account, err := s.accountRepo.GetByID(ctx, txn.AccountID)
	if err != nil {
		s.logger.Error("Failed to fetch account", zap.String("account_id", txn.AccountID), zap.Error(err))
		return nil, fmt.Errorf("account not found: %w", err)
	}

	// Fetch user
	user, err := s.userRepo.GetByID(ctx, account.UserID)
	if err != nil {
		s.logger.Error("Failed to fetch user", zap.String("user_id", account.UserID), zap.Error(err))
		return nil, fmt.Errorf("user not found: %w", err)
	}

	// Build user context
	recentTxns, _ := s.txnRepo.GetRecentTransactions(ctx, txn.AccountID, 5)
	devices, _ := s.deviceRepo.GetByUserID(ctx, user.ID)

	userContext := &domain.UserContext{
		RecentTransactions: recentTxns,
		KnownDevices:       devices,
		Account:            account,
		User:               user,
	}

	// Evaluate risk using rule engine
	_, results, _ := s.riskEngine.EvaluateTransaction(ctx, txn, userContext)

	// Calculate total raw score and max possible score
	var totalRawScore, maxPossibleScore int
	for _, result := range results {
		totalRawScore += int(result.Score)
		maxPossibleScore += result.MaxScore
		// Log each rule result
		s.logger.Info("Rule evaluation result",
			zap.String("txn_id", txnID),
			zap.String("rule", result.RuleName),
			zap.Int64("score", result.Score),
			zap.Int("max_score", result.MaxScore),
			zap.Bool("triggered", result.Triggered),
			zap.String("reason", result.Reason))
	}

	// Calculate normalized score (0-100 scale)
	var normalizedScore int
	if maxPossibleScore > 0 {
		normalizedScore = (totalRawScore * 100) / maxPossibleScore
	}

	s.logger.Info("Risk score calculated",
		zap.String("txn_id", txnID),
		zap.Int("total_raw_score", totalRawScore),
		zap.Int("max_possible_score", maxPossibleScore),
		zap.Int("normalized_score", normalizedScore))

	// NEW THRESHOLDS: 0-30 APPROVED, 31-70 FLAGGED, 71-100 BLOCKED
	var decision string
	var newStatus domain.TransactionStatus

	if normalizedScore >= 71 {
		decision = "BLOCKED"
		newStatus = domain.TransactionBlocked
	} else if normalizedScore >= 31 {
		decision = "FLAGGED"
		newStatus = domain.TransactionFlagged
	} else {
		decision = "APPROVED"
		newStatus = domain.TransactionApproved
	}

	s.logger.Info("Risk decision made",
		zap.String("txn_id", txnID),
		zap.Int("score", normalizedScore),
		zap.String("decision", decision),
		zap.String("status", string(newStatus)))

	// Update transaction with risk score and decision
	if err := s.txnRepo.UpdateRiskScore(ctx, txnID, normalizedScore, decision); err != nil {
		s.logger.Error("Failed to update transaction risk score", zap.String("txn_id", txnID), zap.Error(err))
		return nil, fmt.Errorf("failed to update risk score: %w", err)
	}

	// Update transaction status
	if err := s.txnRepo.UpdateStatus(ctx, txnID, newStatus); err != nil {
		s.logger.Error("Failed to update transaction status", zap.String("txn_id", txnID), zap.Error(err))
	}

	// Update transaction object with new values
	txn.RiskScore = &normalizedScore
	txn.Decision = &decision
	txn.Status = newStatus

	// Log RISK_EVALUATED audit event
	oldStatus := string(domain.TransactionPending)
	s.CreateAuditEvent(ctx, txnID, "RISK_EVALUATED", &oldStatus, decision)

	// Create rule breakdown records (now referencing transaction_id directly)
	now := time.Now().Unix()

	ruleBreakdowns := make([]*domain.RuleBreakdown, 0, len(results))
	for _, result := range results {
		ruleBreakdowns = append(ruleBreakdowns, &domain.RuleBreakdown{
			ID:            uuid.New().String(),
			TransactionID: txnID,
			RuleName:      result.RuleName,
			RawScore:      result.Score,
			MaxScore:      int64(result.MaxScore),
			Triggered:     result.Triggered,
			CreatedAt:     now,
		})
	}

	if err := s.ruleBreakdownRepo.CreateBatch(ctx, ruleBreakdowns); err != nil {
		s.logger.Error("Failed to store rule breakdowns", zap.Error(err))
	}

	// Handle decision-specific actions
	switch decision {
	case "APPROVED":
		s.CreateAuditEvent(ctx, txnID, "APPROVED", nil, decision)
		s.logger.Info("Transaction approved", zap.String("txn_id", txnID), zap.Int("score", normalizedScore))

	case "FLAGGED":
		// Generate verification link (signed, no database storage)
		verificationLink := s.generateVerificationLink(txnID)

		// Send flagged notification email with verification link
		if err := s.emailService.SendVerificationLink(user.Email, txn.SenderAmount, verificationLink); err != nil {
			s.logger.Error("Failed to send flagged notification", zap.Error(err))
		}

		s.CreateAuditEvent(ctx, txnID, "FLAGGED", nil, decision)
		s.logger.Info("Transaction flagged", zap.String("txn_id", txnID), zap.Int("score", normalizedScore))

	case "BLOCKED":
		// Collect reasons for blocking
		blockReasons := []string{}
		for _, result := range results {
			if result.Triggered {
				blockReasons = append(blockReasons, result.Reason)
			}
		}

		// Send block notification email
		if err := s.emailService.SendBlockedNotification(user.Email, txn.SenderAmount, blockReasons); err != nil {
			s.logger.Error("Failed to send block notification", zap.Error(err))
		}

		s.CreateAuditEvent(ctx, txnID, "BLOCKED", nil, decision)
		s.logger.Info("Transaction blocked", zap.String("txn_id", txnID), zap.Int("score", normalizedScore), zap.Strings("reasons", blockReasons))
	}

	// Update account aggregates immediately after evaluation
	if s.aggregateCalc != nil {
		if err := s.aggregateCalc.CalculateForAccount(ctx, txn.AccountID); err != nil {
			s.logger.Error("Failed to update account aggregates",
				zap.String("account_id", txn.AccountID),
				zap.Error(err))
		}
	}

	return txn, nil
}

func (s *TransactionService) CreateAuditEvent(ctx context.Context, txnID string, eventType string, oldStatus *string, newStatus string) error {
	event := &domain.TransactionEvent{
		ID:            uuid.New().String(),
		TransactionID: txnID,
		EventType:     eventType,
		OldStatus:     oldStatus,
		NewStatus:     newStatus,
		CreatedAt:     time.Now().Unix(),
	}

	return s.eventRepo.Create(ctx, event)
}

func (s *TransactionService) GetTransaction(ctx context.Context, txnID string) (*domain.Transaction, error) {
	return s.txnRepo.GetByID(ctx, txnID)
}

func (s *TransactionService) GetAllTransactions(ctx context.Context) ([]*domain.Transaction, error) {
	return s.txnRepo.GetAll(ctx)
}

func (s *TransactionService) GetAllUserTransactions(ctx context.Context, userID string) ([]*domain.Transaction, error) {
	return s.txnRepo.GetAllByUserID(ctx, userID)
}

func (s *TransactionService) GetTransactionAudit(ctx context.Context, txnID string) ([]*domain.TransactionEvent, error) {
	return s.eventRepo.GetByTransactionID(ctx, txnID)
}

func (s *TransactionService) VerifyHMACSignature(payload []byte, signature string) bool {
	expectedMAC := hmac.New(sha256.New, []byte(s.hmacSecret))
	expectedMAC.Write(payload)
	expectedSignature := hex.EncodeToString(expectedMAC.Sum(nil))
	return hmac.Equal([]byte(signature), []byte(expectedSignature))
}

func (s *TransactionService) GenerateHMACSignature(payload []byte) string {
	h := hmac.New(sha256.New, []byte(s.hmacSecret))
	h.Write(payload)
	return hex.EncodeToString(h.Sum(nil))
}

// handleDeviceFingerprint saves or updates device fingerprint for the user
func (s *TransactionService) handleDeviceFingerprint(ctx context.Context, userID, deviceInfo string) {
	if deviceInfo == "" {
		return
	}

	fingerprintHash := generateDeviceFingerprintHash(deviceInfo)

	// Check if device already exists
	existingDevice, err := s.deviceRepo.GetByFingerprintHash(ctx, fingerprintHash)
	if err == nil && existingDevice != nil {
		// Device exists, update last_seen_at
		if err := s.deviceRepo.UpdateLastUsed(ctx, existingDevice.ID); err != nil {
			s.logger.Error("Failed to update device last_seen_at", zap.Error(err))
		} else {
			s.logger.Info("Device fingerprint updated", zap.String("device_id", existingDevice.ID))
		}
		return
	}

	// Device doesn't exist, create new one
	now := time.Now().Unix()
	device := &domain.DeviceFingerprint{
		ID:              uuid.New().String(),
		UserID:          userID,
		FingerprintHash: fingerprintHash,
		LastSeenAt:      time.Now(),
		CreatedAt:       now,
	}

	if err := s.deviceRepo.Create(ctx, device); err != nil {
		s.logger.Error("Failed to save device fingerprint", zap.Error(err))
	} else {
		s.logger.Info("New device fingerprint saved", zap.String("user_id", userID), zap.String("hash", fingerprintHash))
	}
}

// generateDeviceFingerprintHash creates a SHA256 hash of the device info
func generateDeviceFingerprintHash(deviceInfo string) string {
	if deviceInfo == "" {
		return ""
	}
	hash := sha256.Sum256([]byte(deviceInfo))
	return hex.EncodeToString(hash[:])
}

// generateVerificationLink creates a signed verification link for a transaction
// The link contains the transaction ID and expiry timestamp, signed with HMAC
// No database storage required - verification is done by validating the signature
func (s *TransactionService) generateVerificationLink(txnID string) string {
	// Token expires in 30 minutes
	expiryTime := time.Now().Add(30 * time.Minute).Unix()

	// Create payload: txnID|expiryTimestamp
	payload := fmt.Sprintf("%s|%d", txnID, expiryTime)

	// Generate HMAC signature
	h := hmac.New(sha256.New, []byte(s.hmacSecret))
	h.Write([]byte(payload))
	signature := hex.EncodeToString(h.Sum(nil))

	// Create verification link pointing to confirmation page
	// Format: frontend/approve-transaction?txn=ID&exp=TIMESTAMP&sig=SIGNATURE
	verificationURL := fmt.Sprintf("%s/approve-transaction?txn=%s&exp=%d&sig=%s",
		s.frontendBaseURL, txnID, expiryTime, signature)

	return verificationURL
}

// VerifyTransaction validates a verification link and approves the transaction
// Validates the HMAC signature and expiry without database lookup
func (s *TransactionService) VerifyTransaction(ctx context.Context, txnID string, expiryTime int64, signature string) error {
	// Check if link has expired
	if time.Now().Unix() > expiryTime {
		return fmt.Errorf("verification link has expired")
	}

	// Recreate payload and validate signature
	payload := fmt.Sprintf("%s|%d", txnID, expiryTime)
	h := hmac.New(sha256.New, []byte(s.hmacSecret))
	h.Write([]byte(payload))
	expectedSignature := hex.EncodeToString(h.Sum(nil))

	if signature != expectedSignature {
		s.logger.Warn("Invalid verification signature",
			zap.String("txn_id", txnID),
			zap.String("expected", expectedSignature),
			zap.String("received", signature))
		return fmt.Errorf("invalid verification signature")
	}

	// Get transaction
	txn, err := s.txnRepo.GetByID(ctx, txnID)
	if err != nil {
		return fmt.Errorf("transaction not found: %w", err)
	}

	// Check if transaction is in FLAGGED status
	if txn.Status != domain.TransactionFlagged {
		return fmt.Errorf("transaction is not in FLAGGED status")
	}

	// Approve the transaction
	if err := s.txnRepo.UpdateStatus(ctx, txnID, domain.TransactionVerified); err != nil {
		return fmt.Errorf("failed to update transaction: %w", err)
	}

	// Create audit event with proper status transition
	oldStatus := string(domain.TransactionFlagged)
	s.CreateAuditEvent(ctx, txnID, "VERIFIED", &oldStatus, string(domain.TransactionVerified))

	s.logger.Info("Transaction verified and approved", zap.String("txn_id", txnID))
	return nil
}

// ApproveTransaction approves a flagged transaction (authenticated endpoint, no HMAC required)
func (s *TransactionService) ApproveTransaction(ctx context.Context, txnID string, userID string) error {
	// Get transaction
	txn, err := s.txnRepo.GetByID(ctx, txnID)
	if err != nil {
		return fmt.Errorf("transaction not found: %w", err)
	}

	// Check if transaction is in FLAGGED status
	if txn.Status != domain.TransactionFlagged {
		return fmt.Errorf("transaction is not in FLAGGED status, current status: %s", txn.Status)
	}

	// Approve the transaction
	if err := s.txnRepo.UpdateStatus(ctx, txnID, domain.TransactionVerified); err != nil {
		return fmt.Errorf("failed to update transaction: %w", err)
	}

	// Create audit event
	s.CreateAuditEvent(ctx, txnID, "VERIFIED", nil, fmt.Sprintf("User %s approved via in-app button", userID))

	s.logger.Info("Transaction approved by user",
		zap.String("txn_id", txnID),
		zap.String("user_id", userID))
	return nil
}

// RejectTransaction rejects a flagged transaction via email link
func (s *TransactionService) RejectTransaction(ctx context.Context, txnID string, expiryTime int64, signature string) error {
	// Check if link has expired
	if time.Now().Unix() > expiryTime {
		return fmt.Errorf("rejection link has expired")
	}

	// Recreate payload and validate signature
	payload := fmt.Sprintf("%s|%d", txnID, expiryTime)
	h := hmac.New(sha256.New, []byte(s.hmacSecret))
	h.Write([]byte(payload))
	expectedSignature := hex.EncodeToString(h.Sum(nil))

	if signature != expectedSignature {
		s.logger.Warn("Invalid rejection signature",
			zap.String("txn_id", txnID))
		return fmt.Errorf("invalid rejection signature")
	}

	// Get transaction
	txn, err := s.txnRepo.GetByID(ctx, txnID)
	if err != nil {
		return fmt.Errorf("transaction not found: %w", err)
	}

	// Check if transaction is in FLAGGED status
	if txn.Status != domain.TransactionFlagged {
		return fmt.Errorf("transaction is not in FLAGGED status")
	}

	// Reject the transaction
	if err := s.txnRepo.UpdateStatus(ctx, txnID, domain.TransactionRejected); err != nil {
		return fmt.Errorf("failed to update transaction: %w", err)
	}

	// Create audit event with proper status transition
	oldStatus := string(domain.TransactionFlagged)
	s.CreateAuditEvent(ctx, txnID, "REJECTED", &oldStatus, string(domain.TransactionRejected))

	s.logger.Info("Transaction rejected by user via email", zap.String("txn_id", txnID))
	return nil
}

// GetTransactionForVerification returns basic transaction details for verification page
// Validates HMAC signature before returning details (no authentication required)
func (s *TransactionService) GetTransactionForVerification(ctx context.Context, txnID string, expiryTime int64, signature string) (*domain.Transaction, error) {
	// Check if link has expired
	if time.Now().Unix() > expiryTime {
		return nil, fmt.Errorf("verification link has expired")
	}

	// Recreate payload and validate signature
	payload := fmt.Sprintf("%s|%d", txnID, expiryTime)
	h := hmac.New(sha256.New, []byte(s.hmacSecret))
	h.Write([]byte(payload))
	expectedSignature := hex.EncodeToString(h.Sum(nil))

	if signature != expectedSignature {
		s.logger.Warn("Invalid verification signature for details fetch",
			zap.String("txn_id", txnID))
		return nil, fmt.Errorf("invalid verification signature")
	}

	// Get transaction
	txn, err := s.txnRepo.GetByID(ctx, txnID)
	if err != nil {
		return nil, fmt.Errorf("transaction not found: %w", err)
	}

	return txn, nil
}
