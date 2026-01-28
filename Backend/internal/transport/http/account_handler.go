package http

import (
	"encoding/json"
	"fraud-detection-engine/internal/domain"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

type AccountHandler struct {
	accountRepo domain.AccountRepository
	logger      *zap.Logger
}

func NewAccountHandler(accountRepo domain.AccountRepository, logger *zap.Logger) *AccountHandler {
	return &AccountHandler{
		accountRepo: accountRepo,
		logger:      logger,
	}
}

func (h *AccountHandler) RegisterRoutes(router chi.Router) {
	router.Post("/deposit", h.DepositFunds)
}

type DepositRequest struct {
	AccountNumber string `json:"account_number"`
	Amount        int64  `json:"amount"`
}

func (h *AccountHandler) DepositFunds(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Verify admin role
	role, ok := ctx.Value("role").(string)
	if !ok || role != "admin" {
		h.logger.Warn("Non-admin user attempted to deposit funds")
		h.respondError(w, "Admin access required", http.StatusForbidden)
		return
	}

	var req DepositRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error("Invalid request body", zap.Error(err))
		h.respondError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate inputs
	if req.AccountNumber == "" {
		h.respondError(w, "Account number is required", http.StatusBadRequest)
		return
	}

	if req.Amount <= 0 {
		h.respondError(w, "Amount must be greater than zero", http.StatusBadRequest)
		return
	}

	// Get account by account number
	account, err := h.accountRepo.GetByAccountNo(ctx, req.AccountNumber)
	if err != nil {
		h.logger.Error("Failed to find account", zap.String("account_number", req.AccountNumber), zap.Error(err))
		h.respondError(w, "Account not found", http.StatusNotFound)
		return
	}

	// Calculate new balance
	newBalance := account.Balance + req.Amount

	// Update balance
	if err := h.accountRepo.UpdateBalance(ctx, account.ID, newBalance); err != nil {
		h.logger.Error("Failed to update balance", zap.Error(err))
		h.respondError(w, "Failed to deposit funds", http.StatusInternalServerError)
		return
	}

	h.logger.Info("Funds deposited successfully",
		zap.String("account_number", req.AccountNumber),
		zap.String("account_id", account.ID),
		zap.Int64("previous_balance", account.Balance),
		zap.Int64("deposit_amount", req.Amount),
		zap.Int64("new_balance", newBalance))

	h.respondSuccess(w, map[string]interface{}{
		"account_number":   account.AccountNo,
		"previous_balance": account.Balance,
		"deposit_amount":   req.Amount,
		"new_balance":      newBalance,
	}, "Funds deposited successfully", http.StatusOK, "")
}

func (h *AccountHandler) respondSuccess(w http.ResponseWriter, data interface{}, message string, statusCode int, token string) {
	response := APIResponse{
		Header: APIHeader{
			StatusCode: statusCode,
			Message:    message,
			Token:      token,
			Timestamp:  time.Now().UTC().Format(time.RFC3339),
		},
		Body: data,
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(response)
}

func (h *AccountHandler) respondError(w http.ResponseWriter, message string, statusCode int) {
	response := APIResponse{
		Header: APIHeader{
			StatusCode: statusCode,
			Message:    message,
			Timestamp:  time.Now().UTC().Format(time.RFC3339),
		},
		Body: nil,
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(response)
}
