package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yourusername/bus-tracking-platform/internal/models"
	pkg_geospatial "github.com/yourusername/bus-tracking-platform/pkg/geospatial"
)

// ─── Sentinel errors ──────────────────────────────────────────────────────────

var (
	ErrNotFound = errors.New("record not found")
	ErrConflict = errors.New("record already exists")
)

func notFound(err error, entity string) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("%s: %w", entity, ErrNotFound)
	}
	return fmt.Errorf("%s: %w", entity, err)
}

// ─── Pagination & filtering types ─────────────────────────────────────────────

// PaginationParams holds page/limit for list endpoints.
// Page is 1-indexed. Limit is capped at 100.
type PaginationParams struct {
	Page  int
	Limit int
}

// Offset computes the SQL OFFSET value.
func (p PaginationParams) Offset() int {
	if p.Page < 1 {
		p.Page = 1
	}
	return (p.Page - 1) * p.SafeLimit()
}

// SafeLimit clamps the limit to 1–100.
func (p PaginationParams) SafeLimit() int {
	if p.Limit <= 0 {
		return 20
	}
	if p.Limit > 100 {
		return 100
	}
	return p.Limit
}

// PagedResult wraps a slice result with total count for the client.
type PagedResult[T any] struct {
	Items      []T `json:"items"`
	TotalCount int `json:"total_count"`
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	TotalPages int `json:"total_pages"`
}

// NewPagedResult builds a PagedResult from a slice + total count.
func NewPagedResult[T any](items []T, total, page, limit int) PagedResult[T] {
	if items == nil {
		items = []T{}
	}
	totalPages := (total + limit - 1) / limit
	if totalPages < 1 {
		totalPages = 1
	}
	return PagedResult[T]{
		Items:      items,
		TotalCount: total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}
}

// TripFilter holds optional filters for listing trips.
// All fields are optional — zero value means "no filter".
type TripFilter struct {
	OperatorID *uuid.UUID          // only trips whose route belongs to this operator
	RouteID    *uuid.UUID          // filter by specific route
	DriverID   *uuid.UUID          // filter by driver
	Status     *models.TripStatus  // filter by status (scheduled/in_progress/completed/cancelled)
	Date       *time.Time          // filter trips whose scheduled_start is on this calendar date
	Pagination PaginationParams
}

// ─── Repositories ─────────────────────────────────────────────────────────────

type Repositories struct {
	User           UserRepository
	Operator       OperatorRepository
	Route          RouteRepository
	Stop           StopRepository
	Bus            BusRepository
	Trip           TripRepository
	GPS            GPSRepository
	TripStopStatus TripStopStatusRepository
	Passenger      PassengerRepository
}

