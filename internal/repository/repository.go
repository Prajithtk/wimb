package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yourusername/bus-tracking-platform/internal/models"
	pkg_geospatial "github.com/yourusername/bus-tracking-platform/pkg/geospatial"
)

// ─── Repositories ─────────────────────────────────────────────────────────────

type Repositories struct {
	User     UserRepository
	Operator OperatorRepository
	Route    RouteRepository
	Stop     StopRepository
	Bus      BusRepository
	Trip     TripRepository
	GPS      GPSRepository
}

func NewRepositories(db *pgxpool.Pool) *Repositories {
	return &Repositories{
		User:     NewUserRepository(db),
		Operator: NewOperatorRepository(db),
		Route:    NewRouteRepository(db),
		Stop:     NewStopRepository(db),
		Bus:      NewBusRepository(db),
		Trip:     NewTripRepository(db),
		GPS:      NewGPSRepository(db),
	}
}

// ─── Interfaces ───────────────────────────────────────────────────────────────

type UserRepository interface {
	Create(ctx context.Context, user *models.User) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.User, error)
	GetByEmail(ctx context.Context, email string) (*models.User, error)
	Update(ctx context.Context, user *models.User) error
}

type OperatorRepository interface {
	Create(ctx context.Context, operator *models.Operator) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Operator, error)
}

type RouteRepository interface {
	Create(ctx context.Context, route *models.Route) error
	GetAll(ctx context.Context) ([]*models.Route, error)
	GetByID(ctx context.Context, id uuid.UUID) (*models.Route, error)
	GetByOperatorID(ctx context.Context, operatorID uuid.UUID) ([]*models.Route, error)
	Update(ctx context.Context, route *models.Route) error
	Delete(ctx context.Context, id uuid.UUID) error
	CreateRouteStop(ctx context.Context, routeStop *models.RouteStop) error
	GetRouteStops(ctx context.Context, routeID uuid.UUID) ([]*models.RouteStop, error)
}

type StopRepository interface {
	Create(ctx context.Context, stop *models.Stop) error
	GetAll(ctx context.Context) ([]*models.Stop, error)
	GetByID(ctx context.Context, id uuid.UUID) (*models.Stop, error)
}

type BusRepository interface {
	Create(ctx context.Context, bus *models.Bus) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Bus, error)
	GetByOperatorID(ctx context.Context, operatorID uuid.UUID) ([]*models.Bus, error)
	Update(ctx context.Context, bus *models.Bus) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type TripRepository interface {
	Create(ctx context.Context, trip *models.Trip) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Trip, error)
	GetActive(ctx context.Context) ([]*models.Trip, error)
	GetByRouteID(ctx context.Context, routeID uuid.UUID) ([]*models.Trip, error)
	GetByDriverID(ctx context.Context, driverID uuid.UUID) ([]*models.Trip, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status models.TripStatus) error
	UpdateLocation(ctx context.Context, id uuid.UUID, lat, lng float64) error
	SetActualStart(ctx context.Context, id uuid.UUID, t time.Time) error
	SetActualEnd(ctx context.Context, id uuid.UUID, t time.Time) error
}

type GPSRepository interface {
	Insert(ctx context.Context, location *models.GPSLocation) error
	GetLatest(ctx context.Context, tripID uuid.UUID) (*models.GPSLocation, error)
	GetTrail(ctx context.Context, tripID uuid.UUID, limit int) ([]*models.GPSLocation, error)
}

// ─── User Repository ──────────────────────────────────────────────────────────

type userRepository struct{ db *pgxpool.Pool }

func NewUserRepository(db *pgxpool.Pool) UserRepository { return &userRepository{db: db} }

