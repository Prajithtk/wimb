package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yourusername/bus-tracking-platform/internal/models"
	pkg_geospatial "github.com/yourusername/bus-tracking-platform/pkg/geospatial"
)

type Repositories struct {
	User     UserRepository
	Operator OperatorRepository  // Add this line
	Route    RouteRepository
	Stop     StopRepository
	Trip     TripRepository
	GPS      GPSRepository
}

func NewRepositories(db *pgxpool.Pool) *Repositories {
	return &Repositories{
		User:     NewUserRepository(db),
		Operator: NewOperatorRepository(db),  // Add this line
		Route:    NewRouteRepository(db),
		Stop:     NewStopRepository(db),
		Trip:     NewTripRepository(db),
		GPS:      NewGPSRepository(db),
	}
}

type UserRepository interface {
	Create(ctx context.Context, user *models.User) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.User, error)
	GetByEmail(ctx context.Context, email string) (*models.User, error)
	Update(ctx context.Context, user *models.User) error
}

type RouteRepository interface {
	Create(ctx context.Context, route *models.Route) error
	GetAll(ctx context.Context) ([]*models.Route, error)
	GetByID(ctx context.Context, id uuid.UUID) (*models.Route, error)
	Update(ctx context.Context, route *models.Route) error
	Delete(ctx context.Context, id uuid.UUID) error
	CreateRouteStop(ctx context.Context, routeStop *models.RouteStop) error  // Add this
}

type StopRepository interface {
	Create(ctx context.Context, stop *models.Stop) error
	GetAll(ctx context.Context) ([]*models.Stop, error)
	GetByID(ctx context.Context, id uuid.UUID) (*models.Stop, error)
}

type TripRepository interface {
	Create(ctx context.Context, trip *models.Trip) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Trip, error)
	GetActive(ctx context.Context) ([]*models.Trip, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status models.TripStatus) error
	UpdateLocation(ctx context.Context, id uuid.UUID, lat, lng float64) error
}

type GPSRepository interface {
	Insert(ctx context.Context, location *models.GPSLocation) error
	GetLatest(ctx context.Context, tripID uuid.UUID) (*models.GPSLocation, error)
	GetTrail(ctx context.Context, tripID uuid.UUID, limit int) ([]*models.GPSLocation, error)
}

type OperatorRepository interface {
	Create(ctx context.Context, operator *models.Operator) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Operator, error)
}

type userRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) UserRepository {
	return &userRepository{db: db}
}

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
	query := `
		UPDATE users SET name = $1, phone = $2, is_active = $3
		WHERE id = $4
	`
	_, err := r.db.Exec(ctx, query, user.Name, user.Phone, user.IsActive, user.ID)
	return err
}

type routeRepository struct {
	db *pgxpool.Pool
}

func NewRouteRepository(db *pgxpool.Pool) RouteRepository {
	return &routeRepository{db: db}
}

