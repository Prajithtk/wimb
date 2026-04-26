-- Buses table
CREATE TABLE IF NOT EXISTS buses (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    operator_id     UUID NOT NULL REFERENCES operators(id) ON DELETE CASCADE,
    registration_no VARCHAR(20) NOT NULL UNIQUE,
    model           VARCHAR(100) NOT NULL DEFAULT '',
    capacity        INT NOT NULL DEFAULT 40,
    is_active       BOOLEAN NOT NULL DEFAULT true,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_buses_operator_id ON buses(operator_id);

-- Trips table
CREATE TABLE IF NOT EXISTS trips (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    route_id        UUID NOT NULL REFERENCES routes(id) ON DELETE RESTRICT,
    bus_id          UUID NOT NULL REFERENCES buses(id) ON DELETE RESTRICT,
    driver_id       UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    scheduled_start TIMESTAMPTZ NOT NULL,
    actual_start    TIMESTAMPTZ,
    scheduled_end   TIMESTAMPTZ NOT NULL,
    actual_end      TIMESTAMPTZ,
    status          VARCHAR(20) NOT NULL DEFAULT 'scheduled'
                        CHECK (status IN ('scheduled', 'in_progress', 'completed', 'cancelled')),
    current_stop_id UUID REFERENCES stops(id),
    current_lat     DOUBLE PRECISION,
    current_lng     DOUBLE PRECISION,
    last_updated    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_trips_route_id        ON trips(route_id);
CREATE INDEX idx_trips_bus_id          ON trips(bus_id);
CREATE INDEX idx_trips_driver_id       ON trips(driver_id);
CREATE INDEX idx_trips_status          ON trips(status);
CREATE INDEX idx_trips_scheduled_start ON trips(scheduled_start);

-- GPS locations table (append-only location history)
CREATE TABLE IF NOT EXISTS gps_locations (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    trip_id    UUID NOT NULL REFERENCES trips(id) ON DELETE CASCADE,
    bus_id     UUID NOT NULL REFERENCES buses(id) ON DELETE CASCADE,
    location   GEOMETRY(Point, 4326),
    latitude   DOUBLE PRECISION NOT NULL,
    longitude  DOUBLE PRECISION NOT NULL,
    accuracy   DOUBLE PRECISION NOT NULL DEFAULT 0,
    speed      DOUBLE PRECISION NOT NULL DEFAULT 0,
    heading    DOUBLE PRECISION NOT NULL DEFAULT 0,
    timestamp  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_gps_trip_id   ON gps_locations(trip_id);
CREATE INDEX idx_gps_timestamp ON gps_locations(timestamp DESC);
CREATE INDEX idx_gps_location  ON gps_locations USING GIST(location);

-- Trip stop statuses
CREATE TABLE IF NOT EXISTS trip_stop_statuses (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    trip_id           UUID NOT NULL REFERENCES trips(id) ON DELETE CASCADE,
    stop_id           UUID NOT NULL REFERENCES stops(id) ON DELETE RESTRICT,
    stop_sequence     INT NOT NULL,
    scheduled_arrival TIMESTAMPTZ NOT NULL,
    estimated_arrival TIMESTAMPTZ,
    actual_arrival    TIMESTAMPTZ,
    actual_departure  TIMESTAMPTZ,
    status            VARCHAR(20) NOT NULL DEFAULT 'pending'
                          CHECK (status IN ('pending', 'approaching', 'arrived', 'departed', 'skipped')),
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (trip_id, stop_id)
);

CREATE INDEX idx_trip_stop_trip_id ON trip_stop_statuses(trip_id);