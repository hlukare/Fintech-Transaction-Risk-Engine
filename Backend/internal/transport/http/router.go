package http

import (
	"fraud-detection-engine/internal/domain"
	"fraud-detection-engine/internal/service"
	"fraud-detection-engine/internal/transport/http/middleware"
	"fraud-detection-engine/pkg/cache"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type Router struct {
	router                *chi.Mux
	userHandler           *UserHandler
	txnHandler            *TransactionHandler
	authHandler           *AuthHandler
	accountHandler        *AccountHandler
	accountRequestHandler *AccountRequestHandler
	authMiddleware        *middleware.AuthMiddleware
	loggingMiddleware     *middleware.LoggingMiddleware
	rateLimiter           *middleware.RateLimiter
	logger                *zap.Logger
}

func NewRouter(
	userService *service.UserService,
	txnService *service.TransactionService,
	authService *service.AuthService,
	accountRequestService *service.AccountRequestService,
	accountRepo domain.AccountRepository,
	sessionCache *cache.SessionCache,
	redisClient *redis.Client,
	jwtSecret string,
	logger *zap.Logger,
) *Router {
	r := chi.NewRouter()

	loggingMw := middleware.NewLoggingMiddleware()
	authMw := middleware.NewAuthMiddleware(jwtSecret, sessionCache)
	rateLimiter := middleware.NewRateLimiter(redisClient, logger, 60) // 60 requests per minute
	corsMw := middleware.NewCORSMiddleware("http://localhost:3000")

	userHandler := NewUserHandler(userService, jwtSecret, authMw, logger)
	txnHandler := NewTransactionHandler(txnService, logger)
	authHandler := NewAuthHandler(authService, jwtSecret, logger)
	accountHandler := NewAccountHandler(accountRepo, logger)
	accountRequestHandler := NewAccountRequestHandler(accountRequestService, logger)

	r.Use(loggingMw.Log)
	r.Use(corsMw.Handle)
	r.Use(rateLimiter.Limit) // Apply rate limiting globally

	// Auth endpoints (no authentication required)
	authHandler.RegisterRoutes(r)

	// Transaction verification endpoint (public, no auth required)
	r.Get("/verify-transaction", txnHandler.VerifyTransaction)
	
	// Email-based approval/rejection endpoints (public, no auth required - secured by HMAC signature)
	r.Post("/approve-email", txnHandler.ApproveTransactionViaEmail)
	r.Post("/reject-email", txnHandler.RejectTransactionViaEmail)
	r.Get("/transaction-details-for-verification", txnHandler.GetTransactionForVerification)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"header":{"status_code":200,"message":"Service is healthy","timestamp":"` + time.Now().UTC().Format(time.RFC3339) + `"},"body":{"status":"UP"}}`))
	})

	r.Route("/api/v1", func(apiRouter chi.Router) {
		apiRouter.Use(authMw.AuthorizeRequest)

		userHandler.RegisterRoutes(apiRouter)
		txnHandler.RegisterRoutes(apiRouter)

		// Admin-only routes
		apiRouter.Group(func(adminRouter chi.Router) {
			adminRouter.Use(authMw.AdminOnly)

			// Admin transaction endpoints
			txnHandler.RegisterAdminRoutes(adminRouter)

			// Admin account management endpoints
			accountHandler.RegisterRoutes(adminRouter.Route("/accounts", func(r chi.Router) {}))
		})

		// Account request endpoints for regular users
		apiRouter.Post("/account-requests", accountRequestHandler.CreateRequest)
		apiRouter.Get("/account-requests/my-requests", accountRequestHandler.GetMyRequests)

		// Admin-only account request endpoints
		apiRouter.Group(func(adminRouter chi.Router) {
			adminRouter.Use(authMw.AdminOnly)
			adminRouter.Get("/account-requests/pending", accountRequestHandler.GetPendingRequests)
			adminRouter.Get("/account-requests/{id}", accountRequestHandler.GetRequestByID)
			adminRouter.Post("/account-requests/{id}/approve", accountRequestHandler.ApproveRequest)
			adminRouter.Post("/account-requests/{id}/reject", accountRequestHandler.RejectRequest)
		})
	})

	return &Router{
		router:                r,
		userHandler:           userHandler,
		txnHandler:            txnHandler,
		authHandler:           authHandler,
		accountHandler:        accountHandler,
		accountRequestHandler: accountRequestHandler,
		authMiddleware:        authMw,
		loggingMiddleware:     loggingMw,
		rateLimiter:           rateLimiter,
		logger:                logger,
	}
}

func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.router.ServeHTTP(w, req)
}

func (r *Router) GetRouter() *chi.Mux {
	return r.router
}
