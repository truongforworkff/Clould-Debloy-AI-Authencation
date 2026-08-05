.DEFAULT_GOAL := help
COMPOSE      := docker compose
COMPOSE_DEV  := docker compose -f docker-compose.yml -f docker-compose.dev.yml

# The race detector needs cgo and a C compiler, which a stock Windows Go
# install does not have. Override to run without it: make test TESTFLAGS=-count=1
TESTFLAGS    ?= -race -count=1

.PHONY: help setup up dev down logs ps build test fmt vet tidy clean

help: ## Show this help
	@grep -hE '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) \
		| awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-10s\033[0m %s\n", $$1, $$2}'

setup: ## Create .env from the template and generate a JWT secret
	@# One shell block on purpose: make runs every recipe line in its own
	@# shell, so an "exit 0" guard on its own line would not stop the lines
	@# below it from clobbering an existing .env.
	@if [ -f .env ]; then \
		echo ".env already exists, leaving it alone"; \
	else \
		cp .env.example .env; \
		secret=$$(openssl rand -base64 48 | tr -d '\n'); \
		sed -i.bak "s|^JWT_SECRET=.*|JWT_SECRET=$$secret|" .env && rm -f .env.bak; \
		echo ".env created with a fresh JWT_SECRET"; \
	fi

up: ## Start the stack in the background (production image)
	$(COMPOSE) up -d --build

dev: ## Start the stack with hot reload (air)
	$(COMPOSE_DEV) up --build

down: ## Stop the stack
	$(COMPOSE) down

clean: ## Stop the stack and delete the database volume
	$(COMPOSE) down -v

logs: ## Tail application logs
	$(COMPOSE) logs -f app

ps: ## Show container status
	$(COMPOSE) ps

build: ## Compile the binary locally
	go build -o bin/server ./cmd/server

test: ## Run the test suite (TESTFLAGS=-count=1 to drop the race detector)
	go test ./... $(TESTFLAGS)

fmt: ## Format the source
	gofmt -w .

vet: ## Run go vet
	go vet ./...

tidy: ## Tidy go.mod / go.sum
	go mod tidy
