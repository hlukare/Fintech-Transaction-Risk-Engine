package database

import (
	"fmt"
	"fraud-detection-engine/config"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"go.uber.org/zap"
)

func Init(cfg *config.DatabaseConfig, logger *zap.Logger) (*sqlx.DB, error) {
	dsn := cfg.DSN()
	db, err := sqlx.Open("postgres", dsn)
	if err != nil {
		logger.Error("Failed to open database", zap.Error(err))
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		logger.Error("Failed to ping database", zap.Error(err))
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)

	logger.Info("Database connected successfully")
	return db, nil
}

func Close(db *sqlx.DB, logger *zap.Logger) error {
	if db != nil {
		if err := db.Close(); err != nil {
			logger.Error("Failed to close database", zap.Error(err))
			return err
		}
		logger.Info("Database connection closed")
	}
	return nil
}
