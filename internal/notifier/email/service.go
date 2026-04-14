package email

import (
	"context"

	"github.com/wb-go/wbf/logger"
)

type Service struct {
	fromEmail string
	log       logger.Logger
}

func NewService(fromEmail string, log logger.Logger) *Service {
	return &Service{
		fromEmail: fromEmail,
		log:       log,
	}
}

func (s *Service) SendBookingExpiredEmail(ctx context.Context, toEmail, eventTitle string) error {
	s.log.Infow(
		"booking expiration email queued",
		"from_email", s.fromEmail,
		"to_email", toEmail,
		"event_title", eventTitle,
	)

	return nil
}
