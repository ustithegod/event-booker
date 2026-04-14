package http

import (
	"time"

	"github.com/ustithegod/event-booker/internal/domain"
)

type createUserRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type createEventRequest struct {
	Title      string `json:"title"`
	Date       string `json:"date"`
	TotalSeats int    `json:"total_seats"`
	BookingTTL string `json:"booking_ttl"`
}

type errorResponse struct {
	Error string `json:"error"`
}

type tokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
}

type userResponse struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	Name      string `json:"name"`
	CreatedAt string `json:"created_at"`
}

type eventResponse struct {
	ID             string `json:"id"`
	Title          string `json:"title"`
	Date           string `json:"date"`
	TotalSeats     int    `json:"total_seats"`
	AvailableSeats int    `json:"available_seats"`
	BookingTTL     string `json:"booking_ttl"`
	CreatedAt      string `json:"created_at"`
	UpdatedAt      string `json:"updated_at"`
}

type bookingResponse struct {
	ID        string `json:"id"`
	EventID   string `json:"event_id"`
	UserID    string `json:"user_id"`
	Status    string `json:"status"`
	ExpiresAt string `json:"expires_at"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type eventListResponse struct {
	Events []eventResponse `json:"events"`
}

type bookingListResponse struct {
	Bookings []bookingResponse `json:"bookings"`
}

func newUserResponse(user domain.User) userResponse {
	return userResponse{
		ID:        user.ID.String(),
		Email:     user.Email,
		Name:      user.Name,
		CreatedAt: user.CreatedAt.Format(time.RFC3339),
	}
}

func newEventResponse(event domain.Event) eventResponse {
	return eventResponse{
		ID:             event.ID.String(),
		Title:          event.Title,
		Date:           event.Date.Format(time.RFC3339),
		TotalSeats:     event.TotalSeats,
		AvailableSeats: event.AvailableSeats,
		BookingTTL:     event.BookingTTL.String(),
		CreatedAt:      event.CreatedAt.Format(time.RFC3339),
		UpdatedAt:      event.UpdatedAt.Format(time.RFC3339),
	}
}

func newBookingResponse(booking domain.Booking) bookingResponse {
	return bookingResponse{
		ID:        booking.ID.String(),
		EventID:   booking.EventID.String(),
		UserID:    booking.UserID.String(),
		Status:    booking.Status,
		ExpiresAt: booking.ExpiresAt.Format(time.RFC3339),
		CreatedAt: booking.CreatedAt.Format(time.RFC3339),
		UpdatedAt: booking.UpdatedAt.Format(time.RFC3339),
	}
}
