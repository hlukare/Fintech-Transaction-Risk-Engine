package redis

import (
	"context"
	"fmt"
	"fraud-detection-engine/config"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

func Init(cfg *config.RedisConfig, logger *zap.Logger) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr(),
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	ctx := context.Background()
	if err := client.Ping(ctx).Err(); err != nil {
		logger.Error("Failed to connect to Redis", zap.Error(err))
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	logger.Info("Redis connected successfully")
	return client, nil
}

func Close(client *redis.Client, logger *zap.Logger) error {
	if client != nil {
		if err := client.Close(); err != nil {
			logger.Error("Failed to close Redis connection", zap.Error(err))
			return err
		}
		logger.Info("Redis connection closed")
	}
	return nil
}