func (r *routeRepository) Create(ctx context.Context, route *models.Route) error {
	query := `
		INSERT INTO routes (id, operator_id, name, short_code, description, is_active, color)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := r.db.Exec(ctx, query,
		route.ID, route.OperatorID, route.Name, route.ShortCode,
		route.Description, route.IsActive, route.Color)
	return err
}

func (r *routeRepository) GetAll(ctx context.Context) ([]*models.Route, error) {
	query := `
		SELECT id, operator_id, name, short_code, description, is_active, color, created_at, updated_at
		FROM routes
		WHERE is_active = true
		ORDER BY short_code
	`
	
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var routes []*models.Route
	for rows.Next() {
		var route models.Route
		err := rows.Scan(
			&route.ID, &route.OperatorID, &route.Name, &route.ShortCode,
			&route.Description, &route.IsActive, &route.Color,
			&route.CreatedAt, &route.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		routes = append(routes, &route)
	}
	
	return routes, nil
}

func (r *routeRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Route, error) {
	query := `
		SELECT id, operator_id, name, short_code, description, is_active, color, created_at, updated_at
		FROM routes WHERE id = $1
	`
	
	var route models.Route
	err := r.db.QueryRow(ctx, query, id).Scan(
		&route.ID, &route.OperatorID, &route.Name, &route.ShortCode,
		&route.Description, &route.IsActive, &route.Color,
		&route.CreatedAt, &route.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	
	return &route, nil
}

func (r *routeRepository) Update(ctx context.Context, route *models.Route) error {
	query := `
		UPDATE routes 
		SET name = $1, short_code = $2, description = $3, color = $4
		WHERE id = $5
	`
	_, err := r.db.Exec(ctx, query,
		route.Name, route.ShortCode, route.Description, route.Color, route.ID)
	return err
}

func (r *routeRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE routes SET is_active = false WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	return err
}

func (r *routeRepository) CreateRouteStop(ctx context.Context, routeStop *models.RouteStop) error {
	query := `
		INSERT INTO route_stops (id, route_id, stop_id, stop_sequence, distance_from_start)
		VALUES ($1, $2, $3, $4, $5)
	`
	_, err := r.db.Exec(ctx, query,
		routeStop.ID, routeStop.RouteID, routeStop.StopID,
		routeStop.StopSequence, routeStop.DistanceFromStart)
	return err
}

type stopRepository struct {
	db *pgxpool.Pool
}

func NewStopRepository(db *pgxpool.Pool) StopRepository {
	return &stopRepository{db: db}
}

func (r *stopRepository) Create(ctx context.Context, stop *models.Stop) error {
	// Update location from lat/lng
	stop.Location = pkg_geospatial.PostGISPoint(stop.Latitude, stop.Longitude)

	query := `
		INSERT INTO stops (id, name, description, location, latitude, longitude)
		VALUES ($1, $2, $3, ST_GeomFromText($4), $5, $6)
	`
	_, err := r.db.Exec(ctx, query,
		stop.ID, stop.Name, stop.Description, stop.Location, stop.Latitude, stop.Longitude)
	return err
}

func (r *stopRepository) GetAll(ctx context.Context) ([]*models.Stop, error) {
	query := `
		SELECT id, name, description, latitude, longitude, created_at, updated_at
		FROM stops
		ORDER BY name
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stops []*models.Stop
	for rows.Next() {
		var stop models.Stop
		err := rows.Scan(
			&stop.ID, &stop.Name, &stop.Description,
			&stop.Latitude, &stop.Longitude,
			&stop.CreatedAt, &stop.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		stops = append(stops, &stop)
	}

	return stops, nil
}

func (r *stopRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Stop, error) {
	query := `
		SELECT id, name, description, latitude, longitude, created_at, updated_at
		FROM stops WHERE id = $1
	`

	var stop models.Stop
	err := r.db.QueryRow(ctx, query, id).Scan(
		&stop.ID, &stop.Name, &stop.Description,
		&stop.Latitude, &stop.Longitude,
		&stop.CreatedAt, &stop.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &stop, nil
}

type tripRepository struct {
	db *pgxpool.Pool
}

func NewTripRepository(db *pgxpool.Pool) TripRepository {
	return &tripRepository{db: db}
}

func (r *tripRepository) Create(ctx context.Context, trip *models.Trip) error {
	return nil
}

func (r *tripRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Trip, error) {
	return nil, nil
}

func (r *tripRepository) GetActive(ctx context.Context) ([]*models.Trip, error) {
	return nil, nil
}

func (r *tripRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status models.TripStatus) error {
	return nil
}

func (r *tripRepository) UpdateLocation(ctx context.Context, id uuid.UUID, lat, lng float64) error {
	return nil
}

type gpsRepository struct {
	db *pgxpool.Pool
}

func NewGPSRepository(db *pgxpool.Pool) GPSRepository {
	return &gpsRepository{db: db}
}

func (r *gpsRepository) Insert(ctx context.Context, location *models.GPSLocation) error {
	return nil
}

func (r *gpsRepository) GetLatest(ctx context.Context, tripID uuid.UUID) (*models.GPSLocation, error) {
	return nil, nil
}

func (r *gpsRepository) GetTrail(ctx context.Context, tripID uuid.UUID, limit int) ([]*models.GPSLocation, error) {
	return nil, nil
}

// Operator Repository
type operatorRepository struct {
	db *pgxpool.Pool
}

func NewOperatorRepository(db *pgxpool.Pool) OperatorRepository {
	return &operatorRepository{db: db}
}

func (r *operatorRepository) Create(ctx context.Context, operator *models.Operator) error {
	query := `
		INSERT INTO operators (id, name, contact_info, is_active)
		VALUES ($1, $2, $3, $4)
	`
	_, err := r.db.Exec(ctx, query,
		operator.ID, operator.Name, operator.ContactInfo, operator.IsActive)
	return err
}

func (r *operatorRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Operator, error) {
	query := `
		SELECT id, name, contact_info, is_active, created_at, updated_at
		FROM operators WHERE id = $1
	`
	
	var operator models.Operator
	err := r.db.QueryRow(ctx, query, id).Scan(
		&operator.ID, &operator.Name, &operator.ContactInfo,
		&operator.IsActive, &operator.CreatedAt, &operator.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	
	return &operator, nil
}