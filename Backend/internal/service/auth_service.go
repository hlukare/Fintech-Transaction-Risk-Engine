package service

import (
	"context"
	"fmt"
	"fraud-detection-engine/config"
	"fraud-detection-engine/internal/domain"
	"fraud-detection-engine/pkg/cache"
	"math/rand"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepo     domain.UserRepository
	emailService *EmailService
	sessionCache *cache.SessionCache
	jwtSecret    string
	adminConfig  *config.AdminConfig
	logger       *zap.Logger
}

func NewAuthService(
	userRepo domain.UserRepository,
	emailService *EmailService,
	sessionCache *cache.SessionCache,
	jwtSecret string,
	adminConfig *config.AdminConfig,
	logger *zap.Logger,
) *AuthService {
	return &AuthService{
		userRepo:     userRepo,
		emailService: emailService,
		sessionCache: sessionCache,
		jwtSecret:    jwtSecret,
		adminConfig:  adminConfig,
		logger:       logger,
	}
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type VerifyOTPRequest struct {
	Email    string `json:"email"`
	OTP      string `json:"otp"`
	OTPToken string `json:"otp_token"` // JWT token containing OTP data
}

type LoginResponse struct {
	Message  string `json:"message"`
	OTPToken string `json:"otp_token"` // JWT token for stateless OTP verification
}

// OTPTokenPayload represents the claims in the OTP JWT token
type OTPTokenPayload struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	OTP    string `json:"otp"`
	Exp    int64  `json:"exp"` // Expiration timestamp
}

type OTPVerifyResponse struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Name   string `json:"name"`
	Role   string `json:"role"`
}

// Login validates email and password, then sends OTP
func (s *AuthService) Login(ctx context.Context, req *LoginRequest) (*LoginResponse, error) {
	var user *domain.User

	// Check if this is the hardcoded admin
	if req.Email == s.adminConfig.Email {
		if req.Password != s.adminConfig.Password {
			s.logger.Error("Invalid admin password")
			return nil, fmt.Errorf("invalid email or password")
		}
		// Create virtual admin user
		user = &domain.User{
			ID:    s.adminConfig.ID,
			Email: s.adminConfig.Email,
			Name:  s.adminConfig.Name,
			Role:  s.adminConfig.Role,
		}
		s.logger.Info("Hardcoded admin login attempt", zap.String("email", req.Email))
	} else {
		// Get regular user by email from database
		var err error
		user, err = s.userRepo.GetByEmail(ctx, req.Email)
		if err != nil {
			s.logger.Error("User not found", zap.Error(err))
			return nil, fmt.Errorf("invalid email or password")
		}

		// Validate password for regular users
		err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password))
		if err != nil {
			s.logger.Error("Invalid password", zap.Error(err))
			return nil, fmt.Errorf("invalid email or password")
		}
	}

	// Generate 6-digit OTP
	otp := generateOTP()

	// Create OTP token payload (stateless approach)
	now := time.Now().Unix()
	payload := &OTPTokenPayload{
		UserID: user.ID,
		Email:  user.Email,
		OTP:    otp,
		Exp:    now + 300, // 5 minutes expiration
	}

	// Sign the payload to create JWT token
	otpToken, err := s.generateOTPToken(payload)
	if err != nil {
		s.logger.Error("Failed to generate OTP token", zap.Error(err))
		return nil, fmt.Errorf("failed to generate OTP token")
	}

	// Send OTP via email
	if err := s.emailService.SendOTP(user.Email, otp, "Login"); err != nil {
		s.logger.Error("Failed to send OTP email", zap.Error(err))
	}

	s.logger.Info("OTP generated and sent (stateless)", zap.String("email", user.Email))

	return &LoginResponse{
		Message:  "OTP sent successfully. Check your terminal for OTP code.",
		OTPToken: otpToken,
	}, nil
}

