-- 000004_add_constraints.up.sql
-- Adds optimised indexes on top of what 000001 already created.
-- All indexes use IF NOT EXISTS so re-runs are safe.

-- Better composite index for GPS trail queries (replaces the simpler one from 000001)
DROP INDEX IF EXISTS idx_gps_locations_trip;
CREATE INDEX IF NOT EXISTS idx_gps_locations_trip_timestamp
    ON gps_locations (trip_id, timestamp DESC);

-- Partial index for active trip queries (much smaller than a full index on status)
DROP INDEX IF EXISTS idx_trips_status;
CREATE INDEX IF NOT EXISTS idx_trips_status
    ON trips (status)
    WHERE status = 'in_progress';

-- Index for driver trip lookups (000001 used idx_trips_driver, renaming for consistency)
DROP INDEX IF EXISTS idx_trips_driver;
CREATE INDEX IF NOT EXISTS idx_trips_driver_id
    ON trips (driver_id);

-- Index for fast stop status lookups per trip
DROP INDEX IF EXISTS idx_trip_stop_trip_id;
CREATE INDEX IF NOT EXISTS idx_trip_stop_statuses_trip_id
    ON trip_stop_statuses (trip_id);
