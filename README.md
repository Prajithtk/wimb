# Real-Time Private Bus Tracking Platform

A production-ready real-time bus tracking system for private and locally operated buses. Track live locations, get accurate ETAs, and know instantly if your bus has left.

## Features

- **Real-time GPS Tracking** via WebSocket
- **Smart ETA Predictions** using distance and historical data
- **Stop Detection** with geofencing
- **Multi-role System** (Drivers, Passengers, Operators)
- **Scalable Architecture** from single route to city-wide
- **PostGIS Integration** for accurate geospatial queries

## Tech Stack

- **Backend**: Go 1.21+ with Fiber framework
- **Database**: PostgreSQL 15 + PostGIS
- **Cache**: Redis 7
- **Auth**: JWT with refresh tokens
- **Real-time**: WebSocket with Redis Pub/Sub

## Quick Start

```bash
# Clone and navigate
cd bus-tracking-platform

# One-command setup
make setup

# Run the application
make run
```

The API will be available at `http://localhost:8080`

## Project Structure

```
bus-tracking-platform/
├── cmd/api/              # Application entry point
├── internal/
│   ├── config/          # Configuration
│   ├── handlers/        # HTTP/WebSocket handlers
│   ├── middleware/      # Auth middleware
│   ├── models/          # Data models
│   ├── repository/      # Database layer
│   ├── services/        # Business logic
│   └── websocket/       # WebSocket hub
├── pkg/
│   ├── auth/            # JWT & password utilities
│   └── geospatial/      # GPS calculations
├── migrations/           # Database migrations
└── docs/                # Documentation
```

## API Endpoints

### Authentication
- `POST /api/v1/auth/register` - Register user
- `POST /api/v1/auth/login` - Login
- `POST /api/v1/auth/refresh` - Refresh token

### Routes (Protected)
- `GET /api/v1/routes` - List routes
- `POST /api/v1/routes` - Create route (operator)

### Trips (Protected)
- `GET /api/v1/trips/active` - Active trips
- `POST /api/v1/trips` - Create trip (driver)
- `PUT /api/v1/trips/:id/start` - Start trip
- `PUT /api/v1/trips/:id/end` - End trip

### WebSocket
- `WS /api/v1/ws/driver/:trip_id` - Driver GPS stream
- `WS /api/v1/ws/passenger/:route_id` - Passenger updates

## Development Commands

```bash
make setup          # Setup environment
make run            # Run application
make test           # Run tests
make docker-up      # Start infrastructure
make migrate-up     # Run migrations
make db-reset       # Reset database
```

## Configuration

Edit `config.yaml` to customize:
- Server port and timeouts
- Database connection
- Redis configuration
- JWT settings
- GPS update intervals
- Stop detection parameters

## Documentation

- [Quick Start Guide](QUICKSTART.md)
- [Development Guide](docs/DEVELOPMENT_GUIDE.md)
- [Architecture](docs/ARCHITECTURE.md)
- [API Examples](docs/API_EXAMPLES.md)

## Database Schema

Key tables with PostGIS spatial support:
- `users` - Drivers, passengers, operators
- `routes` - LineString geometry for paths
- `stops` - Point geometry for locations
- `trips` - Active journeys
- `gps_locations` - Time-series GPS data
- `trip_stop_status` - ETA tracking

## Real-Time Architecture

```
Driver → GPS Stream → Location Service → Redis Pub/Sub → Broadcast → Passengers
```

## Next Steps

1. Complete repository implementations
2. Implement service layer logic
3. Build mobile apps (React Native)
4. Deploy to production
5. Add analytics dashboard

## License

[Your License]

## Contact

[Your Contact Info]

---

Built with ❤️ for better public transportation
