package http

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	jwtauth "github.com/ustithegod/event-booker/internal/auth/jwt"
	"github.com/ustithegod/event-booker/internal/lib/sl"
	bookingrepo "github.com/ustithegod/event-booker/internal/repository/booking"
	eventrepo "github.com/ustithegod/event-booker/internal/repository/event"
	userrepo "github.com/ustithegod/event-booker/internal/repository/user"
	bookingservice "github.com/ustithegod/event-booker/internal/service/booking"
	eventservice "github.com/ustithegod/event-booker/internal/service/event"
	userservice "github.com/ustithegod/event-booker/internal/service/user"
	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/logger"
)

type Handler struct {
	userService    *userservice.Service
	eventService   *eventservice.Service
	bookingService *bookingservice.Service
	jwtService     *jwtauth.Service
	log            logger.Logger
}

type contextKey string

const userIDContextKey contextKey = "user_id"

func NewRouter(
	userService *userservice.Service,
	eventService *eventservice.Service,
	bookingService *bookingservice.Service,
	jwtService *jwtauth.Service,
	log logger.Logger,
	env string,
) http.Handler {
	handler := &Handler{
		userService:    userService,
		eventService:   eventService,
		bookingService: bookingService,
		jwtService:     jwtService,
		log:            log,
	}

	ginMode := "debug"
	if env == "prod" {
		ginMode = "release"
	}

	router := ginext.New(ginMode)
	router.Use(ginext.Logger(), ginext.Recovery(), corsMiddleware())

	router.POST("/users", handler.createUser)
	router.POST("/auth/login", handler.login)
	router.GET("/events", handler.listEvents)
	router.GET("/events/:id", handler.getEvent)

	protected := router.Group("/")
	protected.Use(handler.authMiddleware())
	protected.POST("/events", handler.createEvent)
	protected.POST("/events/:id/book", handler.createBooking)
	protected.POST("/bookings/:id/confirm", handler.confirmBooking)
	protected.GET("/bookings/me", handler.getMyBookings)

	return router
}

func (h *Handler) createUser(c *ginext.Context) {
	var req createUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, err.Error())
		return
	}

	user, err := h.userService.CreateUser(c.Request.Context(), req.Email, req.Password, req.Name)
	if err != nil {
		switch {
		case errors.Is(err, userservice.ErrInvalidEmail), errors.Is(err, userservice.ErrPasswordTooShort), errors.Is(err, userservice.ErrInvalidName):
			writeError(c, http.StatusBadRequest, err.Error())
		default:
			h.log.Error("failed to create user", sl.Err(err))
			writeError(c, http.StatusInternalServerError, "failed to create user")
		}
		return
	}

	c.JSON(http.StatusCreated, newUserResponse(user))
}

func (h *Handler) login(c *ginext.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, err.Error())
		return
	}

	user, err := h.userService.AuthenticateUser(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, userrepo.ErrUserNotFound), errors.Is(err, userservice.ErrInvalidCredentials):
			writeError(c, http.StatusUnauthorized, "invalid credentials")
		default:
			h.log.Error("failed to authenticate user", sl.Err(err))
			writeError(c, http.StatusInternalServerError, "failed to authenticate user")
		}
		return
	}

	token, err := h.jwtService.GenerateToken(user.ID)
	if err != nil {
		h.log.Error("failed to generate jwt token", sl.Err(err))
		writeError(c, http.StatusInternalServerError, "failed to generate token")
		return
	}

	c.JSON(http.StatusOK, tokenResponse{
		AccessToken: token,
		TokenType:   "Bearer",
	})
}

func (h *Handler) createEvent(c *ginext.Context) {
	var req createEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, err.Error())
		return
	}

	date, err := time.Parse(time.RFC3339, req.Date)
	if err != nil {
		writeError(c, http.StatusBadRequest, "invalid date")
		return
	}

	bookingTTL, err := time.ParseDuration(req.BookingTTL)
	if err != nil {
		writeError(c, http.StatusBadRequest, "invalid booking_ttl")
		return
	}

	event, err := h.eventService.CreateEvent(c.Request.Context(), req.Title, date, req.TotalSeats, bookingTTL)
	if err != nil {
		switch {
		case errors.Is(err, eventservice.ErrInvalidTotalSeats),
			errors.Is(err, eventservice.ErrInvalidBookingTTL),
			errors.Is(err, eventservice.ErrInvalidEventDate),
			errors.Is(err, eventservice.ErrInvalidTitle):
			writeError(c, http.StatusBadRequest, err.Error())
		default:
			h.log.Error("failed to create event", sl.Err(err))
			writeError(c, http.StatusInternalServerError, "failed to create event")
		}

		return
	}

	c.JSON(http.StatusCreated, newEventResponse(event))
}

