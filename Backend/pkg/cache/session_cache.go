package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

// SessionData represents cached session information
type SessionData struct {
	UserID    string    `json:"user_id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

// SessionCache handles Redis-based session caching
type SessionCache struct {
	client *redis.Client
	logger *zap.Logger
	ttl    time.Duration
}

// NewSessionCache creates a new session cache instance
func NewSessionCache(client *redis.Client, logger *zap.Logger, ttl time.Duration) *SessionCache {
	if ttl == 0 {
		ttl = 24 * time.Hour // Default 24 hours
	}
	return &SessionCache{
		client: client,
		logger: logger,
		ttl:    ttl,
	}
}

// Set caches a session with the given token as key
func (sc *SessionCache) Set(ctx context.Context, token string, session *SessionData) error {
	if sc.client == nil {
		sc.logger.Warn("Redis client is nil, skipping session cache")
		return nil
	}

	key := fmt.Sprintf("session:%s", token)
	data, err := json.Marshal(session)
	if err != nil {
		sc.logger.Error("Failed to marshal session data", zap.Error(err))
		return fmt.Errorf("failed to marshal session: %w", err)
	}

	err = sc.client.Set(ctx, key, data, sc.ttl).Err()
	if err != nil {
		sc.logger.Error("Failed to cache session", zap.Error(err), zap.String("key", key))
		return fmt.Errorf("failed to cache session: %w", err)
	}

	sc.logger.Info("Session cached successfully",
		zap.String("user_id", session.UserID),
		zap.String("email", session.Email),
		zap.Duration("ttl", sc.ttl))
	return nil
}

// Get retrieves a cached session by token
func (sc *SessionCache) Get(ctx context.Context, token string) (*SessionData, error) {
	if sc.client == nil {
		sc.logger.Warn("Redis client is nil, skipping session cache lookup")
		return nil, fmt.Errorf("redis not available")
	}

	key := fmt.Sprintf("session:%s", token)
	data, err := sc.client.Get(ctx, key).Result()
	if err == redis.Nil {
		// Key does not exist - not an error, just not cached
		return nil, nil
	}
	if err != nil {
		sc.logger.Error("Failed to get cached session", zap.Error(err), zap.String("key", key))
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	var session SessionData
	if err := json.Unmarshal([]byte(data), &session); err != nil {
		sc.logger.Error("Failed to unmarshal session data", zap.Error(err))
		return nil, fmt.Errorf("failed to unmarshal session: %w", err)
	}

	// Check if session has expired
	if time.Now().After(session.ExpiresAt) {
		sc.logger.Info("Cached session expired, removing", zap.String("user_id", session.UserID))
		sc.Delete(ctx, token)
		return nil, nil
	}

	return &session, nil
}

// Delete removes a cached session
func (sc *SessionCache) Delete(ctx context.Context, token string) error {
	if sc.client == nil {
		return nil
	}

	key := fmt.Sprintf("session:%s", token)
	err := sc.client.Del(ctx, key).Err()
	if err != nil {
		sc.logger.Error("Failed to delete cached session", zap.Error(err), zap.String("key", key))
		return fmt.Errorf("failed to delete session: %w", err)
	}

	sc.logger.Info("Session deleted from cache", zap.String("key", key))
	return nil
}

// Invalidate removes a session by user ID (useful for logout from all devices)
func (sc *SessionCache) InvalidateByUserID(ctx context.Context, userID string) error {
	if sc.client == nil {
		return nil
	}

	// Scan for all sessions belonging to this user
	pattern := "session:*"
	iter := sc.client.Scan(ctx, 0, pattern, 0).Iterator()

	deletedCount := 0
	for iter.Next(ctx) {
		key := iter.Val()
		data, err := sc.client.Get(ctx, key).Result()
		if err != nil {
			continue
		}

		var session SessionData
		if err := json.Unmarshal([]byte(data), &session); err != nil {
			continue
		}

		if session.UserID == userID {
			if err := sc.client.Del(ctx, key).Err(); err != nil {
				sc.logger.Error("Failed to delete session", zap.Error(err), zap.String("key", key))
			} else {
				deletedCount++
			}
		}
	}

	if err := iter.Err(); err != nil {
		return fmt.Errorf("error scanning sessions: %w", err)
	}

	sc.logger.Info("Invalidated user sessions", zap.String("user_id", userID), zap.Int("count", deletedCount))
	return nil
}

// Refresh extends the TTL of a cached session
func (sc *SessionCache) Refresh(ctx context.Context, token string) error {
	if sc.client == nil {
		return nil
	}

	key := fmt.Sprintf("session:%s", token)
	err := sc.client.Expire(ctx, key, sc.ttl).Err()
	if err != nil {
		sc.logger.Error("Failed to refresh session TTL", zap.Error(err), zap.String("key", key))
		return fmt.Errorf("failed to refresh session: %w", err)
	}

	sc.logger.Debug("Session TTL refreshed", zap.String("key", key), zap.Duration("ttl", sc.ttl))
	return nil
}
