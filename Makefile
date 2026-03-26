# Fortress Bridge Makefile
# One-command deployment and management

.PHONY: help build run test clean deploy logs status stop

# Default variables
APP_NAME := fortress-bridge
DOCKER_COMPOSE := cd deploy && docker-compose

help: ## Show this help message
	@echo "🏰 Fortress Bridge - Available Commands"
	@echo "=========================================="
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'

build: ## Build Docker image
	@echo "🐳 Building $(APP_NAME)..."
	$(DOCKER_COMPOSE) build

run: ## Run the bridge (foreground)
	@echo "🚀 Starting $(APP_NAME) in foreground..."
	$(DOCKER_COMPOSE) up

start: ## Start the bridge (background)
	@echo "🚀 Starting $(APP_NAME) in background..."
	$(DOCKER_COMPOSE) up -d
	@echo "✅ Bridge is running! Check status with: make status"

stop: ## Stop the bridge
	@echo "🛑 Stopping $(APP_NAME)..."
	$(DOCKER_COMPOSE) down

restart: ## Restart the bridge
	@echo "🔄 Restarting $(APP_NAME)..."
	$(DOCKER_COMPOSE) restart

deploy: ## Full deploy: build + start
	@echo "🚀 Deploying $(APP_NAME)..."
	@$(MAKE) build
	@$(MAKE) start
	@echo ""
	@echo "✅ Deployment complete!"
	@echo "🔗 Health check: curl http://localhost:8080/health"

logs: ## View container logs
	$(DOCKER_COMPOSE) logs -f $(APP_NAME)

status: ## Check container status
	@echo "📊 Container Status:"
	$(DOCKER_COMPOSE) ps

clean: ## Stop and remove all containers, volumes
	@echo "🧹 Cleaning up..."
	$(DOCKER_COMPOSE) down -v --remove-orphans
	@echo "✅ Cleanup complete"

test: ## Test SSH connection to Resembool
	@echo "🔍 Testing SSH connection..."
	$(DOCKER_COMPOSE) exec $(APP_NAME) /app/scripts/test-ssh.sh

config: ## Validate and show configuration
	@echo "⚙️  Configuration:"
	@cat deploy/.env 2>/dev/null || echo "  No .env file found. Copy from .env.example"

update: ## Pull latest code and redeploy
	@echo "⬇️  Pulling latest changes..."
	git pull origin main
	@echo "🔄 Rebuilding and restarting..."
	@$(MAKE) deploy
