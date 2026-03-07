# Development Guide

Complete implementation guide for the Bus Tracking Platform.

## Phase 1: Complete Backend (1-2 weeks)

### Repository Layer

Complete the repository implementations in `internal/repository/repository.go`.

**Key methods to implement:**

**RouteRepository:**
- `Create()` - Insert new route with stops
- `GetAll()` - List all active routes
- `GetByID()` - Get route details with stops
- `Update()` - Update route information
- `Delete()` - Soft delete route

**TripRepository:**
- `Create()` - Start new trip
- `GetActive()` - List currently running trips
- `UpdateStatus()` - Change trip status
- `UpdateLocation()` - Update current position

**GPSRepository:**
- `Insert()` - Store GPS points
- `GetLatest()` - Get most recent location
- `GetTrail()` - Get trip history

### Service Layer

Implement business logic in `internal/services/`:

**auth.go** - User registration and login
**location.go** - GPS processing and broadcasting
**eta.go** - Arrival time calculations
**stop_detection.go** - Geofencing logic

### Handler Layer

Complete HTTP endpoints in `internal/handlers/handlers.go`:

- Authentication handlers (register, login)
- Route management (CRUD)
- Trip operations (create, start, end)
- WebSocket handlers (driver, passenger)

## Phase 2: Testing

### Unit Tests
```bash
go test ./pkg/...
go test ./internal/services/...
```

### Integration Tests
```bash
make docker-up
go test ./internal/repository/...
```

## Phase 3: Frontend

### Driver App (React Native)
```bash
npx expo init driver-app
npm install @react-native-community/geolocation
```

### Passenger App (React Native)
```bash
npx expo init passenger-app
npm install react-native-maps
```

## Implementation Checklist

### Backend
- [ ] Complete repository layer
- [ ] Implement services
- [ ] Add handler logic
- [ ] Write tests
- [ ] Add validation

### Frontend
- [ ] Driver app
- [ ] Passenger app
- [ ] Operator dashboard

### Deployment
- [ ] Production config
- [ ] SSL setup
- [ ] Monitoring
- [ ] Backups

## Resources

- [Go Documentation](https://go.dev/doc/)
- [Fiber Framework](https://docs.gofiber.io/)
- [PostGIS](https://postgis.net/documentation/)
- [React Native](https://reactnative.dev/)

---

Happy building! 🚀
