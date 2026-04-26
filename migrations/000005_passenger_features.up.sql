-- ─── Passenger Favorites ──────────────────────────────────────────────────────
-- Allows passengers to save routes they travel frequently.

CREATE TABLE IF NOT EXISTS passenger_favorites (
    id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    passenger_id UUID        NOT NULL REFERENCES users(id)   ON DELETE CASCADE,
    route_id     UUID        NOT NULL REFERENCES routes(id)  ON DELETE CASCADE,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT passenger_favorites_unique UNIQUE (passenger_id, route_id)
);

CREATE INDEX IF NOT EXISTS idx_passenger_favorites_passenger
    ON passenger_favorites (passenger_id);

CREATE INDEX IF NOT EXISTS idx_passenger_favorites_route
    ON passenger_favorites (route_id);

-- ─── Passenger Trip Notifications ─────────────────────────────────────────────
-- Stores which stops a passenger wants to be notified about.
-- (Used later for push notifications — stored now so the schema is ready.)

CREATE TABLE IF NOT EXISTS passenger_stop_alerts (
    id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    passenger_id UUID        NOT NULL REFERENCES users(id)  ON DELETE CASCADE,
    stop_id      UUID        NOT NULL REFERENCES stops(id)  ON DELETE CASCADE,
    route_id     UUID        NOT NULL REFERENCES routes(id) ON DELETE CASCADE,
    is_active    BOOLEAN     NOT NULL DEFAULT TRUE,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT passenger_stop_alerts_unique UNIQUE (passenger_id, stop_id, route_id)
);

CREATE INDEX IF NOT EXISTS idx_passenger_stop_alerts_passenger
    ON passenger_stop_alerts (passenger_id);
