package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	_ "modernc.org/sqlite"

	"vektor-test-task/internal/application"
	"vektor-test-task/internal/domain"
)

var _ application.Repository = (*Repository)(nil)

// Repository implements application.Repository using SQLite.
type Repository struct {
	db *sql.DB
}

func Open(dsn string) (*Repository, error) {
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, err
	}
	if _, err := db.Exec(`PRAGMA foreign_keys = ON;`); err != nil {
		_ = db.Close()
		return nil, err
	}
	r := &Repository{db: db}
	if err := r.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return r, nil
}

func (r *Repository) Close() error {
	return r.db.Close()
}

func (r *Repository) migrate() error {
	_, err := r.db.Exec(`
CREATE TABLE IF NOT EXISTS shipments (
	id TEXT PRIMARY KEY,
	reference_number TEXT NOT NULL UNIQUE,
	origin TEXT NOT NULL,
	destination TEXT NOT NULL,
	current_status INTEGER NOT NULL,
	driver_id TEXT NOT NULL,
	unit_id TEXT NOT NULL,
	amount_minor INTEGER NOT NULL,
	driver_revenue_minor INTEGER NOT NULL,
	created_at_ms INTEGER NOT NULL,
	updated_at_ms INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS shipment_events (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	shipment_id TEXT NOT NULL REFERENCES shipments(id),
	status INTEGER NOT NULL,
	occurred_at_ms INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_shipment_events_order ON shipment_events(shipment_id, occurred_at_ms, id);
`)
	return err
}

func (r *Repository) CreateShipment(ctx context.Context, s *domain.Shipment, initial domain.StatusEvent) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if err := insertShipment(ctx, tx, s); err != nil {
		return mapErr(err)
	}
	if err := insertEvent(ctx, tx, initial); err != nil {
		return err
	}
	return mapErr(tx.Commit())
}

func (r *Repository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Shipment, error) {
	row := r.db.QueryRowContext(ctx, `
SELECT id, reference_number, origin, destination, current_status,
	driver_id, unit_id, amount_minor, driver_revenue_minor, created_at_ms, updated_at_ms
FROM shipments WHERE id = ?`, id.String())
	s, err := scanShipment(row)
	if err != nil {
		return nil, mapErr(err)
	}
	return s, nil
}

func (r *Repository) AppendEvent(ctx context.Context, s *domain.Shipment, ev *domain.StatusEvent) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.ExecContext(ctx, `
INSERT INTO shipment_events (shipment_id, status, occurred_at_ms) VALUES (?, ?, ?)`,
		ev.ShipmentID.String(), int(ev.Status), ev.OccurredAt.UnixMilli())
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	ev.ID = id

	_, err = tx.ExecContext(ctx, `
UPDATE shipments SET current_status = ?, updated_at_ms = ? WHERE id = ?`,
		int(s.CurrentStatus), s.UpdatedAt.UnixMilli(), s.ID.String())
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (r *Repository) ListEvents(ctx context.Context, shipmentID uuid.UUID) ([]domain.StatusEvent, error) {
	rows, err := r.db.QueryContext(ctx, `
SELECT id, shipment_id, status, occurred_at_ms
FROM shipment_events WHERE shipment_id = ?
ORDER BY occurred_at_ms ASC, id ASC`, shipmentID.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.StatusEvent
	for rows.Next() {
		var (
			id, status, atMs int64
			sid              string
		)
		if err := rows.Scan(&id, &sid, &status, &atMs); err != nil {
			return nil, err
		}
		uid, err := uuid.Parse(sid)
		if err != nil {
			return nil, err
		}
		out = append(out, domain.StatusEvent{
			ID:         id,
			ShipmentID: uid,
			Status:     domain.Status(status),
			OccurredAt: time.UnixMilli(atMs).UTC(),
		})
	}
	return out, rows.Err()
}

func insertShipment(ctx context.Context, tx *sql.Tx, s *domain.Shipment) error {
	_, err := tx.ExecContext(ctx, `
INSERT INTO shipments (
	id, reference_number, origin, destination, current_status,
	driver_id, unit_id, amount_minor, driver_revenue_minor, created_at_ms, updated_at_ms
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		s.ID.String(), s.ReferenceNumber, s.Origin, s.Destination, int(s.CurrentStatus),
		s.DriverID, s.UnitID, s.AmountMinor, s.DriverRevenueMinor,
		s.CreatedAt.UnixMilli(), s.UpdatedAt.UnixMilli())
	return err
}

func insertEvent(ctx context.Context, tx *sql.Tx, ev domain.StatusEvent) error {
	res, err := tx.ExecContext(ctx, `
INSERT INTO shipment_events (shipment_id, status, occurred_at_ms) VALUES (?, ?, ?)`,
		ev.ShipmentID.String(), int(ev.Status), ev.OccurredAt.UnixMilli())
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	// initial event ID available after commit; optional for domain
	_ = id
	return nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanShipment(row rowScanner) (*domain.Shipment, error) {
	var (
		idStr, ref, origin, dest, driverID, unitID string
		st, amount, revenue, createdMS, updatedMS  int64
	)
	if err := row.Scan(&idStr, &ref, &origin, &dest, &st, &driverID, &unitID, &amount, &revenue, &createdMS, &updatedMS); err != nil {
		return nil, err
	}
	uid, err := uuid.Parse(idStr)
	if err != nil {
		return nil, err
	}
	return &domain.Shipment{
		ID:                 uid,
		ReferenceNumber:    ref,
		Origin:             origin,
		Destination:        dest,
		CurrentStatus:      domain.Status(st),
		DriverID:           driverID,
		UnitID:             unitID,
		AmountMinor:        amount,
		DriverRevenueMinor: revenue,
		CreatedAt:          time.UnixMilli(createdMS).UTC(),
		UpdatedAt:          time.UnixMilli(updatedMS).UTC(),
	}, nil
}

func mapErr(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrShipmentNotFound
	}
	if isUniqueConstraint(err) {
		return domain.ErrReferenceExists
	}
	return err
}

func isUniqueConstraint(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "unique constraint failed")
}
