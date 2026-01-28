package service_test

import (
	"context"
	"errors"
	"fraud-detection-engine/internal/domain"
	"fraud-detection-engine/internal/service"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

// Mock user repository for auth tests
type mockAuthUserRepository struct {
	users  map[string]*domain.User
	errMap map[string]error
}

func newMockAuthUserRepository() *mockAuthUserRepository {
	return &mockAuthUserRepository{
		users:  make(map[string]*domain.User),
		errMap: make(map[string]error),
	}
}

func (m *mockAuthUserRepository) Create(ctx context.Context, user *domain.User) error {
	if err, ok := m.errMap["Create"]; ok {
		return err
	}
	m.users[user.ID] = user
	return nil
}

func (m *mockAuthUserRepository) GetByID(ctx context.Context, id string) (*domain.User, error) {
	if err, ok := m.errMap["GetByID"]; ok {
		return nil, err
	}
	user, exists := m.users[id]
	if !exists {
		return nil, errors.New("user not found")
	}
	return user, nil
}

func (m *mockAuthUserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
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

func (m *mockAuthUserRepository) GetAll(ctx context.Context) ([]*domain.User, error) {
	users := make([]*domain.User, 0, len(m.users))
	for _, user := range m.users {
		users = append(users, user)
	}
	return users, nil
}

func (m *mockAuthUserRepository) Update(ctx context.Context, user *domain.User) error {
	m.users[user.ID] = user
	return nil
}

func (m *mockAuthUserRepository) Delete(ctx context.Context, id string) error {
	delete(m.users, id)
	return nil
}

// Test Login - Success with Regular User
func TestAuthService_Login_Success(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	userRepo := newMockAuthUserRepository()
	emailService := service.NewEmailService(logger, "test@test.com", "dummy-password")
	jwtSecret := "test-secret-key"
	adminConfig := getTestAdminConfig()

	authService := service.NewAuthService(userRepo, emailService, nil, jwtSecret, adminConfig, logger)

	// Create test user with hashed password
	passwordHash, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	testUser := &domain.User{
		ID:           "user-123",
		Email:        "test@example.com",
		Name:         "Test User",
		Role:         "user",
		PasswordHash: string(passwordHash),
		CreatedAt:    time.Now().Unix(),
	}
	userRepo.users[testUser.ID] = testUser

	// Perform login
	req := &service.LoginRequest{
		Email:    "test@example.com",
		Password: "password123",
	}

	resp, err := authService.Login(context.Background(), req)

	// Assertions
	if err != nil {
		t.Fatalf("Login failed: %v", err)
	}

	if resp.OTPToken == "" {
		t.Error("Expected OTP token to be generated")
	}

	if resp.Message == "" {
		t.Error("Expected message in response")
	}

	// Verify OTP token is valid JWT
	token, err := jwt.Parse(resp.OTPToken, func(token *jwt.Token) (interface{}, error) {
		return []byte(jwtSecret), nil
	})

	if err != nil {
		t.Errorf("OTP token is not valid JWT: %v", err)
	}

	if !token.Valid {
		t.Error("OTP token is invalid")
	}

	// Verify token contains required claims
	if claims, ok := token.Claims.(jwt.MapClaims); ok {
		if claims["user_id"] != testUser.ID {
			t.Errorf("Expected user_id %s, got %v", testUser.ID, claims["user_id"])
		}
		if claims["email"] != testUser.Email {
			t.Errorf("Expected email %s, got %v", testUser.Email, claims["email"])
		}
		if claims["otp"] == nil {
			t.Error("Expected OTP in token claims")
		}
		if claims["exp"] == nil {
			t.Error("Expected expiration in token claims")
		}
	}
}

// Test Login - Hardcoded Admin
func TestAuthService_Login_HardcodedAdmin(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	userRepo := newMockAuthUserRepository()
	emailService := service.NewEmailService(logger, "test@test.com", "dummy-password")
	jwtSecret := "test-secret-key"
	adminConfig := getTestAdminConfig()

	authService := service.NewAuthService(userRepo, emailService, nil, jwtSecret, adminConfig, logger)

	req := &service.LoginRequest{
		Email:    adminConfig.Email,
		Password: adminConfig.Password,
	}

	resp, err := authService.Login(context.Background(), req)

	if err != nil {
		t.Fatalf("Admin login failed: %v", err)
	}

	if resp.OTPToken == "" {
		t.Error("Expected OTP token for admin")
	}

	// Verify token contains admin user ID
	token, _ := jwt.Parse(resp.OTPToken, func(token *jwt.Token) (interface{}, error) {
		return []byte(jwtSecret), nil
	})

	if claims, ok := token.Claims.(jwt.MapClaims); ok {
		if claims["user_id"] != adminConfig.ID {
			t.Errorf("Expected admin user_id %s, got %v", adminConfig.ID, claims["user_id"])
		}
	}
}

// Test Login - Invalid Email
func TestAuthService_Login_InvalidEmail(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	userRepo := newMockAuthUserRepository()
	emailService := service.NewEmailService(logger, "test@test.com", "dummy-password")
	jwtSecret := "test-secret-key"
	adminConfig := getTestAdminConfig()

	authService := service.NewAuthService(userRepo, emailService, nil, jwtSecret, adminConfig, logger)

	req := &service.LoginRequest{
		Email:    "nonexistent@example.com",
		Password: "password123",
	}

	_, err := authService.Login(context.Background(), req)

	if err == nil {
		t.Error("Expected error for invalid email")
	}
}

// Test Login - Invalid Password
func TestAuthService_Login_InvalidPassword(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	userRepo := newMockAuthUserRepository()
	emailService := service.NewEmailService(logger, "test@test.com", "dummy-password")
	jwtSecret := "test-secret-key"
	adminConfig := getTestAdminConfig()

	authService := service.NewAuthService(userRepo, emailService, nil, jwtSecret, adminConfig, logger)

	// Create test user
	passwordHash, _ := bcrypt.GenerateFromPassword([]byte("correct-password"), bcrypt.DefaultCost)
	testUser := &domain.User{
		ID:           "user-123",
		Email:        "test@example.com",
		PasswordHash: string(passwordHash),
		CreatedAt:    time.Now().Unix(),
	}
	userRepo.users[testUser.ID] = testUser

	req := &service.LoginRequest{
		Email:    "test@example.com",
		Password: "wrong-password",
	}

	_, err := authService.Login(context.Background(), req)

	if err == nil {
		t.Error("Expected error for invalid password")
	}
}

// Test VerifyOTP - Success
func TestAuthService_VerifyOTP_Success(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	userRepo := newMockAuthUserRepository()
	emailService := service.NewEmailService(logger, "test@test.com", "dummy-password")
	jwtSecret := "test-secret-key"
	adminConfig := getTestAdminConfig()

	authService := service.NewAuthService(userRepo, emailService, nil, jwtSecret, adminConfig, logger)

	// Create test user
	testUser := &domain.User{
		ID:        "user-456",
		Email:     "verify@example.com",
		Name:      "Verify User",
		Role:      "user",
		CreatedAt: time.Now().Unix(),
	}
	userRepo.users[testUser.ID] = testUser

	// Generate OTP token manually
	otp := "123456"
	now := time.Now().Unix()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": testUser.ID,
		"email":   testUser.Email,
		"otp":     otp,
		"exp":     now + 300, // 5 minutes
	})
	otpToken, _ := token.SignedString([]byte(jwtSecret))

	// Verify OTP
	req := &service.VerifyOTPRequest{
		Email:    testUser.Email,
		OTP:      otp,
		OTPToken: otpToken,
	}

	resp, err := authService.VerifyOTP(context.Background(), req)

	// Assertions
	if err != nil {
		t.Fatalf("VerifyOTP failed: %v", err)
	}

	if resp.UserID != testUser.ID {
		t.Errorf("Expected user_id %s, got %s", testUser.ID, resp.UserID)
	}

	if resp.Email != testUser.Email {
		t.Errorf("Expected email %s, got %s", testUser.Email, resp.Email)
	}

	if resp.Name != testUser.Name {
		t.Errorf("Expected name %s, got %s", testUser.Name, resp.Name)
	}

	if resp.Role != testUser.Role {
		t.Errorf("Expected role %s, got %s", testUser.Role, resp.Role)
	}
}

