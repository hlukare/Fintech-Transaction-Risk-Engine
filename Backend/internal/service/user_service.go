package service

import (
	"context"
	"fmt"
	"fraud-detection-engine/config"
	"fraud-detection-engine/internal/domain"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	userRepo     domain.UserRepository
	accountRepo  domain.AccountRepository
	deviceRepo   domain.DeviceFingerprintRepository
	emailService *EmailService
	adminConfig  *config.AdminConfig
	logger       *zap.Logger
}

func NewUserService(
	userRepo domain.UserRepository,
	accountRepo domain.AccountRepository,
	deviceRepo domain.DeviceFingerprintRepository,
	emailService *EmailService,
	adminConfig *config.AdminConfig,
	logger *zap.Logger,
) *UserService {
	return &UserService{
		userRepo:     userRepo,
		accountRepo:  accountRepo,
		deviceRepo:   deviceRepo,
		emailService: emailService,
		adminConfig:  adminConfig,
		logger:       logger,
	}
}

type CreateUserRequest struct {
	Email          string   `json:"email"`
	Name           string   `json:"name"`
	Phone          string   `json:"phone"`
	Password       string   `json:"password"`
	DeviceInfo     string   `json:"device_info"`
	Latitude       *float64 `json:"latitude"`
	Longitude      *float64 `json:"longitude"`
	InitialBalance int64    `json:"initial_balance"` // Initial account balance in INR
}

type UserResponse struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	Name      string `json:"name"`
	Phone     string `json:"phone"`
	Role      string `json:"role"`
	CreatedAt int64  `json:"created_at"`
}

func (s *UserService) CreateUser(ctx context.Context, req *CreateUserRequest) (*UserResponse, error) {
	// Check if user with email already exists
	existingUser, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err == nil && existingUser != nil {
		return nil, fmt.Errorf("user with email %s already exists", req.Email)
	}

	// Set default password if not provided (for admin-created users)
	password := req.Password
	if password == "" {
		password = "account@123" // Default password for admin-created accounts
	}

	// Hash password
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	now := time.Now().Unix()
	user := &domain.User{
		ID:                    uuid.New().String(),
		Email:                 req.Email,
		Name:                  req.Name,
		Phone:                 req.Phone,
		Role:                  "user", // Default role for new users
		PasswordHash:          string(passwordHash),
		DeviceInfo:            req.DeviceInfo,
		RegistrationLatitude:  req.Latitude,
		RegistrationLongitude: req.Longitude,
		CreatedAt:             now,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		s.logger.Error("Failed to create user", zap.Error(err))
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Auto-create default account for new user
	accountNumber := fmt.Sprintf("ACC-%d", time.Now().Unix())
	defaultAccount := &domain.Account{
		ID:               uuid.New().String(),
		UserID:           user.ID,
		AccountNo:        accountNumber,
		AccountType:      "SAVINGS",          // Default account type
		Balance:          req.InitialBalance, // Use initial balance from request
		Currency:         "INR",
		AggAmount:        0,   // Initialize aggregate fields
		TransactionCount: 0,   // Initialize aggregate fields
		LastUpdated:      nil, // Initialize as NULL (pointer type)
		CreatedAt:        now,
	}
	if err := s.accountRepo.Create(ctx, defaultAccount); err != nil {
		s.logger.Error("Failed to create default account", zap.Error(err))
		// Continue despite error - account can be created later
	} else {
		s.logger.Info("Default account created",
			zap.String("user_id", user.ID),
			zap.String("account_no", accountNumber),
			zap.Int64("initial_balance", req.InitialBalance))
	}

	// Send welcome email with credentials (if password was auto-generated)
	if req.Password == "" && s.emailService != nil {
		err := s.emailService.SendAccountCreatedNotification(req.Email, req.Name, password)
		if err != nil {
			s.logger.Error("Failed to send welcome email", zap.Error(err))
			// Don't fail user creation if email fails
		}
	}

	// Save device fingerprint if device info is provided
	if req.DeviceInfo != "" {
		fingerprintHash := generateDeviceFingerprintHash(req.DeviceInfo)
		device := &domain.DeviceFingerprint{
			ID:              uuid.New().String(),
			UserID:          user.ID,
			FingerprintHash: fingerprintHash,
			LastSeenAt:      time.Now(),
			CreatedAt:       now,
		}
		if err := s.deviceRepo.Create(ctx, device); err != nil {
			s.logger.Error("Failed to save device fingerprint", zap.Error(err))
			// Continue despite error - device fingerprint is not critical for user creation
		} else {
			s.logger.Info("Device fingerprint saved", zap.String("user_id", user.ID), zap.String("hash", fingerprintHash))
		}
	}

	s.logger.Info("User created successfully", zap.String("id", user.ID), zap.String("email", user.Email), zap.String("role", user.Role))

	return &UserResponse{
		ID:        user.ID,
		Email:     user.Email,
		Name:      user.Name,
		Phone:     user.Phone,
		Role:      user.Role,
		CreatedAt: user.CreatedAt,
	}, nil
}

func (s *UserService) GetUser(ctx context.Context, userID string) (*UserResponse, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		s.logger.Error("Failed to fetch user", zap.String("id", userID), zap.Error(err))
		return nil, fmt.Errorf("user not found: %w", err)
	}

	return &UserResponse{
		ID:        user.ID,
		Email:     user.Email,
		Name:      user.Name,
		Phone:     user.Phone,
		CreatedAt: user.CreatedAt,
	}, nil
}

