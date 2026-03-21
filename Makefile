.PHONY: up down build clean dev-backend dev-frontend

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

# Remove all containers, images, and volumes (dangerous, full reset)
clean-docker:
	docker-compose down -v || true
	docker rm -f $(docker ps -aq) || true
	docker rmi -f $(docker images -q) || true
	docker volume rm $(docker volume ls -q) || true
	docker network prune -f || true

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

# View logs
logs:
	docker-compose logs -f

# View API logs
logs-api:
	docker-compose logs -f api

# View frontend logs
logs-frontend:
	docker-compose logs -f frontend