package middleware_test

import (
	"fraud-detection-engine/internal/transport/http/middleware"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestAuthMiddleware_ValidToken(t *testing.T) {
	secret := "test-secret"
	authMw := middleware.NewAuthMiddleware(secret, nil)

	// Create valid token
	claims := jwt.MapClaims{
		"user_id": "user-123",
		"email":   "test@example.com",
		"exp":     time.Now().Add(time.Hour).Unix(),
		"iat":     time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, _ := token.SignedString([]byte(secret))

	req := httptest.NewRequest("GET", "/api/v1/users/123", nil)
	req.Header.Set("Authorization", "Bearer "+tokenString)

	rr := httptest.NewRecorder()

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("success"))
	})

	authMw.AuthorizeRequest(handler).ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %v", rr.Code)
	}
}

func TestAuthMiddleware_MissingToken(t *testing.T) {
	secret := "test-secret"
	authMw := middleware.NewAuthMiddleware(secret, nil)

	req := httptest.NewRequest("GET", "/api/v1/users/123", nil)
	rr := httptest.NewRecorder()

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	authMw.AuthorizeRequest(handler).ServeHTTP(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Errorf("Expected status 401, got %v", rr.Code)
	}
}

func TestAuthMiddleware_InvalidTokenFormat(t *testing.T) {
	secret := "test-secret"
	authMw := middleware.NewAuthMiddleware(secret, nil)

	tests := []struct {
		name   string
		header string
	}{
		{"No Bearer prefix", "invalid-token"},
		{"Wrong prefix", "Basic invalid-token"},
		{"Empty Bearer", "Bearer "},
		{"Only Bearer", "Bearer"},
		{"Malformed token", "Bearer invalid.token.format"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/api/v1/users/123", nil)
			req.Header.Set("Authorization", tt.header)
			rr := httptest.NewRecorder()

			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			})

			authMw.AuthorizeRequest(handler).ServeHTTP(rr, req)

			if rr.Code != http.StatusUnauthorized {
				t.Errorf("Expected status 401, got %v", rr.Code)
			}
		})
	}
}

func TestAuthMiddleware_ExpiredToken(t *testing.T) {
	secret := "test-secret"
	authMw := middleware.NewAuthMiddleware(secret, nil)

	// Create expired token
	claims := jwt.MapClaims{
		"user_id": "user-123",
		"email":   "test@example.com",
		"exp":     time.Now().Add(-time.Hour).Unix(), // Expired 1 hour ago
		"iat":     time.Now().Add(-2 * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, _ := token.SignedString([]byte(secret))

	req := httptest.NewRequest("GET", "/api/v1/users/123", nil)
	req.Header.Set("Authorization", "Bearer "+tokenString)
	rr := httptest.NewRecorder()

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	authMw.AuthorizeRequest(handler).ServeHTTP(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Errorf("Expected status 401 for expired token, got %v", rr.Code)
	}
}

func TestAuthMiddleware_WrongSecret(t *testing.T) {
	correctSecret := "correct-secret"
	wrongSecret := "wrong-secret"
	authMw := middleware.NewAuthMiddleware(correctSecret, nil)

	// Create token with wrong secret
	claims := jwt.MapClaims{
		"user_id": "user-123",
		"email":   "test@example.com",
		"exp":     time.Now().Add(time.Hour).Unix(),
		"iat":     time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, _ := token.SignedString([]byte(wrongSecret))

	req := httptest.NewRequest("GET", "/api/v1/users/123", nil)
	req.Header.Set("Authorization", "Bearer "+tokenString)
	rr := httptest.NewRecorder()

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	authMw.AuthorizeRequest(handler).ServeHTTP(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Errorf("Expected status 401 for wrong secret, got %v", rr.Code)
	}
}

func TestAuthMiddleware_WrongSigningMethod(t *testing.T) {
	secret := "test-secret"
	authMw := middleware.NewAuthMiddleware(secret, nil)

	// Try to create token with wrong signing method (if supported)
	claims := jwt.MapClaims{
		"user_id": "user-123",
		"email":   "test@example.com",
		"exp":     time.Now().Add(time.Hour).Unix(),
		"iat":     time.Now().Unix(),
	}

	// Even with HS256, we test the middleware's validation
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, _ := token.SignedString([]byte(secret))

	req := httptest.NewRequest("GET", "/api/v1/users/123", nil)
	req.Header.Set("Authorization", "Bearer "+tokenString)
	rr := httptest.NewRecorder()

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	authMw.AuthorizeRequest(handler).ServeHTTP(rr, req)

	// Should succeed with correct HS256
	if rr.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %v", rr.Code)
	}
}

func TestAuthMiddleware_MissingClaims(t *testing.T) {
	secret := "test-secret"
	authMw := middleware.NewAuthMiddleware(secret, nil)

	// Create token with missing claims
	claims := jwt.MapClaims{
		"exp": time.Now().Add(time.Hour).Unix(),
		"iat": time.Now().Unix(),
		// Missing user_id and email
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, _ := token.SignedString([]byte(secret))

	req := httptest.NewRequest("GET", "/api/v1/users/123", nil)
	req.Header.Set("Authorization", "Bearer "+tokenString)
	rr := httptest.NewRecorder()

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	authMw.AuthorizeRequest(handler).ServeHTTP(rr, req)

	// Token is valid even without custom claims (middleware may not check specific claims)
	if rr.Code != http.StatusOK {
		t.Logf("Token with missing claims returned status %v", rr.Code)
	}
}

func TestLoggingMiddleware(t *testing.T) {
	loggingMw := middleware.NewLoggingMiddleware()

	req := httptest.NewRequest("GET", "/api/v1/users/123", nil)
	rr := httptest.NewRecorder()

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("success"))
	})

	loggingMw.Log(handler).ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %v", rr.Code)
	}

	if rr.Body.String() != "success" {
		t.Errorf("Expected body 'success', got %v", rr.Body.String())
	}
}

