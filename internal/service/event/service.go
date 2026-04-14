package event

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/ustithegod/event-booker/internal/domain"
	eventrepo "github.com/ustithegod/event-booker/internal/repository/event"
)

var ErrInvalidTotalSeats = errors.New("total seats must be greater than zero")
var ErrInvalidBookingTTL = errors.New("booking ttl must be greater than zero")
var ErrInvalidEventDate = errors.New("event date must be in the future")
var ErrInvalidTitle = errors.New("title is required")

// Service provides business logic for events.
type Service struct {
	repo *eventrepo.Repository
}

// NewService creates a new Service.
func NewService(repo *eventrepo.Repository) *Service {
	return &Service{repo: repo}
}

// CreateEvent creates a new event with generated ID and timestamps.
func (s *Service) CreateEvent(
	ctx context.Context,
	title string,
	date time.Time,
	totalSeats int,
	bookingTTL time.Duration,
) (domain.Event, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return domain.Event{}, ErrInvalidTitle
	}
	if totalSeats <= 0 {
		return domain.Event{}, ErrInvalidTotalSeats
	}
	if bookingTTL <= 0 {
		return domain.Event{}, ErrInvalidBookingTTL
	}

	now := time.Now().UTC()
	if !date.UTC().After(now) {
		return domain.Event{}, ErrInvalidEventDate
	}

	event := domain.Event{
		ID:             uuid.New(),
		Title:          title,
		Date:           date.UTC(),
		TotalSeats:     totalSeats,
		AvailableSeats: totalSeats,
		BookingTTL:     bookingTTL,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	return s.repo.CreateEvent(ctx, &event)
}

// GetEventByID returns an event by ID.
func (s *Service) GetEventByID(ctx context.Context, id uuid.UUID) (domain.Event, error) {
	return s.repo.GetEventByID(ctx, id)
}

// ListEvents returns all events.
func (s *Service) ListEvents(ctx context.Context) ([]domain.Event, error) {
	return s.repo.ListEvents(ctx)
}
