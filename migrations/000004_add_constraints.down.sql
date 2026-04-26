-- 000004_add_constraints.down.sql

DROP INDEX IF EXISTS idx_trip_stop_statuses_trip_id;
DROP INDEX IF EXISTS idx_trips_driver_id;
DROP INDEX IF EXISTS idx_trips_status;
DROP INDEX IF EXISTS idx_gps_locations_trip_timestamp;

-- Restore the original simpler indexes that were dropped in the up migration
CREATE INDEX IF NOT EXISTS idx_trips_driver     ON trips (driver_id);
CREATE INDEX IF NOT EXISTS idx_trips_status     ON trips (status);
CREATE INDEX IF NOT EXISTS idx_gps_trip_id      ON gps_locations (trip_id);
CREATE INDEX IF NOT EXISTS idx_trip_stop_trip_id ON trip_stop_statuses (trip_id);
