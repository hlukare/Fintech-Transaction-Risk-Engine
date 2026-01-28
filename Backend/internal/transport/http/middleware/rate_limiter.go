package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

// RateLimiter implements token bucket rate limiting using Redis
type RateLimiter struct {
	client         *redis.Client
	logger         *zap.Logger
	requestsPerMin int
	enabled        bool
}

// NewRateLimiter creates a new rate limiter instance
func NewRateLimiter(client *redis.Client, logger *zap.Logger, requestsPerMin int) *RateLimiter {
	enabled := client != nil
	if !enabled {
		logger.Warn("Redis not available, rate limiting disabled")
	}
	return &RateLimiter{
		client:         client,
		logger:         logger,
		requestsPerMin: requestsPerMin,
		enabled:        enabled,
	}
}

// Limit is the middleware handler for rate limiting
func (rl *RateLimiter) Limit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Skip if rate limiting is disabled
		if !rl.enabled {
			next.ServeHTTP(w, r)
			return
		}

		// Use IP address as the rate limit key
		clientIP := getClientIP(r)
		key := fmt.Sprintf("rate_limit:%s", clientIP)

		ctx := context.Background()
		allowed, remaining, resetTime, err := rl.checkRateLimit(ctx, key)
		if err != nil {
			rl.logger.Error("Rate limit check failed", zap.Error(err), zap.String("ip", clientIP))
			// On error, allow the request but log it
			next.ServeHTTP(w, r)
			return
		}

		// Set rate limit headers
		w.Header().Set("X-RateLimit-Limit", strconv.Itoa(rl.requestsPerMin))
		w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(remaining))
		w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(resetTime, 10))

		if !allowed {
			rl.logger.Warn("Rate limit exceeded", 
				zap.String("ip", clientIP),
				zap.Int("limit", rl.requestsPerMin))
			
			w.Header().Set("Retry-After", strconv.FormatInt(resetTime-time.Now().Unix(), 10))
			http.Error(w, "Rate limit exceeded. Please try again later.", http.StatusTooManyRequests)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// checkRateLimit implements sliding window rate limiting
func (rl *RateLimiter) checkRateLimit(ctx context.Context, key string) (allowed bool, remaining int, resetTime int64, err error) {
	now := time.Now()
	windowStart := now.Add(-1 * time.Minute).UnixNano()
	
	pipe := rl.client.Pipeline()
	
	// Remove old entries outside the current window
	pipe.ZRemRangeByScore(ctx, key, "0", fmt.Sprintf("%d", windowStart))
	
	// Count requests in current window
	countCmd := pipe.ZCard(ctx, key)
	
	// Add current request with timestamp
	pipe.ZAdd(ctx, key, redis.Z{
		Score:  float64(now.UnixNano()),
		Member: fmt.Sprintf("%d", now.UnixNano()),
	})
	
	// Set expiration to cleanup old keys (2 minutes to be safe)
	pipe.Expire(ctx, key, 2*time.Minute)
	
	_, err = pipe.Exec(ctx)
	if err != nil {
		return false, 0, 0, err
	}
	
	count := int(countCmd.Val())
	
	// Check if limit exceeded (count is before adding current request)
	allowed = count < rl.requestsPerMin
	remaining = rl.requestsPerMin - count - 1
	if remaining < 0 {
		remaining = 0
	}
	
	resetTime = now.Add(1 * time.Minute).Unix()
	
	return allowed, remaining, resetTime, nil
}

// getClientIP extracts the real client IP from the request
func getClientIP(r *http.Request) string {
	// Check X-Forwarded-For header first (for proxies/load balancers)
	xff := r.Header.Get("X-Forwarded-For")
	if xff != "" {
		// X-Forwarded-For can contain multiple IPs, take the first one
		return xff
	}
	
	// Check X-Real-IP header
	xri := r.Header.Get("X-Real-IP")
	if xri != "" {
		return xri
	}
	
	// Fall back to RemoteAddr
	return r.RemoteAddr
}

// ResetRateLimit manually resets the rate limit for a specific IP (admin function)
func (rl *RateLimiter) ResetRateLimit(ctx context.Context, clientIP string) error {
	if !rl.enabled {
		return fmt.Errorf("rate limiting not enabled")
	}
	
	key := fmt.Sprintf("rate_limit:%s", clientIP)
	err := rl.client.Del(ctx, key).Err()
	if err != nil {
		return fmt.Errorf("failed to reset rate limit: %w", err)
	}
	
	rl.logger.Info("Rate limit reset", zap.String("ip", clientIP))
	return nil
}

// GetRateLimitInfo returns current rate limit status for an IP
func (rl *RateLimiter) GetRateLimitInfo(ctx context.Context, clientIP string) (count int, limit int, err error) {
	if !rl.enabled {
		return 0, 0, fmt.Errorf("rate limiting not enabled")
	}
	
	key := fmt.Sprintf("rate_limit:%s", clientIP)
	now := time.Now()
	windowStart := now.Add(-1 * time.Minute).UnixNano()
	
	// Count requests in current window
	count64, err := rl.client.ZCount(ctx, key, fmt.Sprintf("%d", windowStart), "+inf").Result()
	if err != nil {
		return 0, 0, err
	}
	
	return int(count64), rl.requestsPerMin, nil
}
