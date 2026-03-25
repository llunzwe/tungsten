#!/bin/bash

# Comprehensive CRUD Test Runner for SmartSure API
# This script starts the API server, seeds test data, and runs comprehensive CRUD tests

set -e

echo "🚀 SmartSure Comprehensive CRUD Test Runner"
echo "==========================================="

# Configuration
export TEST_BASE_URL="${TEST_BASE_URL:-http://localhost:8082}"
export DB_HOST="${DB_HOST:-localhost}"
export DB_PORT="${DB_PORT:-5432}"
export DB_USER="${DB_USER:-postgres}"
export DB_PASSWORD="${DB_PASSWORD:-postgres}"
export DB_NAME="${DB_NAME:-smartsure_test}"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Function to print colored output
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

# Function to check if PostgreSQL is running
check_database() {
    print_status "Checking database connectivity..."
    if pg_isready -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" >/dev/null 2>&1; then
        print_success "Database is accessible"
        return 0
    else
        print_error "Database is not accessible"
        return 1
    fi
}

# Function to seed test data
seed_test_data() {
    print_status "Seeding production test data..."
    if go run ../../scripts/seed/production_data.go; then
        print_success "Test data seeded successfully"
        return 0
    else
        print_warning "Test data seeding failed or partially completed"
        return 0  # Continue even if seeding fails
    fi
}

# Function to start API server in background
start_api_server() {
    print_status "Starting API server..."

    # Kill any existing server processes
    pkill -f "smartsure-api" || true
    sleep 2

    # Start server in background
    go build -o smartsure-api ../../cmd/api
    ./smartsure-api &
    SERVER_PID=$!

    # Wait for server to start
    print_status "Waiting for server to start..."
    for i in {1..30}; do
        if curl -s "$TEST_BASE_URL/api/v1/health" >/dev/null 2>&1; then
            print_success "API server is running (PID: $SERVER_PID)"
            return 0
        fi
        sleep 2
        echo -n "."
    done

    print_error "API server failed to start within 60 seconds"
    kill $SERVER_PID 2>/dev/null || true
    return 1
}

# Function to run CRUD tests
run_crud_tests() {
    print_status "Running comprehensive CRUD tests..."

    # Run the test suite
    if go test -v ../../tests/e2e/comprehensive_crud_test.go -timeout=300s; then
        print_success "CRUD tests completed successfully"
        return 0
    else
        print_error "CRUD tests failed"
        return 1
    fi
}

# Function to generate test report
generate_report() {
    print_status "Generating test report..."

    TIMESTAMP=$(date +"%Y%m%d_%H%M%S")
    REPORT_FILE="test_report_${TIMESTAMP}.json"

    # Create reports directory if it doesn't exist
    mkdir -p ../../reports

    # Generate basic report
    cat > "../../reports/${REPORT_FILE}" << EOF
{
  "test_run": {
    "timestamp": "$(date -Iseconds)",
    "test_type": "comprehensive_crud",
    "base_url": "$TEST_BASE_URL",
    "database": "$DB_HOST:$DB_PORT/$DB_NAME"
  },
  "configuration": {
    "api_server_timeout": "60s",
    "test_timeout": "300s",
    "database_host": "$DB_HOST",
    "database_port": "$DB_PORT"
  },
  "note": "Comprehensive CRUD tests completed. Check test output above for detailed results."
}
EOF

    print_success "Test report saved to reports/${REPORT_FILE}"
}

# Function to cleanup
cleanup() {
    print_status "Cleaning up..."

    # Kill server process
    if [ ! -z "$SERVER_PID" ]; then
        kill $SERVER_PID 2>/dev/null || true
        wait $SERVER_PID 2>/dev/null || true
        print_success "API server stopped"
    fi

    # Clean up binary
    rm -f smartsure-api

    print_success "Cleanup completed"
}

# Function to show usage
show_usage() {
    echo "Usage: $0 [OPTIONS]"
    echo ""
    echo "Run comprehensive CRUD tests for SmartSure API"
    echo ""
    echo "Options:"
    echo "  -h, --help          Show this help message"
    echo "  --no-seed           Skip test data seeding"
    echo "  --no-cleanup        Skip cleanup after tests"
    echo "  --report-only       Only generate report (assume tests already run)"
    echo ""
    echo "Environment Variables:"
    echo "  TEST_BASE_URL       API server URL (default: http://localhost:8082)"
    echo "  DB_HOST            Database host (default: localhost)"
    echo "  DB_PORT            Database port (default: 5432)"
    echo "  DB_USER            Database user (default: postgres)"
    echo "  DB_PASSWORD        Database password (default: postgres)"
    echo "  DB_NAME            Database name (default: smartsure_test)"
}

# Main execution
main() {
    local skip_seed=false
    local skip_cleanup=false
    local report_only=false

    # Parse command line arguments
    while [[ $# -gt 0 ]]; do
        case $1 in
            -h|--help)
                show_usage
                exit 0
                ;;
            --no-seed)
                skip_seed=true
                shift
                ;;
            --no-cleanup)
                skip_cleanup=true
                shift
                ;;
            --report-only)
                report_only=true
                shift
                ;;
            *)
                print_error "Unknown option: $1"
                show_usage
                exit 1
                ;;
        esac
    done

    # Trap for cleanup
    if [ "$skip_cleanup" = false ]; then
        trap cleanup EXIT
    fi

    if [ "$report_only" = true ]; then
        generate_report
        exit 0
    fi

    # Pre-flight checks
    if ! check_database; then
        exit 1
    fi

    # Seed test data (unless skipped)
    if [ "$skip_seed" = false ]; then
        if ! seed_test_data; then
            print_warning "Continuing without test data seeding"
        fi
    fi

    # Start API server
    if ! start_api_server; then
        exit 1
    fi

    # Run CRUD tests
    if run_crud_tests; then
        print_success "All CRUD tests passed!"
        exit 0
    else
        print_error "Some CRUD tests failed"
        exit 1
    fi
}

# Run main function with all arguments
main "$@"
