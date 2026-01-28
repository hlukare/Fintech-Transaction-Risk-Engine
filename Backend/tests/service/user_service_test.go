package service_test

import (
	"context"
	"errors"
	"fraud-detection-engine/internal/domain"
	"fraud-detection-engine/internal/service"
	"testing"
	"time"

	"go.uber.org/zap"
)

// Mock repositories
type mockUserRepository struct {
	users  map[string]*domain.User
	errMap map[string]error
}

func newMockUserRepository() *mockUserRepository {
	return &mockUserRepository{
		users:  make(map[string]*domain.User),
		errMap: make(map[string]error),
	}
}

func (m *mockUserRepository) Create(ctx context.Context, user *domain.User) error {
	if err, ok := m.errMap["Create"]; ok {
		return err
	}
	// Check if email already exists
	for _, existingUser := range m.users {
		if existingUser.Email == user.Email {
			return errors.New("duplicate email")
		}
	}
	m.users[user.ID] = user
	return nil
}

func (m *mockUserRepository) GetByID(ctx context.Context, id string) (*domain.User, error) {
	if err, ok := m.errMap["GetByID"]; ok {
		return nil, err
	}
	user, exists := m.users[id]
	if !exists {
		return nil, errors.New("user not found")
	}
	return user, nil
}

func (m *mockUserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	if err, ok := m.errMap["GetByEmail"]; ok {
		return nil, err
	}
	for _, user := range m.users {
		if user.Email == email {
			return user, nil
		}
	}
	return nil, errors.New("user not found")
}

func (m *mockUserRepository) GetAll(ctx context.Context) ([]*domain.User, error) {
	if err, ok := m.errMap["GetAll"]; ok {
		return nil, err
	}
	users := make([]*domain.User, 0, len(m.users))
	for _, user := range m.users {
		users = append(users, user)
	}
	return users, nil
}

func (m *mockUserRepository) Delete(ctx context.Context, id string) error {
	if err, ok := m.errMap["Delete"]; ok {
		return err
	}
	delete(m.users, id)
	return nil
}

func (m *mockUserRepository) Update(ctx context.Context, user *domain.User) error {
	if err, ok := m.errMap["Update"]; ok {
		return err
	}
	m.users[user.ID] = user
	return nil
}

type mockAccountRepository struct {
	accounts map[string]*domain.Account
	errMap   map[string]error
}

func newMockAccountRepository() *mockAccountRepository {
	return &mockAccountRepository{
		accounts: make(map[string]*domain.Account),
		errMap:   make(map[string]error),
	}
}

func (m *mockAccountRepository) Create(ctx context.Context, account *domain.Account) error {
	if err, ok := m.errMap["Create"]; ok {
		return err
	}
	m.accounts[account.ID] = account
	return nil
}

func (m *mockAccountRepository) GetByID(ctx context.Context, id string) (*domain.Account, error) {
	if err, ok := m.errMap["GetByID"]; ok {
		return nil, err
	}
	account, exists := m.accounts[id]
	if !exists {
		return nil, errors.New("account not found")
	}
	return account, nil
}

func (m *mockAccountRepository) GetByUserID(ctx context.Context, userID string) ([]*domain.Account, error) {
	if err, ok := m.errMap["GetByUserID"]; ok {
		return nil, err
	}
	var accounts []*domain.Account
	for _, account := range m.accounts {
		if account.UserID == userID {
			accounts = append(accounts, account)
		}
	}
	return accounts, nil
}

func (m *mockAccountRepository) Update(ctx context.Context, account *domain.Account) error {
	if err, ok := m.errMap["Update"]; ok {
		return err
	}
	m.accounts[account.ID] = account
	return nil
}

func (m *mockAccountRepository) UpdateBalance(ctx context.Context, accountID string, newBalance int64) error {
	if err, ok := m.errMap["UpdateBalance"]; ok {
		return err
	}
	if account, ok := m.accounts[accountID]; ok {
		account.Balance = newBalance
		return nil
	}
	return errors.New("account not found")
}

func (m *mockAccountRepository) GetByAccountNo(ctx context.Context, accountNo string) (*domain.Account, error) {
	if err, ok := m.errMap["GetByAccountNo"]; ok {
		return nil, err
	}
	for _, account := range m.accounts {
		if account.AccountNo == accountNo {
			return account, nil
		}
	}
	return nil, errors.New("account not found")
}