func NewRepositories(db *pgxpool.Pool) *Repositories {
	return &Repositories{
		User:           NewUserRepository(db),
		Operator:       NewOperatorRepository(db),
		Route:          NewRouteRepository(db),
		Stop:           NewStopRepository(db),
		Bus:            NewBusRepository(db),
		Trip:           NewTripRepository(db),
		GPS:            NewGPSRepository(db),
		TripStopStatus: NewTripStopStatusRepository(db),
		Passenger:      NewPassengerRepository(db),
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
	GetAllPaginated(ctx context.Context, p PaginationParams) ([]*models.Route, int, error)
	GetByID(ctx context.Context, id uuid.UUID) (*models.Route, error)
	GetByOperatorID(ctx context.Context, operatorID uuid.UUID) ([]*models.Route, error)
	GetByOperatorIDPaginated(ctx context.Context, operatorID uuid.UUID, p PaginationParams) ([]*models.Route, int, error)
	Update(ctx context.Context, route *models.Route) error
	Delete(ctx context.Context, id uuid.UUID) error
	CreateRouteStop(ctx context.Context, routeStop *models.RouteStop) error
	GetRouteStops(ctx context.Context, routeID uuid.UUID) ([]*models.RouteStop, error)
}

type StopRepository interface {
	Create(ctx context.Context, stop *models.Stop) error
	GetAll(ctx context.Context) ([]*models.Stop, error)
	GetAllPaginated(ctx context.Context, p PaginationParams) ([]*models.Stop, int, error)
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
	GetFiltered(ctx context.Context, filter TripFilter) ([]*models.Trip, int, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status models.TripStatus) error
	UpdateLocation(ctx context.Context, id uuid.UUID, lat, lng float64) error
	UpdateCurrentStop(ctx context.Context, id uuid.UUID, stopID *uuid.UUID) error
	SetActualStart(ctx context.Context, id uuid.UUID, t time.Time) error
	SetActualEnd(ctx context.Context, id uuid.UUID, t time.Time) error
}

type GPSRepository interface {
	Insert(ctx context.Context, location *models.GPSLocation) error
	GetLatest(ctx context.Context, tripID uuid.UUID) (*models.GPSLocation, error)
	GetTrail(ctx context.Context, tripID uuid.UUID, limit int) ([]*models.GPSLocation, error)
}

type TripStopStatusRepository interface {
	InitForTrip(ctx context.Context, tripID uuid.UUID, routeStops []*models.RouteStop) error
	GetByTrip(ctx context.Context, tripID uuid.UUID) ([]*models.TripStopStatus, error)
	GetByTripAndStop(ctx context.Context, tripID, stopID uuid.UUID) (*models.TripStopStatus, error)
	UpdateStatus(ctx context.Context, tripID, stopID uuid.UUID, status models.StopStatus) error
	SetArrival(ctx context.Context, tripID, stopID uuid.UUID, t time.Time) error
	SetDeparture(ctx context.Context, tripID, stopID uuid.UUID, t time.Time) error
	SetEstimatedArrival(ctx context.Context, tripID, stopID uuid.UUID, t time.Time) error
}

// ─── User Repository ──────────────────────────────────────────────────────────

type userRepository struct{ db *pgxpool.Pool }

func NewUserRepository(db *pgxpool.Pool) UserRepository { return &userRepository{db: db} }

// Create inserts a new user and scans back the DB-generated timestamps.
func (r *userRepository) Create(ctx context.Context, user *models.User) error {
	return r.db.QueryRow(ctx,
		`INSERT INTO users (id, email, password_hash, name, phone, role, operator_id)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)
		 RETURNING created_at, updated_at`,
		user.ID, user.Email, user.PasswordHash, user.Name, user.Phone, user.Role, user.OperatorID,
	).Scan(&user.CreatedAt, &user.UpdatedAt)
}

func (r *userRepository) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	var user models.User
	err := r.db.QueryRow(ctx,
		`SELECT id, email, password_hash, name, phone, role, operator_id, is_active, created_at, updated_at
		 FROM users WHERE email = $1`, email,
	).Scan(
		&user.ID, &user.Email, &user.PasswordHash, &user.Name, &user.Phone,
		&user.Role, &user.OperatorID, &user.IsActive, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		return nil, notFound(err, "user")
	}
	return &user, nil
}

func (r *userRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	var user models.User
	err := r.db.QueryRow(ctx,
		`SELECT id, email, password_hash, name, phone, role, operator_id, is_active, created_at, updated_at
		 FROM users WHERE id = $1`, id,
	).Scan(
		&user.ID, &user.Email, &user.PasswordHash, &user.Name, &user.Phone,
		&user.Role, &user.OperatorID, &user.IsActive, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		return nil, notFound(err, "user")
	}
	return &user, nil
}

func (r *userRepository) Update(ctx context.Context, user *models.User) error {
	_, err := r.db.Exec(ctx,
		`UPDATE users SET name=$1, phone=$2, is_active=$3, updated_at=NOW() WHERE id=$4`,
		user.Name, user.Phone, user.IsActive, user.ID)
	return err
}

// ─── Operator Repository ──────────────────────────────────────────────────────

type operatorRepository struct{ db *pgxpool.Pool }

func NewOperatorRepository(db *pgxpool.Pool) OperatorRepository {
	return &operatorRepository{db: db}
}