func (r *userRepository) Create(ctx context.Context, user *models.User) error {
	query := `
		INSERT INTO users (id, email, password_hash, name, phone, role, operator_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := r.db.Exec(ctx, query,
		user.ID, user.Email, user.PasswordHash, user.Name, user.Phone, user.Role, user.OperatorID)
	return err
}

func (r *userRepository) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	query := `
		SELECT id, email, password_hash, name, phone, role, operator_id, is_active, created_at, updated_at
		FROM users WHERE email = $1
	`
	var user models.User
	err := r.db.QueryRow(ctx, query, email).Scan(
		&user.ID, &user.Email, &user.PasswordHash, &user.Name, &user.Phone,
		&user.Role, &user.OperatorID, &user.IsActive, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	query := `
		SELECT id, email, password_hash, name, phone, role, operator_id, is_active, created_at, updated_at
		FROM users WHERE id = $1
	`
	var user models.User
	err := r.db.QueryRow(ctx, query, id).Scan(
		&user.ID, &user.Email, &user.PasswordHash, &user.Name, &user.Phone,
		&user.Role, &user.OperatorID, &user.IsActive, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) Update(ctx context.Context, user *models.User) error {
	_, err := r.db.Exec(ctx,
		`UPDATE users SET name = $1, phone = $2, is_active = $3 WHERE id = $4`,
		user.Name, user.Phone, user.IsActive, user.ID)
	return err
}

// ─── Operator Repository ──────────────────────────────────────────────────────

type operatorRepository struct{ db *pgxpool.Pool }

func NewOperatorRepository(db *pgxpool.Pool) OperatorRepository {
	return &operatorRepository{db: db}
}

func (r *operatorRepository) Create(ctx context.Context, operator *models.Operator) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO operators (id, name, contact_info, is_active) VALUES ($1, $2, $3, $4)`,
		operator.ID, operator.Name, operator.ContactInfo, operator.IsActive)
	return err
}

func (r *operatorRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Operator, error) {
	var o models.Operator
	err := r.db.QueryRow(ctx,
		`SELECT id, name, contact_info, is_active, created_at, updated_at FROM operators WHERE id = $1`, id,
	).Scan(&o.ID, &o.Name, &o.ContactInfo, &o.IsActive, &o.CreatedAt, &o.UpdatedAt)
	return &o, err
}

// ─── Route Repository ─────────────────────────────────────────────────────────

type routeRepository struct{ db *pgxpool.Pool }

func NewRouteRepository(db *pgxpool.Pool) RouteRepository { return &routeRepository{db: db} }

const routeSelectCols = `id, operator_id, name, short_code, description, is_active, color, created_at, updated_at`

func (r *routeRepository) scanRoute(row interface{ Scan(...any) error }) (*models.Route, error) {
	var route models.Route
	err := row.Scan(
		&route.ID, &route.OperatorID, &route.Name, &route.ShortCode,
		&route.Description, &route.IsActive, &route.Color,
		&route.CreatedAt, &route.UpdatedAt,
	)
	return &route, err
}

func (r *routeRepository) Create(ctx context.Context, route *models.Route) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO routes (id, operator_id, name, short_code, description, is_active, color)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		route.ID, route.OperatorID, route.Name, route.ShortCode,
		route.Description, route.IsActive, route.Color)
	return err
}

