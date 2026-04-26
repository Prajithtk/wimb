-- 000004_add_constraints.down.sql

DROP INDEX IF EXISTS idx_trips_driver_id;
DROP INDEX IF EXISTS idx_trips_status;
DROP INDEX IF EXISTS idx_gps_locations_trip_timestamp;
DROP INDEX IF EXISTS idx_trip_stop_statuses_trip_id;

ALTER TABLE trip_stop_statuses
  DROP CONSTRAINT IF EXISTS trip_stop_statuses_trip_id_stop_id_key;
