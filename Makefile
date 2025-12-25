.PHONY: help server_start server_stop server_restart client_start build_server build_client build clean test

# Default values
NETWORK ?= wow-network
SERVER_NAME ?= wow-server
SERVER_PORT ?= 8080
CLIENT_HOST ?= wow-server
CLIENT_HOST_PORT ?= 8080

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-15s %s\n", $$1, $$2}'

network: ## Create Docker network
	@docker network create $(NETWORK) 2>/dev/null || echo "Network $(NETWORK) already exists"

server_start: network ## Start server container (foreground mode with logs)
	@echo "Starting server on port $(SERVER_PORT)..."
	@echo "Press Ctrl+C to stop"
	@docker run --rm \
		--network $(NETWORK) \
		--name $(SERVER_NAME) \
		-p $(SERVER_PORT):$(SERVER_PORT) \
		-e WOW_SERVER_PORT=:$(SERVER_PORT) \
		wow-service-server

server_stop: ## Stop server container
	@echo "Stopping server..."
	@docker stop $(SERVER_NAME) 2>/dev/null || echo "Server not running"
	@docker rm $(SERVER_NAME) 2>/dev/null || echo "Server container not found"
	@echo "Server stopped"

server_restart: server_stop server_start ## Restart server

client_start: ## Start client container
	@echo "Starting client..."
	@docker run --rm --network $(NETWORK) \
		-e WOW_CLIENT_HOST=$(CLIENT_HOST) \
		-e WOW_CLIENT_HOST_PORT=$(CLIENT_HOST_PORT) \
		wow-service-client

build_server: ## Build Docker image for server
	@echo "Building server image..."
	@docker build -f .ci/Dockerfile.server -t wow-service-server .

build_client: ## Build Docker image for client
	@echo "Building client image..."
	@docker build -f .ci/Dockerfile.client -t wow-service-client .

build: build_server build_client ## Build both Docker images

clean: server_stop ## Stop server and clean up
	@echo "Cleaning up..."
	@docker network rm $(NETWORK) 2>/dev/null || echo "Network $(NETWORK) not found or has containers"

test: ## Run tests
	@echo "Running tests..."
	@go test ./...

