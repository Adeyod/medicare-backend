package mail

import (
	"context"
)

type MailSender interface {
	Send(
		ctx context.Context,
		job SendEmailJob,
		html string,
	) error
}
