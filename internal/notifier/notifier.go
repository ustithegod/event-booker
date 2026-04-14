package notifier

import "context"

type Notifier interface {
	SendBookingExpiredEmail(ctx context.Context, toEmail, eventTitle string) error
}
