package domain

import (
	"time"

	"github.com/google/uuid"
)

type Event struct {
	ID             uuid.UUID
	Title          string
	Date           time.Time
	TotalSeats     int
	AvailableSeats int
	BookingTTL     time.Duration
	CreatedAt      time.Time
	UpdatedAt      time.Time
}
