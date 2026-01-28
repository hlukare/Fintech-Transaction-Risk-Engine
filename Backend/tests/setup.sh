#!/bin/bash

# Test Setup Script for FinTech Risk Score API
# This script sets up the test environment

set -e

# Load environment variables from .env file if it exists
if [ -f "../.env" ]; then
    export $(cat ../.env | grep -v '^#' | xargs)
fi

# Database configuration from environment or defaults
DB_USER=${DB_USER:-postgres}
DB_PASSWORD=${DB_PASSWORD:-postgres}
DB_HOST=${DB_HOST:-localhost}
DB_PORT=${DB_PORT:-5432}
DB_TEST_NAME=${DB_TEST_NAME:-fraud_detection_test}

echo "=================================="
echo "FinTech Risk Score - Test Setup"
echo "=================================="
echo ""
echo "Database: $DB_TEST_NAME"
echo "User: $DB_USER"
echo "Host: $DB_HOST:$DB_PORT"
echo ""

# Colors
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Check PostgreSQL
echo "Checking PostgreSQL..."
if ! command -v psql &> /dev/null; then
    echo -e "${RED}✗ PostgreSQL not found${NC}"
    exit 1
fi
echo -e "${GREEN}✓ PostgreSQL found${NC}"

# Check Redis
echo "Checking Redis..."
if ! command -v redis-cli &> /dev/null; then
    echo -e "${YELLOW}⚠ Redis CLI not found (tests may fail)${NC}"
else
    if redis-cli ping &> /dev/null; then
        echo -e "${GREEN}✓ Redis running${NC}"
    else
        echo -e "${YELLOW}⚠ Redis not responding${NC}"
    fi
fi

# Setup test database
echo ""
echo "Setting up test database..."
PGPASSWORD=$DB_PASSWORD dropdb -U $DB_USER -h $DB_HOST -p $DB_PORT $DB_TEST_NAME 2>/dev/null || true
PGPASSWORD=$DB_PASSWORD createdb -U $DB_USER -h $DB_HOST -p $DB_PORT $DB_TEST_NAME

if [ $? -eq 0 ]; then
    echo -e "${GREEN}✓ Test database created${NC}"
else
    echo -e "${RED}✗ Failed to create test database${NC}"
    exit 1
fi

# Run migrations
echo "Running migrations on test database..."
PGPASSWORD=$DB_PASSWORD psql -U $DB_USER -h $DB_HOST -p $DB_PORT -d $DB_TEST_NAME -f migrations/100_complete_schema.sql > /dev/null 2>&1

if [ $? -eq 0 ]; then
    echo -e "${GREEN}✓ Migrations applied${NC}"
else
    echo -e "${RED}✗ Failed to apply migrations${NC}"
    exit 1
fi

# Verify tables
echo "Verifying tables..."
TABLE_COUNT=$(PGPASSWORD=$DB_PASSWORD psql -U $DB_USER -h $DB_HOST -p $DB_PORT -d $DB_TEST_NAME -t -c "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = 'public';")

if [ "$TABLE_COUNT" -ge 7 ]; then
    echo -e "${GREEN}✓ All tables created ($TABLE_COUNT tables)${NC}"
else
    echo -e "${RED}✗ Table count mismatch (expected >= 7, got $TABLE_COUNT)${NC}"
    exit 1
fi

echo ""
echo -e "${GREEN}=================================="
echo "Setup Complete!"
echo "==================================${NC}"
echo ""
echo "Run tests with:"
echo "  make test              # All tests"
echo "  make test-unit         # Unit tests only"
echo "  make test-handlers     # HTTP handler tests"
echo "  make test-integration  # Integration tests"
echo "  make test-coverage     # With coverage report"
echo ""