type UserWithAccountsResponse struct {
	ID           string            `json:"id"`
	Email        string            `json:"email"`
	Name         string            `json:"name"`
	Phone        string            `json:"phone"`
	Role         string            `json:"role"`
	CreatedAt    int64             `json:"created_at"`
	Accounts     []AccountResponse `json:"accounts"`
	TotalBalance int64             `json:"total_balance"`
}

func (s *UserService) GetAllUsers(ctx context.Context) ([]*UserWithAccountsResponse, error) {
	users, err := s.userRepo.GetAll(ctx)
	if err != nil {
		s.logger.Error("Failed to fetch users", zap.Error(err))
		return nil, fmt.Errorf("failed to fetch users: %w", err)
	}

	var response []*UserWithAccountsResponse
	for _, user := range users {
		// Skip hardcoded admin
		if user.ID == s.adminConfig.ID {
			continue
		}

		accounts, err := s.accountRepo.GetByUserID(ctx, user.ID)
		if err != nil {
			s.logger.Warn("Failed to fetch accounts for user", zap.String("user_id", user.ID), zap.Error(err))
			accounts = []*domain.Account{}
		}

		var accountResponses []AccountResponse
		var totalBalance int64
		for _, acc := range accounts {
			accountResponses = append(accountResponses, AccountResponse{
				ID:        acc.ID,
				UserID:    acc.UserID,
				AccountNo: acc.AccountNo,
				Balance:   acc.Balance,
				Currency:  acc.Currency,
				CreatedAt: acc.CreatedAt,
			})
			totalBalance += acc.Balance
		}

		response = append(response, &UserWithAccountsResponse{
			ID:           user.ID,
			Email:        user.Email,
			Name:         user.Name,
			Phone:        user.Phone,
			Role:         user.Role,
			CreatedAt:    user.CreatedAt,
			Accounts:     accountResponses,
			TotalBalance: totalBalance,
		})
	}

	return response, nil
}

type CreateAccountRequest struct {
	UserID    string `json:"user_id"`
	AccountNo string `json:"account_no"`
	Balance   int64  `json:"balance"`  // Amount in paise
	Currency  string `json:"currency"` // Must be "INR"
}

type AccountResponse struct {
	ID        string `json:"id"`
	UserID    string `json:"user_id"`
	AccountNo string `json:"account_no"`
	Balance   int64  `json:"balance"`  // Amount in INR
	Currency  string `json:"currency"` // Always "INR"
	CreatedAt int64  `json:"created_at"`
}

func (s *UserService) CreateAccount(ctx context.Context, req *CreateAccountRequest) (*AccountResponse, error) {
	// Enforce INR currency
	if req.Currency == "" {
		req.Currency = "INR"
	} else if req.Currency != "INR" {
		return nil, fmt.Errorf("only INR currency is supported")
	}

	now := time.Now().Unix()
	account := &domain.Account{
		ID:        uuid.New().String(),
		UserID:    req.UserID,
		AccountNo: req.AccountNo,
		Balance:   req.Balance,
		Currency:  "INR",
		CreatedAt: now,
	}

	if err := s.accountRepo.Create(ctx, account); err != nil {
		s.logger.Error("Failed to create account", zap.Error(err))
		return nil, fmt.Errorf("failed to create account: %w", err)
	}

	s.logger.Info("Account created", zap.String("id", account.ID), zap.String("account_no", account.AccountNo))

	return &AccountResponse{
		ID:        account.ID,
		UserID:    account.UserID,
		AccountNo: account.AccountNo,
		Balance:   account.Balance,
		Currency:  account.Currency,
		CreatedAt: account.CreatedAt,
	}, nil
}

func (s *UserService) GetAccount(ctx context.Context, accountID string) (*AccountResponse, error) {
	account, err := s.accountRepo.GetByID(ctx, accountID)
	if err != nil {
		s.logger.Error("Failed to fetch account", zap.String("id", accountID), zap.Error(err))
		return nil, fmt.Errorf("account not found: %w", err)
	}

	return &AccountResponse{
		ID:        account.ID,
		UserID:    account.UserID,
		AccountNo: account.AccountNo,
		Balance:   account.Balance,
		Currency:  account.Currency,
		CreatedAt: account.CreatedAt,
	}, nil
}

func (s *UserService) GetUserAccounts(ctx context.Context, userID string) ([]*AccountResponse, error) {
	accounts, err := s.accountRepo.GetByUserID(ctx, userID)
	if err != nil {
		s.logger.Error("Failed to fetch accounts", zap.String("user_id", userID), zap.Error(err))
		return nil, fmt.Errorf("failed to fetch accounts: %w", err)
	}

	var responses []*AccountResponse
	for _, account := range accounts {
		responses = append(responses, &AccountResponse{
			ID:        account.ID,
			UserID:    account.UserID,
			AccountNo: account.AccountNo,
			Balance:   account.Balance,
			Currency:  account.Currency,
			CreatedAt: account.CreatedAt,
		})
	}

	return responses, nil
}