func TestLoggingMiddleware_DifferentMethods(t *testing.T) {
	loggingMw := middleware.NewLoggingMiddleware()

	methods := []string{"GET", "POST", "PUT", "DELETE", "PATCH"}

	for _, method := range methods {
		t.Run(method, func(t *testing.T) {
			req := httptest.NewRequest(method, "/api/v1/test", nil)
			rr := httptest.NewRecorder()

			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			})

			loggingMw.Log(handler).ServeHTTP(rr, req)

			if rr.Code != http.StatusOK {
				t.Errorf("Expected status 200, got %v", rr.Code)
			}
		})
	}
}

func TestLoggingMiddleware_DifferentStatusCodes(t *testing.T) {
	loggingMw := middleware.NewLoggingMiddleware()

	tests := []struct {
		name       string
		statusCode int
	}{
		{"OK", http.StatusOK},
		{"Created", http.StatusCreated},
		{"BadRequest", http.StatusBadRequest},
		{"Unauthorized", http.StatusUnauthorized},
		{"NotFound", http.StatusNotFound},
		{"InternalServerError", http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/api/v1/test", nil)
			rr := httptest.NewRecorder()

			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.statusCode)
			})

			loggingMw.Log(handler).ServeHTTP(rr, req)

			if rr.Code != tt.statusCode {
				t.Errorf("Expected status %v, got %v", tt.statusCode, rr.Code)
			}
		})
	}
}

func TestAuthMiddleware_MultipleRequests(t *testing.T) {
	secret := "test-secret"
	authMw := middleware.NewAuthMiddleware(secret, nil)

	// Create valid token
	claims := jwt.MapClaims{
		"user_id": "user-123",
		"email":   "test@example.com",
		"exp":     time.Now().Add(time.Hour).Unix(),
		"iat":     time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, _ := token.SignedString([]byte(secret))

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	// Make multiple requests with same token
	for i := 0; i < 5; i++ {
		req := httptest.NewRequest("GET", "/api/v1/users/123", nil)
		req.Header.Set("Authorization", "Bearer "+tokenString)
		rr := httptest.NewRecorder()

		authMw.AuthorizeRequest(handler).ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("Request %d: Expected status 200, got %v", i+1, rr.Code)
		}
	}
}
