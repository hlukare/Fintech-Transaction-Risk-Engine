-- Drop existing tables if they exist (in reverse dependency order)
DROP TABLE IF EXISTS rule_breakdown CASCADE;
DROP TABLE IF EXISTS transaction_events CASCADE;
DROP TABLE IF EXISTS transactions CASCADE;
DROP TABLE IF EXISTS device_fingerprints CASCADE;
DROP TABLE IF EXISTS account_requests CASCADE;
DROP TABLE IF EXISTS accounts CASCADE;
DROP TABLE IF EXISTS users CASCADE;

-- User accounts with authentication and profile information
CREATE TABLE users (
    id UUID NOT NULL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    phone VARCHAR(20),
    password_hash VARCHAR(255) NOT NULL,
    role VARCHAR(20) NOT NULL DEFAULT 'user',
    device_info TEXT,
    registration_latitude DOUBLE PRECISION,
    registration_longitude DOUBLE PRECISION,
    created_at BIGINT NOT NULL,
    CONSTRAINT check_user_role CHECK (role IN ('user', 'admin'))
);

CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_phone ON users(phone);
CREATE INDEX idx_users_role ON users(role);

COMMENT ON TABLE users IS 'User accounts with authentication and profile information';
COMMENT ON COLUMN users.role IS 'User role: user or admin';
COMMENT ON COLUMN users.registration_latitude IS 'Latitude where user registered (DOUBLE PRECISION for accuracy)';
COMMENT ON COLUMN users.registration_longitude IS 'Longitude where user registered (DOUBLE PRECISION for accuracy)';

-- Bank accounts belonging to users with transaction aggregates
CREATE TABLE accounts (
    id UUID NOT NULL PRIMARY KEY,
    user_id UUID NOT NULL,
    account_no VARCHAR(50) NOT NULL UNIQUE,
    account_type VARCHAR(20) NOT NULL DEFAULT 'SAVINGS',
    balance BIGINT NOT NULL DEFAULT 0,
    currency CHAR(3) NOT NULL DEFAULT 'INR',
    agg_amount BIGINT DEFAULT 0,
    transaction_count INTEGER DEFAULT 0,
    last_updated BIGINT,
    created_at BIGINT NOT NULL,
    CONSTRAINT fk_accounts_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    CONSTRAINT check_account_type CHECK (account_type IN ('SAVINGS', 'CURRENT', 'SALARY'))
);

CREATE INDEX idx_accounts_user_id ON accounts(user_id);
CREATE INDEX idx_accounts_account_no ON accounts(account_no);
CREATE UNIQUE INDEX idx_unique_user_account_type ON accounts(user_id, account_type);

COMMENT ON TABLE accounts IS 'Bank accounts with balance and transaction aggregates';
COMMENT ON COLUMN accounts.account_type IS 'Type of account: SAVINGS, CURRENT, or SALARY';
COMMENT ON COLUMN accounts.balance IS 'Account balance in paise (1 rupee = 100 paise)';
COMMENT ON COLUMN accounts.agg_amount IS 'Average transaction amount in paise (calculated by background job)';
COMMENT ON COLUMN accounts.transaction_count IS 'Total number of transactions (calculated by background job)';
COMMENT ON COLUMN accounts.last_updated IS 'Timestamp when aggregates were last calculated';

-- Financial transactions with fraud detection scores and decisions
CREATE TABLE transactions (
    id UUID NOT NULL PRIMARY KEY,
    account_id UUID NOT NULL,
    sender_amount BIGINT NOT NULL,
    currency CHAR(3) NOT NULL DEFAULT 'INR',
    recipient_account VARCHAR(50) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'PENDING',
    risk_score INTEGER,
    decision VARCHAR(20),
    idempotency_key VARCHAR(255),
    device_info TEXT,
    payment_method VARCHAR(50),
    transaction_latitude DOUBLE PRECISION,
    transaction_longitude DOUBLE PRECISION,
    note TEXT,
    created_at BIGINT NOT NULL,
    CONSTRAINT fk_transactions_account FOREIGN KEY (account_id) REFERENCES accounts(id) ON DELETE CASCADE,
    CONSTRAINT check_transaction_status CHECK (status IN ('PENDING', 'APPROVED', 'FLAGGED', 'BLOCKED', 'VERIFIED'))
);

CREATE INDEX idx_transactions_account_id ON transactions(account_id);
CREATE INDEX idx_transactions_status ON transactions(status);
CREATE INDEX idx_transactions_created_at ON transactions(created_at);
CREATE INDEX idx_transactions_recipient_account ON transactions(recipient_account);
CREATE UNIQUE INDEX idx_transactions_idempotency_key ON transactions(idempotency_key) WHERE idempotency_key IS NOT NULL;

COMMENT ON TABLE transactions IS 'Financial transactions with fraud detection results';
COMMENT ON COLUMN transactions.sender_amount IS 'Transaction amount in paise (1 rupee = 100 paise)';
COMMENT ON COLUMN transactions.status IS 'Transaction status: PENDING, APPROVED, FLAGGED, BLOCKED, or VERIFIED';
COMMENT ON COLUMN transactions.risk_score IS 'Risk score from fraud detection (0-100)';
COMMENT ON COLUMN transactions.decision IS 'Fraud detection decision: APPROVED, FLAGGED, or BLOCKED';
COMMENT ON COLUMN transactions.transaction_latitude IS 'Latitude where transaction occurred (DOUBLE PRECISION for accuracy)';
COMMENT ON COLUMN transactions.transaction_longitude IS 'Longitude where transaction occurred (DOUBLE PRECISION for accuracy)';