// Create inserts a new operator and scans back timestamps.
func (r *operatorRepository) Create(ctx context.Context, operator *models.Operator) error {
	return r.db.QueryRow(ctx,
		`INSERT INTO operators (id, name, contact_info, is_active)
		 VALUES ($1, $2, $3, $4)
		 RETURNING created_at, updated_at`,
		operator.ID, operator.Name, operator.ContactInfo, operator.IsActive,
	).Scan(&operator.CreatedAt, &operator.UpdatedAt)
}

func (r *operatorRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Operator, error) {
	var o models.Operator
	err := r.db.QueryRow(ctx,
		`SELECT id, name, contact_info, is_active, created_at, updated_at
		 FROM operators WHERE id = $1`, id,
	).Scan(&o.ID, &o.Name, &o.ContactInfo, &o.IsActive, &o.CreatedAt, &o.UpdatedAt)
	if err != nil {
		return nil, notFound(err, "operator")
	}
	return &o, nil
}

// ─── Route Repository ─────────────────────────────────────────────────────────

type routeRepository struct{ db *pgxpool.Pool }

func NewRouteRepository(db *pgxpool.Pool) RouteRepository { return &routeRepository{db: db} }

const routeSelectCols = `id, operator_id, name, short_code, description, is_active, color, created_at, updated_at`

// Create inserts a route and scans back timestamps.
func (r *routeRepository) Create(ctx context.Context, route *models.Route) error {
	return r.db.QueryRow(ctx,
		`INSERT INTO routes (id, operator_id, name, short_code, description, is_active, color)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)
		 RETURNING created_at, updated_at`,
		route.ID, route.OperatorID, route.Name, route.ShortCode,
		route.Description, route.IsActive, route.Color,
	).Scan(&route.CreatedAt, &route.UpdatedAt)
}

func (r *routeRepository) GetAll(ctx context.Context) ([]*models.Route, error) {
	rows, err := r.db.Query(ctx,
		`SELECT `+routeSelectCols+` FROM routes WHERE is_active = true ORDER BY short_code`)
	if err != nil {
		return nil, fmt.Errorf("routes: %w", err)
	}
	defer rows.Close()
	return scanRouteRows(rows)
}

func (r *routeRepository) GetAllPaginated(ctx context.Context, p PaginationParams) ([]*models.Route, int, error) {
	var total int
	if err := r.db.QueryRow(ctx,
		`SELECT COUNT(*) FROM routes WHERE is_active = true`).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count routes: %w", err)
	}

	rows, err := r.db.Query(ctx,
		`SELECT `+routeSelectCols+` FROM routes WHERE is_active = true
		 ORDER BY short_code LIMIT $1 OFFSET $2`,
		p.SafeLimit(), p.Offset())
	if err != nil {
		return nil, 0, fmt.Errorf("routes paginated: %w", err)
	}
	defer rows.Close()
	routes, err := scanRouteRows(rows)
	return routes, total, err
}

func (r *routeRepository) GetByOperatorID(ctx context.Context, operatorID uuid.UUID) ([]*models.Route, error) {
	rows, err := r.db.Query(ctx,
		`SELECT `+routeSelectCols+` FROM routes WHERE operator_id=$1 AND is_active=true ORDER BY short_code`,
		operatorID)
	if err != nil {
		return nil, fmt.Errorf("routes: %w", err)
	}
	defer rows.Close()
	return scanRouteRows(rows)
}

func (r *routeRepository) GetByOperatorIDPaginated(ctx context.Context, operatorID uuid.UUID, p PaginationParams) ([]*models.Route, int, error) {
	var total int
	if err := r.db.QueryRow(ctx,
		`SELECT COUNT(*) FROM routes WHERE operator_id=$1 AND is_active=true`, operatorID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count operator routes: %w", err)
	}

	rows, err := r.db.Query(ctx,
		`SELECT `+routeSelectCols+` FROM routes WHERE operator_id=$1 AND is_active=true
		 ORDER BY short_code LIMIT $2 OFFSET $3`,
		operatorID, p.SafeLimit(), p.Offset())
	if err != nil {
		return nil, 0, fmt.Errorf("operator routes paginated: %w", err)
	}
	defer rows.Close()
	routes, err := scanRouteRows(rows)
	return routes, total, err
}

