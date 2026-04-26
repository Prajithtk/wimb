-- 000003_add_trips.up.sql
-- 000001 already created trips, buses, gps_locations, and trip_stop_status.
-- This migration only renames trip_stop_status → trip_stop_statuses for consistency
-- and cleans up the duplicate index names from 000001.

-- Rename table
ALTER TABLE trip_stop_status RENAME TO trip_stop_statuses;

-- Rename indexes to match new table name
ALTER INDEX idx_trip_stop_status_trip   RENAME TO idx_trip_stop_trip_id;
ALTER INDEX idx_trip_stop_status_stop   RENAME TO idx_trip_stop_stop_id;
ALTER INDEX idx_trip_stop_status_status RENAME TO idx_trip_stop_status;
