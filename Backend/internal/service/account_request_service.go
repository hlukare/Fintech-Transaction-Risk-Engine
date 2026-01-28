package service

import (
	"context"
	"fmt"
	"fraud-detection-engine/internal/domain"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type AccountRequestService struct {
	accountRequestRepo domain.AccountRequestRepository
	accountRepo        domain.AccountRepository
	userRepo           domain.UserRepository
	emailService       *EmailService
	logger             *zap.Logger
}

func NewAccountRequestService(
	accountRequestRepo domain.AccountRequestRepository,
	accountRepo domain.AccountRepository,
	userRepo domain.UserRepository,
	emailService *EmailService,
	logger *zap.Logger,
) *AccountRequestService {
	return &AccountRequestService{
		accountRequestRepo: accountRequestRepo,
		accountRepo:        accountRepo,
		userRepo:           userRepo,
		emailService:       emailService,
		logger:             logger,
	}
}

type AccountRequestCreateRequest struct {
	UserID         string `json:"user_id"`
	AccountNo      string `json:"account_no"`
	AccountType    string `json:"account_type"`
	InitialBalance int64  `json:"initial_balance"`
	Currency       string `json:"currency"`
}

type AccountRequestResponse struct {
	ID                 string  `json:"id"`
	UserID             string  `json:"user_id"`
	RequestedAccountNo string  `json:"requested_account_no"`
	AccountType        string  `json:"account_type"`
	InitialBalance     int64   `json:"initial_balance"`
	Currency           string  `json:"currency"`
	Status             string  `json:"status"`
	RequestedAt        int64   `json:"requested_at"`
	ReviewedAt         *int64  `json:"reviewed_at,omitempty"`
	ReviewedBy         *string `json:"reviewed_by,omitempty"`
	RejectionReason    *string `json:"rejection_reason,omitempty"`
}

// CreateRequest creates a new account creation request
func (s *AccountRequestService) CreateRequest(ctx context.Context, req *AccountRequestCreateRequest) (*AccountRequestResponse, error) {
	// Verify user exists
	_, err := s.userRepo.GetByID(ctx, req.UserID)
	if err != nil {
		s.logger.Error("User not found", zap.String("user_id", req.UserID), zap.Error(err))
		return nil, fmt.Errorf("user not found: %w", err)
	}

	// Validate account type
	validTypes := map[string]bool{"SAVINGS": true, "CURRENT": true, "SALARY": true}
	if !validTypes[req.AccountType] {
		return nil, fmt.Errorf("invalid account type: %s. Must be SAVINGS, CURRENT, or SALARY", req.AccountType)
	}

	// Check if user already has an account of this type
	existingAccounts, err := s.accountRepo.GetByUserID(ctx, req.UserID)
	if err != nil {
		s.logger.Error("Failed to check existing accounts", zap.Error(err))
		return nil, fmt.Errorf("failed to check existing accounts: %w", err)
	}

	for _, acc := range existingAccounts {
		if acc.AccountType == req.AccountType {
			return nil, fmt.Errorf("user already has a %s account. Only one account per type is allowed", req.AccountType)
		}
	}

	now := time.Now().Unix()
	accountRequest := &domain.AccountRequest{
		ID:                 uuid.New().String(),
		UserID:             req.UserID,
		RequestedAccountNo: req.AccountNo,
		AccountType:        req.AccountType,
		InitialBalance:     req.InitialBalance,
		Currency:           req.Currency,
		Status:             "pending",
		RequestedAt:        now,
	}

	if err := s.accountRequestRepo.Create(ctx, accountRequest); err != nil {
		s.logger.Error("Failed to create account request", zap.Error(err))
		return nil, fmt.Errorf("failed to create account request: %w", err)
	}

	s.logger.Info("Account request created", zap.String("id", accountRequest.ID), zap.String("user_id", req.UserID), zap.String("account_type", req.AccountType))

	return &AccountRequestResponse{
		ID:                 accountRequest.ID,
		UserID:             accountRequest.UserID,
		RequestedAccountNo: accountRequest.RequestedAccountNo,
		AccountType:        accountRequest.AccountType,
		InitialBalance:     accountRequest.InitialBalance,
		Currency:           accountRequest.Currency,
		Status:             accountRequest.Status,
		RequestedAt:        accountRequest.RequestedAt,
	}, nil
}

// GetPendingRequests returns all pending account requests
func (s *AccountRequestService) GetPendingRequests(ctx context.Context) ([]*AccountRequestResponse, error) {
	requests, err := s.accountRequestRepo.GetPending(ctx)
	if err != nil {
		s.logger.Error("Failed to get pending requests", zap.Error(err))
		return nil, fmt.Errorf("failed to get pending requests: %w", err)
	}

	responses := make([]*AccountRequestResponse, len(requests))
	for i, req := range requests {
		responses[i] = &AccountRequestResponse{
			ID:                 req.ID,
			UserID:             req.UserID,
			RequestedAccountNo: req.RequestedAccountNo,
			InitialBalance:     req.InitialBalance,
			Currency:           req.Currency,
			Status:             req.Status,
			RequestedAt:        req.RequestedAt,
			ReviewedAt:         req.ReviewedAt,
			ReviewedBy:         req.ReviewedBy,
			RejectionReason:    req.RejectionReason,
		}
	}

	return responses, nil
}

// GetRequestsByUser returns all account requests for a specific user
func (s *AccountRequestService) GetRequestsByUser(ctx context.Context, userID string) ([]*AccountRequestResponse, error) {
	requests, err := s.accountRequestRepo.GetByUserID(ctx, userID)
	if err != nil {
		s.logger.Error("Failed to get user requests", zap.String("user_id", userID), zap.Error(err))
		return nil, fmt.Errorf("failed to get user requests: %w", err)
	}

	responses := make([]*AccountRequestResponse, len(requests))
	for i, req := range requests {
		responses[i] = &AccountRequestResponse{
			ID:                 req.ID,
			UserID:             req.UserID,
			RequestedAccountNo: req.RequestedAccountNo,
			AccountType:        req.AccountType,
			InitialBalance:     req.InitialBalance,
			Currency:           req.Currency,
			Status:             req.Status,
			RequestedAt:        req.RequestedAt,
			ReviewedAt:         req.ReviewedAt,
			ReviewedBy:         req.ReviewedBy,
			RejectionReason:    req.RejectionReason,
		}
	}

	return responses, nil
}

// ApproveRequest approves an account request and creates the account
func (s *AccountRequestService) ApproveRequest(ctx context.Context, requestID, reviewerID string) error {
	request, err := s.accountRequestRepo.GetByID(ctx, requestID)
	if err != nil {
		s.logger.Error("Request not found", zap.String("request_id", requestID), zap.Error(err))
		return fmt.Errorf("request not found: %w", err)
	}

	if request.Status != "pending" {
		return fmt.Errorf("request is not pending")
	}

	// Create the account
	now := time.Now().Unix()
	account := &domain.Account{
		ID:          uuid.New().String(),
		UserID:      request.UserID,
		AccountNo:   request.RequestedAccountNo,
		AccountType: request.AccountType,
		Balance:     request.InitialBalance,
		Currency:    request.Currency,
		CreatedAt:   now,
	}

	if err := s.accountRepo.Create(ctx, account); err != nil {
		s.logger.Error("Failed to create account", zap.Error(err))
		return fmt.Errorf("failed to create account: %w", err)
	}

	// Update request status
	if err := s.accountRequestRepo.UpdateStatus(ctx, requestID, "approved", reviewerID, nil); err != nil {
		s.logger.Error("Failed to update request status", zap.Error(err))
		return fmt.Errorf("failed to update request status: %w", err)
	}

	// Send approval email
	user, err := s.userRepo.GetByID(ctx, request.UserID)
	if err == nil && s.emailService != nil {
		if err := s.emailService.SendAccountRequestApproved(user.Email, user.Name, request.RequestedAccountNo); err != nil {
			s.logger.Error("Failed to send approval email", zap.Error(err))
		}
	}

	s.logger.Info("Account request approved", zap.String("request_id", requestID), zap.String("account_no", request.RequestedAccountNo))
	return nil
}

// RejectRequest rejects an account request
func (s *AccountRequestService) RejectRequest(ctx context.Context, requestID, reviewerID, reason string) error {
	request, err := s.accountRequestRepo.GetByID(ctx, requestID)
	if err != nil {
		s.logger.Error("Request not found", zap.String("request_id", requestID), zap.Error(err))
		return fmt.Errorf("request not found: %w", err)
	}

	if request.Status != "pending" {
		return fmt.Errorf("request is not pending")
	}

	// Update request status
	if err := s.accountRequestRepo.UpdateStatus(ctx, requestID, "rejected", reviewerID, &reason); err != nil {
		s.logger.Error("Failed to update request status", zap.Error(err))
		return fmt.Errorf("failed to update request status: %w", err)
	}

	// Send rejection email
	user, err := s.userRepo.GetByID(ctx, request.UserID)
	if err == nil && s.emailService != nil {
		if err := s.emailService.SendAccountRequestRejected(user.Email, user.Name, request.RequestedAccountNo, reason); err != nil {
			s.logger.Error("Failed to send rejection email", zap.Error(err))
		}
	}

	s.logger.Info("Account request rejected", zap.String("request_id", requestID), zap.String("reason", reason))
	return nil
}

// GetRequestByID returns a specific account request
func (s *AccountRequestService) GetRequestByID(ctx context.Context, requestID string) (*AccountRequestResponse, error) {
	request, err := s.accountRequestRepo.GetByID(ctx, requestID)
	if err != nil {
		s.logger.Error("Request not found", zap.String("request_id", requestID), zap.Error(err))
		return nil, fmt.Errorf("request not found: %w", err)
	}

	return &AccountRequestResponse{
		ID:                 request.ID,
		UserID:             request.UserID,
		RequestedAccountNo: request.RequestedAccountNo,
		InitialBalance:     request.InitialBalance,
		Currency:           request.Currency,
		Status:             request.Status,
		RequestedAt:        request.RequestedAt,
		ReviewedAt:         request.ReviewedAt,
		ReviewedBy:         request.ReviewedBy,
		RejectionReason:    request.RejectionReason,
	}, nil
}
