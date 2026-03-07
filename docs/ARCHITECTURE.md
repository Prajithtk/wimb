# Architecture

## System Overview

```
Mobile Apps → API Gateway → Services → Repository → Database
                    ↓
              WebSocket Hub → Redis Pub/Sub
```

## Components

### API Gateway (Fiber)
- HTTP REST endpoints
- WebSocket connections
- Authentication middleware
- CORS handling

### Service Layer
- **AuthService** - User authentication
- **LocationService** - GPS processing
- **ETAService** - Arrival predictions
- **TripService** - Trip management
- **RouteService** - Route operations

### Repository Layer
- **UserRepository** - User CRUD
- **RouteRepository** - Route management
- **TripRepository** - Trip lifecycle
- **GPSRepository** - Location storage

### Data Layer
- **PostgreSQL + PostGIS** - Main database
- **Redis** - Caching and Pub/Sub

## Data Flow

### GPS Streaming
```
Driver App → WebSocket → Location Service → PostgreSQL
                              ↓
                         Redis Pub/Sub
                              ↓
                      Broadcast Service
                              ↓
                      Passenger Apps
```

### ETA Calculation
```
Background Job (30s) → Get Active Trips
                            ↓
                    Get Current Location
                            ↓
                    Calculate Distance (PostGIS)
                            ↓
                    Factor in Speed
                            ↓
                    Update Database
                            ↓
                    Broadcast to Passengers
```

### Stop Detection
```
GPS Update → Check Distance to Stop
                    ↓
            Within 100m radius?
                    ↓
            Check if stationary
                    ↓
            Dwell time > 20s?
                    ↓
            Mark as "arrived"
                    ↓
            Bus moves away?
                    ↓
            Mark as "departed"
                    ↓
            Broadcast update
```

## Database Schema

### Core Tables
- `users` - Authentication and roles
- `operators` - Bus companies
- `buses` - Vehicle registry
- `routes` - Route paths (LineString)
- `stops` - Stop locations (Point)
- `route_stops` - Route-stop relationships
- `trips` - Active journeys
- `gps_locations` - Time-series GPS data
- `trip_stop_status` - ETA tracking

### Spatial Indexes
- GIST indexes on geometry columns
- Optimized for distance queries
- Fast proximity searches

## Technology Stack

### Backend
- **Go 1.21+** - High performance
- **Fiber v2** - Web framework
- **pgx** - PostgreSQL driver
- **go-redis** - Redis client

### Database
- **PostgreSQL 15** - Relational data
- **PostGIS** - Spatial extension
- **Redis 7** - Cache & Pub/Sub

### Real-Time
- **WebSocket** - Bi-directional communication
- **Redis Pub/Sub** - Message broadcasting

## Scaling Strategy

### Horizontal Scaling
```
Load Balancer (Nginx)
        ↓
    [Server 1] [Server 2] [Server 3]
        ↓           ↓           ↓
      Redis Pub/Sub (Shared)
               ↓
        PostgreSQL (Primary)
               ↓
        Read Replicas
```

### Performance Optimizations
- Connection pooling
- In-memory caching (routes, stops)
- Spatial indexes
- Batch GPS writes
- WebSocket connection limits

## Security

### Authentication
- JWT tokens (15min expiry)
- Refresh tokens (7 days)
- Role-based access control

### Data Protection
- HTTPS/WSS in production
- Password hashing (bcrypt)
- SQL injection prevention (parameterized queries)
- Rate limiting

## Monitoring

### Metrics
- Active connections
- GPS update rate
- Database query latency
- Redis latency
- Error rates

### Logging
- Structured JSON logs (zerolog)
- Request/response logging
- Error tracking
- Performance metrics

## Future Enhancements

1. **Machine Learning**
   - Predictive ETA using historical patterns
   - Anomaly detection for delays

2. **Advanced Features**
   - Multi-modal transit
   - Crowdsourced updates
   - Dynamic routing

3. **Integration**
   - Google Maps API
   - Payment systems
   - Third-party apps

---

For implementation details, see [Development Guide](DEVELOPMENT_GUIDE.md).