// VerifyOTP validates the OTP using stateless JWT token
func (s *AuthService) VerifyOTP(ctx context.Context, req *VerifyOTPRequest) (*OTPVerifyResponse, error) {
	// Verify and decode the OTP token
	payload, err := s.verifyOTPToken(req.OTPToken)
	if err != nil {
		s.logger.Error("Invalid OTP token", zap.Error(err))
		return nil, fmt.Errorf("invalid or expired OTP token")
	}

	// Check if OTP is expired
	now := time.Now().Unix()
	if payload.Exp < now {
		s.logger.Error("OTP expired")
		return nil, fmt.Errorf("OTP has expired. Please request a new one")
	}

	// Verify OTP matches
	if payload.OTP != req.OTP {
		s.logger.Error("Invalid OTP", zap.String("provided", req.OTP))
		return nil, fmt.Errorf("invalid OTP code")
	}

	// Verify email matches
	if payload.Email != req.Email {
		s.logger.Error("Email mismatch", zap.String("token_email", payload.Email), zap.String("request_email", req.Email))
		return nil, fmt.Errorf("invalid request")
	}

	// Get user details
	var user *domain.User
	// Check if this is the hardcoded admin
	if payload.UserID == s.adminConfig.ID {
		// Create virtual admin user (doesn't exist in DB)
		user = &domain.User{
			ID:    s.adminConfig.ID,
			Email: s.adminConfig.Email,
			Name:  s.adminConfig.Name,
			Role:  s.adminConfig.Role,
		}
	} else {
		// Get regular user from database
		var err error
		user, err = s.userRepo.GetByID(ctx, payload.UserID)
		if err != nil {
			s.logger.Error("User not found", zap.Error(err))
			return nil, fmt.Errorf("user not found")
		}
	}

	s.logger.Info("OTP verified successfully (stateless)", zap.String("email", user.Email), zap.String("role", user.Role))

	return &OTPVerifyResponse{
		UserID: user.ID,
		Email:  user.Email,
		Name:   user.Name,
		Role:   user.Role,
	}, nil
}

// generateOTP creates a 6-digit OTP
func generateOTP() string {
	rand.Seed(time.Now().UnixNano())
	otp := rand.Intn(900000) + 100000 // Generate 6-digit number (100000-999999)
	return fmt.Sprintf("%06d", otp)
}

// generateOTPToken creates a signed JWT token containing OTP data
func (s *AuthService) generateOTPToken(payload *OTPTokenPayload) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": payload.UserID,
		"email":   payload.Email,
		"otp":     payload.OTP,
		"exp":     payload.Exp,
	})

	return token.SignedString([]byte(s.jwtSecret))
}

// verifyOTPToken verifies and decodes the OTP JWT token
func (s *AuthService) verifyOTPToken(tokenString string) (*OTPTokenPayload, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.jwtSecret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		payload := &OTPTokenPayload{
			UserID: claims["user_id"].(string),
			Email:  claims["email"].(string),
			OTP:    claims["otp"].(string),
			Exp:    int64(claims["exp"].(float64)),
		}
		return payload, nil
	}

	return nil, fmt.Errorf("invalid token")
}

// CacheSession stores user session in Redis cache
func (s *AuthService) CacheSession(ctx context.Context, token string, userID, email, name, role string, expiresAt time.Time) error {
	if s.sessionCache == nil {
		s.logger.Warn("Session cache not available, skipping cache")
		return nil
	}

	session := &cache.SessionData{
		UserID:    userID,
		Email:     email,
		Name:      name,
		Role:      role,
		CreatedAt: time.Now(),
		ExpiresAt: expiresAt,
	}

	return s.sessionCache.Set(ctx, token, session)
}

// InvalidateSession removes a session from cache (for logout)
func (s *AuthService) InvalidateSession(ctx context.Context, token string) error {
	if s.sessionCache == nil {
		return nil
	}
	return s.sessionCache.Delete(ctx, token)
}

// InvalidateAllUserSessions removes all sessions for a user (logout from all devices)
func (s *AuthService) InvalidateAllUserSessions(ctx context.Context, userID string) error {
	if s.sessionCache == nil {
		return nil
	}
	return s.sessionCache.InvalidateByUserID(ctx, userID)
}
