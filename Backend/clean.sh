#!/bin/bash

# Load environment variables from .env file if it exists
if [ -f ".env" ]; then
    export $(cat .env | grep -v '^#' | xargs)
fi

# Database configuration from environment or defaults
DB_NAME=${DB_NAME:-fraud_detection_db}
DB_USER=${DB_USER:-postgres}
DB_PASSWORD=${DB_PASSWORD:-postgres}
DB_HOST=${DB_HOST:-localhost}
DB_PORT=${DB_PORT:-5432}

PGPASSWORD=$DB_PASSWORD psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" <<EOF

-- Disable foreign key checks temporarily
SET session_replication_role = 'replica';

-- Truncate all tables (updated for merged schema)
TRUNCATE TABLE account_requests CASCADE;
TRUNCATE TABLE transaction_events CASCADE;
TRUNCATE TABLE rule_breakdown CASCADE;
TRUNCATE TABLE device_fingerprints CASCADE;
TRUNCATE TABLE transactions CASCADE;
TRUNCATE TABLE accounts CASCADE;
TRUNCATE TABLE users CASCADE;

-- Re-enable foreign key checks
SET session_replication_role = 'origin';

-- Display message
SELECT 'Database cleaned successfully - all table data has been removed' AS status;

EOF
