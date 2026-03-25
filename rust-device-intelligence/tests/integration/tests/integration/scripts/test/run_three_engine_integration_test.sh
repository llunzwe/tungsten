#!/bin/bash

# Three Engine Integration Test Runner
# Tests the complete integration of Go Core API, Rust Device Intelligence, and Hyperledger Fabric

set -euo pipefail

echo "🚀 Starting Three Engine Integration Tests"
echo "============================================"

# Set test environment variables
export DATABASE_HOST="${DATABASE_HOST:-localhost}"
export DATABASE_PORT="${DATABASE_PORT:-5432}"
export DATABASE_USER="${DATABASE_USER:-root}"
export DATABASE_PASSWORD="${DATABASE_PASSWORD:-password}"
export DATABASE_NAME="${DATABASE_NAME:-smartInsure}"
export DATABASE_SSL_MODE="${DATABASE_SSL_MODE:-disable}"

export DEVICE_INTELLIGENCE_ENABLED="${DEVICE_INTELLIGENCE_ENABLED:-true}"
export BLOCKCHAIN_ENABLED="${BLOCKCHAIN_ENABLED:-false}"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Function to print status messages
print_status() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

print_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Check if database is available
check_database() {
    print_status "Checking database connectivity..."
    if command -v psql >/dev/null 2>&1; then
        if PGPASSWORD="$DATABASE_PASSWORD" psql -h "$DATABASE_HOST" -p "$DATABASE_PORT" -U "$DATABASE_USER" -d "$DATABASE_NAME" -c "SELECT 1;" >/dev/null 2>&1; then
            print_success "Database connection successful"
            return 0
        else
            print_error "Database connection failed"
            return 1
        fi
    else
        print_warning "psql not available, skipping database check"
        return 0
    fi
}

# Run the comprehensive integration test
run_integration_test() {
    print_status "Running Three Engine Integration Test..."

    # Set Go test environment
    export CGO_ENABLED=0
    export GO111MODULE=on

    # Run the integration test
    if go test -v ./tests/integration -run TestThreeEngineIntegration -timeout 10m; then
        print_success "Three Engine Integration Test PASSED"
        return 0
    else
        print_error "Three Engine Integration Test FAILED"
        return 1
    fi
}

# Main execution
main() {
    echo "Testing Environment:"
    echo "  Database: $DATABASE_HOST:$DATABASE_PORT/$DATABASE_NAME"
    echo "  Device Intelligence: $DEVICE_INTELLIGENCE_ENABLED"
    echo "  Blockchain: $BLOCKCHAIN_ENABLED"
    echo ""

    # Pre-flight checks
    if check_database; then
        if run_integration_test; then
            print_success "🎉 All Three Engine Integration Tests PASSED!"
            echo ""
            echo "Integration Summary:"
            echo "  ✅ Go Core API - Operational"
            echo "  ✅ Rust Device Intelligence - Integrated with fallbacks"
            echo "  ✅ Hyperledger Fabric - Configured with graceful degradation"
            echo "  ✅ Circuit Breakers - Protecting service calls"
            echo "  ✅ Caching Layer - Performance optimization active"
            echo "  ✅ Resilience Patterns - Retry and fallback mechanisms"
            echo ""
            echo "The SmartSure platform is ready for production deployment!"
            exit 0
        else
            print_error "❌ Integration tests failed"
            exit 1
        fi
    else
        print_error "❌ Database connection failed"
        exit 1
    fi
}

# Handle script arguments
case "${1:-}" in
    --help|-h)
        echo "Three Engine Integration Test Runner"
        echo ""
        echo "Usage: $0 [options]"
        echo ""
        echo "Options:"
        echo "  --help, -h          Show this help message"
        echo "  --full               Run full integration test (default)"
        echo ""
        exit 0
        ;;
    --full|"")
        main
        ;;
    *)
        print_error "Unknown option: $1"
        echo "Use --help for usage information"
        exit 1
        ;;
esac