// Test VerifyOTP - Invalid Token
func TestAuthService_VerifyOTP_InvalidToken(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	userRepo := newMockAuthUserRepository()
	emailService := service.NewEmailService(logger, "test@test.com", "dummy-password")
	jwtSecret := "test-secret-key"
	adminConfig := getTestAdminConfig()

	authService := service.NewAuthService(userRepo, emailService, nil, jwtSecret, adminConfig, logger)

	req := &service.VerifyOTPRequest{
		Email:    "test@example.com",
		OTP:      "123456",
		OTPToken: "invalid-token",
	}

	_, err := authService.VerifyOTP(context.Background(), req)

	if err == nil {
		t.Error("Expected error for invalid token")
	}
}

// Test VerifyOTP - Expired Token
func TestAuthService_VerifyOTP_ExpiredToken(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	userRepo := newMockAuthUserRepository()
	emailService := service.NewEmailService(logger, "test@test.com", "dummy-password")
	jwtSecret := "test-secret-key"
	adminConfig := getTestAdminConfig()

	authService := service.NewAuthService(userRepo, emailService, nil, jwtSecret, adminConfig, logger)

	// Generate expired token
	otp := "123456"
	expiredTime := time.Now().Unix() - 600 // 10 minutes ago
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": "user-123",
		"email":   "test@example.com",
		"otp":     otp,
		"exp":     expiredTime,
	})
	otpToken, _ := token.SignedString([]byte(jwtSecret))

	req := &service.VerifyOTPRequest{
		Email:    "test@example.com",
		OTP:      otp,
		OTPToken: otpToken,
	}

	_, err := authService.VerifyOTP(context.Background(), req)

	if err == nil {
		t.Error("Expected error for expired token")
	}
}

