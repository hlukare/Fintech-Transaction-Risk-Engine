CREATE TABLE "users"(
    "id" UUID NOT NULL,
    "email" TEXT NOT NULL,
    "name" TEXT NOT NULL,
    "phone" TEXT NOT NULL,
    "device_info" TEXT NOT NULL,
    "registration_latitude" DOUBLE PRECISION NOT NULL,
    "registration_longitude" DOUBLE PRECISION NOT NULL,
    "password_hash" TEXT NOT NULL,
    "created_at" BIGINT NOT NULL,
    "role" VARCHAR(255) NOT NULL
);
ALTER TABLE
    "users" ADD PRIMARY KEY("id");
ALTER TABLE
    "users" ADD CONSTRAINT "users_email_unique" UNIQUE("email");
CREATE TABLE "accounts"(
    "id" UUID NOT NULL,
    "user_id" UUID NOT NULL,
    "account_no" TEXT NOT NULL,
    "balance" BIGINT NOT NULL,
    "currency" CHAR(3) NOT NULL,
    "created_at" BIGINT NOT NULL,
    "account_type" VARCHAR(255) NOT NULL,
    "agg_amount" BIGINT NOT NULL,
    "transaction_count" INTEGER NOT NULL,
    "last_updated" BIGINT NOT NULL
);
ALTER TABLE
    "accounts" ADD PRIMARY KEY("id");
ALTER TABLE
    "accounts" ADD CONSTRAINT "accounts_account_no_unique" UNIQUE("account_no");
CREATE TABLE "transactions"(
    "id" UUID NOT NULL,
    "account_id" UUID NOT NULL,
    "sender_amount" BIGINT NOT NULL,
    "currency" CHAR(3) NOT NULL,
    "recipient_account" TEXT NOT NULL,
    "status" TEXT NOT NULL,
    "idempotency_key" TEXT NOT NULL,
    "device_info" TEXT NOT NULL,
    "transaction_latitude" DOUBLE PRECISION NOT NULL,
    "transaction_longitude" DOUBLE PRECISION NOT NULL,
    "created_at" BIGINT NOT NULL,
    "payment_method" VARCHAR(255) NOT NULL,
    "risk_score" INTEGER NOT NULL,
    "decision" TEXT NOT NULL,
    "note" TEXT NOT NULL
);
ALTER TABLE
    "transactions" ADD PRIMARY KEY("id");
ALTER TABLE
    "transactions" ADD CONSTRAINT "transactions_idempotency_key_unique" UNIQUE("idempotency_key");
CREATE TABLE "fraud_scores"(
    "id" UUID NOT NULL,
    "transaction_id" UUID NOT NULL,
    "risk_score" INTEGER NOT NULL,
    "decision" TEXT NOT NULL,
    "created_at" BIGINT NOT NULL
);
ALTER TABLE
    "fraud_scores" ADD PRIMARY KEY("id");
ALTER TABLE
    "fraud_scores" ADD CONSTRAINT "fraud_scores_transaction_id_unique" UNIQUE("transaction_id");
CREATE TABLE "transaction_events"(
    "id" UUID NOT NULL,
    "transaction_id" UUID NOT NULL,
    "event_type" TEXT NOT NULL,
    "old_status" TEXT NULL,
    "new_status" TEXT NOT NULL,
    "created_at" BIGINT NOT NULL
);
ALTER TABLE
    "transaction_events" ADD PRIMARY KEY("id");
CREATE TABLE "device_fingerprints"(
    "id" UUID NOT NULL,
    "user_id" UUID NOT NULL,
    "fingerprint_hash" TEXT NOT NULL,
    "last_seen_at" TIMESTAMP(0) WITH
        TIME zone NOT NULL,
        "created_at" BIGINT NOT NULL
);
ALTER TABLE
    "device_fingerprints" ADD PRIMARY KEY("id");
CREATE TABLE "rule_breakdown"(
    "id" UUID NOT NULL,
    "transaction_id" UUID NOT NULL,
    "rule_name" TEXT NOT NULL,
    "raw_score" BIGINT NOT NULL,
    "max_score" BIGINT NOT NULL,
    "triggered" BOOLEAN NOT NULL,
    "created_at" BIGINT NOT NULL
);
ALTER TABLE
    "rule_breakdown" ADD PRIMARY KEY("id");
CREATE TABLE "account_requests"(
    "id" UUID NOT NULL,
    "user_id" UUID NOT NULL,
    "requested_acc_no" VARCHAR(255) NOT NULL,
    "initial_balance" BIGINT NOT NULL,
    "currency" CHAR(255) NOT NULL,
    "status" VARCHAR(255) NOT NULL,
    "requested_at" BIGINT NOT NULL,
    "reviewed_at" BIGINT NOT NULL,
    "reviewed_by" VARCHAR(255) NOT NULL,
    "rejection_reason" TEXT NOT NULL,
    "account_type" VARCHAR(255) NOT NULL
);
ALTER TABLE
    "account_requests" ADD PRIMARY KEY("id");
ALTER TABLE
    "transaction_events" ADD CONSTRAINT "transaction_events_transaction_id_foreign" FOREIGN KEY("transaction_id") REFERENCES "transactions"("id");
ALTER TABLE
    "transactions" ADD CONSTRAINT "transactions_account_id_foreign" FOREIGN KEY("account_id") REFERENCES "accounts"("id");
ALTER TABLE
    "rule_breakdown" ADD CONSTRAINT "rule_breakdown_transaction_id_foreign" FOREIGN KEY("transaction_id") REFERENCES "transactions"("id");
ALTER TABLE
    "accounts" ADD CONSTRAINT "accounts_user_id_foreign" FOREIGN KEY("user_id") REFERENCES "users"("id");
ALTER TABLE
    "account_requests" ADD CONSTRAINT "account_requests_user_id_foreign" FOREIGN KEY("user_id") REFERENCES "users"("id");
ALTER TABLE
    "device_fingerprints" ADD CONSTRAINT "device_fingerprints_user_id_foreign" FOREIGN KEY("user_id") REFERENCES "users"("id");