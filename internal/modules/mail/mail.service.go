package mail

import (
	"context"

	"github.com/Adeyod/medicare-backend/internal/modules/queue"
)

const appName = "AI Agent Platform App"

type MailService struct {
	queueService queue.QueueService
}

func NewMailService(queueService queue.QueueService) *MailService {
	return &MailService{
		queueService: queueService,
	}
}

func (service *MailService) sendMail(
	ctx context.Context,
	data SendEmailJob,
) error {
	return service.queueService.Add(
		ctx,
		queue.Job{

			Type:    "send_email",
			Payload: data,
			Options: queue.JobOptions{
				MaxRetry: 3,
				Queue:    "mail",
			},
		},
	)
}

func (service *MailService) SendBusinessInvitation(
	ctx context.Context,
	to string,
	firstName string,
	businessName string,
	role string,
	token string,
) error {
	return service.sendMail(
		ctx,
		SendEmailJob{
			To:           to,
			Subject:      "You have been invited to join " + businessName,
			TemplateName: "business-invitation.html",
			TemplateData: map[string]any{
				"FirstName":    firstName,
				"BusinessName": businessName,
				"Role":         role,
				"Token":        token,
				"AppName":      appName,
			},
		},
	)
}

func (service *MailService) SendVerificationEmail(
	ctx context.Context,
	to string,
	firstName string,
	token string,
) error {
	return service.sendMail(
		ctx,
		SendEmailJob{
			To:           to,
			Subject:      "Verify your email",
			TemplateName: "email-verification.html",
			TemplateData: map[string]any{
				"FirstName": firstName,
				"Token":     token,
				"AppName":   appName,
			},
		},
	)
}

func (service *MailService) SendPasswordReset(
	ctx context.Context,
	to string,
	firstName string,
	token string,
) error {
	return service.sendMail(
		ctx,
		SendEmailJob{
			To:           to,
			Subject:      "Password Reset",
			TemplateName: "password-reset.html",
			TemplateData: map[string]any{
				"FirstName": firstName,
				"Token":     token,
				"AppName":   appName,
			},
		},
	)
}

func (service *MailService) SendBulkEmails(
	ctx context.Context,
	recipients []BulkRecipient,
	subject string,
	additionalTemplateData map[string]any,
) error {
	if len(recipients) == 0 {
		return nil
	}

	allJobs := make([]queue.Job, 0, len(recipients))

	for _, recipient := range recipients {
		templateData := make(map[string]any)

		for key, value := range additionalTemplateData {
			templateData[key] = value
		}

		templateData["first_name"] = recipient.FirstName
		templateData["app_name"] = appName

		allJobs = append(allJobs, queue.Job{
			Type: "send_email",
			Payload: SendEmailJob{
				To:           recipient.Email,
				Subject:      subject,
				TemplateName: "plan-activation-email.html",
				TemplateData: templateData,
			},
			Options: queue.JobOptions{
				MaxRetry: 3,
				Queue:    "mail",
			},
		})

	}

	return service.queueService.AddBulk(ctx, allJobs)
}
