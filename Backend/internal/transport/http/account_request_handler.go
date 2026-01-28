package http

import (
	"encoding/json"
	"fraud-detection-engine/internal/service"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

type AccountRequestHandler struct {
	accountRequestService *service.AccountRequestService
	logger                *zap.Logger
}

func NewAccountRequestHandler(accountRequestService *service.AccountRequestService, logger *zap.Logger) *AccountRequestHandler {
	return &AccountRequestHandler{
		accountRequestService: accountRequestService,
		logger:                logger,
	}
}

func (h *AccountRequestHandler) respondError(w http.ResponseWriter, message string, statusCode int) {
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

func (h *AccountRequestHandler) respondSuccess(w http.ResponseWriter, data interface{}, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	response := APIResponse{
		Header: APIHeader{
			StatusCode: statusCode,
			Message:    message,
			Timestamp:  time.Now().UTC().Format(time.RFC3339),
		},
		Body: data,
	}
	json.NewEncoder(w).Encode(response)
}

// CreateRequest handles account creation requests from regular users
func (h *AccountRequestHandler) CreateRequest(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req service.AccountRequestCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error("Invalid request body", zap.Error(err))
		h.respondError(w, "Invalid request", http.StatusBadRequest)
		return
	}

	// Get user ID from context (set by auth middleware)
	userID, ok := ctx.Value("userID").(string)
	if !ok {
		h.logger.Error("User ID not found in context")
		h.respondError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Override user_id from request with authenticated user's ID
	req.UserID = userID

	response, err := h.accountRequestService.CreateRequest(ctx, &req)
	if err != nil {
		h.logger.Error("Failed to create account request", zap.Error(err))
		h.respondError(w, err.Error(), http.StatusBadRequest)
		return
	}

	h.respondSuccess(w, response, "Account request created successfully", http.StatusCreated)
}

// GetMyRequests returns account requests for the authenticated user
func (h *AccountRequestHandler) GetMyRequests(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, ok := ctx.Value("userID").(string)
	if !ok {
		h.logger.Error("User ID not found in context")
		h.respondError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	requests, err := h.accountRequestService.GetRequestsByUser(ctx, userID)
	if err != nil {
		h.logger.Error("Failed to get account requests", zap.Error(err))
		h.respondError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	h.respondSuccess(w, map[string]interface{}{
		"requests": requests,
	}, "Account requests retrieved successfully", http.StatusOK)
}

// GetPendingRequests returns all pending account requests (admin only)
func (h *AccountRequestHandler) GetPendingRequests(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	requests, err := h.accountRequestService.GetPendingRequests(ctx)
	if err != nil {
		h.logger.Error("Failed to get pending requests", zap.Error(err))
		h.respondError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	h.respondSuccess(w, map[string]interface{}{
		"requests": requests,
	}, "Pending requests retrieved successfully", http.StatusOK)
}

// GetRequestByID returns a specific account request (admin only)
func (h *AccountRequestHandler) GetRequestByID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	requestID := chi.URLParam(r, "id")

	request, err := h.accountRequestService.GetRequestByID(ctx, requestID)
	if err != nil {
		h.logger.Error("Failed to get request", zap.String("request_id", requestID), zap.Error(err))
		h.respondError(w, err.Error(), http.StatusNotFound)
		return
	}

	h.respondSuccess(w, request, "Request retrieved successfully", http.StatusOK)
}

// ApproveRequest approves an account request (admin only)
func (h *AccountRequestHandler) ApproveRequest(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	requestID := chi.URLParam(r, "id")

	// Get reviewer ID from context
	reviewerID, ok := ctx.Value("userID").(string)
	if !ok {
		h.logger.Error("User ID not found in context")
		h.respondError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	if err := h.accountRequestService.ApproveRequest(ctx, requestID, reviewerID); err != nil {
		h.logger.Error("Failed to approve request", zap.String("request_id", requestID), zap.Error(err))
		h.respondError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	h.respondSuccess(w, nil, "Account request approved successfully", http.StatusOK)
}

// RejectRequest rejects an account request (admin only)
func (h *AccountRequestHandler) RejectRequest(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	requestID := chi.URLParam(r, "id")

	var reqBody struct {
		Reason string `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		h.logger.Error("Invalid request body", zap.Error(err))
		h.respondError(w, "Invalid request", http.StatusBadRequest)
		return
	}

	if reqBody.Reason == "" {
		h.respondError(w, "Rejection reason is required", http.StatusBadRequest)
		return
	}

	// Get reviewer ID from context
	reviewerID, ok := ctx.Value("userID").(string)
	if !ok {
		h.logger.Error("User ID not found in context")
		h.respondError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	if err := h.accountRequestService.RejectRequest(ctx, requestID, reviewerID, reqBody.Reason); err != nil {
		h.logger.Error("Failed to reject request", zap.String("request_id", requestID), zap.Error(err))
		h.respondError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	h.respondSuccess(w, nil, "Account request rejected successfully", http.StatusOK)
}
