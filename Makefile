# SmartSure - Enterprise Smartphone Insurance Blockchain Platform
# Makefile for building, testing, and deploying

.PHONY: help build test clean docker-build docker-run deploy-local deploy-staging deploy-production

# Variables
BINARY_NAME=smartsure
DOCKER_IMAGE=smartsure/blockchain-insurance
VERSION=$(shell git describe --tags --always --dirty)
BUILD_TIME=$(shell date -u '+%Y-%m-%d_%H:%M:%S')
LDFLAGS=-ldflags "-X main.Version=${VERSION} -X main.BuildTime=${BUILD_TIME}"

# Default target
help: ## Show this help message
	@echo 'SmartSure - Enterprise Smartphone Insurance Blockchain Platform'
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# System startup targets
start: ## Start the entire SmartSure system (Go backend + FastAPI proxy)
	@echo "🚀 Starting SmartSure Enterprise System..."
	@./start-smartsure.sh

start-go: ## Start only the Go backend service
	@echo "🚀 Starting Go Backend Service..."
	@go run cmd/api/main.go

start-backend: ## Start the Go backend service
	@echo "🔵 Starting SmartSure Go Backend Service..."
	@./start-go-backend.sh

open-fastapi: ## Open the FastAPI proxy project
	@echo "🐍 Opening FastAPI Proxy Project..."
	@echo "The FastAPI Proxy is now a standalone project at:"
	@echo "📁 /home/insight/Documents/smartSure-fastapi-proxy"
	@echo ""
	@echo "To start the FastAPI Proxy:"
	@echo "1. cd /home/insight/Documents/smartSure-fastapi-proxy"
	@echo "2. ./start.sh"

start-services: ## Start services using master script
	@echo "🚀 Starting SmartSure Services..."
	@./start-smartsure-services.sh

# Development
build: ## Build the application
	@echo "Building SmartSure..."
	go build ${LDFLAGS} -o bin/${BINARY_NAME} ./cmd/api
	go build ${LDFLAGS} -o bin/worker ./cmd/worker
	go build ${LDFLAGS} -o bin/blockchain ./cmd/blockchain

test: ## Run tests
	@echo "Running tests..."
	go test -v ./...
	go test -v -race ./...

test-unit: ## Run unit tests
	@echo "Running unit tests..."
	go test -v ./tests/unit/...

test-integration: ## Run integration tests
	@echo "Running integration tests..."
	go test -v ./tests/integration/...

test-e2e: ## Run end-to-end tests
	@echo "Running e2e tests..."
	go test -v ./tests/e2e/...

lint: ## Run linter
	@echo "Running linter..."
	golangci-lint run

format: ## Format code
	@echo "Formatting code..."
	go fmt ./...
	goimports -w .

# Dependencies
deps: ## Download dependencies
	@echo "Downloading dependencies..."
	go mod download
	go mod tidy

deps-vendor: ## Vendor dependencies
	@echo "Vendoring dependencies..."
	go mod vendor

# Docker
docker-build: ## Build Docker image
	@echo "Building Docker image..."
	docker build -t ${DOCKER_IMAGE}:${VERSION} -f deployments/docker/development/Dockerfile .
	docker tag ${DOCKER_IMAGE}:${VERSION} ${DOCKER_IMAGE}:latest

docker-run: ## Run Docker container
	@echo "Running Docker container..."
	docker run -p 8080:8080 ${DOCKER_IMAGE}:latest

docker-compose-up: ## Start services with Docker Compose
	@echo "Starting services..."
	docker-compose -f deployments/docker/development/docker-compose.yml up -d

docker-compose-down: ## Stop services with Docker Compose
	@echo "Stopping services..."
	docker-compose -f deployments/docker/development/docker-compose.yml down

# Blockchain
blockchain-setup: ## Setup Hyperledger Fabric network
	@echo "Setting up blockchain network..."
	./scripts/deploy/blockchain-setup.sh

blockchain-deploy: ## Deploy chaincode
	@echo "Deploying chaincode..."
	./scripts/deploy/chaincode-deploy.sh

# Database
db-migrate: ## Run database migrations
	@echo "Running database migrations..."
	./tools/migration/database/migrate.sh

db-seed: ## Seed database with test data
	@echo "Seeding database..."
	./tools/migration/database/seed.sh

# API
api-generate: ## Generate API documentation
	@echo "Generating API documentation..."
	swag init -g cmd/api/main.go -o docs/api/openapi

# Deployment
deploy-local: ## Deploy locally
	@echo "Deploying locally..."
	./scripts/deploy/local.sh

deploy-staging: ## Deploy to staging
	@echo "Deploying to staging..."
	./scripts/deploy/staging/deploy.sh

deploy-production: ## Deploy to production
	@echo "Deploying to production..."
	./scripts/deploy/production/deploy.sh

# Kubernetes
k8s-apply: ## Apply Kubernetes manifests
	@echo "Applying Kubernetes manifests..."
	kubectl apply -k deployments/kubernetes/overlays/development

k8s-delete: ## Delete Kubernetes resources
	@echo "Deleting Kubernetes resources..."
	kubectl delete -k deployments/kubernetes/overlays/development

# Monitoring
monitor-start: ## Start monitoring stack
	@echo "Starting monitoring..."
	docker-compose -f deployments/docker/development/monitoring.yml up -d

monitor-stop: ## Stop monitoring stack
	@echo "Stopping monitoring..."
	docker-compose -f deployments/docker/development/monitoring.yml down

# Security
security-scan: ## Run security scans
	@echo "Running security scans..."
	gosec ./...
	trivy fs .

# Cleanup
clean: ## Clean build artifacts
	@echo "Cleaning build artifacts..."
	rm -rf bin/
	rm -rf vendor/
	go clean -cache

clean-docker: ## Clean Docker images
	@echo "Cleaning Docker images..."
	docker system prune -f

# Development tools
dev-setup: ## Setup development environment
	@echo "Setting up development environment..."
	./scripts/build/dev-setup.sh

dev-reset: ## Reset development environment
	@echo "Resetting development environment..."
	./scripts/build/dev-reset.sh

# Documentation
docs-serve: ## Serve documentation
	@echo "Serving documentation..."
	cd docs && python3 -m http.server 8000

# All-in-one commands
all: deps build test ## Download deps, build, and test
dev: deps-vendor docker-compose-up ## Setup development environment
prod: deps build test docker-build deploy-production ## Full production deployment 