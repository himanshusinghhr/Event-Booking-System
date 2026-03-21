# Clean Docker (full reset)

To remove all containers, images, and volumes (dangerous, will delete ALL Docker resources on your system):

```
make clean-docker
```

Then start everything fresh:

```
make up
```
# Event Booking System

A high-performance, concurrent event booking system built with Go, React-like frontend, PostgreSQL, Redis, and ClickHouse. Inspired by BookMyShow's architecture.

## 🏗️ Architecture

```
User Request Flow:
┌─────────────┐    ┌─────────────┐    ┌─────────────┐    ┌─────────────┐
│   Frontend  │───▶│    API      │───▶│   Redis     │───▶│ PostgreSQL  │
│  (HTML/JS)  │    │   (Go)      │    │   (Cache)   │    │  (Source)   │
└─────────────┘    └─────────────┘    └─────────────┘    └─────────────┘
                                                        │
                                                        ▼
                                               ┌─────────────┐
                                               │ ClickHouse  │
                                               │   (Audit)   │
                                               └─────────────┘
```

### Key Features
- **Concurrent Bookings**: Redis distributed locks prevent double-bookings
- **Real-time Updates**: Live seat availability
- **Audit Logging**: All actions logged to ClickHouse
- **Database Integrity**: PostgreSQL constraints ensure consistency
- **Single Command Setup**: Docker + Makefile for easy deployment

## 🚀 Quick Start

### Prerequisites
- Docker & Docker Compose
- Make (optional, for convenience commands)

### Run Everything
```bash
# Clone and navigate to project
git clone <your-repo>
cd event-booking

# Start all services (databases + API + frontend)
make up
```

**Access Points:**
- **Frontend UI**: http://localhost:3000
- **API**: http://localhost:8080
- **API Health**: http://localhost:8080/healthz

## 📋 Usage

### 1. Create an Event
- Click "Create Event" button
- Enter event name
- Event is created with 6 rows × 10 seats

### 2. View Seats
- Click on any event in the list
- Seat selector appears below with color legend:
  - 🟢 **Available**: Gray seats
  - 🟡 **Selected**: Green seats
  - 🔴 **Booked**: Red seats

### 3. Book Seats
- Select desired seats (click to select/deselect)
- Click "Book Now"
- Confirmation appears inline

### 4. Delete Events
- Click "Delete" button next to any event

## 🛠️ Development

### Local Development
```bash
# Run backend only
make dev-backend

# Run frontend only
make dev-frontend

# Run databases only
make db-up
```

### Database Access

#### PostgreSQL (Main Database)
```bash
docker-compose exec postgres psql -U booking -d event_booking
```

#### Redis (Cache & Locks)
```bash
docker-compose exec redis redis-cli
```

#### ClickHouse (Audit Logs)
```bash
docker-compose exec clickhouse clickhouse-client
```

## 📊 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/healthz` | Health check |
| POST | `/api/v1/events` | Create event |
| GET | `/api/v1/events` | List events |
| GET | `/api/v1/events/{id}` | Get event details |
| DELETE | `/api/v1/events/{id}` | Delete event |
| GET | `/api/v1/events/{id}/seats` | Get seat availability |
| POST | `/api/v1/events/{id}/book` | Book seats |
| GET | `/api/v1/bookings` | List bookings |
| POST | `/api/v1/bookings/{id}/cancel` | Cancel booking |

## 🏛️ Tech Stack

### Backend
- **Go**: High-performance API server
- **PostgreSQL**: Primary data store
- **Redis**: Distributed locks & caching
- **ClickHouse**: Audit logging & analytics

### Frontend
- **HTML5/CSS3**: Responsive UI
- **Vanilla JavaScript**: Dynamic interactions
- **REST API**: Backend integration

### Infrastructure
- **Docker**: Containerization
- **Docker Compose**: Multi-service orchestration
- **Makefile**: Development commands

## 🔧 Configuration

### Environment Variables
```yaml
# Database
POSTGRES_USER: booking
POSTGRES_PASSWORD: booking123
POSTGRES_DB: event_booking

# Redis
REDIS_URL: redis://redis:6379

# ClickHouse
CLICKHOUSE_URL: tcp://clickhouse:9000
```

## 📈 Performance Features

- **Redis SetNX Locks**: 8-minute TTL prevents duplicate bookings
- **Database Constraints**: `booked_count <= total_capacity` at DB level
- **Atomic Updates**: Row-level locking for concurrent safety
- **Async Audit**: Fire-and-forget logging to ClickHouse

## 🧪 Testing Concurrency

```bash
# Test with 20 concurrent users for an event with capacity 5
for i in {1..20}; do
  curl -s -X POST http://localhost:8080/api/v1/events/{EVENT_ID}/book \
    -H "Content-Type: application/json" \
    -d '{"user_id":"user-'$i'","seats":["A1"]}' &
done
wait
```

## 📁 Project Structure

```
event-booking/
├── Makefile                    # Build commands
├── docker-compose.yaml         # Service orchestration
├── backend/                    # Go API server
│   ├── cmd/api/               # HTTP handlers
│   ├── internal/              # Business logic
│   │   ├── models/           # Data structures
│   │   ├── repository/       # Database layer
│   │   └── booking/          # Booking service
│   └── migrations/           # DB migrations
├── frontend/                   # Static web app
│   ├── index.html            # Main page
│   ├── styles.css            # Styling
│   ├── script.js             # Frontend logic
│   └── Dockerfile            # Nginx container
└── images/                    # Static assets
```

## 🎯 Interview Highlights

- **Scalable Architecture**: Microservices with proper separation
- **Concurrency Control**: Redis locks for race condition prevention
- **Data Integrity**: Database constraints + atomic operations
- **Audit Trail**: Complete action logging
- **Containerization**: Production-ready deployment
- **Real-time UI**: Dynamic seat selection with live updates

## 🤝 Contributing

1. Fork the repository
2. Create feature branch
3. Make changes
4. Test with `make up`
5. Submit pull request

## 📄 License

MIT License - feel free to use for learning and interviews!

---

**Built with ❤️ for demonstrating full-stack development skills**