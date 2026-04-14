package booking

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/ustithegod/event-booker/internal/domain"
	bookingrepo "github.com/ustithegod/event-booker/internal/repository/booking"
	eventrepo "github.com/ustithegod/event-booker/internal/repository/event"
	userrepo "github.com/ustithegod/event-booker/internal/repository/user"
	"github.com/wb-go/wbf/dbpg"
)

var ErrNoAvailableSeats = errors.New("no available seats")
var ErrBookingAlreadyConfirmed = errors.New("booking already confirmed")
var ErrBookingAlreadyExpired = errors.New("booking already expired")
var ErrBookingExpired = errors.New("booking expired")
var ErrBookingForbidden = errors.New("booking forbidden")

// Service provides business logic for bookings.
type Service struct {
	db        *dbpg.DB
	repo      *bookingrepo.Repository
	eventRepo *eventrepo.Repository
	userRepo  *userrepo.Repository
}

// NewService creates a new Service.
func NewService(
	db *dbpg.DB,
	repo *bookingrepo.Repository,
	eventRepo *eventrepo.Repository,
	userRepo *userrepo.Repository,
) *Service {
	return &Service{
		db:        db,
		repo:      repo,
		eventRepo: eventRepo,
		userRepo:  userRepo,
	}
}

// GetBookingByID returns a booking by ID.
func (s *Service) GetBookingByID(ctx context.Context, id uuid.UUID) (domain.Booking, error) {
	return s.repo.GetBookingByID(ctx, id)
}

// GetBookingsByUserID returns bookings created by a user.
func (s *Service) GetBookingsByUserID(ctx context.Context, userID uuid.UUID) ([]domain.Booking, error) {
	return s.repo.GetBookingsByUserID(ctx, userID)
}

// CreateBooking creates a pending booking and reserves one seat.
func (s *Service) CreateBooking(ctx context.Context, eventID, userID uuid.UUID) (domain.Booking, error) {
	if _, err := s.userRepo.GetUserByID(ctx, userID); err != nil {
		return domain.Booking{}, err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Booking{}, err
	}
	defer tx.Rollback()

	event, err := s.eventRepo.GetEventByIDForUpdate(ctx, tx, eventID)
	if err != nil {
		return domain.Booking{}, err
	}

	if event.AvailableSeats <= 0 {
		return domain.Booking{}, ErrNoAvailableSeats
	}

	now := time.Now().UTC()
	booking := domain.Booking{
		ID:        uuid.New(),
		EventID:   eventID,
		UserID:    userID,
		Status:    domain.BookingStatusPending,
		ExpiresAt: now.Add(event.BookingTTL),
		CreatedAt: now,
		UpdatedAt: now,
	}

	createdBooking, err := s.repo.CreateBookingTx(ctx, tx, &booking)
	if err != nil {
		return domain.Booking{}, err
	}

	err = s.eventRepo.UpdateAvailableSeatsTx(
		ctx,
		tx,
		event.ID,
		event.AvailableSeats-1,
		now,
	)
	if err != nil {
		return domain.Booking{}, err
	}

	if err := tx.Commit(); err != nil {
		return domain.Booking{}, err
	}

	return createdBooking, nil
}

// ConfirmBooking confirms a pending booking before expiration.
func (s *Service) ConfirmBooking(ctx context.Context, bookingID, userID uuid.UUID) (domain.Booking, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Booking{}, err
	}
	defer tx.Rollback()

	booking, err := s.repo.GetBookingByIDForUpdate(ctx, tx, bookingID)
	if err != nil {
		return domain.Booking{}, err
	}

	if booking.UserID != userID {
		return domain.Booking{}, ErrBookingForbidden
	}

	switch booking.Status {
	case domain.BookingStatusConfirmed:
		return domain.Booking{}, ErrBookingAlreadyConfirmed
	case domain.BookingStatusExpired:
		return domain.Booking{}, ErrBookingAlreadyExpired
	}

	now := time.Now().UTC()
	if !booking.ExpiresAt.After(now) {
		err = s.repo.UpdateBookingStatusTx(ctx, tx, booking.ID, domain.BookingStatusExpired, now)
		if err != nil {
			return domain.Booking{}, err
		}

		event, err := s.eventRepo.GetEventByIDForUpdate(ctx, tx, booking.EventID)
		if err != nil {
			return domain.Booking{}, err
		}

		err = s.eventRepo.UpdateAvailableSeatsTx(ctx, tx, event.ID, event.AvailableSeats+1, now)
		if err != nil {
			return domain.Booking{}, err
		}

		if err := tx.Commit(); err != nil {
			return domain.Booking{}, err
		}

		return domain.Booking{}, ErrBookingExpired
	}

	err = s.repo.UpdateBookingStatusTx(ctx, tx, booking.ID, domain.BookingStatusConfirmed, now)
	if err != nil {
		return domain.Booking{}, err
	}

	booking.Status = domain.BookingStatusConfirmed
	booking.UpdatedAt = now

	if err := tx.Commit(); err != nil {
		return domain.Booking{}, err
	}

	return booking, nil
}

// ExpirePendingBookings expires pending bookings and returns them for further processing.
func (s *Service) ExpirePendingBookings(ctx context.Context, now time.Time, limit int) ([]domain.Booking, error) {
	bookings, err := s.repo.GetExpiredPendingBookings(ctx, now.UTC(), limit)
	if err != nil {
		return nil, err
	}

	expiredBookings := make([]domain.Booking, 0, len(bookings))
	for _, booking := range bookings {
		expiredBooking, err := s.expireBooking(ctx, booking.ID, now.UTC())
		if err != nil {
			if errors.Is(err, bookingrepo.ErrBookingNotFound) || errors.Is(err, eventrepo.ErrEventNotFound) {
				continue
			}

			if errors.Is(err, ErrBookingAlreadyConfirmed) || errors.Is(err, ErrBookingAlreadyExpired) {
				continue
			}

			return nil, err
		}

		if expiredBooking.ID == uuid.Nil {
			continue
		}

		expiredBookings = append(expiredBookings, expiredBooking)
	}

	return expiredBookings, nil
}

func (s *Service) expireBooking(ctx context.Context, bookingID uuid.UUID, now time.Time) (domain.Booking, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Booking{}, err
	}
	defer tx.Rollback()

	booking, err := s.repo.GetBookingByIDForUpdate(ctx, tx, bookingID)
	if err != nil {
		return domain.Booking{}, err
	}

	switch booking.Status {
	case domain.BookingStatusConfirmed:
		return domain.Booking{}, ErrBookingAlreadyConfirmed
	case domain.BookingStatusExpired:
		return domain.Booking{}, ErrBookingAlreadyExpired
	}

	if booking.ExpiresAt.After(now) {
		return domain.Booking{}, nil
	}

	err = s.repo.UpdateBookingStatusTx(ctx, tx, booking.ID, domain.BookingStatusExpired, now)
	if err != nil {
		return domain.Booking{}, err
	}

	event, err := s.eventRepo.GetEventByIDForUpdate(ctx, tx, booking.EventID)
	if err != nil {
		return domain.Booking{}, err
	}

	err = s.eventRepo.UpdateAvailableSeatsTx(ctx, tx, event.ID, event.AvailableSeats+1, now)
	if err != nil {
		return domain.Booking{}, err
	}

	booking.Status = domain.BookingStatusExpired
	booking.UpdatedAt = now

	if err := tx.Commit(); err != nil {
		return domain.Booking{}, err
	}

	return booking, nil
}
