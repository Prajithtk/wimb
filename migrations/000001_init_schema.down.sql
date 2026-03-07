DROP TRIGGER IF EXISTS update_trip_stop_status_updated_at ON trip_stop_status;
DROP TRIGGER IF EXISTS update_trips_updated_at ON trips;
DROP TRIGGER IF EXISTS update_buses_updated_at ON buses;
DROP TRIGGER IF EXISTS update_stops_updated_at ON stops;
DROP TRIGGER IF EXISTS update_routes_updated_at ON routes;
DROP TRIGGER IF EXISTS update_operators_updated_at ON operators;
DROP TRIGGER IF EXISTS update_users_updated_at ON users;

DROP FUNCTION IF EXISTS update_updated_at_column();

DROP TABLE IF EXISTS trip_stop_status;
DROP TABLE IF EXISTS gps_locations;
DROP TABLE IF EXISTS trips;
DROP TABLE IF EXISTS buses;
DROP TABLE IF EXISTS route_stops;
DROP TABLE IF EXISTS stops;
DROP TABLE IF EXISTS routes;
DROP TABLE IF EXISTS operators;
DROP TABLE IF EXISTS users;