// Test VerifyOTP - Wrong OTP
func TestAuthService_VerifyOTP_WrongOTP(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	userRepo := newMockAuthUserRepository()
	emailService := service.NewEmailService(logger, "test@test.com", "dummy-password")
	jwtSecret := "test-secret-key"
	adminConfig := getTestAdminConfig()

	authService := service.NewAuthService(userRepo, emailService, nil, jwtSecret, adminConfig, logger)

	// Create test user
	testUser := &domain.User{
		ID:        "user-789",
		Email:     "otp@example.com",
		Name:      "OTP User",
		Role:      "user",
		CreatedAt: time.Now().Unix(),
	}
	userRepo.users[testUser.ID] = testUser

	// Generate token with correct OTP
	correctOTP := "123456"
	now := time.Now().Unix()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": testUser.ID,
		"email":   testUser.Email,
		"otp":     correctOTP,
		"exp":     now + 300,
	})
	otpToken, _ := token.SignedString([]byte(jwtSecret))

	// Try to verify with wrong OTP
	req := &service.VerifyOTPRequest{
		Email:    testUser.Email,
		OTP:      "654321", // Wrong OTP
		OTPToken: otpToken,
	}

	_, err := authService.VerifyOTP(context.Background(), req)

	if err == nil {
		t.Error("Expected error for wrong OTP")
	}
}

// Test VerifyOTP - Email Mismatch
func TestAuthService_VerifyOTP_EmailMismatch(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	userRepo := newMockAuthUserRepository()
	emailService := service.NewEmailService(logger, "test@test.com", "dummy-password")
	jwtSecret := "test-secret-key"
	adminConfig := getTestAdminConfig()

	authService := service.NewAuthService(userRepo, emailService, nil, jwtSecret, adminConfig, logger)

	// Generate token with one email
	otp := "123456"
	now := time.Now().Unix()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": "user-123",
		"email":   "correct@example.com",
		"otp":     otp,
		"exp":     now + 300,
	})
	otpToken, _ := token.SignedString([]byte(jwtSecret))

	// Try to verify with different email
	req := &service.VerifyOTPRequest{
		Email:    "different@example.com",
		OTP:      otp,
		OTPToken: otpToken,
	}

	_, err := authService.VerifyOTP(context.Background(), req)

	if err == nil {
		t.Error("Expected error for email mismatch")
	}
}

