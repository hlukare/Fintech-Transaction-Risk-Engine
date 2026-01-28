# Makefile for Fraud Detection Engine

.PHONY: help build run test test-unit test-handlers test-integration test-coverage clean generate-token db-migrate db-recreate db-clear db-test-setup

# Load environment variables from .env file
ifneq (,$(wildcard ./.env))
    include .env
    export
endif

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOTEST=$(GOCMD) test
GOCLEAN=$(GOCMD) clean
BINARY_NAME=fraud-api
BINARY_PATH=bin/$(BINARY_NAME)

# Database parameters from environment
DB_USER?=postgres
DB_PASSWORD?=postgres
DB_HOST?=localhost
DB_PORT?=5432
DB_NAME?=fraud_detection_db
DB_TEST_NAME?=fraud_detection_test

help:
	@echo "Fraud Detection Engine - Available Commands"
	@echo ""
	@echo "Development:"
	@echo "  make build              - Build the application"
	@echo "  make run                - Run the application"
	@echo "  make test               - Run all tests"
	@echo "  make test-unit          - Run unit tests only"
	@echo "  make test-handlers      - Run HTTP handler tests"
	@echo "  make test-integration   - Run integration tests"
	@echo "  make test-coverage      - Run tests with coverage"
	@echo ""
	@echo "Database:"
	@echo "  make db-migrate         - Run database migrations"
	@echo "  make db-recreate        - Drop and recreate database"
	@echo "  make db-clear           - Clear all table data (keep schema)"
	@echo "  make db-test-setup      - Setup test database"
	@echo ""
	@echo "Utilities:"
	@echo "  make generate-token     - Generate JWT token for testing"
	@echo "  make clean              - Clean build files"
	@echo ""

build:
	@echo "Building application..."
	$(GOBUILD) -v -o $(BINARY_PATH) ./cmd/config

run: build
	@echo "Starting application..."
	./$(BINARY_PATH)

test:
	@echo "Running all tests..."
	$(GOTEST) -v ./tests/...

test-unit:
	@echo "Running unit tests..."
	$(GOTEST) -v -short ./tests/domain/... ./tests/service/...

test-handlers:
	@echo "Running HTTP handler tests..."
	$(GOTEST) -v ./tests/transport/http/...

test-integration:
	@echo "Running integration tests..."
	$(GOTEST) -v ./tests/integration/...

test-coverage:
	@echo "Running tests with coverage..."
	$(GOTEST) -v -coverprofile=coverage.out ./tests/...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

db-migrate:
	@echo "Running database migrations..."
	@echo "Checking if database exists..."
	@PGPASSWORD=$(DB_PASSWORD) psql -U $(DB_USER) -h $(DB_HOST) -p $(DB_PORT) -lqt | cut -d \| -f 1 | grep -qw $(DB_NAME) || \
		(echo "Creating database $(DB_NAME)..." && PGPASSWORD=$(DB_PASSWORD) createdb -U $(DB_USER) -h $(DB_HOST) -p $(DB_PORT) $(DB_NAME))
	@echo "Running migrations on $(DB_NAME)..."
	@PGPASSWORD=$(DB_PASSWORD) psql -U $(DB_USER) -h $(DB_HOST) -p $(DB_PORT) -d $(DB_NAME) -f migrations/100_complete_schema.sql
	@echo "✓ Database migration completed successfully!"

db-recreate:
	@echo "Recreating database..."
	@PGPASSWORD=$(DB_PASSWORD) dropdb -U $(DB_USER) -h $(DB_HOST) -p $(DB_PORT) $(DB_NAME) || true
	@PGPASSWORD=$(DB_PASSWORD) createdb -U $(DB_USER) -h $(DB_HOST) -p $(DB_PORT) $(DB_NAME)
	@PGPASSWORD=$(DB_PASSWORD) psql -U $(DB_USER) -h $(DB_HOST) -p $(DB_PORT) -d $(DB_NAME) -f migrations/100_complete_schema.sql
	@echo "✓ Database recreated successfully!"

db-clear:
	@echo "Clearing all table data..."
	@PGPASSWORD=$(DB_PASSWORD) psql -U $(DB_USER) -h $(DB_HOST) -p $(DB_PORT) -d $(DB_NAME) -c "\
		SET session_replication_role = 'replica'; \
		TRUNCATE TABLE account_requests CASCADE; \
		TRUNCATE TABLE transaction_events CASCADE; \
		TRUNCATE TABLE rule_breakdown CASCADE; \
		TRUNCATE TABLE device_fingerprints CASCADE; \
		TRUNCATE TABLE transactions CASCADE; \
		TRUNCATE TABLE accounts CASCADE; \
		TRUNCATE TABLE users CASCADE; \
		SET session_replication_role = 'origin'; \
		SELECT 'All table data cleared successfully' AS status;" 2>/dev/null
	@echo "✓ All table data cleared (schema preserved)!"

db-test-setup:
	@echo "Setting up test database..."
	@PGPASSWORD=$(DB_PASSWORD) dropdb -U $(DB_USER) -h $(DB_HOST) -p $(DB_PORT) $(DB_TEST_NAME) || true
	@PGPASSWORD=$(DB_PASSWORD) createdb -U $(DB_USER) -h $(DB_HOST) -p $(DB_PORT) $(DB_TEST_NAME)
	@PGPASSWORD=$(DB_PASSWORD) psql -U $(DB_USER) -h $(DB_HOST) -p $(DB_PORT) -d $(DB_TEST_NAME) -f migrations/100_complete_schema.sql
	@echo "✓ Test database setup completed!"

generate-token:
	@$(GOCMD) run scripts/generate_token.go

clean:
	@echo "Cleaning..."
	$(GOCLEAN)
	rm -f $(BINARY_PATH)
	rm -f fraud-detection-engine
	rm -f coverage.out coverage.html
