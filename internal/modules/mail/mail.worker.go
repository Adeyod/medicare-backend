package mail

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"html/template"

	"github.com/hibiken/asynq"
)

//go:embed templates/*.html
var emailTemplates embed.FS

type MailWorker struct {
	sender MailSender
}

func NewMailWorker(
	sender MailSender,
) *MailWorker {
	return &MailWorker{
		sender: sender,
	}
}

func (worker *MailWorker) ProcessTask(
	ctx context.Context,
	task *asynq.Task,
) error {

	fmt.Println("========== EMAIL WORKER STARTED ==========")

	var job SendEmailJob

	if err := json.Unmarshal(
		task.Payload(),
		&job,
	); err != nil {

		fmt.Printf(
			"EMAIL DECODE ERROR: %v\n",
			err,
		)

		return fmt.Errorf(
			"failed to decode email job: %w",
			err,
		)
	}

	fmt.Printf(
		"EMAIL JOB RECEIVED: To=%s Subject=%s Template=%s\n",
		job.To,
		job.Subject,
		job.TemplateName,
	)

	htmlBody, err := renderEmailTemplate(
		job.TemplateName,
		job.TemplateData,
	)

	if err != nil {

		fmt.Printf(
			"EMAIL TEMPLATE ERROR: %v\n",
			err,
		)

		return fmt.Errorf(
			"failed to render email template: %w",
			err,
		)
	}

	fmt.Println(
		"EMAIL TEMPLATE RENDERED SUCCESSFULLY",
	)

	fmt.Println("STARTING EMAIL SEND...")

	if err := worker.sender.Send(
		ctx,
		job,
		htmlBody,
	); err != nil {

		fmt.Printf(
			"EMAIL SEND ERROR: %v\n",
			err,
		)

		return fmt.Errorf(
			"failed to send email: %w",
			err,
		)
	}

	fmt.Printf(
		"EMAIL SENT SUCCESSFULLY: %s\n",
		job.To,
	)

	fmt.Println(
		"========== EMAIL WORKER FINISHED ==========",
	)

	return nil
}

func renderEmailTemplate(
	templateName string,
	data map[string]any,
) (string, error) {

	tmpl, err := template.ParseFS(
		emailTemplates,
		"templates/"+templateName,
	)

	if err != nil {

		fmt.Printf(
			"EMAIL TEMPLATE ERROR: %v\n",
			err,
		)

		return "", fmt.Errorf(
			"failed to parse email template: %w",
			err,
		)
	}

	var body bytes.Buffer

	if err := tmpl.Execute(
		&body,
		data,
	); err != nil {

		return "", fmt.Errorf(
			"failed to execute email template: %w",
			err,
		)
	}

	return body.String(), nil
}
