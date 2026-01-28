package http

import (
	"encoding/json"
	"fraud-detection-engine/internal/service"
	"fraud-detection-engine/internal/transport/http/middleware"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

type AuthHandler struct {
	authService *service.AuthService
	jwtSecret   string
	logger      *zap.Logger
}

func NewAuthHandler(authService *service.AuthService, jwtSecret string, logger *zap.Logger) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		jwtSecret:   jwtSecret,
		logger:      logger,
	}
}

func (h *AuthHandler) RegisterRoutes(router chi.Router) {
	router.Post("/login", h.Login)
	router.Post("/verify-otp", h.VerifyOTP)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req service.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate input
	if req.Email == "" || req.Password == "" {
		h.respondError(w, "Email and password are required", http.StatusBadRequest)
		return
	}

	resp, err := h.authService.Login(r.Context(), &req)
	if err != nil {
		h.logger.Error("Login failed", zap.Error(err))

		// Check if it's invalid credentials
		if strings.Contains(err.Error(), "invalid email or password") {
			h.respondError(w, "Invalid email or password", http.StatusUnauthorized)
			return
		}

		h.respondError(w, "Login failed", http.StatusInternalServerError)
		return
	}

	h.respondSuccess(w, resp, "OTP sent successfully. Please verify OTP to complete login.", http.StatusOK, "")
}

func (h *AuthHandler) VerifyOTP(w http.ResponseWriter, r *http.Request) {
	var req service.VerifyOTPRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate input
	if req.Email == "" || req.OTP == "" || req.OTPToken == "" {
		h.respondError(w, "Email, OTP, and OTP token are required", http.StatusBadRequest)
		return
	}

	resp, err := h.authService.VerifyOTP(r.Context(), &req)
	if err != nil {
		h.logger.Error("OTP verification failed", zap.Error(err))

		// Check specific error types
		errMsg := err.Error()
		if strings.Contains(errMsg, "invalid OTP") || strings.Contains(errMsg, "expired") {
			h.respondError(w, err.Error(), http.StatusUnauthorized)
			return
		}

		h.respondError(w, "OTP verification failed", http.StatusInternalServerError)
		return
	}

	// Generate JWT token after successful OTP verification
	token, err := middleware.GenerateToken(resp.UserID, resp.Email, resp.Role, h.jwtSecret, 1440) // 24 hours
	if err != nil {
		h.logger.Error("Failed to generate token", zap.Error(err))
		h.respondError(w, "Failed to generate authentication token", http.StatusInternalServerError)
		return
	}

	// Cache the session in Redis
	expiresAt := time.Now().Add(24 * time.Hour)
	if err := h.authService.CacheSession(r.Context(), token, resp.UserID, resp.Email, resp.Name, resp.Role, expiresAt); err != nil {
		h.logger.Warn("Failed to cache session", zap.Error(err))
		// Continue even if caching fails - not critical
	}

	// Wrap response in user field to match frontend expectations
	responseBody := map[string]interface{}{
		"user": map[string]interface{}{
			"id":    resp.UserID,
			"email": resp.Email,
			"name":  resp.Name,
			"role":  resp.Role,
		},
	}

	h.respondSuccess(w, responseBody, "Login successful", http.StatusOK, token)
}

func (h *AuthHandler) respondSuccess(w http.ResponseWriter, data interface{}, message string, statusCode int, token string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := APIResponse{
		Header: APIHeader{
			StatusCode: statusCode,
			Message:    message,
			Token:      token,
			Timestamp:  time.Now().UTC().Format(time.RFC3339),
		},
		Body: data,
	}

	json.NewEncoder(w).Encode(response)
}

func (h *AuthHandler) respondError(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := APIResponse{
		Header: APIHeader{
			StatusCode: statusCode,
			Message:    message,
			Timestamp:  time.Now().UTC().Format(time.RFC3339),
		},
		Body: nil,
	}

	json.NewEncoder(w).Encode(response)
}
