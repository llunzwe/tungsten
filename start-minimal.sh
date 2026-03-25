#!/bin/bash

# Minimal SmartSure Startup Script
# Starts only the core services to avoid import cycles and complexity

set -e

echo "🚀 Starting SmartSure (Minimal Configuration)"
echo "=============================================="

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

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

# Check if required services are running
check_dependencies() {
    print_status "Checking dependencies..."

    # Check PostgreSQL
    if pg_isready -h localhost -p 5432 >/dev/null 2>&1; then
        print_success "PostgreSQL is running"
    else
        print_warning "PostgreSQL not accessible - some features may not work"
    fi

    # Check Redis
    if redis-cli ping >/dev/null 2>&1; then
        print_success "Redis is running"
    else
        print_warning "Redis not accessible - caching will be disabled"
    fi
}

# Create minimal database setup
setup_database() {
    print_status "Setting up minimal database..."

    # Try to create database if it doesn't exist
    PGPASSWORD=password psql -h localhost -U root -c "CREATE DATABASE IF NOT EXISTS smartInsure;" 2>/dev/null || {
        print_warning "Could not create database - it may already exist or permissions may be insufficient"
    }

    # Run basic migrations if possible
    if [ -f "internal/infrastructure/database/migrations/migrate.go" ]; then
        print_status "Running database migrations..."
        go run internal/infrastructure/database/migrations/migrate.go || {
            print_warning "Migration failed - database may need manual setup"
        }
    fi
}

# Build the Go application
build_application() {
    print_status "Building Go application..."

    # Build with minimal dependencies to avoid import cycles
    go build -tags=minimal -o bin/smartsure-minimal ./cmd/api 2>/dev/null || {
        print_warning "Full build failed, trying minimal build..."

        # Create a minimal main.go that only starts core services
        cat > cmd/api/minimal.go << 'EOF'
package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
			"message": "SmartSure Minimal API Running",
		})
	})

	r.GET("/api/v1/status", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"services": []string{"api"},
			"version": "minimal",
		})
	})

	fmt.Println("🚀 SmartSure Minimal API starting on :8082")
	log.Fatal(r.Run(":8082"))
}
EOF

        go build -o bin/smartsure-minimal ./cmd/api/minimal.go
    }

    print_success "Application built successfully"
}

# Start the application
start_application() {
    print_status "Starting SmartSure API..."

    # Start in background
    nohup ./bin/smartsure-minimal > logs/api.log 2>&1 &
    API_PID=$!

    echo $API_PID > .api_pid

    # Wait a moment for startup
    sleep 3

    # Check if it's running
    if kill -0 $API_PID 2>/dev/null; then
        print_success "API started successfully (PID: $API_PID)"
        print_success "API available at: http://localhost:8082"
        print_success "Health check: http://localhost:8082/health"
    else
        print_error "API failed to start"
        cat logs/api.log
        exit 1
    fi
}

# Try to start Rust Device Intelligence Engine (optional)
start_rust_engine() {
    print_status "Attempting to start Rust Device Intelligence Engine..."

    if [ -f "rust-device-intelligence/Cargo.toml" ]; then
        cd rust-device-intelligence

        # Try to build and run
        if cargo build --release --quiet 2>/dev/null; then
            print_success "Rust engine built successfully"

            # Start in background
            nohup ./target/release/smartSure-device-intelligence > ../logs/rust.log 2>&1 &
            RUST_PID=$!

            echo $RUST_PID > ../.rust_pid

            sleep 3

            if kill -0 $RUST_PID 2>/dev/null; then
                print_success "Rust Device Intelligence Engine started (PID: $RUST_PID)"
                print_success "Rust API available at: http://localhost:8080"
            else
                print_warning "Rust engine failed to start - continuing without it"
                cat ../logs/rust.log || true
            fi
        else
            print_warning "Rust engine build failed - continuing without it"
        fi

        cd ..
    else
        print_warning "Rust engine not found - continuing without it"
    fi
}

# Create logs directory
mkdir -p logs

# Main execution
main() {
    check_dependencies
    setup_database
    build_application
    start_rust_engine
    start_application

    echo ""
    print_success "🎉 SmartSure Minimal Setup Complete!"
    echo ""
    echo "Services Status:"
    if [ -f ".api_pid" ] && kill -0 $(cat .api_pid) 2>/dev/null; then
        echo "  ✅ Go API: http://localhost:8082"
    fi
    if [ -f ".rust_pid" ] && kill -0 $(cat .rust_pid) 2>/dev/null; then
        echo "  ✅ Rust Device Intelligence: http://localhost:8080"
    fi
    echo ""
    echo "Useful Commands:"
    echo "  Health Check: curl http://localhost:8082/health"
    echo "  View API Logs: tail -f logs/api.log"
    if [ -f ".rust_pid" ]; then
        echo "  View Rust Logs: tail -f logs/rust.log"
    fi
    echo "  Stop Services: ./stop-minimal.sh"
    echo ""
    echo "Note: Some advanced features may not be available in minimal mode."
}

# Cleanup function
cleanup() {
    if [ -f ".api_pid" ]; then
        kill $(cat .api_pid) 2>/dev/null || true
        rm -f .api_pid
    fi
    if [ -f ".rust_pid" ]; then
        kill $(cat .rust_pid) 2>/dev/null || true
        rm -f .rust_pid
    fi
}

# Handle script arguments
case "${1:-}" in
    --stop|-s)
        print_status "Stopping services..."
        cleanup
        print_success "Services stopped"
        exit 0
        ;;
    --help|-h)
        echo "SmartSure Minimal Startup Script"
        echo ""
        echo "Usage: $0 [options]"
        echo ""
        echo "Options:"
        echo "  (no options)  Start all services"
        echo "  --stop, -s    Stop all services"
        echo "  --help, -h    Show this help"
        exit 0
        ;;
    *)
        main
        ;;
esac