func (r *routeRepository) GetAll(ctx context.Context) ([]*models.Route, error) {
	rows, err := r.db.Query(ctx,
		`SELECT `+routeSelectCols+` FROM routes WHERE is_active = true ORDER BY short_code`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanRouteRows(rows)
}

func (r *routeRepository) GetByOperatorID(ctx context.Context, operatorID uuid.UUID) ([]*models.Route, error) {
	rows, err := r.db.Query(ctx,
		`SELECT `+routeSelectCols+` FROM routes WHERE operator_id = $1 AND is_active = true ORDER BY short_code`,
		operatorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanRouteRows(rows)
}

func (r *routeRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Route, error) {
	var route models.Route
	err := r.db.QueryRow(ctx,
		`SELECT `+routeSelectCols+` FROM routes WHERE id = $1`, id,
	).Scan(
		&route.ID, &route.OperatorID, &route.Name, &route.ShortCode,
		&route.Description, &route.IsActive, &route.Color,
		&route.CreatedAt, &route.UpdatedAt,
	)
	return &route, err
}

func (r *routeRepository) Update(ctx context.Context, route *models.Route) error {
	_, err := r.db.Exec(ctx,
		`UPDATE routes SET name=$1, short_code=$2, description=$3, color=$4, updated_at=NOW() WHERE id=$5`,
		route.Name, route.ShortCode, route.Description, route.Color, route.ID)
	return err
}

func (r *routeRepository) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.Exec(ctx, `UPDATE routes SET is_active = false WHERE id = $1`, id)
	return err
}

func (r *routeRepository) CreateRouteStop(ctx context.Context, rs *models.RouteStop) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO route_stops (id, route_id, stop_id, stop_sequence, distance_from_start)
		 VALUES ($1, $2, $3, $4, $5)`,
		rs.ID, rs.RouteID, rs.StopID, rs.StopSequence, rs.DistanceFromStart)
	return err
}

func (r *routeRepository) GetRouteStops(ctx context.Context, routeID uuid.UUID) ([]*models.RouteStop, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, route_id, stop_id, stop_sequence, distance_from_start, created_at
		 FROM route_stops WHERE route_id = $1 ORDER BY stop_sequence`,
		routeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stops []*models.RouteStop
	for rows.Next() {
		var rs models.RouteStop
		if err := rows.Scan(&rs.ID, &rs.RouteID, &rs.StopID, &rs.StopSequence, &rs.DistanceFromStart, &rs.CreatedAt); err != nil {
			return nil, err
		}
		stops = append(stops, &rs)
	}
	return stops, nil
}

func scanRouteRows(rows interface {
	Next() bool
	Scan(...any) error
}) ([]*models.Route, error) {
	var routes []*models.Route
	for rows.Next() {
		var route models.Route
		if err := rows.Scan(
			&route.ID, &route.OperatorID, &route.Name, &route.ShortCode,
			&route.Description, &route.IsActive, &route.Color,
			&route.CreatedAt, &route.UpdatedAt,
		); err != nil {
			return nil, err
		}
		routes = append(routes, &route)
	}
	return routes, nil
}

// ─── Stop Repository ──────────────────────────────────────────────────────────

type stopRepository struct{ db *pgxpool.Pool }

func NewStopRepository(db *pgxpool.Pool) StopRepository { return &stopRepository{db: db} }

func (r *stopRepository) Create(ctx context.Context, stop *models.Stop) error {
	stop.Location = pkg_geospatial.PostGISPoint(stop.Latitude, stop.Longitude)
	_, err := r.db.Exec(ctx,
		`INSERT INTO stops (id, name, description, location, latitude, longitude)
		 VALUES ($1, $2, $3, ST_GeomFromText($4), $5, $6)`,
		stop.ID, stop.Name, stop.Description, stop.Location, stop.Latitude, stop.Longitude)
	return err
}

func (r *stopRepository) GetAll(ctx context.Context) ([]*models.Stop, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, name, description, latitude, longitude, created_at, updated_at FROM stops ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stops []*models.Stop
	for rows.Next() {
		var s models.Stop
		if err := rows.Scan(&s.ID, &s.Name, &s.Description, &s.Latitude, &s.Longitude, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		stops = append(stops, &s)
	}
	return stops, nil
}

func (r *stopRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Stop, error) {
	var s models.Stop
	err := r.db.QueryRow(ctx,
		`SELECT id, name, description, latitude, longitude, created_at, updated_at FROM stops WHERE id = $1`, id,
	).Scan(&s.ID, &s.Name, &s.Description, &s.Latitude, &s.Longitude, &s.CreatedAt, &s.UpdatedAt)
	return &s, err
}

// ─── Bus Repository ───────────────────────────────────────────────────────────

type busRepository struct{ db *pgxpool.Pool }

func NewBusRepository(db *pgxpool.Pool) BusRepository { return &busRepository{db: db} }

const busSelectCols = `id, operator_id, registration_no, model, capacity, is_active, created_at, updated_at`

func scanBus(row interface{ Scan(...any) error }) (*models.Bus, error) {
	var b models.Bus
	err := row.Scan(&b.ID, &b.OperatorID, &b.RegistrationNo, &b.Model, &b.Capacity, &b.IsActive, &b.CreatedAt, &b.UpdatedAt)
	return &b, err
}

func (r *busRepository) Create(ctx context.Context, bus *models.Bus) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO buses (id, operator_id, registration_no, model, capacity, is_active)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		bus.ID, bus.OperatorID, bus.RegistrationNo, bus.Model, bus.Capacity, bus.IsActive)
	return err
}

