package middleware

import (
	"context"
	"fmt"
	"fraud-detection-engine/pkg/cache"
	"fraud-detection-engine/pkg/logger"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

type AuthMiddleware struct {
	jwtSecret    string
	sessionCache *cache.SessionCache
}

func NewAuthMiddleware(jwtSecret string, sessionCache *cache.SessionCache) *AuthMiddleware {
	return &AuthMiddleware{
		jwtSecret:    jwtSecret,
		sessionCache: sessionCache,
	}
}

func (am *AuthMiddleware) AuthorizeRequest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "missing authorization header", http.StatusUnauthorized)
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			http.Error(w, "invalid authorization header", http.StatusUnauthorized)
			return
		}

		tokenString := parts[1]
		claims := &Claims{}

		// Check session cache first if available
		if am.sessionCache != nil {
			cachedSession, err := am.sessionCache.Get(r.Context(), tokenString)
			if err != nil {
				// Log error but continue to JWT validation
				log := logger.Sugar()
				log.Warnw("Failed to check session cache", "error", err.Error())
			} else if cachedSession != nil {
				// Session found in cache, validate expiry
				if time.Now().Before(cachedSession.ExpiresAt) {
					// Valid cached session, refresh TTL and proceed
					am.sessionCache.Refresh(r.Context(), tokenString)
					ctx := context.WithValue(r.Context(), "userID", cachedSession.UserID)
					ctx = context.WithValue(ctx, "email", cachedSession.Email)
					ctx = context.WithValue(ctx, "role", cachedSession.Role)
					next.ServeHTTP(w, r.WithContext(ctx))
					return
				}
				// Session expired in cache, remove it
				am.sessionCache.Delete(r.Context(), tokenString)
			}
		}

		// Fallback to JWT validation if cache miss or cache unavailable
		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return []byte(am.jwtSecret), nil
		})

		if err != nil || !token.Valid {
			http.Error(w, "invalid token", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), "userID", claims.UserID)
		ctx = context.WithValue(ctx, "email", claims.Email)
		ctx = context.WithValue(ctx, "role", claims.Role)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// AdminOnly middleware ensures only admin users can access the route
func (am *AuthMiddleware) AdminOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		role, ok := r.Context().Value("role").(string)
		if !ok || role != "admin" {
			http.Error(w, "forbidden: admin access required", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func GenerateToken(userID string, email string, role string, jwtSecret string, expiryMinutes int) (string, error) {
	claims := &Claims{
		UserID: userID,
		Email:  email,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(expiryMinutes) * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(jwtSecret))
}

type LoggingMiddleware struct{}

func NewLoggingMiddleware() *LoggingMiddleware {
	return &LoggingMiddleware{}
}

func (lm *LoggingMiddleware) Log(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log := logger.Sugar()
		start := time.Now()

		log.Infow("Request started",
			"method", r.Method,
			"path", r.RequestURI,
			"ip", r.RemoteAddr)

		next.ServeHTTP(w, r)

		duration := time.Since(start)
		log.Infow("Request completed",
			"method", r.Method,
			"path", r.RequestURI,
			"duration_ms", duration.Milliseconds())
	})
}

type RateLimitMiddleware struct {
	requestsPerMinute int
}

func NewRateLimitMiddleware(requestsPerMinute int) *RateLimitMiddleware {
	return &RateLimitMiddleware{
		requestsPerMinute: requestsPerMinute,
	}
}

func (rlm *RateLimitMiddleware) RateLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", rlm.requestsPerMinute))
		next.ServeHTTP(w, r)
	})
}

type ReplayProtectionMiddleware struct {
	nonces map[string]time.Time
}

func NewReplayProtectionMiddleware() *ReplayProtectionMiddleware {
	return &ReplayProtectionMiddleware{
		nonces: make(map[string]time.Time),
	}
}

func (rpm *ReplayProtectionMiddleware) CheckNonce(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nonce := r.Header.Get("X-Nonce")
		timestamp := r.Header.Get("X-Timestamp")

		if nonce == "" || timestamp == "" {
			http.Error(w, "missing nonce or timestamp", http.StatusBadRequest)
			return
		}

		if _, exists := rpm.nonces[nonce]; exists {
			http.Error(w, "replay attack detected", http.StatusBadRequest)
			return
		}

		rpm.nonces[nonce] = time.Now()

		next.ServeHTTP(w, r)
	})
}
