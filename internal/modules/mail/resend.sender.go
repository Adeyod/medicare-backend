package mail

import (
	"context"

	"github.com/Adeyod/medicare-backend/pkg/config"
	"github.com/resend/resend-go/v4"
)

type ResendMailSender struct {
	client   *resend.Client
	from     string
	fromName string
}

func NewResendMailSender(config *config.Config) *ResendMailSender {
	return &ResendMailSender{
		client:   resend.NewClient(config.ResendAPIKey),
		from:     config.ResendFromEmail,
		fromName: config.ResendFromName,
	}
}

func (sender *ResendMailSender) Send(
	ctx context.Context,
	job SendEmailJob,
	html string,
) error {
	from := sender.from

	if sender.fromName != "" {
		from = sender.fromName + " <" + sender.from + ">"
	}

	params := &resend.SendEmailRequest{
		From:    from,
		To:      []string{job.To},
		Subject: job.Subject,
		Html:    html,
	}

	_, err := sender.client.Emails.Send(params)

	return err
}
