# Fraud Detection Engine - Backend

A production-ready transaction fraud detection system built with Go for real-time financial transaction risk assessment.

## Overview

Backend service for analyzing financial transactions with real-time fraud detection capabilities. Built with modern Go practices for scalability and performance.

### Technology Stack

**Web Framework**
- Chi Router (v5) - HTTP router with middleware support
- RESTful API with grouped routes

**Database & Caching**
- PostgreSQL 12+ - Primary database
- Redis 6+ - Session cache and rate limiting

**Authentication & Security**
- JWT (golang-jwt/jwt v5) - Token-based auth
- bcrypt - Password hashing
- OTP-based 2FA via email
- RBAC (user and admin roles)
- Admin credentials from .env (no DB dependency)

**Key Libraries**
- go-chi/chi - Router
- lib/pq - PostgreSQL driver
- go-redis/v9 - Redis client
- zap - Structured logging
- godotenv - Environment config

### Core Features

**Risk Engine**
- Pluggable rule-based fraud detection
- Dynamic amount anomaly (2x user average)
- Velocity checks (transaction frequency)
- New device detection
- Geo-location anomaly analysis

**Transaction Processing**
- Idempotency key support
- State machine (pending → approved/flagged/rejected)
- Email verification for flagged transactions (HMAC signed)
- Audit trail with event tracking
- Device fingerprinting

**Account Management**
- Admin approval workflow for account requests
- Multi-account per user
- Background aggregation service (2-minute intervals)

**Middleware**
- CORS, rate limiting (60 req/min)
- Request logging with metrics
- JWT auth and admin-only protection

**API Design**
- Standardized JSON responses (header/body pattern)
- Public: Health, login, OTP verification, transaction verification
- Protected: User/transaction management, account operations
- Admin: User management, account approvals, oversight