func (r *busRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Bus, error) {
	return scanBus(r.db.QueryRow(ctx,
		`SELECT `+busSelectCols+` FROM buses WHERE id = $1`, id))
}

func (r *busRepository) GetByOperatorID(ctx context.Context, operatorID uuid.UUID) ([]*models.Bus, error) {
	rows, err := r.db.Query(ctx,
		`SELECT `+busSelectCols+` FROM buses WHERE operator_id = $1 AND is_active = true ORDER BY registration_no`,
		operatorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var buses []*models.Bus
	for rows.Next() {
		b, err := scanBus(rows)
		if err != nil {
			return nil, err
		}
		buses = append(buses, b)
	}
	return buses, nil
}

func (r *busRepository) Update(ctx context.Context, bus *models.Bus) error {
	_, err := r.db.Exec(ctx,
		`UPDATE buses SET registration_no=$1, model=$2, capacity=$3, updated_at=NOW() WHERE id=$4`,
		bus.RegistrationNo, bus.Model, bus.Capacity, bus.ID)
	return err
}

func (r *busRepository) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.Exec(ctx, `UPDATE buses SET is_active = false WHERE id = $1`, id)
	return err
}

// ─── Trip Repository ──────────────────────────────────────────────────────────

type tripRepository struct{ db *pgxpool.Pool }

func NewTripRepository(db *pgxpool.Pool) TripRepository { return &tripRepository{db: db} }

const tripSelectCols = `
	id, route_id, bus_id, driver_id,
	scheduled_start, actual_start, scheduled_end, actual_end,
	status, current_stop_id, current_lat, current_lng,
	last_updated, created_at, updated_at`

func scanTrip(row interface{ Scan(...any) error }) (*models.Trip, error) {
	var t models.Trip
	err := row.Scan(
		&t.ID, &t.RouteID, &t.BusID, &t.DriverID,
		&t.ScheduledStart, &t.ActualStart, &t.ScheduledEnd, &t.ActualEnd,
		&t.Status, &t.CurrentStopID, &t.CurrentLat, &t.CurrentLng,
		&t.LastUpdated, &t.CreatedAt, &t.UpdatedAt,
	)
	return &t, err
}

func (r *tripRepository) Create(ctx context.Context, trip *models.Trip) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO trips (id, route_id, bus_id, driver_id, scheduled_start, scheduled_end, status)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		trip.ID, trip.RouteID, trip.BusID, trip.DriverID,
		trip.ScheduledStart, trip.ScheduledEnd, trip.Status)
	return err
}

func (r *tripRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Trip, error) {
	return scanTrip(r.db.QueryRow(ctx,
		`SELECT `+tripSelectCols+` FROM trips WHERE id = $1`, id))
}

func (r *tripRepository) GetActive(ctx context.Context) ([]*models.Trip, error) {
	return r.queryTrips(ctx,
		`SELECT `+tripSelectCols+` FROM trips WHERE status = 'in_progress' ORDER BY scheduled_start`)
}

func (r *tripRepository) GetByRouteID(ctx context.Context, routeID uuid.UUID) ([]*models.Trip, error) {
	return r.queryTrips(ctx,
		`SELECT `+tripSelectCols+` FROM trips WHERE route_id = $1 ORDER BY scheduled_start DESC`, routeID)
}

func (r *tripRepository) GetByDriverID(ctx context.Context, driverID uuid.UUID) ([]*models.Trip, error) {
	return r.queryTrips(ctx,
		`SELECT `+tripSelectCols+` FROM trips WHERE driver_id = $1 ORDER BY scheduled_start DESC`, driverID)
}

