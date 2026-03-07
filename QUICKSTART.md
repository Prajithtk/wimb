# Quick Start Guide

Get your Bus Tracking Platform running in 5 minutes!

## Prerequisites

- Docker and Docker Compose
- Go 1.21+
- Git

## Step 1: Extract the Project

```bash
# If you have the tar.gz file
tar -xzf bus-tracking-platform.tar.gz
cd bus-tracking-platform

# Or if you cloned from git
cd bus-tracking-platform
```

## Step 2: One-Command Setup

```bash
make setup
```

This will:
✅ Install Go dependencies
✅ Start PostgreSQL + PostGIS
✅ Start Redis
✅ Run database migrations

## Step 3: Run the Application

```bash
make run
```

You should see:
```
INFO Server starting address=:8080
```

## Step 4: Test the API

Open a new terminal:

```bash
curl http://localhost:8080/health
```

Expected response:
```json
{"status":"ok","time":"2025-02-09T..."}
```

## Common Commands

```bash
make docker-up      # Start infrastructure
make run            # Run application
make test           # Run tests
make db-reset       # Reset database
make docker-down    # Stop everything
```

## Next Steps

1. Read [Development Guide](docs/DEVELOPMENT_GUIDE.md) for implementation steps
2. See [API Examples](docs/API_EXAMPLES.md) for testing endpoints
3. Check [Architecture](docs/ARCHITECTURE.md) for system design

## Troubleshooting

### Port already in use
Change port in `config.yaml`:
```yaml
server:
  port: "8081"
```

### Database connection failed
```bash
make db-reset
```

## What's Included

✅ Complete database schema with PostGIS
✅ JWT authentication infrastructure  
✅ WebSocket hub for real-time updates
✅ Geospatial utilities (distance, ETA)
✅ Docker setup for development
✅ Comprehensive documentation

## Implementation Status

- ✅ Infrastructure (100%)
- ✅ Database schema (100%)
- ✅ Core framework (80%)
- ⬜ Repository layer (templates provided)
- ⬜ Service layer (templates provided)
- ⬜ Handler implementations (stubs ready)

Follow the Development Guide to complete the implementation!

---

🚀 You're all set! Happy coding!