func (r *routeRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Route, error) {
	var route models.Route
	err := r.db.QueryRow(ctx,
		`SELECT `+routeSelectCols+` FROM routes WHERE id=$1`, id,
	).Scan(
		&route.ID, &route.OperatorID, &route.Name, &route.ShortCode,
		&route.Description, &route.IsActive, &route.Color,
		&route.CreatedAt, &route.UpdatedAt,
	)
	if err != nil {
		return nil, notFound(err, "route")
	}
	return &route, nil
}

func (r *routeRepository) Update(ctx context.Context, route *models.Route) error {
	_, err := r.db.Exec(ctx,
		`UPDATE routes SET name=$1, short_code=$2, description=$3, color=$4, updated_at=NOW() WHERE id=$5`,
		route.Name, route.ShortCode, route.Description, route.Color, route.ID)
	return err
}

func (r *routeRepository) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.Exec(ctx, `UPDATE routes SET is_active=false WHERE id=$1`, id)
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
		 FROM route_stops WHERE route_id=$1 ORDER BY stop_sequence`, routeID)
	if err != nil {
		return nil, fmt.Errorf("route stops: %w", err)
	}
	defer rows.Close()

	var stops []*models.RouteStop
	for rows.Next() {
		var rs models.RouteStop
		if err := rows.Scan(&rs.ID, &rs.RouteID, &rs.StopID, &rs.StopSequence, &rs.DistanceFromStart, &rs.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning route stop: %w", err)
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
			return nil, fmt.Errorf("scanning route: %w", err)
		}
		routes = append(routes, &route)
	}
	return routes, nil
}

// ─── Stop Repository ──────────────────────────────────────────────────────────

type stopRepository struct{ db *pgxpool.Pool }

func NewStopRepository(db *pgxpool.Pool) StopRepository { return &stopRepository{db: db} }

// Create inserts a stop and scans back timestamps.
func (r *stopRepository) Create(ctx context.Context, stop *models.Stop) error {
	stop.Location = pkg_geospatial.PostGISPoint(stop.Latitude, stop.Longitude)
	return r.db.QueryRow(ctx,
		`INSERT INTO stops (id, name, description, location, latitude, longitude)
		 VALUES ($1, $2, $3, ST_GeomFromText($4), $5, $6)
		 RETURNING created_at, updated_at`,
		stop.ID, stop.Name, stop.Description, stop.Location, stop.Latitude, stop.Longitude,
	).Scan(&stop.CreatedAt, &stop.UpdatedAt)
}

func (r *stopRepository) GetAll(ctx context.Context) ([]*models.Stop, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, name, description, latitude, longitude, created_at, updated_at FROM stops ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("stops: %w", err)
	}
	defer rows.Close()
	return scanStopRows(rows)
}

func (r *stopRepository) GetAllPaginated(ctx context.Context, p PaginationParams) ([]*models.Stop, int, error) {
	var total int
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM stops`).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count stops: %w", err)
	}

	rows, err := r.db.Query(ctx,
		`SELECT id, name, description, latitude, longitude, created_at, updated_at
		 FROM stops ORDER BY name LIMIT $1 OFFSET $2`,
		p.SafeLimit(), p.Offset())
	if err != nil {
		return nil, 0, fmt.Errorf("stops paginated: %w", err)
	}
	defer rows.Close()
	stops, err := scanStopRows(rows)
	return stops, total, err
}

func (r *stopRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Stop, error) {
	var s models.Stop
	err := r.db.QueryRow(ctx,
		`SELECT id, name, description, latitude, longitude, created_at, updated_at FROM stops WHERE id=$1`, id,
	).Scan(&s.ID, &s.Name, &s.Description, &s.Latitude, &s.Longitude, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		return nil, notFound(err, "stop")
	}
	return &s, nil
}