type mockDeviceFingerprintRepository struct {
	devices map[string]*domain.DeviceFingerprint
	errMap  map[string]error
}

func newMockDeviceFingerprintRepository() *mockDeviceFingerprintRepository {
	return &mockDeviceFingerprintRepository{
		devices: make(map[string]*domain.DeviceFingerprint),
		errMap:  make(map[string]error),
	}
}

func (m *mockDeviceFingerprintRepository) Create(ctx context.Context, device *domain.DeviceFingerprint) error {
	if err, ok := m.errMap["Create"]; ok {
		return err
	}
	m.devices[device.ID] = device
	return nil
}

func (m *mockDeviceFingerprintRepository) GetByUserID(ctx context.Context, userID string) ([]*domain.DeviceFingerprint, error) {
	if err, ok := m.errMap["GetByUserID"]; ok {
		return nil, err
	}
	var devices []*domain.DeviceFingerprint
	for _, device := range m.devices {
		if device.UserID == userID {
			devices = append(devices, device)
		}
	}
	return devices, nil
}

func (m *mockDeviceFingerprintRepository) GetByFingerprintHash(ctx context.Context, hash string) (*domain.DeviceFingerprint, error) {
	if err, ok := m.errMap["GetByFingerprintHash"]; ok {
		return nil, err
	}
	for _, device := range m.devices {
		if device.FingerprintHash == hash {
			return device, nil
		}
	}
	return nil, errors.New("device not found")
}

func (m *mockDeviceFingerprintRepository) UpdateLastUsed(ctx context.Context, id string) error {
	return nil
}

func (m *mockDeviceFingerprintRepository) MarkAsKnown(ctx context.Context, id string) error {
	return nil
}

