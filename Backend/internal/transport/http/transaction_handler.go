package http

import (
	"encoding/json"
	"fmt"
	"fraud-detection-engine/internal/service"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

type TransactionHandler struct {
	txnService *service.TransactionService
	logger     *zap.Logger
}

func NewTransactionHandler(txnService *service.TransactionService, logger *zap.Logger) *TransactionHandler {
	return &TransactionHandler{
		txnService: txnService,
		logger:     logger,
	}
}

func (h *TransactionHandler) RegisterRoutes(router chi.Router) {
	router.Post("/transactions", h.CreateTransaction)
	router.Get("/transactions", h.GetAllUserTransactions)
	router.Get("/transactions/{id}", h.GetTransaction)
	router.Post("/transactions/{id}/evaluate", h.EvaluateTransaction)
	router.Get("/transactions/{id}/audit", h.GetTransactionAudit)
	// Note: verify-transaction, approve-email, reject-email routes are registered in router.go as public endpoints
}

func (h *TransactionHandler) RegisterAdminRoutes(router chi.Router) {
	router.Get("/admin/transactions", h.GetAllTransactions)
}

type CreateTransactionRequest struct {
	AccountID            string   `json:"account_id"`
	SenderAmount         int64    `json:"sender_amount"` // Amount in INR
	Currency             string   `json:"currency"`      // Must be "INR"
	RecipientAccount     string   `json:"recipient_account"`
	IdempotencyKey       string   `json:"idempotency_key"`
	DeviceInfo           string   `json:"device_info,omitempty"`
	PaymentMethod        string   `json:"payment_method,omitempty"`
	TransactionLatitude  *float64 `json:"transaction_latitude,omitempty"`
	TransactionLongitude *float64 `json:"transaction_longitude,omitempty"`
}

type TransactionResponseData struct {
	ID        string `json:"id"`
	Status    string `json:"status"`
	RiskScore int    `json:"risk_score,omitempty"`
	CreatedAt int64  `json:"created_at"`
}

type FraudScoreResponse struct {
	ID                string `json:"id"`
	TransactionID     string `json:"transaction_id"`
	RiskScore         int    `json:"risk_score"`
	Decision          string `json:"decision"`
	VerificationToken string `json:"verification_token,omitempty"`
	CreatedAt         int64  `json:"created_at"`
}

type AuditEventResponse struct {
	ID            string  `json:"id"`
	TransactionID string  `json:"transaction_id"`
	EventType     string  `json:"event_type"`
	OldStatus     *string `json:"old_status"` // Nullable
	NewStatus     string  `json:"new_status"`
	CreatedAt     int64   `json:"created_at"`
}

func (h *TransactionHandler) CreateTransaction(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req CreateTransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Get user ID from context (set by auth middleware)
	userID, ok := ctx.Value("userID").(string)
	if !ok {
		h.logger.Error("User ID not found in context")
		h.respondError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	serviceReq := &service.CreateTransactionRequest{
		UserID:               userID, // Pass userID for automatic account lookup
		AccountID:            req.AccountID,
		SenderAmount:         req.SenderAmount,
		Currency:             req.Currency,
		RecipientAccount:     req.RecipientAccount,
		IdempotencyKey:       req.IdempotencyKey,
		DeviceInfo:           req.DeviceInfo,
		PaymentMethod:        req.PaymentMethod,
		TransactionLatitude:  req.TransactionLatitude,
		TransactionLongitude: req.TransactionLongitude,
	}

	txn, err := h.txnService.CreateTransaction(r.Context(), serviceReq)
	if err != nil {
		h.logger.Error("Failed to create transaction", zap.Error(err))
		h.respondError(w, err.Error(), http.StatusBadRequest)
		return
	}

	h.respondSuccess(w, txn, "Transaction created successfully", http.StatusCreated, "")
}

func (h *TransactionHandler) GetAllTransactions(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	txns, err := h.txnService.GetAllTransactions(ctx)
	if err != nil {
		h.logger.Error("Failed to fetch all transactions", zap.Error(err))
		h.respondError(w, "Failed to fetch transactions", http.StatusInternalServerError)
		return
	}

	h.respondSuccess(w, map[string]interface{}{
		"transactions": txns,
		"count":        len(txns),
	}, "All transactions retrieved successfully", http.StatusOK, "")
}

func (h *TransactionHandler) GetAllUserTransactions(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Get user ID from context
	userID, ok := ctx.Value("userID").(string)
	if !ok {
		h.logger.Error("User ID not found in context")
		h.respondError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	txns, err := h.txnService.GetAllUserTransactions(ctx, userID)
	if err != nil {
		h.logger.Error("Failed to fetch user transactions", zap.Error(err))
		h.respondError(w, "Failed to fetch transactions", http.StatusInternalServerError)
		return
	}

	h.respondSuccess(w, map[string]interface{}{
		"transactions": txns,
		"count":        len(txns),
	}, "Transactions retrieved successfully", http.StatusOK, "")
}

func (h *TransactionHandler) GetTransaction(w http.ResponseWriter, r *http.Request) {
	txnID := chi.URLParam(r, "id")

	txn, err := h.txnService.GetTransaction(r.Context(), txnID)
	if err != nil {
		h.logger.Error("Failed to fetch transaction", zap.Error(err))
		h.respondError(w, "Transaction not found", http.StatusNotFound)
		return
	}

	h.respondSuccess(w, txn, "Transaction retrieved successfully", http.StatusOK, "")
}

func (h *TransactionHandler) EvaluateTransaction(w http.ResponseWriter, r *http.Request) {
	txnID := chi.URLParam(r, "id")

	txn, err := h.txnService.EvaluateTransaction(r.Context(), txnID)
	if err != nil {
		h.logger.Error("Failed to evaluate transaction", zap.Error(err))
		h.respondError(w, "Failed to evaluate transaction", http.StatusInternalServerError)
		return
	}

	// Build response from transaction data
	response := map[string]interface{}{
		"id":             txn.ID,
		"transaction_id": txn.ID,
		"risk_score":     txn.RiskScore,
		"decision":       txn.Decision,
		"status":         txn.Status,
		"created_at":     txn.CreatedAt,
	}

	// Customize message based on decision
	message := "Transaction evaluated successfully"
	if txn.Decision != nil && *txn.Decision == "APPROVED" && txn.RiskScore != nil && *txn.RiskScore == 0 {
		message = "Transaction already approved"
	}

	h.respondSuccess(w, response, message, http.StatusOK, "")
}

func (h *TransactionHandler) GetTransactionAudit(w http.ResponseWriter, r *http.Request) {
	txnID := chi.URLParam(r, "id")

	events, err := h.txnService.GetTransactionAudit(r.Context(), txnID)
	if err != nil {
		h.logger.Error("Failed to fetch transaction audit", zap.Error(err))
		h.respondError(w, "Failed to fetch audit trail", http.StatusInternalServerError)
		return
	}

	var responses []*AuditEventResponse
	for _, event := range events {
		responses = append(responses, &AuditEventResponse{
			ID:            event.ID,
			TransactionID: event.TransactionID,
			EventType:     event.EventType,
			OldStatus:     event.OldStatus,
			NewStatus:     event.NewStatus,
			CreatedAt:     event.CreatedAt,
		})
	}

	h.respondSuccess(w, responses, "Audit trail retrieved successfully", http.StatusOK, "")
}

func (h *TransactionHandler) respondSuccess(w http.ResponseWriter, data interface{}, message string, statusCode int, token string) {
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

// VerifyTransaction handles transaction verification via email link
func (h *TransactionHandler) VerifyTransaction(w http.ResponseWriter, r *http.Request) {
	// Get query parameters
	txnID := r.URL.Query().Get("txn")
	expStr := r.URL.Query().Get("exp")
	signature := r.URL.Query().Get("sig")

	if txnID == "" || expStr == "" || signature == "" {
		h.respondError(w, "Missing verification parameters", http.StatusBadRequest)
		return
	}

	// Parse expiry time
	var expiryTime int64
	if _, err := fmt.Sscanf(expStr, "%d", &expiryTime); err != nil {
		h.respondError(w, "Invalid expiry time", http.StatusBadRequest)
		return
	}

	// Verify the transaction
	if err := h.txnService.VerifyTransaction(r.Context(), txnID, expiryTime, signature); err != nil {
		h.logger.Error("Transaction verification failed", zap.Error(err))
		h.respondError(w, err.Error(), http.StatusBadRequest)
		return
	}

	h.respondSuccess(w, map[string]interface{}{
		"transaction_id": txnID,
		"status":         "VERIFIED",
		"message":        "Transaction has been verified and approved",
	}, "Transaction verified successfully", http.StatusOK, "")
}

// ApproveTransaction handles transaction approval via authenticated user action (REMOVED - use email only)
// This endpoint is removed as per new requirement - users must approve via email link
func (h *TransactionHandler) ApproveTransaction(w http.ResponseWriter, r *http.Request) {
	h.respondError(w, "Please use the approval link sent to your email", http.StatusBadRequest)
}

// ApproveTransactionViaEmail handles transaction approval via email link (public endpoint)
func (h *TransactionHandler) ApproveTransactionViaEmail(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Get query parameters
	txnID := r.URL.Query().Get("txn")
	expStr := r.URL.Query().Get("exp")
	signature := r.URL.Query().Get("sig")

	if txnID == "" || expStr == "" || signature == "" {
		h.respondError(w, "Missing required parameters", http.StatusBadRequest)
		return
	}

	// Parse expiry time
	var expiryTime int64
	if _, err := fmt.Sscanf(expStr, "%d", &expiryTime); err != nil {
		h.respondError(w, "Invalid expiry time", http.StatusBadRequest)
		return
	}

	// Verify and approve the transaction
	if err := h.txnService.VerifyTransaction(ctx, txnID, expiryTime, signature); err != nil {
		h.logger.Error("Transaction approval failed",
			zap.String("txn_id", txnID),
			zap.Error(err))
		h.respondError(w, err.Error(), http.StatusBadRequest)
		return
	}

	h.respondSuccess(w, map[string]interface{}{
		"transaction_id": txnID,
		"status":         "VERIFIED",
		"message":        "Transaction has been approved successfully",
	}, "Transaction approved successfully", http.StatusOK, "")
}

// RejectTransactionViaEmail handles transaction rejection via email link (public endpoint)
func (h *TransactionHandler) RejectTransactionViaEmail(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Get query parameters
	txnID := r.URL.Query().Get("txn")
	expStr := r.URL.Query().Get("exp")
	signature := r.URL.Query().Get("sig")

	if txnID == "" || expStr == "" || signature == "" {
		h.respondError(w, "Missing required parameters", http.StatusBadRequest)
		return
	}

	// Parse expiry time
	var expiryTime int64
	if _, err := fmt.Sscanf(expStr, "%d", &expiryTime); err != nil {
		h.respondError(w, "Invalid expiry time", http.StatusBadRequest)
		return
	}

	// Reject the transaction
	if err := h.txnService.RejectTransaction(ctx, txnID, expiryTime, signature); err != nil {
		h.logger.Error("Transaction rejection failed",
			zap.String("txn_id", txnID),
			zap.Error(err))
		h.respondError(w, err.Error(), http.StatusBadRequest)
		return
	}

	h.respondSuccess(w, map[string]interface{}{
		"transaction_id": txnID,
		"status":         "REJECTED",
		"message":        "Transaction has been rejected successfully",
	}, "Transaction rejected successfully", http.StatusOK, "")
}

// GetTransactionForVerification returns basic transaction details for the verification page
// This is a public endpoint secured by HMAC signature validation
func (h *TransactionHandler) GetTransactionForVerification(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Get query parameters
	txnID := r.URL.Query().Get("txn")
	expStr := r.URL.Query().Get("exp")
	signature := r.URL.Query().Get("sig")

	if txnID == "" || expStr == "" || signature == "" {
		h.respondError(w, "Missing required parameters", http.StatusBadRequest)
		return
	}

	// Parse expiry time
	var expiryTime int64
	if _, err := fmt.Sscanf(expStr, "%d", &expiryTime); err != nil {
		h.respondError(w, "Invalid expiry time", http.StatusBadRequest)
		return
	}

	// Get transaction details with HMAC validation
	txn, err := h.txnService.GetTransactionForVerification(ctx, txnID, expiryTime, signature)
	if err != nil {
		h.logger.Error("Failed to get transaction for verification",
			zap.String("txn_id", txnID),
			zap.Error(err))
		h.respondError(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Return basic transaction details (safe to expose with valid signature)
	h.respondSuccess(w, map[string]interface{}{
		"id":                     txn.ID,
		"sender_amount":          txn.SenderAmount,
		"currency":               txn.Currency,
		"recipient_account":      txn.RecipientAccount,
		"status":                 string(txn.Status),
		"payment_method":         txn.PaymentMethod,
		"device_info":            txn.DeviceInfo,
		"transaction_latitude":   txn.TransactionLatitude,
		"transaction_longitude":  txn.TransactionLongitude,
		"created_at":             txn.CreatedAt,
	}, "Transaction details retrieved successfully", http.StatusOK, "")
}

func (h *TransactionHandler) respondError(w http.ResponseWriter, message string, statusCode int) {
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
