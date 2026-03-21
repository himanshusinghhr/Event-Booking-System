.PHONY: up down build clean dev-backend dev-frontend dev-frontend-react

# Start all services (databases, API, frontend)
up:
	docker-compose up --build

# Start services in background
up-d:
	docker-compose up --build -d

# Stop all services
down:
	docker-compose down

# Stop and remove volumes
clean:
	docker-compose down -v

# Build images without starting
build:
	docker-compose build

# Run backend locally (requires Go)
dev-backend:
	cd backend && go run cmd/api/main.go

# Run frontend locally (requires Python)
dev-frontend:
	cd frontend && python3 -m http.server 3000

# Run only databases
db-up:
	docker-compose up postgres redis clickhouse migrate-pg

# Run only API
api-up:
	docker-compose up --build api

# Run only frontend
frontend-up:
	docker-compose up --build frontend

# Run only React frontend
frontend-react-up:
	docker-compose up --build frontend_react

# View logs
logs:
	docker-compose logs -f

# View API logs
logs-api:
	docker-compose logs -f api

# View frontend logs
logs-frontend:
	docker-compose logs -f frontend