func (r *tripRepository) queryTrips(ctx context.Context, query string, args ...interface{}) ([]*models.Trip, error) {
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var trips []*models.Trip
	for rows.Next() {
		t, err := scanTrip(rows)
		if err != nil {
			return nil, fmt.Errorf("scanning trip: %w", err)
		}
		trips = append(trips, t)
	}
	return trips, nil
}

func (r *tripRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status models.TripStatus) error {
	_, err := r.db.Exec(ctx,
		`UPDATE trips SET status=$1, updated_at=NOW() WHERE id=$2`, status, id)
	return err
}

func (r *tripRepository) UpdateLocation(ctx context.Context, id uuid.UUID, lat, lng float64) error {
	_, err := r.db.Exec(ctx,
		`UPDATE trips SET current_lat=$1, current_lng=$2, last_updated=NOW(), updated_at=NOW() WHERE id=$3`,
		lat, lng, id)
	return err
}

func (r *tripRepository) SetActualStart(ctx context.Context, id uuid.UUID, t time.Time) error {
	_, err := r.db.Exec(ctx,
		`UPDATE trips SET actual_start=$1, updated_at=NOW() WHERE id=$2`, t, id)
	return err
}

func (r *tripRepository) SetActualEnd(ctx context.Context, id uuid.UUID, t time.Time) error {
	_, err := r.db.Exec(ctx,
		`UPDATE trips SET actual_end=$1, updated_at=NOW() WHERE id=$2`, t, id)
	return err
}

// ─── GPS Repository ───────────────────────────────────────────────────────────

type gpsRepository struct{ db *pgxpool.Pool }

func NewGPSRepository(db *pgxpool.Pool) GPSRepository { return &gpsRepository{db: db} }

func (r *gpsRepository) Insert(ctx context.Context, loc *models.GPSLocation) error {
	// Note: $4=lat, $5=lng — ST_MakePoint takes (lng, lat) for correct WGS84
	_, err := r.db.Exec(ctx,
		`INSERT INTO gps_locations (id, trip_id, bus_id, location, latitude, longitude, accuracy, speed, heading, timestamp)
		 VALUES ($1, $2, $3, ST_SetSRID(ST_MakePoint($5, $4), 4326), $4, $5, $6, $7, $8, $9)`,
		loc.ID, loc.TripID, loc.BusID,
		loc.Latitude, loc.Longitude,
		loc.Accuracy, loc.Speed, loc.Heading, loc.Timestamp)
	return err
}

func (r *gpsRepository) GetLatest(ctx context.Context, tripID uuid.UUID) (*models.GPSLocation, error) {
	var loc models.GPSLocation
	err := r.db.QueryRow(ctx,
		`SELECT id, trip_id, bus_id, latitude, longitude, accuracy, speed, heading, timestamp, created_at
		 FROM gps_locations WHERE trip_id = $1 ORDER BY timestamp DESC LIMIT 1`,
		tripID,
	).Scan(
		&loc.ID, &loc.TripID, &loc.BusID,
		&loc.Latitude, &loc.Longitude,
		&loc.Accuracy, &loc.Speed, &loc.Heading,
		&loc.Timestamp, &loc.CreatedAt,
	)
	return &loc, err
}

func (r *gpsRepository) GetTrail(ctx context.Context, tripID uuid.UUID, limit int) ([]*models.GPSLocation, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	rows, err := r.db.Query(ctx,
		`SELECT id, trip_id, bus_id, latitude, longitude, accuracy, speed, heading, timestamp, created_at
		 FROM gps_locations WHERE trip_id = $1 ORDER BY timestamp DESC LIMIT $2`,
		tripID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var locations []*models.GPSLocation
	for rows.Next() {
		var loc models.GPSLocation
		if err := rows.Scan(
			&loc.ID, &loc.TripID, &loc.BusID,
			&loc.Latitude, &loc.Longitude,
			&loc.Accuracy, &loc.Speed, &loc.Heading,
			&loc.Timestamp, &loc.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scanning gps location: %w", err)
		}
		locations = append(locations, &loc)
	}
	return locations, nil
}