// Test VerifyOTP - Hardcoded Admin
func TestAuthService_VerifyOTP_HardcodedAdmin(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	userRepo := newMockAuthUserRepository()
	emailService := service.NewEmailService(logger, "test@test.com", "dummy-password")
	jwtSecret := "test-secret-key"
	adminConfig := getTestAdminConfig()

	authService := service.NewAuthService(userRepo, emailService, nil, jwtSecret, adminConfig, logger)

	// Generate token for admin
	otp := "123456"
	now := time.Now().Unix()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": adminConfig.ID,
		"email":   adminConfig.Email,
		"otp":     otp,
		"exp":     now + 300,
	})
	otpToken, _ := token.SignedString([]byte(jwtSecret))

	req := &service.VerifyOTPRequest{
		Email:    adminConfig.Email,
		OTP:      otp,
		OTPToken: otpToken,
	}

	resp, err := authService.VerifyOTP(context.Background(), req)

	if err != nil {
		t.Fatalf("Admin OTP verification failed: %v", err)
	}

	if resp.Role != adminConfig.Role {
		t.Errorf("Expected admin role, got %s", resp.Role)
	}
}

// Test VerifyOTP - User Not Found
func TestAuthService_VerifyOTP_UserNotFound(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	userRepo := newMockAuthUserRepository()
	emailService := service.NewEmailService(logger, "test@test.com", "dummy-password")
	jwtSecret := "test-secret-key"
	adminConfig := getTestAdminConfig()

	authService := service.NewAuthService(userRepo, emailService, nil, jwtSecret, adminConfig, logger)

	// Generate token for non-existent user
	otp := "123456"
	now := time.Now().Unix()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": "nonexistent-user-id",
		"email":   "ghost@example.com",
		"otp":     otp,
		"exp":     now + 300,
	})
	otpToken, _ := token.SignedString([]byte(jwtSecret))

	req := &service.VerifyOTPRequest{
		Email:    "ghost@example.com",
		OTP:      otp,
		OTPToken: otpToken,
	}

	_, err := authService.VerifyOTP(context.Background(), req)

	if err == nil {
		t.Error("Expected error for non-existent user")
	}
}

// Test OTP Token Expiration Boundary
func TestAuthService_OTPToken_ExpirationBoundary(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	userRepo := newMockAuthUserRepository()
	emailService := service.NewEmailService(logger, "test@test.com", "dummy-password")
	jwtSecret := "test-secret-key"
	adminConfig := getTestAdminConfig()

	authService := service.NewAuthService(userRepo, emailService, nil, jwtSecret, adminConfig, logger)

	// Create test user
	testUser := &domain.User{
		ID:        "user-boundary",
		Email:     "boundary@example.com",
		Name:      "Boundary User",
		Role:      "user",
		CreatedAt: time.Now().Unix(),
	}
	userRepo.users[testUser.ID] = testUser

	// Generate token that expires in 1 second
	otp := "123456"
	now := time.Now().Unix()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": testUser.ID,
		"email":   testUser.Email,
		"otp":     otp,
		"exp":     now + 1, // 1 second
	})
	otpToken, _ := token.SignedString([]byte(jwtSecret))

	req := &service.VerifyOTPRequest{
		Email:    testUser.Email,
		OTP:      otp,
		OTPToken: otpToken,
	}

	// Should work immediately
	_, err := authService.VerifyOTP(context.Background(), req)
	if err != nil {
		t.Errorf("Token should be valid immediately: %v", err)
	}

	// Wait 2 seconds
	time.Sleep(2 * time.Second)

	// Should fail after expiration
	_, err = authService.VerifyOTP(context.Background(), req)
	if err == nil {
		t.Error("Token should be expired after 2 seconds")
	}
}

// Test Session Caching
func TestAuthService_CacheSession(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	userRepo := newMockAuthUserRepository()
	emailService := service.NewEmailService(logger, "test@test.com", "dummy-password")
	jwtSecret := "test-secret-key"
	adminConfig := getTestAdminConfig()

	// Session cache is optional (nil is valid)
	authService := service.NewAuthService(userRepo, emailService, nil, jwtSecret, adminConfig, logger)

	// Should not error with nil cache
	err := authService.CacheSession(
		context.Background(),
		"test-token",
		"user-123",
		"test@example.com",
		"Test User",
		"user",
		time.Now().Add(24*time.Hour),
	)

	if err != nil {
		t.Errorf("CacheSession should not error with nil cache: %v", err)
	}
}