-- Detailed breakdown of fraud detection rule evaluations
CREATE TABLE rule_breakdown (
    id UUID NOT NULL PRIMARY KEY,
    transaction_id UUID NOT NULL,
    rule_name VARCHAR(100) NOT NULL,
    raw_score BIGINT NOT NULL,
    max_score BIGINT NOT NULL,
    triggered BOOLEAN NOT NULL DEFAULT FALSE,
    created_at BIGINT NOT NULL,
    CONSTRAINT fk_rule_breakdown_transaction FOREIGN KEY (transaction_id) REFERENCES transactions(id) ON DELETE CASCADE
);

CREATE INDEX idx_rule_breakdown_transaction_id ON rule_breakdown(transaction_id);
CREATE INDEX idx_rule_breakdown_rule_name ON rule_breakdown(rule_name);
CREATE INDEX idx_rule_breakdown_triggered ON rule_breakdown(triggered);

COMMENT ON TABLE rule_breakdown IS 'Detailed breakdown of fraud detection rule evaluations per transaction';
COMMENT ON COLUMN rule_breakdown.raw_score IS 'Raw score assigned by this rule';
COMMENT ON COLUMN rule_breakdown.max_score IS 'Maximum possible score for this rule';
COMMENT ON COLUMN rule_breakdown.triggered IS 'Whether this rule was triggered (contributed to risk score)';

-- Audit trail for transaction lifecycle events
CREATE TABLE transaction_events (
    id UUID NOT NULL PRIMARY KEY,
    transaction_id UUID NOT NULL,
    event_type VARCHAR(50) NOT NULL,
    old_status VARCHAR(20),
    new_status VARCHAR(20) NOT NULL,
    created_at BIGINT NOT NULL,
    CONSTRAINT fk_transaction_events_transaction FOREIGN KEY (transaction_id) REFERENCES transactions(id) ON DELETE CASCADE
);

CREATE INDEX idx_transaction_events_transaction_id ON transaction_events(transaction_id);
CREATE INDEX idx_transaction_events_event_type ON transaction_events(event_type);
CREATE INDEX idx_transaction_events_created_at ON transaction_events(created_at);

COMMENT ON TABLE transaction_events IS 'Audit trail of transaction state changes and events';
COMMENT ON COLUMN transaction_events.event_type IS 'Type of event: TRANSACTION_CREATED, RISK_EVALUATED, APPROVED, FLAGGED, BLOCKED, VERIFIED';

-- Known devices for users to detect unauthorized access
CREATE TABLE device_fingerprints (
    id UUID NOT NULL PRIMARY KEY,
    user_id UUID NOT NULL,
    fingerprint_hash VARCHAR(255) NOT NULL,
    last_seen_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_at BIGINT NOT NULL,
    CONSTRAINT fk_device_fingerprints_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE INDEX idx_device_fingerprints_user_id ON device_fingerprints(user_id);
CREATE INDEX idx_device_fingerprints_fingerprint_hash ON device_fingerprints(fingerprint_hash);
CREATE UNIQUE INDEX idx_unique_user_fingerprint ON device_fingerprints(user_id, fingerprint_hash);

COMMENT ON TABLE device_fingerprints IS 'Known devices for users to detect unauthorized access';
COMMENT ON COLUMN device_fingerprints.fingerprint_hash IS 'SHA256 hash of device information';
COMMENT ON COLUMN device_fingerprints.last_seen_at IS 'Timestamp when device was last used';
COMMENT ON COLUMN device_fingerprints.created_at IS 'Unix epoch timestamp when device was first seen';

-- Account creation requests requiring admin approval
CREATE TABLE account_requests (
    id UUID NOT NULL PRIMARY KEY,
    user_id UUID NOT NULL,
    requested_account_no VARCHAR(50) NOT NULL,
    account_type VARCHAR(20) NOT NULL DEFAULT 'SAVINGS',
    initial_balance BIGINT NOT NULL DEFAULT 0,
    currency CHAR(3) NOT NULL DEFAULT 'INR',
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    requested_at BIGINT NOT NULL,
    reviewed_at BIGINT,
    reviewed_by VARCHAR(255),
    rejection_reason TEXT,
    CONSTRAINT fk_account_requests_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    CONSTRAINT check_request_status CHECK (status IN ('pending', 'approved', 'rejected')),
    CONSTRAINT check_request_account_type CHECK (account_type IN ('SAVINGS', 'CURRENT', 'SALARY'))
);

CREATE INDEX idx_account_requests_user_id ON account_requests(user_id);
CREATE INDEX idx_account_requests_status ON account_requests(status);
CREATE INDEX idx_account_requests_requested_at ON account_requests(requested_at);

COMMENT ON TABLE account_requests IS 'Account creation requests that require admin approval';
COMMENT ON COLUMN account_requests.account_type IS 'Type of account being requested: SAVINGS, CURRENT, or SALARY';
COMMENT ON COLUMN account_requests.status IS 'Request status: pending, approved, rejected';
COMMENT ON COLUMN account_requests.reviewed_by IS 'Email of admin who reviewed the request';
COMMENT ON COLUMN account_requests.initial_balance IS 'Requested initial balance in paise';
