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

type APIResponse struct {
	Header APIHeader   `json:"header"`
	Body   interface{} `json:"body"`
}

type APIHeader struct {
	StatusCode int    `json:"status_code"`
	Message    string `json:"message"`
	Token      string `json:"token,omitempty"`
	Timestamp  string `json:"timestamp"`
}

type UserHandler struct {
	userService    *service.UserService
	jwtSecret      string
	logger         *zap.Logger
	authMiddleware *middleware.AuthMiddleware
}

func NewUserHandler(userService *service.UserService, jwtSecret string, authMiddleware *middleware.AuthMiddleware, logger *zap.Logger) *UserHandler {
	return &UserHandler{
		userService:    userService,
		jwtSecret:      jwtSecret,
		authMiddleware: authMiddleware,
		logger:         logger,
	}
}

func (h *UserHandler) RegisterRoutes(router chi.Router) {
	// Admin-only routes
	router.With(h.authMiddleware.AdminOnly).Post("/users", h.CreateUser)
	router.With(h.authMiddleware.AdminOnly).Get("/users", h.GetAllUsers)

	// Regular authenticated routes
	router.Get("/users/{id}", h.GetUser)
	router.Post("/accounts", h.CreateAccount)
	router.Get("/accounts/{id}", h.GetAccount)
	router.Get("/users/{id}/accounts", h.GetUserAccounts)
}

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req service.CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	user, err := h.userService.CreateUser(r.Context(), &req)
	if err != nil {
		h.logger.Error("Failed to create user", zap.Error(err))

		// Check if it's a duplicate email error
		errMsg := err.Error()
		if strings.Contains(errMsg, "already exists") ||
			strings.Contains(errMsg, "duplicate key") ||
			strings.Contains(errMsg, "users_email_unique") {
			h.respondError(w, "User with this email already exists", http.StatusConflict)
			return
		}

		h.respondError(w, "Failed to create user", http.StatusInternalServerError)
		return
	}

	token, _ := middleware.GenerateToken(user.ID, user.Email, user.Role, h.jwtSecret, 1440)

	h.respondSuccess(w, user, "User created successfully", http.StatusCreated, token)
}

func (h *UserHandler) GetAllUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.userService.GetAllUsers(r.Context())
	if err != nil {
		h.logger.Error("Failed to fetch users", zap.Error(err))
		h.respondError(w, "Failed to fetch users", http.StatusInternalServerError)
		return
	}

	h.respondSuccess(w, map[string]interface{}{
		"users": users,
		"count": len(users),
	}, "Users retrieved successfully", http.StatusOK, "")
}

func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "id")

	user, err := h.userService.GetUser(r.Context(), userID)
	if err != nil {
		h.logger.Error("Failed to fetch user", zap.Error(err))
		h.respondError(w, "User not found", http.StatusNotFound)
		return
	}

	h.respondSuccess(w, user, "User retrieved successfully", http.StatusOK, "")
}

func (h *UserHandler) CreateAccount(w http.ResponseWriter, r *http.Request) {
	var req service.CreateAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	account, err := h.userService.CreateAccount(r.Context(), &req)
	if err != nil {
		h.logger.Error("Failed to create account", zap.Error(err))
		h.respondError(w, "Failed to create account", http.StatusInternalServerError)
		return
	}

	h.respondSuccess(w, account, "Account created successfully", http.StatusCreated, "")
}

func (h *UserHandler) GetAccount(w http.ResponseWriter, r *http.Request) {
	accountID := chi.URLParam(r, "id")

	account, err := h.userService.GetAccount(r.Context(), accountID)
	if err != nil {
		h.logger.Error("Failed to fetch account", zap.Error(err))
		h.respondError(w, "Account not found", http.StatusNotFound)
		return
	}

	h.respondSuccess(w, account, "Account retrieved successfully", http.StatusOK, "")
}

func (h *UserHandler) GetUserAccounts(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "id")

	accounts, err := h.userService.GetUserAccounts(r.Context(), userID)
	if err != nil {
		h.logger.Error("Failed to fetch accounts", zap.Error(err))
		h.respondError(w, "Failed to fetch accounts", http.StatusInternalServerError)
		return
	}

	h.respondSuccess(w, accounts, "Accounts retrieved successfully", http.StatusOK, "")
}

func (h *UserHandler) respondSuccess(w http.ResponseWriter, data interface{}, message string, statusCode int, token string) {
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

func (h *UserHandler) respondError(w http.ResponseWriter, message string, statusCode int) {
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
