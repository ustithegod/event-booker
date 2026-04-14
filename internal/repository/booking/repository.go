package booking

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

var ErrBookingNotFound = errors.New("booking not found")

type queryRowExecer interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// Repository provides methods for interacting with the bookings table.
type Repository struct {
	db *dbpg.DB
}

// NewRepository creates a new Repository.
func NewRepository(db *dbpg.DB) *Repository {
	return &Repository{db: db}
}

// CreateBooking creates a new booking.
func (r *Repository) CreateBooking(ctx context.Context, booking *domain.Booking) (domain.Booking, error) {
	return r.createBooking(ctx, r.db.Master, booking)
}

// CreateBookingTx creates a new booking inside a transaction.
func (r *Repository) CreateBookingTx(ctx context.Context, tx *sql.Tx, booking *domain.Booking) (domain.Booking, error) {
	return r.createBooking(ctx, tx, booking)
}

// GetBookingByID returns a booking by ID.
func (r *Repository) GetBookingByID(ctx context.Context, id uuid.UUID) (domain.Booking, error) {
	query := `
		SELECT id, event_id, user_id, status, expires_at, created_at, updated_at
		FROM bookings
		WHERE id = $1
	`

	var booking domain.Booking

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&booking.ID,
		&booking.EventID,
		&booking.UserID,
		&booking.Status,
		&booking.ExpiresAt,
		&booking.CreatedAt,
		&booking.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Booking{}, ErrBookingNotFound
		}

		return domain.Booking{}, fmt.Errorf("failed to get booking by id: %w", err)
	}

	return booking, nil
}

// GetBookingByIDForUpdate returns a booking by ID with a row lock.
func (r *Repository) GetBookingByIDForUpdate(ctx context.Context, tx *sql.Tx, id uuid.UUID) (domain.Booking, error) {
	query := `
		SELECT id, event_id, user_id, status, expires_at, created_at, updated_at
		FROM bookings
		WHERE id = $1
		FOR UPDATE
	`

	var booking domain.Booking

	err := tx.QueryRowContext(ctx, query, id).Scan(
		&booking.ID,
		&booking.EventID,
		&booking.UserID,
		&booking.Status,
		&booking.ExpiresAt,
		&booking.CreatedAt,
		&booking.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Booking{}, ErrBookingNotFound
		}

		return domain.Booking{}, fmt.Errorf("failed to get booking by id for update: %w", err)
	}

	return booking, nil
}

// GetExpiredPendingBookings returns pending bookings that have expired.
func (r *Repository) GetExpiredPendingBookings(ctx context.Context, now time.Time, limit int) ([]domain.Booking, error) {
	query := `
		SELECT id, event_id, user_id, status, expires_at, created_at, updated_at
		FROM bookings
		WHERE status = $1
		  AND expires_at <= $2
		ORDER BY expires_at ASC
		LIMIT $3
	`

	rows, err := r.db.QueryContext(ctx, query, domain.BookingStatusPending, now, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get expired pending bookings: %w", err)
	}
	defer rows.Close()

	bookings := make([]domain.Booking, 0, limit)
	for rows.Next() {
		var booking domain.Booking

		if err := rows.Scan(
			&booking.ID,
			&booking.EventID,
			&booking.UserID,
			&booking.Status,
			&booking.ExpiresAt,
			&booking.CreatedAt,
			&booking.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan booking: %w", err)
		}

		bookings = append(bookings, booking)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to get expired pending bookings: %w", err)
	}

	return bookings, nil
}

// GetBookingsByUserID returns bookings created by a specific user.
func (r *Repository) GetBookingsByUserID(ctx context.Context, userID uuid.UUID) ([]domain.Booking, error) {
	query := `
		SELECT id, event_id, user_id, status, expires_at, created_at, updated_at
		FROM bookings
		WHERE user_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get bookings by user id: %w", err)
	}
	defer rows.Close()

	var bookings []domain.Booking
	for rows.Next() {
		var booking domain.Booking

		if err := rows.Scan(
			&booking.ID,
			&booking.EventID,
			&booking.UserID,
			&booking.Status,
			&booking.ExpiresAt,
			&booking.CreatedAt,
			&booking.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan booking: %w", err)
		}

		bookings = append(bookings, booking)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to get bookings by user id: %w", err)
	}

	return bookings, nil
}

// UpdateBookingStatusTx updates booking status inside a transaction.
func (r *Repository) UpdateBookingStatusTx(
	ctx context.Context,
	tx *sql.Tx,
	bookingID uuid.UUID,
	status string,
	updatedAt time.Time,
) error {
	query := `
		UPDATE bookings
		SET status = $2,
		    updated_at = $3
		WHERE id = $1
	`

	res, err := tx.ExecContext(ctx, query, bookingID, status, updatedAt)
	if err != nil {
		return fmt.Errorf("failed to update booking status: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return ErrBookingNotFound
	}

	return nil
}

func (r *Repository) createBooking(
	ctx context.Context,
	execer queryRowExecer,
	booking *domain.Booking,
) (domain.Booking, error) {
	query := `
		INSERT INTO bookings (id, event_id, user_id, status, expires_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, event_id, user_id, status, expires_at, created_at, updated_at
	`

	var createdBooking domain.Booking

	err := execer.QueryRowContext(
		ctx,
		query,
		booking.ID,
		booking.EventID,
		booking.UserID,
		booking.Status,
		booking.ExpiresAt,
		booking.CreatedAt,
		booking.UpdatedAt,
	).Scan(
		&createdBooking.ID,
		&createdBooking.EventID,
		&createdBooking.UserID,
		&createdBooking.Status,
		&createdBooking.ExpiresAt,
		&createdBooking.CreatedAt,
		&createdBooking.UpdatedAt,
	)
	if err != nil {
		return domain.Booking{}, fmt.Errorf("failed to create booking: %w", err)
	}

	return createdBooking, nil
}
