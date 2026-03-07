# API Examples

## Base URL
```
http://localhost:8080/api/v1
```

## Authentication

### Register
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "driver@example.com",
    "password": "password123",
    "name": "John Driver",
    "phone": "+1234567890",
    "role": "driver"
  }'
```

### Login
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "driver@example.com",
    "password": "password123"
  }'
```

Save the `access_token` from response:
```bash
export TOKEN="your-token-here"
```

## Routes

### Get All Routes
```bash
curl http://localhost:8080/api/v1/routes \
  -H "Authorization: Bearer $TOKEN"
```

### Create Route
```bash
curl -X POST http://localhost:8080/api/v1/routes \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "City Center to Airport",
    "short_code": "R1",
    "description": "Express route",
    "color": "#FF5733"
  }'
```

## Trips

### Create Trip
```bash
curl -X POST http://localhost:8080/api/v1/trips \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "route_id": "route-uuid",
    "bus_id": "bus-uuid",
    "scheduled_start": "2025-02-09T08:00:00Z",
    "scheduled_end": "2025-02-09T09:30:00Z"
  }'
```

### Start Trip
```bash
curl -X PUT http://localhost:8080/api/v1/trips/{trip-id}/start \
  -H "Authorization: Bearer $TOKEN"
```

### Get Active Trips
```bash
curl http://localhost:8080/api/v1/trips/active \
  -H "Authorization: Bearer $TOKEN"
```

## WebSocket Examples

### Driver Connection (JavaScript)
```javascript
const ws = new WebSocket('ws://localhost:8080/api/v1/ws/driver/{trip-id}');

ws.onopen = () => {
  // Send GPS update
  ws.send(JSON.stringify({
    type: 'gps_update',
    data: {
      trip_id: 'trip-uuid',
      latitude: 40.7128,
      longitude: -74.0060,
      speed: 45.5,
      heading: 180.0
    },
    timestamp: new Date().toISOString()
  }));
};
```

### Passenger Connection
```javascript
const ws = new WebSocket('ws://localhost:8080/api/v1/ws/passenger/{route-id}');

ws.onmessage = (event) => {
  const message = JSON.parse(event.data);
  
  if (message.type === 'trip_update') {
    console.log('Bus location:', message.data);
  }
  
  if (message.type === 'stop_update') {
    console.log('Stop status:', message.data);
  }
};
```

### Using wscat
```bash
# Install
npm install -g wscat

# Connect as driver
wscat -c "ws://localhost:8080/api/v1/ws/driver/{trip-id}"

# Send GPS update
{"type":"gps_update","data":{"latitude":40.7128,"longitude":-74.0060}}
```

## Testing Workflow

1. Register users (driver, passenger, operator)
2. Create operator account
3. Create routes and stops
4. Assign bus to route
5. Create trip
6. Driver starts trip
7. Driver streams GPS
8. Passengers connect and receive updates
9. Driver ends trip

## Response Examples

### Successful Login
```json
{
  "user": {
    "id": "uuid",
    "email": "driver@example.com",
    "name": "John Driver",
    "role": "driver"
  },
  "access_token": "eyJhbGc...",
  "refresh_token": "eyJhbGc..."
}
```

### Active Trips
```json
{
  "trips": [
    {
      "id": "uuid",
      "route_id": "uuid",
      "route_name": "City Center to Airport",
      "status": "in_progress",
      "current_location": {
        "latitude": 40.7128,
        "longitude": -74.0060
      }
    }
  ]
}
```

---

For more examples, see the [Development Guide](DEVELOPMENT_GUIDE.md).
