package main

import (
	"context"
	"fmt"
	"fraud-detection-engine/config"
	"fraud-detection-engine/internal/repository"
	"fraud-detection-engine/internal/service"
	"fraud-detection-engine/internal/service/riskengine"
	httptransport "fraud-detection-engine/internal/transport/http"
	"fraud-detection-engine/pkg/cache"
	"fraud-detection-engine/pkg/database"
	"fraud-detection-engine/pkg/logger"
	"fraud-detection-engine/pkg/redis"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"go.uber.org/zap"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		fmt.Printf("Warning: .env file not found or could not be loaded: %v\n", err)
	}

	cfg := config.Load()

	if err := logger.Init(cfg.App.LogLevel); err != nil {
		fmt.Printf("Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer logger.Close()

	log := logger.Get()

	db, err := database.Init(&cfg.Database, log)
	if err != nil {
		log.Fatal("Failed to initialize database", zap.Error(err))
	}
	defer database.Close(db, log)

	redisClient, err := redis.Init(&cfg.Redis, log)
	if err != nil {
		log.Warn("Redis not available, continuing without it", zap.Error(err))
	} else {
		defer redis.Close(redisClient, log)
	}

	userRepo := repository.NewUserRepository(db)
	accountRepo := repository.NewAccountRepository(db)
	txnRepo := repository.NewTransactionRepository(db)
	eventRepo := repository.NewTransactionEventRepository(db)
	deviceRepo := repository.NewDeviceFingerprintRepository(db)
	ruleBreakdownRepo := repository.NewRuleBreakdownRepository(db)
	accountRequestRepo := repository.NewAccountRequestRepository(db)

	// Initialize email service with SMTP credentials
	emailService := service.NewEmailService(log, cfg.Email.User, cfg.Email.Password)

	// Initialize session cache (24 hour TTL)
	var sessionCache *cache.SessionCache
	if redisClient != nil {
		sessionCache = cache.NewSessionCache(redisClient, log, 24*time.Hour)
		log.Info("Session cache initialized with Redis")
	} else {
		log.Warn("Session cache disabled - Redis not available")
	}

	engine := riskengine.NewRiskEngine()
	// Updated scoring with Dynamic Large Amount rule (replaces static threshold)
	// Dynamic Amount: 35 points - checks if transaction is 2x user's average
	// Fallback threshold: 100,000 INR (1 lakh) if no transaction history exists
	// Velocity: 25 points, New Device: 20 points, Geo Anomaly: 20 points (total 100)
	engine.AddRule(riskengine.NewDynamicAmountRule(accountRepo, 2.0, 35, 100000))
	engine.AddRule(riskengine.NewVelocityRule(5, 5, 25))
	engine.AddRule(riskengine.NewNewDeviceRule(20))
	engine.AddRule(riskengine.NewGeoAnomalyRule(20))

	userService := service.NewUserService(userRepo, accountRepo, deviceRepo, emailService, &cfg.Admin, log)
	authService := service.NewAuthService(userRepo, emailService, sessionCache, cfg.JWT.Secret, &cfg.Admin, log)
	accountRequestService := service.NewAccountRequestService(accountRequestRepo, accountRepo, userRepo, emailService, log)

	// Initialize and start aggregate calculator service (runs every 2 minutes)
	aggregateCalcService := service.NewAggregateCalculatorService(txnRepo, accountRepo, log)
	aggregateCalcService.Start(context.Background(), 2*time.Minute)
	log.Info("Aggregate calculator service started", zap.Duration("interval", 2*time.Minute))

	txnService := service.NewTransactionService(
		txnRepo, accountRepo, userRepo, ruleBreakdownRepo, eventRepo, deviceRepo,
		emailService, engine, aggregateCalcService, log, cfg.JWT.Secret, "http://localhost:3000",
	)

	router := httptransport.NewRouter(userService, txnService, authService, accountRequestService, accountRepo, sessionCache, redisClient, cfg.JWT.Secret, log)

	server := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	go func() {
		log.Info("Starting server", zap.String("port", cfg.Server.Port))
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Server error", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("Shutting down server")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Error("Server shutdown error", zap.Error(err))
	}

	log.Info("Server stopped")
}
