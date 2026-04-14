package event

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/ustithegod/event-booker/internal/domain"
	"github.com/wb-go/wbf/dbpg"
)

var ErrEventNotFound = errors.New("event not found")

// Repository provides methods for interacting with the events table.
type Repository struct {
	db *dbpg.DB
}

// NewRepository creates a new Repository.
func NewRepository(db *dbpg.DB) *Repository {
	return &Repository{db: db}
}

// CreateEvent creates a new event.
func (r *Repository) CreateEvent(ctx context.Context, event *domain.Event) (domain.Event, error) {
	query := `
		INSERT INTO events (
			id,
			title,
			date,
			total_seats,
			available_seats,
			booking_ttl_seconds,
			created_at,
			updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING
			id,
			title,
			date,
			total_seats,
			available_seats,
			booking_ttl_seconds,
			created_at,
			updated_at
	`

	var (
		createdEvent      domain.Event
		bookingTTLSeconds int64
	)

	err := r.db.QueryRowContext(
		ctx,
		query,
		event.ID,
		event.Title,
		event.Date,
		event.TotalSeats,
		event.AvailableSeats,
		int64(event.BookingTTL/time.Second),
		event.CreatedAt,
		event.UpdatedAt,
	).Scan(
		&createdEvent.ID,
		&createdEvent.Title,
		&createdEvent.Date,
		&createdEvent.TotalSeats,
		&createdEvent.AvailableSeats,
		&bookingTTLSeconds,
		&createdEvent.CreatedAt,
		&createdEvent.UpdatedAt,
	)
	if err != nil {
		return domain.Event{}, fmt.Errorf("failed to create event: %w", err)
	}

	createdEvent.BookingTTL = time.Duration(bookingTTLSeconds) * time.Second

	return createdEvent, nil
}

// GetEventByID returns an event by ID.
func (r *Repository) GetEventByID(ctx context.Context, id uuid.UUID) (domain.Event, error) {
	query := `
		SELECT
			id,
			title,
			date,
			total_seats,
			available_seats,
			booking_ttl_seconds,
			created_at,
			updated_at
		FROM events
		WHERE id = $1
	`

	var (
		event             domain.Event
		bookingTTLSeconds int64
	)

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&event.ID,
		&event.Title,
		&event.Date,
		&event.TotalSeats,
		&event.AvailableSeats,
		&bookingTTLSeconds,
		&event.CreatedAt,
		&event.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Event{}, ErrEventNotFound
		}

		return domain.Event{}, fmt.Errorf("failed to get event by id: %w", err)
	}

	event.BookingTTL = time.Duration(bookingTTLSeconds) * time.Second

	return event, nil
}

// ListEvents returns all events ordered by date.
func (r *Repository) ListEvents(ctx context.Context) ([]domain.Event, error) {
	query := `
		SELECT
			id,
			title,
			date,
			total_seats,
			available_seats,
			booking_ttl_seconds,
			created_at,
			updated_at
		FROM events
		ORDER BY date ASC, created_at ASC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list events: %w", err)
	}
	defer rows.Close()

	var events []domain.Event
	for rows.Next() {
		var (
			event             domain.Event
			bookingTTLSeconds int64
		)

		if err := rows.Scan(
			&event.ID,
			&event.Title,
			&event.Date,
			&event.TotalSeats,
			&event.AvailableSeats,
			&bookingTTLSeconds,
			&event.CreatedAt,
			&event.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan event: %w", err)
		}

		event.BookingTTL = time.Duration(bookingTTLSeconds) * time.Second
		events = append(events, event)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to list events: %w", err)
	}

	return events, nil
}

// GetEventByIDForUpdate returns an event by ID with a row lock.
func (r *Repository) GetEventByIDForUpdate(ctx context.Context, tx *sql.Tx, id uuid.UUID) (domain.Event, error) {
	query := `
		SELECT
			id,
			title,
			date,
			total_seats,
			available_seats,
			booking_ttl_seconds,
			created_at,
			updated_at
		FROM events
		WHERE id = $1
		FOR UPDATE
	`

	var (
		event             domain.Event
		bookingTTLSeconds int64
	)

	err := tx.QueryRowContext(ctx, query, id).Scan(
		&event.ID,
		&event.Title,
		&event.Date,
		&event.TotalSeats,
		&event.AvailableSeats,
		&bookingTTLSeconds,
		&event.CreatedAt,
		&event.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Event{}, ErrEventNotFound
		}

		return domain.Event{}, fmt.Errorf("failed to get event by id for update: %w", err)
	}

	event.BookingTTL = time.Duration(bookingTTLSeconds) * time.Second

	return event, nil
}

// UpdateAvailableSeatsTx updates available seats for an event in a transaction.
func (r *Repository) UpdateAvailableSeatsTx(
	ctx context.Context,
	tx *sql.Tx,
	eventID uuid.UUID,
	availableSeats int,
	updatedAt time.Time,
) error {
	query := `
		UPDATE events
		SET available_seats = $2,
		    updated_at = $3
		WHERE id = $1
	`

	res, err := tx.ExecContext(ctx, query, eventID, availableSeats, updatedAt)
	if err != nil {
		return fmt.Errorf("failed to update available seats: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return ErrEventNotFound
	}

	return nil
}