func (h *Handler) getEvent(c *ginext.Context) {
	eventID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		writeError(c, http.StatusBadRequest, "invalid event id")
		return
	}

	event, err := h.eventService.GetEventByID(c.Request.Context(), eventID)
	if err != nil {
		switch {
		case errors.Is(err, eventrepo.ErrEventNotFound):
			writeError(c, http.StatusNotFound, "event not found")
		default:
			h.log.Error("failed to get event", sl.Err(err))
			writeError(c, http.StatusInternalServerError, "failed to get event")
		}

		return
	}

	c.JSON(http.StatusOK, newEventResponse(event))
}

func (h *Handler) listEvents(c *ginext.Context) {
	events, err := h.eventService.ListEvents(c.Request.Context())
	if err != nil {
		h.log.Error("failed to list events", sl.Err(err))
		writeError(c, http.StatusInternalServerError, "failed to list events")
		return
	}

	response := eventListResponse{
		Events: make([]eventResponse, 0, len(events)),
	}

	for _, event := range events {
		response.Events = append(response.Events, newEventResponse(event))
	}

	c.JSON(http.StatusOK, response)
}

func (h *Handler) createBooking(c *ginext.Context) {
	eventID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		writeError(c, http.StatusBadRequest, "invalid event id")
		return
	}

	userID := userIDFromContext(c)

	booking, err := h.bookingService.CreateBooking(c.Request.Context(), eventID, userID)
	if err != nil {
		switch {
		case errors.Is(err, userrepo.ErrUserNotFound):
			writeError(c, http.StatusNotFound, "user not found")
		case errors.Is(err, eventrepo.ErrEventNotFound):
			writeError(c, http.StatusNotFound, "event not found")
		case errors.Is(err, bookingservice.ErrNoAvailableSeats):
			writeError(c, http.StatusConflict, "no available seats")
		default:
			h.log.Error("failed to create booking", sl.Err(err))
			writeError(c, http.StatusInternalServerError, "failed to create booking")
		}

		return
	}

	c.JSON(http.StatusCreated, newBookingResponse(booking))
}

func (h *Handler) confirmBooking(c *ginext.Context) {
	bookingID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		writeError(c, http.StatusBadRequest, "invalid booking id")
		return
	}

	booking, err := h.bookingService.ConfirmBooking(c.Request.Context(), bookingID, userIDFromContext(c))
	if err != nil {
		switch {
		case errors.Is(err, bookingrepo.ErrBookingNotFound):
			writeError(c, http.StatusNotFound, "booking not found")
		case errors.Is(err, bookingservice.ErrBookingForbidden):
			writeError(c, http.StatusForbidden, "booking does not belong to user")
		case errors.Is(err, bookingservice.ErrBookingAlreadyConfirmed):
			writeError(c, http.StatusConflict, "booking already confirmed")
		case errors.Is(err, bookingservice.ErrBookingAlreadyExpired), errors.Is(err, bookingservice.ErrBookingExpired):
			writeError(c, http.StatusConflict, "booking expired")
		case errors.Is(err, eventrepo.ErrEventNotFound):
			writeError(c, http.StatusNotFound, "event not found")
		default:
			h.log.Error("failed to confirm booking", sl.Err(err))
			writeError(c, http.StatusInternalServerError, "failed to confirm booking")
		}

		return
	}

	c.JSON(http.StatusOK, newBookingResponse(booking))
}

func (h *Handler) getMyBookings(c *ginext.Context) {
	bookings, err := h.bookingService.GetBookingsByUserID(c.Request.Context(), userIDFromContext(c))
	if err != nil {
		h.log.Error("failed to get user bookings", sl.Err(err))
		writeError(c, http.StatusInternalServerError, "failed to get bookings")
		return
	}

	response := bookingListResponse{
		Bookings: make([]bookingResponse, 0, len(bookings)),
	}

	for _, booking := range bookings {
		response.Bookings = append(response.Bookings, newBookingResponse(booking))
	}

	c.JSON(http.StatusOK, response)
}

func writeError(c *ginext.Context, status int, message string) {
	c.JSON(status, errorResponse{Error: message})
}

func (h *Handler) authMiddleware() ginext.HandlerFunc {
	return func(c *ginext.Context) {
		header := c.GetHeader("Authorization")
		if header == "" {
			writeError(c, http.StatusUnauthorized, "missing authorization header")
			c.Abort()
			return
		}

		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			writeError(c, http.StatusUnauthorized, "invalid authorization header")
			c.Abort()
			return
		}

		userID, err := h.jwtService.ParseToken(parts[1])
		if err != nil {
			writeError(c, http.StatusUnauthorized, "invalid token")
			c.Abort()
			return
		}

		ctx := context.WithValue(c.Request.Context(), userIDContextKey, userID)
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}

func userIDFromContext(c *ginext.Context) uuid.UUID {
	userID, _ := c.Request.Context().Value(userIDContextKey).(uuid.UUID)
	return userID
}

func corsMiddleware() ginext.HandlerFunc {
	return func(c *ginext.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}
