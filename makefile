# Variables
DOCKER_COMPOSE_DEV = docker-compose -f docker-compose.yaml
DOCKER_COMPOSE_PROD = docker-compose -f docker-compose.production.yaml
SERVICE_NAME = app

CLAUDE_ENV_FILE ?= $(CURDIR)/.claude/.env
CLAUDE_CONFIG_SOURCE ?= .claude/claude_desktop_config.json
CLAUDE_CONFIG_TEMPLATE ?= .claude/claude_desktop_config.tpl

# Colors for output
RED = \033[0;31m
GREEN = \033[0;32m
YELLOW = \033[1;33m
BLUE = \033[0;34m
PURPLE = \033[0;35m
NC = \033[0m # No Color

help:
	@echo "$(BLUE)Usage: make [target]$(NC)"
	@echo ""
	@echo "$(YELLOW)Apps:$(NC)"
	@echo "  $(GREEN)claude$(NC)               Refresh config and restart Claude [attention!!! restart app Claude]"
	@echo ""
	@echo "$(YELLOW)[DEV][Docker] Development Commands:$(NC)"
	@echo "  $(GREEN)up$(NC)                - Start all containers"
	@echo "  $(GREEN)down$(NC)              - Stop all containers"
	@echo "  $(GREEN)restart$(NC)           - Restart app container"
	@echo ""

# Base commands
## App
app-build: ## Build App (local)
	cd app && go build -o bin/app main.go

app-clean: ## Clean App (local)
	cd app && rm -rf bin

## Testing
test: ## Run tests
	cd app && go test ./tests/... -v

test-cover: ## Tests with coverage
	cd app && ./scripts/test-coverage.sh

test-bench: ## Run benchmarks test
	cd app && go test ./tests/unit/... -bench=. -benchmem

test-load: ## Run load test (requires server running)
	cd app && ./scripts/load-test.sh 100 10

## Linting
lint: ## Run linter
	cd app && golangci-lint run

## Formatting
fmt: ## Run formatter
	cd app && go fmt

## Code Generation
generate: generate-goro generate-models ## Run all code generators

generate-goro: ## Generate boilerplate from goro.yaml
	@echo "$(BLUE)Generating code from goro.yaml...$(NC)"
	goro update --config goro.yaml
	@echo "$(GREEN)✅ Goro code generation complete$(NC)"

generate-models: ## Generate HTTP models from OpenAPI spec
	@echo "$(BLUE)Generating models from OpenAPI spec...$(NC)"
	cd app && oapi-codegen -generate types -package models api/v1/openapi.yaml > internal/handler/http/api/v1/models/generated.go
	@echo "$(GREEN)✅ OpenAPI model generation complete$(NC)"

# Apps commands
## Claude refresh config
claude:
	@make claude:generate
	@make claude:refresh

claude\:refresh:
	@zsh -c "source ~/.zshrc && claude-replace-config $(CLAUDE_CONFIG_SOURCE)"

claude\:generate:
	@zsh -c "source ~/.zshrc && claude-create-config $(CLAUDE_CONFIG_TEMPLATE) $(CLAUDE_CONFIG_SOURCE) $(CLAUDE_ENV_FILE)"

# Development
## Local development commands
local: local-build local-start ## Build and start local development app (no Docker)
	@echo "$(GREEN)✅ Local environment started at http://localhost:8080$(NC)"

local-setup: local-build local-db-generate ## Setup local development environment
	@echo "$(GREEN)🎉 Development environment setup complete!$(NC)"
	@echo "$(BLUE)Next steps:$(NC)"
	@echo "  1. Configure your DATABASE_URL in app/.env"
	@echo "  2. Run: make local-db-migrate"
	@echo "  3. Run: make local-start (or make dev for Docker)"

local-build: ## Install dependencies locally
	cd app && go mod download && go mod tidy

local-start: ## Start local development app (no Docker)
	cd app && go run main.go

### Local development commands - Database
local-db-generate: local-db-migrate local-db-seed ## Generate database client in Local environment
	@echo "$(PURPLE)🔧 Generating database client...$(NC)"

local-db-migrate: ## Run database migrations in Local environment
	@echo "$(PURPLE)🗄️  Running database migrations...$(NC)"
	@echo "$(RED)--- NO IMPLEMENTATION ---$(NC)"

local-db-seed: ## Seed database in Local environment
	@echo "$(PURPLE)🌱 Seeding database...$(NC)"
	@echo "$(RED)--- NO IMPLEMENTATION ---$(NC)"

local-db-reset: ## Reset database in Local environment
	@echo "$(RED)⚠️  Resetting database...$(NC)"
	@read -p "Are you sure? This will delete all data [y/N]: " confirm && [ "$$confirm" = "y" ] || exit 1
	@echo "$(RED)--- NO IMPLEMENTATION ---$(NC)"

## Development Docker commands
dev: dev-build dev-start ## Build and start development environment
	@echo "$(GREEN)✅ Development environment started at http://localhost:8080$(NC)"

dev-setup: dev-build dev-start dev-db-generate ## Setup Docker development environment
	@echo "$(GREEN)🎉 Docker development environment setup complete!$(NC)"
	@echo "$(BLUE)Next steps:$(NC)"
	@echo "  1. Configure your DATABASE_URL in app/.env"
	@echo "  2. Run: make dev-db-migrate"

dev-build: ## Build development Docker image
	@echo "$(BLUE)🔨 Building development image...$(NC)"
	$(DOCKER_COMPOSE_DEV) build

dev-start: ## Start development containers
	@echo "$(BLUE)🚀 Starting development containers...$(NC)"
	$(DOCKER_COMPOSE_DEV) up -d

dev-stop: ## Stop development containers
	@echo "$(YELLOW)⏹️  Stopping development containers...$(NC)"
	$(DOCKER_COMPOSE_DEV) down

dev-restart: ## Restart development containers
	@echo "$(BLUE)🔄 Restarting development containers...$(NC)"
	$(DOCKER_COMPOSE_DEV) restart $(SERVICE_NAME)

dev-logs: ## Show development container logs
	$(DOCKER_COMPOSE_DEV) logs -f $(SERVICE_NAME)

dev-clean: ## Clean development containers and images
	@echo "$(RED)🧹 Cleaning development environment...$(NC)"
	$(DOCKER_COMPOSE_DEV) down --rmi all --volumes --remove-orphans

dev-rebuild: ## Rebuild and restart development containers
	@echo "$(BLUE)🔨 Rebuilding development environment...$(NC)"
	$(DOCKER_COMPOSE_DEV) down
	$(DOCKER_COMPOSE_DEV) build --no-cache
	$(DOCKER_COMPOSE_DEV) up -d
	@echo "$(GREEN)✅ Development environment rebuilt and started$(NC)"

dev-shell: ## Access development container shell
	$(DOCKER_COMPOSE_DEV) exec $(SERVICE_NAME) sh

dev-quick: ## Quick development start (stop prod, start dev)
	@echo "$(BLUE)⚡ Quick switch to development...$(NC)"
	@$(DOCKER_COMPOSE_PROD) down 2>/dev/null || true
	@make dev

dev-health: ## Check development environment health
	@echo "$(BLUE)🏥 Checking development health...$(NC)"
	@curl -f http://localhost:8080 > /dev/null 2>&1 && echo "$(GREEN)✅ Development app is healthy$(NC)" || echo "$(RED)❌Development app is not responding$(NC)"

### Development Docker commands - Database
dev-db-generate: ## Generate database client in Docker container
	@echo "$(PURPLE)🔧 Generating database client in Docker...$(NC)"
	@echo "$(RED)--- NO IMPLEMENTATION ---$(NC)"

dev-db-migrate: ## Run database migrations in Docker container
	@echo "$(PURPLE)🗄️  Running database migrations in Docker...$(NC)"
	@echo "$(RED)--- NO IMPLEMENTATION ---$(NC)"

dev-db-seed: ## Seed database in Docker container
	@echo "$(PURPLE)🌱 Seeding database in Docker...$(NC)"
	@echo "$(RED)--- NO IMPLEMENTATION ---$(NC)"

dev-db-reset: ## Reset database in Docker container
	@echo "$(RED)⚠️  Resetting database in Docker...$(NC)"
	@read -p "Are you sure? This will delete all data [y/N]: " confirm && [ "$$confirm" = "y" ] || exit 1
	@echo "$(RED)--- NO IMPLEMENTATION ---$(NC)"

# General commands
all-status: ## Show containers status
	@echo "$(BLUE)📊 Development containers:$(NC)"
	@$(DOCKER_COMPOSE_DEV) ps 2>/dev/null || echo "No development containers running"
	@echo ""
	@echo "$(BLUE)📊 Production containers:$(NC)"
	@$(DOCKER_COMPOSE_PROD) ps 2>/dev/null || echo "No production containers running"

all-stop: ## Stop all containers (dev + prod)
	@echo "$(YELLOW)⏹️  Stopping all containers...$(NC)"
	$(DOCKER_COMPOSE_DEV) down 2>/dev/null || true
	$(DOCKER_COMPOSE_PROD) down 2>/dev/null || true

all-clean: ## Clean all containers and images
	@echo "$(RED)🧹 Cleaning everything...$(NC)"
	$(DOCKER_COMPOSE_DEV) down --rmi all --volumes --remove-orphans 2>/dev/null || true
	$(DOCKER_COMPOSE_PROD) down --rmi all --volumes --remove-orphans 2>/dev/null || true
	docker system prune -f


######
%:
	@:
