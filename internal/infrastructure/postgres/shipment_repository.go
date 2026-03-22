package postgres

import (
	"context"
	"fmt"

	"github.com/bakhtybayevn/tms/internal/domain/shipment"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ShipmentRepository implements port.ShipmentRepository using PostgreSQL.
type ShipmentRepository struct {
	pool *pgxpool.Pool
}

// NewShipmentRepository creates a new ShipmentRepository.
func NewShipmentRepository(pool *pgxpool.Pool) *ShipmentRepository {
	return &ShipmentRepository{pool: pool}
}

// Create inserts a new shipment into the database.
func (r *ShipmentRepository) Create(ctx context.Context, s *shipment.Shipment) error {
	query := `
		INSERT INTO shipments (
			id, reference_number, origin, destination, current_status,
			driver_name, driver_phone, driver_license,
			unit_number, unit_type,
			shipment_amount, driver_revenue,
			created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)`

	_, err := r.pool.Exec(ctx, query,
		s.ID, s.ReferenceNumber, s.Origin, s.Destination, int(s.CurrentStatus),
		s.DriverName, s.DriverPhone, s.DriverLicense,
		s.UnitNumber, s.UnitType,
		s.Margin.ShipmentAmount, s.Margin.DriverRevenue,
		s.CreatedAt, s.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("inserting shipment: %w", err)
	}
	return nil
}

// GetByID retrieves a shipment by its ID. Returns nil if not found.
func (r *ShipmentRepository) GetByID(ctx context.Context, id string) (*shipment.Shipment, error) {
	return r.queryOne(ctx, "SELECT * FROM shipments WHERE id = $1", id)
}

// GetByReferenceNumber retrieves a shipment by its reference number. Returns nil if not found.
func (r *ShipmentRepository) GetByReferenceNumber(ctx context.Context, ref string) (*shipment.Shipment, error) {
	return r.queryOne(ctx, "SELECT * FROM shipments WHERE reference_number = $1", ref)
}

// Update updates an existing shipment in the database.
func (r *ShipmentRepository) Update(ctx context.Context, s *shipment.Shipment) error {
	query := `
		UPDATE shipments SET
			current_status = $2,
			updated_at = $3
		WHERE id = $1`

	_, err := r.pool.Exec(ctx, query, s.ID, int(s.CurrentStatus), s.UpdatedAt)
	if err != nil {
		return fmt.Errorf("updating shipment: %w", err)
	}
	return nil
}

// List returns a paginated list of shipments using cursor-based pagination.
func (r *ShipmentRepository) List(ctx context.Context, pageSize int, cursor string) ([]*shipment.Shipment, string, error) {
	var rows pgx.Rows
	var err error

	if cursor == "" {
		rows, err = r.pool.Query(ctx,
			"SELECT * FROM shipments ORDER BY created_at DESC, id LIMIT $1",
			pageSize+1,
		)
	} else {
		rows, err = r.pool.Query(ctx,
			`SELECT s.* FROM shipments s
			 WHERE (s.created_at, s.id) < (
				SELECT created_at, id FROM shipments WHERE id = $1
			 )
			 ORDER BY s.created_at DESC, s.id
			 LIMIT $2`,
			cursor, pageSize+1,
		)
	}
	if err != nil {
		return nil, "", fmt.Errorf("listing shipments: %w", err)
	}
	defer rows.Close()

	var shipments []*shipment.Shipment
	for rows.Next() {
		s, err := scanShipment(rows)
		if err != nil {
			return nil, "", err
		}
		shipments = append(shipments, s)
	}

	nextCursor := ""
	if len(shipments) > pageSize {
		shipments = shipments[:pageSize]
		nextCursor = shipments[len(shipments)-1].ID
	}

	return shipments, nextCursor, nil
}

func (r *ShipmentRepository) queryOne(ctx context.Context, query string, args ...any) (*shipment.Shipment, error) {
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("querying shipment: %w", err)
	}
	defer rows.Close()

	if !rows.Next() {
		return nil, nil
	}

	return scanShipment(rows)
}

func scanShipment(rows pgx.Rows) (*shipment.Shipment, error) {
	var s shipment.Shipment
	var status int
	var shipmentAmount, driverRevenue float64

	err := rows.Scan(
		&s.ID, &s.ReferenceNumber, &s.Origin, &s.Destination, &status,
		&s.DriverName, &s.DriverPhone, &s.DriverLicense,
		&s.UnitNumber, &s.UnitType,
		&shipmentAmount, &driverRevenue,
		&s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("scanning shipment: %w", err)
	}

	s.CurrentStatus = shipment.Status(status)
	s.Margin = shipment.Margin{
		ShipmentAmount: shipmentAmount,
		DriverRevenue:  driverRevenue,
	}

	return &s, nil
}
