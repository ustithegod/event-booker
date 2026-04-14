package bookingexpirer

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/robfig/cron/v3"
	"github.com/ustithegod/event-booker/internal/domain"
	"github.com/ustithegod/event-booker/internal/lib/sl"
	"github.com/ustithegod/event-booker/internal/notifier"
	eventrepo "github.com/ustithegod/event-booker/internal/repository/event"
	userrepo "github.com/ustithegod/event-booker/internal/repository/user"
	bookingservice "github.com/ustithegod/event-booker/internal/service/booking"
	eventservice "github.com/ustithegod/event-booker/internal/service/event"
	userservice "github.com/ustithegod/event-booker/internal/service/user"
	"github.com/wb-go/wbf/logger"
)

type Worker struct {
	cron           *cron.Cron
	bookingService *bookingservice.Service
	userService    *userservice.Service
	eventService   *eventservice.Service
	notifier       notifier.Notifier
	log            logger.Logger
	batchSize      int

	wg sync.WaitGroup
}

func NewWorker(
	spec string,
	withSeconds bool,
	batchSize int,
	bookingService *bookingservice.Service,
	userService *userservice.Service,
	eventService *eventservice.Service,
	notifier notifier.Notifier,
	log logger.Logger,
) (*Worker, error) {
	if batchSize <= 0 {
		batchSize = 100
	}

	options := []cron.Option{}
	if withSeconds {
		options = append(options, cron.WithSeconds())
	}

	c := cron.New(options...)

	worker := &Worker{
		cron:           c,
		bookingService: bookingService,
		userService:    userService,
		eventService:   eventService,
		notifier:       notifier,
		log:            log,
		batchSize:      batchSize,
	}

	_, err := c.AddFunc(spec, worker.run)
	if err != nil {
		return nil, err
	}

	return worker, nil
}

func (w *Worker) Start() {
	w.cron.Start()
}

func (w *Worker) Stop(ctx context.Context) {
	stopCtx := w.cron.Stop()

	select {
	case <-stopCtx.Done():
	case <-ctx.Done():
	}

	w.wg.Wait()
}

func (w *Worker) run() {
	w.wg.Add(1)
	defer w.wg.Done()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	now := time.Now().UTC()
	bookings, err := w.bookingService.ExpirePendingBookings(ctx, now, w.batchSize)
	if err != nil {
		w.log.Error("failed to expire pending bookings", sl.Err(err))
		return
	}

	for _, booking := range bookings {
		if err := w.notifyExpiredBooking(ctx, booking); err != nil {
			w.log.Error("failed to notify about expired booking", sl.Err(err))
		}
	}

	if len(bookings) > 0 {
		w.log.Infow("expired pending bookings", "count", len(bookings))
	}
}

func (w *Worker) notifyExpiredBooking(ctx context.Context, booking domain.Booking) error {
	user, err := w.userService.GetUserByID(ctx, booking.UserID)
	if err != nil {
		if errors.Is(err, userrepo.ErrUserNotFound) {
			return nil
		}

		return err
	}

	event, err := w.eventService.GetEventByID(ctx, booking.EventID)
	if err != nil {
		if errors.Is(err, eventrepo.ErrEventNotFound) {
			return nil
		}

		return err
	}

	return w.notifier.SendBookingExpiredEmail(ctx, user.Email, event.Title)
}
