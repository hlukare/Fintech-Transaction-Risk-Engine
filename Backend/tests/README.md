# API Testing Guide

This directory contains comprehensive tests for the FinTech Risk Score API.

## Test Structure

```
tests/
├── domain/              # Domain model tests
├── service/             # Service layer tests
│   └── riskengine/     # Risk engine rule tests
├── transport/
│   └── http/           # HTTP handler tests
│       ├── handler_test.go      # Basic endpoint tests
│       ├── advanced_test.go     # Advanced scenario tests
│       └── middleware/          # Middleware tests
└── integration/        # End-to-end integration tests
```

## Prerequisites

1. **PostgreSQL** - Running on localhost:5432
2. **Redis** - Running on localhost:6379
3. **Test Database** - Create with: `make db-test-setup`

## Running Tests

### All Tests
```bash
make test
```

### Unit Tests Only (Domain + Service)
```bash
make test-unit
```

### HTTP Handler Tests
```bash
make test-handlers
```

### Integration Tests
```bash
make test-integration
```

### Coverage Report
```bash
make test-coverage
```

## Test Database Setup

The tests use a separate database: `fraud_detection_test`

Create it with:
```bash
make db-test-setup
```

Or manually:
```bash
PGPASSWORD=harish createdb -U postgres fraud_detection_test
PGPASSWORD=harish psql -U postgres -d fraud_detection_test -f migrations/100_complete_schema.sql
```

## Test Configuration

Tests use these default configurations:
- Database: `postgres://postgres:harish@localhost:5432/fraud_detection_test?sslmode=disable`
- Redis: `localhost:6379` (DB 1 for tests)
- JWT Secret: `test-secret-key-for-testing-only`

## Available Test Cases

### Authentication Tests
- ✅ Login with valid credentials
- ✅ Verify OTP
- ✅ Unauthorized access
- ✅ Token validation

### User Management Tests
- ✅ Create user (Admin only)
- ✅ Get all users (Admin only)
- ✅ Get user by ID
- ✅ Get user accounts
- ✅ Admin-only access control

### Account Tests
- ✅ Create account
- ✅ Get account by ID
- ✅ Deposit funds (Admin only)
- ✅ Get user accounts
- ✅ Duplicate account number validation

### Transaction Tests
- ✅ Create transaction
- ✅ Get all user transactions
- ✅ Get all transactions (Admin)
- ✅ Get transaction by ID
- ✅ Evaluate transaction (fraud detection)
- ✅ Approve transaction
- ✅ Get transaction audit trail
- ✅ Insufficient balance validation
- ✅ Duplicate idempotency key validation

### Account Request Tests
- ✅ Create account request
- ✅ Get my requests
- ✅ Get pending requests (Admin)
- ✅ Get request by ID (Admin)
- ✅ Approve request (Admin)
- ✅ Reject request (Admin)

### Security Tests
- ✅ Unauthorized access rejection
- ✅ Admin-only endpoint protection
- ✅ JWT token validation
- ✅ Role-based access control

## Test Utilities

### Helper Functions

**setupTest(t)** - Initializes test context with:
- Database connection
- Redis connection
- Session cache
- All repositories and services
- HTTP router

**createTestUser(tc, email, role)** - Creates a test user

**createTestAccount(tc, userID)** - Creates a test account

**generateToken(userID, email, role)** - Generates JWT token

## Writing New Tests

Example test structure:

```go
func TestYourEndpoint(t *testing.T) {
    tc := setupTest(t)
    if tc == nil {
        return
    }
    defer tc.cleanup()

    // Setup test data
    user := createTestUser(t, tc, "test@example.com", "user")
    token := generateToken(user.ID, user.Email, user.Role)

    // Create request
    req := httptest.NewRequest("GET", "/api/v1/your-endpoint", nil)
    req.Header.Set("Authorization", "Bearer "+token)
    w := httptest.NewRecorder()

    // Execute
    tc.router.ServeHTTP(w, req)

    // Assert
    if w.Code != http.StatusOK {
        t.Errorf("Expected status 200, got %d", w.Code)
    }
}
```

## CI/CD Integration

Tests can be run in CI/CD pipelines:

```yaml
# GitHub Actions example
- name: Run tests
  run: |
    make db-test-setup
    make test
```

## Troubleshooting

### Database Connection Issues
```bash
# Check PostgreSQL is running
sudo systemctl status postgresql

# Verify connection
psql -U postgres -d fraud_detection_test -c "SELECT 1"
```

### Redis Connection Issues
```bash
# Check Redis is running
sudo systemctl status redis

# Test connection
redis-cli ping
```

### Test Database Out of Sync
```bash
# Recreate test database
make db-test-setup
```

## Performance

- Handler tests: ~2-5 seconds
- Integration tests: ~10-15 seconds
- Full test suite: ~20-30 seconds

## Coverage

Run coverage report to see test coverage:
```bash
make test-coverage
open coverage.html
```

Target: 80%+ coverage for critical paths
