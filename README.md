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
(Foolproof setup for new developers)

### Prerequisites
- Docker & Docker Compose
- Make (optional, for convenience commands)

### 1. Run Everything
```bash
# Clone and navigate to project
git clone <your-repo>
cd event-booking

# 1. Wipe any old conflicting data (if any)
make clean

# 2. Start all services in the background
make up-d

# 3. IMPORTANT: Wait 10 seconds for databases to boot, then initialize tables!
make init-db
```

### 2. Access Visual Interfaces (GUIs)
Once running, you can access the system and databases visually via your browser:

| Service | URL | Default Credentials |
|---------|-----|---------------------|
| **Main App UI** | [http://localhost:7776](http://localhost:7776) | N/A |
| **React App UI** *(New)* | [http://localhost:7779](http://localhost:7779) | N/A |
| **Redis UI** *(RedisInsight)* | [http://localhost:7777](http://localhost:7777) | Click "Add Redis Database", Host: `redis`, Port: `6379` |
| **Postgres UI** *(pgAdmin)* | http://localhost:7778 | User: `admin@admin.com`, Pass: `admin` |
| **ClickHouse UI** *(Play)* | http://localhost:7774/play | User: `default`, Password: `(leave blank)` |
| **Backend API** | http://localhost:7775/healthz | N/A |

**How to connect pgAdmin to your database:**
1. Open `http://localhost:7778` and login with `admin@admin.com` / `admin`.
2. Click **Add New Server**.
3. In **General** tab, name it "Event Booking".
4. In **Connection** tab, set Host name/address to `postgres`, Port to `5432`, Username to `booking`, and Password to `booking123`. Click Save!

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
The system is designed for high concurrency and performance:
- **Distributed Seat Locks**: Redis `SetNX` with an 8-minute TTL ensures that only one user can attempt to book a specific seat at a time, preventing race conditions. Locks auto-expire for self-healing.
- **Atomic Database Transactions**: All critical booking and cancellation operations are wrapped in PostgreSQL transactions, guaranteeing ACID properties and data consistency.
- **Optimistic Concurrency Control**: The `booked_count` is updated with a check (`booked_count + $1 <= total_capacity`) to prevent overbooking at the database level, even if Redis locks somehow fail.
- **Asynchronous Audit Logging**: Audit logs are sent to ClickHouse via a buffered channel and background goroutine, ensuring that logging does not block user-facing API requests.
- **Caching**: Event details are cached in Redis, reducing database load for frequently accessed data.
## 🧪 Testing Concurrency

```bash
# Test with 20 concurrent users for an event with capacity 5
for i in {1..20}; do
  curl -s -X POST http://localhost:7775/api/v1/events/{EVENT_ID}/book \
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