func scanStopRows(rows interface {
	Next() bool
	Scan(...any) error
}) ([]*models.Stop, error) {
	var stops []*models.Stop
	for rows.Next() {
		var s models.Stop
		if err := rows.Scan(&s.ID, &s.Name, &s.Description, &s.Latitude, &s.Longitude, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scanning stop: %w", err)
		}
		stops = append(stops, &s)
	}
	return stops, nil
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

// Create inserts a bus and scans back timestamps.
func (r *busRepository) Create(ctx context.Context, bus *models.Bus) error {
	return r.db.QueryRow(ctx,
		`INSERT INTO buses (id, operator_id, registration_no, model, capacity, is_active)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING created_at, updated_at`,
		bus.ID, bus.OperatorID, bus.RegistrationNo, bus.Model, bus.Capacity, bus.IsActive,
	).Scan(&bus.CreatedAt, &bus.UpdatedAt)
}

func (r *busRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Bus, error) {
	b, err := scanBus(r.db.QueryRow(ctx, `SELECT `+busSelectCols+` FROM buses WHERE id=$1`, id))
	if err != nil {
		return nil, notFound(err, "bus")
	}
	return b, nil
}

func (r *busRepository) GetByOperatorID(ctx context.Context, operatorID uuid.UUID) ([]*models.Bus, error) {
	rows, err := r.db.Query(ctx,
		`SELECT `+busSelectCols+` FROM buses WHERE operator_id=$1 AND is_active=true ORDER BY registration_no`,
		operatorID)
	if err != nil {
		return nil, fmt.Errorf("buses: %w", err)
	}
	defer rows.Close()

	var buses []*models.Bus
	for rows.Next() {
		b, err := scanBus(rows)
		if err != nil {
			return nil, fmt.Errorf("scanning bus: %w", err)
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
	_, err := r.db.Exec(ctx, `UPDATE buses SET is_active=false WHERE id=$1`, id)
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

// Create inserts a trip and scans back timestamps.
func (r *tripRepository) Create(ctx context.Context, trip *models.Trip) error {
	return r.db.QueryRow(ctx,
		`INSERT INTO trips (id, route_id, bus_id, driver_id, scheduled_start, scheduled_end, status)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)
		 RETURNING created_at, updated_at`,
		trip.ID, trip.RouteID, trip.BusID, trip.DriverID,
		trip.ScheduledStart, trip.ScheduledEnd, trip.Status,
	).Scan(&trip.CreatedAt, &trip.UpdatedAt)
}

func (r *tripRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Trip, error) {
	t, err := scanTrip(r.db.QueryRow(ctx, `SELECT `+tripSelectCols+` FROM trips WHERE id=$1`, id))
	if err != nil {
		return nil, notFound(err, "trip")
	}
	return t, nil
}

func (r *tripRepository) GetActive(ctx context.Context) ([]*models.Trip, error) {
	return r.queryTrips(ctx,
		`SELECT `+tripSelectCols+` FROM trips WHERE status='in_progress' ORDER BY scheduled_start`)
}

func (r *tripRepository) GetByRouteID(ctx context.Context, routeID uuid.UUID) ([]*models.Trip, error) {
	return r.queryTrips(ctx,
		`SELECT `+tripSelectCols+` FROM trips WHERE route_id=$1 ORDER BY scheduled_start DESC`, routeID)
}

func (r *tripRepository) GetByDriverID(ctx context.Context, driverID uuid.UUID) ([]*models.Trip, error) {
	return r.queryTrips(ctx,
		`SELECT `+tripSelectCols+` FROM trips WHERE driver_id=$1 ORDER BY scheduled_start DESC`, driverID)
}

// GetFiltered returns trips with optional filters and pagination.
// Operators call this with OperatorID set to see only their trips.
func (r *tripRepository) GetFiltered(ctx context.Context, filter TripFilter) ([]*models.Trip, int, error) {
	// Build WHERE clause dynamically
	where := "WHERE 1=1"
	args := []interface{}{}
	argN := 1

	if filter.OperatorID != nil {
		where += fmt.Sprintf(" AND t.route_id IN (SELECT id FROM routes WHERE operator_id=$%d)", argN)
		args = append(args, *filter.OperatorID)
		argN++
	}
	if filter.RouteID != nil {
		where += fmt.Sprintf(" AND t.route_id=$%d", argN)
		args = append(args, *filter.RouteID)
		argN++
	}
	if filter.DriverID != nil {
		where += fmt.Sprintf(" AND t.driver_id=$%d", argN)
		args = append(args, *filter.DriverID)
		argN++
	}
	if filter.Status != nil {
		where += fmt.Sprintf(" AND t.status=$%d", argN)
		args = append(args, *filter.Status)
		argN++
	}
	if filter.Date != nil {
		// Match trips whose scheduled_start falls on the given calendar date (UTC)
		where += fmt.Sprintf(" AND DATE(t.scheduled_start AT TIME ZONE 'UTC') = DATE($%d AT TIME ZONE 'UTC')", argN)
		args = append(args, *filter.Date)
		argN++
	}

	// Count total matching trips
	var total int
	countArgs := make([]interface{}, len(args))
	copy(countArgs, args)
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM trips t %s`, where)
	if err := r.db.QueryRow(ctx, countQuery, countArgs...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count trips: %w", err)
	}

	// Paginated result
	p := filter.Pagination
	pagedArgs := append(args, p.SafeLimit(), p.Offset())
	dataQuery := fmt.Sprintf(
		`SELECT `+tripSelectCols+` FROM trips t %s ORDER BY t.scheduled_start DESC LIMIT $%d OFFSET $%d`,
		where, argN, argN+1,
	)
	rows, err := r.db.Query(ctx, dataQuery, pagedArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("get filtered trips: %w", err)
	}
	defer rows.Close()

	var trips []*models.Trip
	for rows.Next() {
		t, err := scanTrip(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scanning trip: %w", err)
		}
		trips = append(trips, t)
	}
	return trips, total, rows.Err()
}

func (r *tripRepository) queryTrips(ctx context.Context, query string, args ...interface{}) ([]*models.Trip, error) {
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("trips query: %w", err)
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

func (r *tripRepository) UpdateCurrentStop(ctx context.Context, id uuid.UUID, stopID *uuid.UUID) error {
	_, err := r.db.Exec(ctx,
		`UPDATE trips SET current_stop_id=$1, updated_at=NOW() WHERE id=$2`, stopID, id)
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
	_, err := r.db.Exec(ctx,
		`INSERT INTO gps_locations
		 (id, trip_id, bus_id, location, latitude, longitude, accuracy, speed, heading, timestamp)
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
		 FROM gps_locations WHERE trip_id=$1 ORDER BY timestamp DESC LIMIT 1`, tripID,
	).Scan(
		&loc.ID, &loc.TripID, &loc.BusID,
		&loc.Latitude, &loc.Longitude,
		&loc.Accuracy, &loc.Speed, &loc.Heading,
		&loc.Timestamp, &loc.CreatedAt,
	)
	if err != nil {
		return nil, notFound(err, "gps location")
	}
	return &loc, nil
}

func (r *gpsRepository) GetTrail(ctx context.Context, tripID uuid.UUID, limit int) ([]*models.GPSLocation, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	rows, err := r.db.Query(ctx,
		`SELECT id, trip_id, bus_id, latitude, longitude, accuracy, speed, heading, timestamp, created_at
		 FROM gps_locations WHERE trip_id=$1 ORDER BY timestamp DESC LIMIT $2`,
		tripID, limit)
	if err != nil {
		return nil, fmt.Errorf("gps trail: %w", err)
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

// ─── TripStopStatus Repository ────────────────────────────────────────────────

type tripStopStatusRepository struct{ db *pgxpool.Pool }

func NewTripStopStatusRepository(db *pgxpool.Pool) TripStopStatusRepository {
	return &tripStopStatusRepository{db: db}
}

const tssSelectCols = `
	id, trip_id, stop_id, stop_sequence, scheduled_arrival,
	estimated_arrival, actual_arrival, actual_departure, status,
	created_at, updated_at`

func scanTSS(row interface{ Scan(...any) error }) (*models.TripStopStatus, error) {
	var t models.TripStopStatus
	err := row.Scan(
		&t.ID, &t.TripID, &t.StopID, &t.StopSequence, &t.ScheduledArrival,
		&t.EstimatedArrival, &t.ActualArrival, &t.ActualDeparture, &t.Status,
		&t.CreatedAt, &t.UpdatedAt,
	)
	return &t, err
}

func (r *tripStopStatusRepository) InitForTrip(ctx context.Context, tripID uuid.UUID, routeStops []*models.RouteStop) error {
	for _, rs := range routeStops {
		_, err := r.db.Exec(ctx,
			`INSERT INTO trip_stop_statuses
			 (id, trip_id, stop_id, stop_sequence, scheduled_arrival, status)
			 VALUES ($1, $2, $3, $4, NOW(), 'pending')
			 ON CONFLICT (trip_id, stop_id) DO NOTHING`,
			uuid.New(), tripID, rs.StopID, rs.StopSequence)
		if err != nil {
			return fmt.Errorf("init stop %s: %w", rs.StopID, err)
		}
	}
	return nil
}

func (r *tripStopStatusRepository) GetByTrip(ctx context.Context, tripID uuid.UUID) ([]*models.TripStopStatus, error) {
	rows, err := r.db.Query(ctx,
		`SELECT `+tssSelectCols+` FROM trip_stop_statuses WHERE trip_id=$1 ORDER BY stop_sequence`,
		tripID)
	if err != nil {
		return nil, fmt.Errorf("stop statuses: %w", err)
	}
	defer rows.Close()

	var statuses []*models.TripStopStatus
	for rows.Next() {
		t, err := scanTSS(rows)
		if err != nil {
			return nil, fmt.Errorf("scanning stop status: %w", err)
		}
		statuses = append(statuses, t)
	}
	return statuses, nil
}

func (r *tripStopStatusRepository) GetByTripAndStop(ctx context.Context, tripID, stopID uuid.UUID) (*models.TripStopStatus, error) {
	t, err := scanTSS(r.db.QueryRow(ctx,
		`SELECT `+tssSelectCols+` FROM trip_stop_statuses WHERE trip_id=$1 AND stop_id=$2`,
		tripID, stopID))
	if err != nil {
		return nil, notFound(err, "stop status")
	}
	return t, nil
}

func (r *tripStopStatusRepository) UpdateStatus(ctx context.Context, tripID, stopID uuid.UUID, status models.StopStatus) error {
	_, err := r.db.Exec(ctx,
		`UPDATE trip_stop_statuses SET status=$1, updated_at=NOW() WHERE trip_id=$2 AND stop_id=$3`,
		status, tripID, stopID)
	return err
}

func (r *tripStopStatusRepository) SetArrival(ctx context.Context, tripID, stopID uuid.UUID, t time.Time) error {
	_, err := r.db.Exec(ctx,
		`UPDATE trip_stop_statuses
		 SET actual_arrival=$1, status='arrived', updated_at=NOW()
		 WHERE trip_id=$2 AND stop_id=$3`,
		t, tripID, stopID)
	return err
}

func (r *tripStopStatusRepository) SetDeparture(ctx context.Context, tripID, stopID uuid.UUID, t time.Time) error {
	_, err := r.db.Exec(ctx,
		`UPDATE trip_stop_statuses
		 SET actual_departure=$1, status='departed', updated_at=NOW()
		 WHERE trip_id=$2 AND stop_id=$3`,
		t, tripID, stopID)
	return err
}

func (r *tripStopStatusRepository) SetEstimatedArrival(ctx context.Context, tripID, stopID uuid.UUID, t time.Time) error {
	_, err := r.db.Exec(ctx,
		`UPDATE trip_stop_statuses
		 SET estimated_arrival=$1, updated_at=NOW()
		 WHERE trip_id=$2 AND stop_id=$3`,
		t, tripID, stopID)
	return err
}