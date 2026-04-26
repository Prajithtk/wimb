-- 000003_add_trips.down.sql
-- Reverses the rename done in the up migration.

ALTER INDEX IF EXISTS idx_trip_stop_status    RENAME TO idx_trip_stop_status_status;
ALTER INDEX IF EXISTS idx_trip_stop_stop_id   RENAME TO idx_trip_stop_status_stop;
ALTER INDEX IF EXISTS idx_trip_stop_trip_id   RENAME TO idx_trip_stop_status_trip;

ALTER TABLE trip_stop_statuses RENAME TO trip_stop_status;
