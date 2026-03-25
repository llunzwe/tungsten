#!/bin/bash

# Script to run Device Intelligence Integration Tests
# This tests the shared database approach between Go core system and Rust Device Intelligence Engine

set -e

echo "🧪 Running Device Intelligence Integration Tests"
echo "=============================================="

# Check if we're in the project root
if [ ! -f "go.mod" ]; then
    echo "❌ Error: Please run this script from the project root directory"
    exit 1
fi

# Set environment variables for testing
export TEST_DB_HOST="${TEST_DB_HOST:-localhost}"
export TEST_DB_PORT="${TEST_DB_PORT:-5432}"
export TEST_DB_USER="${TEST_DB_USER:-root}"
export TEST_DB_PASSWORD="${TEST_DB_PASSWORD:-password}"
export TEST_DB_NAME="${TEST_DB_NAME:-smartInsure}"

# Enable device intelligence for testing
export DEVICE_INTELLIGENCE_ENABLED="${DEVICE_INTELLIGENCE_ENABLED:-false}"
export EXTERNAL_DEVICE_INTELLIGENCE_BASE_URL="${EXTERNAL_DEVICE_INTELLIGENCE_BASE_URL:-http://localhost:8080}"

echo "📋 Test Configuration:"
echo "  Database: $TEST_DB_USER@$TEST_DB_HOST:$TEST_DB_PORT/$TEST_DB_NAME"
echo "  Device Intelligence Enabled: $DEVICE_INTELLIGENCE_ENABLED"
if [ "$DEVICE_INTELLIGENCE_ENABLED" = "true" ]; then
    echo "  Device Intelligence URL: $EXTERNAL_DEVICE_INTELLIGENCE_BASE_URL"
fi
echo ""

# Check if database is accessible
echo "🔍 Checking database connectivity..."
if ! pg_isready -h "$TEST_DB_HOST" -p "$TEST_DB_PORT" -U "$TEST_DB_USER" >/dev/null 2>&1; then
    echo "⚠️  Warning: Database not accessible. Tests may fail."
    echo "   Make sure PostgreSQL is running and credentials are correct."
else
    echo "✅ Database is accessible"
fi

# Check if Rust Device Intelligence Engine is running (if enabled)
if [ "$DEVICE_INTELLIGENCE_ENABLED" = "true" ]; then
    echo "🔍 Checking Device Intelligence Engine..."
    if curl -s --max-time 5 "$EXTERNAL_DEVICE_INTELLIGENCE_BASE_URL/health" >/dev/null; then
        echo "✅ Device Intelligence Engine is running"
    else
        echo "⚠️  Warning: Device Intelligence Engine not accessible."
        echo "   Make sure the Rust service is running on $EXTERNAL_DEVICE_INTELLIGENCE_BASE_URL"
    fi
fi

echo ""
echo "🚀 Running integration tests..."

# Run the Go integration tests
cd tests/integration
go test -v -run TestDeviceIntelligenceIntegration -timeout 60s .

echo ""
echo "✅ Device Intelligence Integration Tests completed"

# Instructions for enabling the integration
if [ "$DEVICE_INTELLIGENCE_ENABLED" = "false" ]; then
    echo ""
    echo "💡 To enable full integration testing:"
    echo "   1. Start the Rust Device Intelligence Engine:"
    echo "      cd rust-device-intelligence"
    echo "      cargo run"
    echo ""
    echo "   2. Enable device intelligence in your config:"
    echo "      export DEVICE_INTELLIGENCE_ENABLED=true"
    echo "      export EXTERNAL_DEVICE_INTELLIGENCE_BASE_URL=http://localhost:8080"
    echo ""
    echo "   3. Run tests again"
fi
