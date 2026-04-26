-- Index for fast stop status lookups per trip
CREATE INDEX IF NOT EXISTS idx_trip_stop_statuses_trip_id
  ON trip_stop_statuses (trip_id);

-- Index for GPS trail queries (trip_id + timestamp DESC is the hot path)
CREATE INDEX IF NOT EXISTS idx_gps_locations_trip_timestamp
  ON gps_locations (trip_id, timestamp DESC);

-- Index for active trip queries
CREATE INDEX IF NOT EXISTS idx_trips_status
  ON trips (status)
  WHERE status = 'in_progress';

-- Index for driver trip lookups
CREATE INDEX IF NOT EXISTS idx_trips_driver_id
  ON trips (driver_id);