func TestUserService_CreateUser(t *testing.T) {
	tests := []struct {
		name      string
		request   *service.CreateUserRequest
		setupMock func(*mockUserRepository)
		wantErr   bool
	}{
		{
			name: "Successful user creation",
			request: &service.CreateUserRequest{
				Email: "test@example.com",
				Name:  "Test User",
				Phone: "+1234567890",
			},
			setupMock: func(m *mockUserRepository) {},
			wantErr:   false,
		},
		{
			name: "Duplicate email",
			request: &service.CreateUserRequest{
				Email: "duplicate@example.com",
				Name:  "Test User",
				Phone: "+1234567890",
			},
			setupMock: func(m *mockUserRepository) {
				m.users["existing"] = &domain.User{
					ID:    "existing",
					Email: "duplicate@example.com",
					Name:  "Existing User",
				}
			},
			wantErr: true,
		},
		{
			name: "Empty email",
			request: &service.CreateUserRequest{
				Email: "",
				Name:  "Test User",
				Phone: "+1234567890",
			},
			setupMock: func(m *mockUserRepository) {},
			wantErr:   false, // Service doesn't validate, would be caught at handler level
		},
		{
			name: "Repository error",
			request: &service.CreateUserRequest{
				Email: "test@example.com",
				Name:  "Test User",
				Phone: "+1234567890",
			},
			setupMock: func(m *mockUserRepository) {
				m.errMap["Create"] = errors.New("database error")
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userRepo := newMockUserRepository()
			accountRepo := newMockAccountRepository()
			deviceRepo := newMockDeviceFingerprintRepository()
			tt.setupMock(userRepo)

			logger, _ := zap.NewDevelopment()
			emailService := service.NewEmailService(logger, "test@test.com", "password")
			adminConfig := getTestAdminConfig()
			userService := service.NewUserService(userRepo, accountRepo, deviceRepo, emailService, adminConfig, logger)

			resp, err := userService.CreateUser(context.Background(), tt.request)

			if (err != nil) != tt.wantErr {
				t.Errorf("CreateUser() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && resp == nil {
				t.Error("Expected non-nil response for successful creation")
			}

			if !tt.wantErr && resp.Email != tt.request.Email {
				t.Errorf("Email = %v, want %v", resp.Email, tt.request.Email)
			}
		})
	}
}

func TestUserService_GetUser(t *testing.T) {
	tests := []struct {
		name      string
		userID    string
		setupMock func(*mockUserRepository)
		wantErr   bool
	}{
		{
			name:   "User exists",
			userID: "user-123",
			setupMock: func(m *mockUserRepository) {
				m.users["user-123"] = &domain.User{
					ID:        "user-123",
					Email:     "test@example.com",
					Name:      "Test User",
					Phone:     "+1234567890",
					CreatedAt: time.Now().Unix(),
				}
			},
			wantErr: false,
		},
		{
			name:   "User not found",
			userID: "nonexistent",
			setupMock: func(m *mockUserRepository) {
			},
			wantErr: true,
		},
		{
			name:   "Repository error",
			userID: "user-123",
			setupMock: func(m *mockUserRepository) {
				m.errMap["GetByID"] = errors.New("database error")
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userRepo := newMockUserRepository()
			accountRepo := newMockAccountRepository()
			deviceRepo := newMockDeviceFingerprintRepository()
			tt.setupMock(userRepo)

			logger, _ := zap.NewDevelopment()
			emailService := service.NewEmailService(logger, "test@test.com", "password")
			adminConfig := getTestAdminConfig()
			userService := service.NewUserService(userRepo, accountRepo, deviceRepo, emailService, adminConfig, logger)

			resp, err := userService.GetUser(context.Background(), tt.userID)

			if (err != nil) != tt.wantErr {
				t.Errorf("GetUser() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && resp == nil {
				t.Error("Expected non-nil response")
			}

			if !tt.wantErr && resp.ID != tt.userID {
				t.Errorf("UserID = %v, want %v", resp.ID, tt.userID)
			}
		})
	}
}

func TestUserService_CreateAccount(t *testing.T) {
	tests := []struct {
		name      string
		request   *service.CreateAccountRequest
		setupMock func(*mockAccountRepository)
		wantErr   bool
		checkCurr bool
	}{
		{
			name: "Successful account creation with INR",
			request: &service.CreateAccountRequest{
				UserID:    "user-123",
				AccountNo: "ACC-001",
				Balance:   100000,
				Currency:  "INR",
			},
			setupMock: func(m *mockAccountRepository) {},
			wantErr:   false,
			checkCurr: true,
		},
		{
			name: "Default to INR when currency empty",
			request: &service.CreateAccountRequest{
				UserID:    "user-123",
				AccountNo: "ACC-002",
				Balance:   50000,
				Currency:  "",
			},
			setupMock: func(m *mockAccountRepository) {},
			wantErr:   false,
			checkCurr: true,
		},
		{
			name: "Reject non-INR currency",
			request: &service.CreateAccountRequest{
				UserID:    "user-123",
				AccountNo: "ACC-003",
				Balance:   100000,
				Currency:  "USD",
			},
			setupMock: func(m *mockAccountRepository) {},
			wantErr:   true,
			checkCurr: false,
		},
		{
			name: "Zero balance",
			request: &service.CreateAccountRequest{
				UserID:    "user-123",
				AccountNo: "ACC-004",
				Balance:   0,
				Currency:  "INR",
			},
			setupMock: func(m *mockAccountRepository) {},
			wantErr:   false,
			checkCurr: true,
		},
		{
			name: "Negative balance",
			request: &service.CreateAccountRequest{
				UserID:    "user-123",
				AccountNo: "ACC-005",
				Balance:   -50000,
				Currency:  "INR",
			},
			setupMock: func(m *mockAccountRepository) {},
			wantErr:   false, // Service doesn't validate negative balance
			checkCurr: true,
		},
		{
			name: "Repository error",
			request: &service.CreateAccountRequest{
				UserID:    "user-123",
				AccountNo: "ACC-006",
				Balance:   100000,
				Currency:  "INR",
			},
			setupMock: func(m *mockAccountRepository) {
				m.errMap["Create"] = errors.New("database error")
			},
			wantErr:   true,
			checkCurr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userRepo := newMockUserRepository()
			accountRepo := newMockAccountRepository()
			deviceRepo := newMockDeviceFingerprintRepository()
			tt.setupMock(accountRepo)

			logger, _ := zap.NewDevelopment()
			emailService := service.NewEmailService(logger, "test@test.com", "password")
			adminConfig := getTestAdminConfig()
			userService := service.NewUserService(userRepo, accountRepo, deviceRepo, emailService, adminConfig, logger)

			resp, err := userService.CreateAccount(context.Background(), tt.request)

			if (err != nil) != tt.wantErr {
				t.Errorf("CreateAccount() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && resp == nil {
				t.Error("Expected non-nil response for successful creation")
			}

			if !tt.wantErr && tt.checkCurr && resp.Currency != "INR" {
				t.Errorf("Currency = %v, want INR", resp.Currency)
			}

			if !tt.wantErr && resp.Balance != tt.request.Balance {
				t.Errorf("Balance = %v, want %v", resp.Balance, tt.request.Balance)
			}
		})
	}
}

func TestUserService_GetAccount(t *testing.T) {
	tests := []struct {
		name      string
		accountID string
		setupMock func(*mockAccountRepository)
		wantErr   bool
	}{
		{
			name:      "Account exists",
			accountID: "acc-123",
			setupMock: func(m *mockAccountRepository) {
				m.accounts["acc-123"] = &domain.Account{
					ID:        "acc-123",
					UserID:    "user-123",
					AccountNo: "ACC-001",
					Balance:   100000,
					Currency:  "INR",
					CreatedAt: time.Now().Unix(),
				}
			},
			wantErr: false,
		},
		{
			name:      "Account not found",
			accountID: "nonexistent",
			setupMock: func(m *mockAccountRepository) {},
			wantErr:   true,
		},
		{
			name:      "Repository error",
			accountID: "acc-123",
			setupMock: func(m *mockAccountRepository) {
				m.errMap["GetByID"] = errors.New("database error")
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userRepo := newMockUserRepository()
			accountRepo := newMockAccountRepository()
			deviceRepo := newMockDeviceFingerprintRepository()
			tt.setupMock(accountRepo)

			logger, _ := zap.NewDevelopment()
			emailService := service.NewEmailService(logger, "test@test.com", "password")
			adminConfig := getTestAdminConfig()
			userService := service.NewUserService(userRepo, accountRepo, deviceRepo, emailService, adminConfig, logger)

			resp, err := userService.GetAccount(context.Background(), tt.accountID)

			if (err != nil) != tt.wantErr {
				t.Errorf("GetAccount() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && resp == nil {
				t.Error("Expected non-nil response")
			}

			if !tt.wantErr && resp.ID != tt.accountID {
				t.Errorf("AccountID = %v, want %v", resp.ID, tt.accountID)
			}
		})
	}
}

func TestUserService_GetUserAccounts(t *testing.T) {
	tests := []struct {
		name      string
		userID    string
		setupMock func(*mockAccountRepository)
		wantCount int
		wantErr   bool
	}{
		{
			name:   "User has multiple accounts",
			userID: "user-123",
			setupMock: func(m *mockAccountRepository) {
				m.accounts["acc-1"] = &domain.Account{
					ID:        "acc-1",
					UserID:    "user-123",
					AccountNo: "ACC-001",
					Balance:   100000,
					Currency:  "INR",
				}
				m.accounts["acc-2"] = &domain.Account{
					ID:        "acc-2",
					UserID:    "user-123",
					AccountNo: "ACC-002",
					Balance:   200000,
					Currency:  "INR",
				}
			},
			wantCount: 2,
			wantErr:   false,
		},
		{
			name:   "User has no accounts",
			userID: "user-456",
			setupMock: func(m *mockAccountRepository) {
				m.accounts["acc-1"] = &domain.Account{
					ID:     "acc-1",
					UserID: "user-123",
				}
			},
			wantCount: 0,
			wantErr:   false,
		},
		{
			name:   "Repository error",
			userID: "user-123",
			setupMock: func(m *mockAccountRepository) {
				m.errMap["GetByUserID"] = errors.New("database error")
			},
			wantCount: 0,
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userRepo := newMockUserRepository()
			accountRepo := newMockAccountRepository()
			deviceRepo := newMockDeviceFingerprintRepository()
			tt.setupMock(accountRepo)

			logger, _ := zap.NewDevelopment()
			emailService := service.NewEmailService(logger, "test@test.com", "password")
			adminConfig := getTestAdminConfig()
			userService := service.NewUserService(userRepo, accountRepo, deviceRepo, emailService, adminConfig, logger)

			resp, err := userService.GetUserAccounts(context.Background(), tt.userID)

			if (err != nil) != tt.wantErr {
				t.Errorf("GetUserAccounts() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && len(resp) != tt.wantCount {
				t.Errorf("Account count = %v, want %v", len(resp), tt.wantCount)
			}
		})
	}
}
