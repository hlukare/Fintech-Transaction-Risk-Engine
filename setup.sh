#!/bin/bash

# Quick Setup Script for FinTech Risk Score Project
# This script helps with initial project setup

set -e

# Colors
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

echo -e "${BLUE}FinTech Risk Score - Quick Setup${NC}"
echo ""

# Check if running from project root
if [ ! -d "Backend" ] || [ ! -d "Frontend" ]; then
    echo -e "${RED}Error: Please run this script from the project root directory${NC}"
    exit 1
fi

# Step 1: Check prerequisites
echo -e "${YELLOW}[1/5] Checking prerequisites...${NC}"

# Check Go
if command -v go &> /dev/null; then
    GO_VERSION=$(go version | awk '{print $3}')
    echo -e "${GREEN} Go installed: $GO_VERSION${NC}"
else
    echo -e "${RED} Go not found. Please install Go 1.21 or higher${NC}"
    exit 1
fi

# Check PostgreSQL
if command -v psql &> /dev/null; then
    PG_VERSION=$(psql --version | awk '{print $3}')
    echo -e "${GREEN} PostgreSQL installed: $PG_VERSION${NC}"
else
    echo -e "${RED} PostgreSQL not found. Please install PostgreSQL 13 or higher${NC}"
    exit 1
fi

# Check Node.js
if command -v node &> /dev/null; then
    NODE_VERSION=$(node --version)
    echo -e "${GREEN} Node.js installed: $NODE_VERSION${NC}"
else
    echo -e "${RED} Node.js not found. Please install Node.js 18 or higher${NC}"
    exit 1
fi

# Check npm
if command -v npm &> /dev/null; then
    NPM_VERSION=$(npm --version)
    echo -e "${GREEN} npm installed: v$NPM_VERSION${NC}"
else
    echo -e "${RED} npm not found. Please install npm${NC}"
    exit 1
fi

# Step 2: Setup Backend environment
echo ""
echo -e "${YELLOW}[2/5] Setting up Backend environment...${NC}"
cd Backend

if [ -f ".env" ]; then
    echo -e "${BLUE}ℹ .env file already exists${NC}"
    read -p "Do you want to overwrite it? (y/N): " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        cp .env.example .env
        echo -e "${GREEN} .env file created from template${NC}"
    fi
else
    cp .env.example .env
    echo -e "${GREEN} .env file created from template${NC}"
fi

# Prompt for database password
echo ""
echo -e "${BLUE}Please configure your database credentials:${NC}"
read -p "PostgreSQL username (default: postgres): " DB_USER
DB_USER=${DB_USER:-postgres}

read -sp "PostgreSQL password: " DB_PASSWORD
echo ""

if [ -z "$DB_PASSWORD" ]; then
    echo -e "${RED}Error: Database password cannot be empty${NC}"
    exit 1
fi

read -p "Database name (default: fraud_detection_db): " DB_NAME
DB_NAME=${DB_NAME:-fraud_detection_db}

# Update .env file
if [[ "$OSTYPE" == "darwin"* ]]; then
    # macOS
    sed -i '' "s/DB_USER=.*/DB_USER=$DB_USER/" .env
    sed -i '' "s/DB_PASSWORD=.*/DB_PASSWORD=$DB_PASSWORD/" .env
    sed -i '' "s/DB_NAME=.*/DB_NAME=$DB_NAME/" .env
else
    # Linux
    sed -i "s/DB_USER=.*/DB_USER=$DB_USER/" .env
    sed -i "s/DB_PASSWORD=.*/DB_PASSWORD=$DB_PASSWORD/" .env
    sed -i "s/DB_NAME=.*/DB_NAME=$DB_NAME/" .env
fi

echo -e "${GREEN} Database configuration updated in .env${NC}"

# Step 3: Install Backend dependencies
echo ""
echo -e "${YELLOW}[3/5] Installing Backend dependencies...${NC}"
go mod download
echo -e "${GREEN} Backend dependencies installed${NC}"

# Step 4: Setup database
echo ""
echo -e "${YELLOW}[4/5] Setting up database...${NC}"
echo "This will create the database and run migrations..."

export DB_USER=$DB_USER
export DB_PASSWORD=$DB_PASSWORD
export DB_NAME=$DB_NAME

make db-migrate

if [ $? -eq 0 ]; then
    echo -e "${GREEN} Database setup completed${NC}"
else
    echo -e "${RED} Database setup failed${NC}"
    echo "Please check your PostgreSQL credentials and try again"
    exit 1
fi

# Step 5: Setup Frontend
cd ../Frontend
echo ""
echo -e "${YELLOW}[5/5] Setting up Frontend...${NC}"

if [ ! -f ".env" ]; then
    echo "VITE_API_BASE_URL=http://localhost:8080/api/v1" > .env
    echo -e "${GREEN} Frontend .env file created${NC}"
fi

echo "Installing Frontend dependencies..."
npm install

if [ $? -eq 0 ]; then
    echo -e "${GREEN} Frontend dependencies installed${NC}"
else
    echo -e "${RED} Frontend setup failed${NC}"
    exit 1
fi

# Final instructions
cd ..
echo ""

echo -e "${GREEN}Setup Complete!${NC}"

echo ""
echo -e "${BLUE}To start the application:${NC}"
echo ""
echo -e "  ${YELLOW}Terminal 1 - Backend:${NC}"
echo "    cd Backend"
echo "    make run"
echo ""
echo -e "  ${YELLOW}Terminal 2 - Frontend:${NC}"
echo "    cd Frontend"
echo "    npm run dev"
echo ""
echo -e "${BLUE}Access the application at:${NC}"
echo "  Frontend: http://localhost:5173"
echo "  Backend API: http://localhost:8080"
echo ""
echo -e "${BLUE}Default Admin Credentials:${NC}"
echo "  Email: hdlukare@gmail.com"
echo "  Password: Harish@123"
echo ""
echo ""
