.PHONY: up down build clean dev-backend dev-frontend

# Start all services (databases, API, frontend)
up:
	docker-compose up --build

# Start services in background
up-d:
	docker-compose up --build -d

# Initialize database tables if they are missing
init-db:
	docker-compose exec -T postgres psql -U booking -d event_booking -c "CREATE EXTENSION IF NOT EXISTS \"uuid-ossp\"; DROP TABLE IF EXISTS event_seats CASCADE; DROP TABLE IF EXISTS bookings CASCADE; DROP TABLE IF EXISTS events CASCADE; CREATE TABLE events (id UUID PRIMARY KEY DEFAULT uuid_generate_v4(), name VARCHAR(255) NOT NULL, description TEXT, venue VARCHAR(255), event_date TIMESTAMP, rows INT, seats_per_row INT, total_capacity INT, booked_count INT DEFAULT 0, created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP, updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP); CREATE TABLE bookings (id UUID PRIMARY KEY DEFAULT uuid_generate_v4(), event_id UUID REFERENCES events(id) ON DELETE CASCADE, user_id VARCHAR(255), seats TEXT[], status VARCHAR(20), created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP, cancelled_at TIMESTAMP); CREATE TABLE event_seats (event_id UUID REFERENCES events(id) ON DELETE CASCADE, seat_label VARCHAR(10), status VARCHAR(20) DEFAULT 'available', booking_id UUID REFERENCES bookings(id), PRIMARY KEY (event_id, seat_label));"
	docker-compose exec -T clickhouse clickhouse-client --query="DROP TABLE IF EXISTS default.audit_logs; CREATE TABLE default.audit_logs (id UUID, event_id String, booking_id String, user_id String, action String, reason String, seats String, created_at DateTime DEFAULT now()) ENGINE = MergeTree() ORDER BY created_at;"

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

# View logs
logs:
	docker-compose logs -f

# View API logs
logs-api:
	docker-compose logs -f api

# View frontend logs
logs-frontend:
	docker-compose logs -f frontend