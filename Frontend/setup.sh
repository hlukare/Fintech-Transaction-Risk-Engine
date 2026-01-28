#!/bin/bash

# Fraud Detection Engine - Frontend Setup Script
# This script installs dependencies and starts the development server

echo "======================================"
echo "Fraud Detection Engine - Frontend"
echo "Setting up React Application"
echo "======================================"
echo ""

# Check if Node.js is installed
if ! command -v node &> /dev/null; then
    echo "❌ Node.js is not installed. Please install Node.js v16 or higher."
    exit 1
fi

echo "✓ Node.js version: $(node --version)"
echo "✓ npm version: $(npm --version)"
echo ""

# Navigate to Frontend directory
cd "$(dirname "$0")"

# Install dependencies
echo "📦 Installing dependencies..."
npm install

if [ $? -ne 0 ]; then
    echo "❌ Failed to install dependencies"
    exit 1
fi

echo ""
echo "✓ Dependencies installed successfully!"
echo ""

# Check if backend is running
echo "🔍 Checking if backend is running on port 8080..."
if curl -s http://localhost:8080/health > /dev/null 2>&1; then
    echo "✓ Backend is running!"
else
    echo "⚠️  Backend is not running on port 8080"
    echo "   Please start the backend server first:"
    echo "   cd ../Backend && make run"
    echo ""
fi

echo "======================================"
echo "Setup Complete!"
echo "======================================"
echo ""
echo "To start the development server, run:"
echo "  npm run dev"
echo ""
echo "The application will be available at:"
echo "  http://localhost:3000"
echo ""
echo "Default Admin Credentials:"
echo "  Email: hdlukare@gmail.com"
echo "  Password: Harish@123"
echo ""
echo "======================================"
