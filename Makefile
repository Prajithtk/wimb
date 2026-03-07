.PHONY: help setup run build test clean migrate-up migrate-down docker-up docker-down

APP_NAME=bus-tracker
DOCKER_COMPOSE=docker-compose
MIGRATE=migrate
DB_URL=postgresql://bustrack:bustrack_dev_pass@localhost:5434t/bus_tracker?sslmode=disable

help:
	@echo "Available commands:"
	@echo "  make setup        - Install dependencies and set up development environment"
	@echo "  make run          - Run the application"
	@echo "  make build        - Build the application binary"
	@echo "  make test         - Run tests"
	@echo "  make clean        - Clean build artifacts"
	@echo "  make migrate-up   - Run database migrations"
	@echo "  make migrate-down - Rollback database migrations"
	@echo "  make docker-up    - Start Docker services (postgres, redis)"
	@echo "  make docker-down  - Stop Docker services"
	@echo "  make docker-build - Build Docker image"
	@echo "  make docker-run   - Run full stack in Docker"

setup:
	@echo "Installing Go dependencies..."
	go mod download
	@echo "Starting infrastructure services..."
	$(DOCKER_COMPOSE) up -d postgres redis
	@echo "Waiting for database to be ready..."
	@sleep 5
	@echo "Running migrations..."
	$(MIGRATE) -path migrations -database "$(DB_URL)" up || echo "Migrations may already be up to date"
	@echo "Setup complete! Run 'make run' to start the application."

run:
	@echo "Starting $(APP_NAME)..."
	go run cmd/api/main.go

build:
	@echo "Building $(APP_NAME)..."
	go build -o bin/$(APP_NAME) cmd/api/main.go
	@echo "Build complete! Binary located at bin/$(APP_NAME)"

test:
	@echo "Running tests..."
	go test -v ./...

test-coverage:
	@echo "Running tests with coverage..."
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

clean:
	@echo "Cleaning build artifacts..."
	rm -rf bin/
	rm -f coverage.out coverage.html
	@echo "Clean complete!"

migrate-up:
	@echo "Running migrations..."
	$(MIGRATE) -path migrations -database "$(DB_URL)" up

migrate-down:
	@echo "Rolling back migrations..."
	$(MIGRATE) -path migrations -database "$(DB_URL)" down

migrate-create:
	@read -p "Enter migration name: " name; \
	$(MIGRATE) create -ext sql -dir migrations -seq $$name

docker-up:
	@echo "Starting Docker services..."
	$(DOCKER_COMPOSE) up -d postgres redis
	@echo "Services started! PostgreSQL on :5432, Redis on :6379"

docker-down:
	@echo "Stopping Docker services..."
	$(DOCKER_COMPOSE) down
	@echo "Services stopped!"

docker-build:
	@echo "Building Docker image..."
	docker build -t $(APP_NAME):latest .
	@echo "Docker image built!"

docker-run:
	@echo "Starting full stack in Docker..."
	$(DOCKER_COMPOSE) up -d
	@echo "Full stack is running!"

db-shell:
	@echo "Connecting to PostgreSQL..."
	docker exec -it bus_tracker_postgres psql -U bustrack -d bus_tracker

db-reset:
	@echo "Resetting database..."
	$(DOCKER_COMPOSE) down -v
	$(DOCKER_COMPOSE) up -d postgres redis
	@sleep 5
	$(MIGRATE) -path migrations -database "$(DB_URL)" up
	@echo "Database reset complete!"

redis-shell:
	@echo "Connecting to Redis..."
	docker exec -it bus_tracker_redis redis-cli

fmt:
	@echo "Formatting code..."
	go fmt ./...
	@echo "Code formatted!"
