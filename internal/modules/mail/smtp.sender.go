package mail

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/smtp"

	"github.com/Adeyod/medicare-backend/pkg/config"
)

type SMTPMailSender struct {
	host     string
	port     string
	username string
	password string
	from     string
	fromName string
}

func NewSMTPMailSender(config *config.Config) *SMTPMailSender {
	return &SMTPMailSender{
		host:     config.SMTPHost,
		port:     config.SMTPPort,
		username: config.SMTPUsername,
		password: config.SMTPPassword,
		from:     config.SMTPFromEmail,
		fromName: config.SMTPFromName,
	}
}

func (sender *SMTPMailSender) Send(
	ctx context.Context,
	job SendEmailJob,
	html string,
) error {

	fmt.Println("SMTP: Send() started")

	address := net.JoinHostPort(
		sender.host,
		sender.port,
	)

	fmt.Printf(
		"SMTP: connecting to %s\n",
		address,
	)

	conn, err := (&net.Dialer{}).DialContext(
		ctx,
		"tcp",
		address,
	)

	if err != nil {
		fmt.Printf(
			"SMTP: connection failed: %v\n",
			err,
		)
		return fmt.Errorf("failed to connect to SMTP server: %w", err)
	}

	fmt.Println("SMTP: TCP connection established")

	defer conn.Close()

	if deadline, ok := ctx.Deadline(); ok {
		if err := conn.SetDeadline(deadline); err != nil {
			return fmt.Errorf("failed to set SMTP deadline: %w", err)
		}
	}
	fmt.Println("SMTP: creating SMTP client")
	client, err := smtp.NewClient(conn, sender.host)

	if err != nil {
		fmt.Printf(
			"SMTP: client creation failed: %v\n",
			err,
		)
		return fmt.Errorf("failed to create SMTP client: %w", err)
	}

	fmt.Println("SMTP: client created")
	defer client.Close()

	fmt.Println("SMTP: starting TLS")

	if ok, _ := client.Extension("STARTTLS"); !ok {
		return fmt.Errorf("SMTP server does not support STARTTLS")
	}

	tlsConfig := &tls.Config{
		ServerName: sender.host,
	}

	if err := client.StartTLS(tlsConfig); err != nil {
		return fmt.Errorf(
			"failed to start SMTP TLS: %w",
			err,
		)
	}

	fmt.Println("SMTP: TLS started successfully")

	fmt.Println("SMTP: authenticating")

	auth := smtp.PlainAuth(
		"",
		sender.username,
		sender.password,
		sender.host,
	)

	if err := client.Auth(auth); err != nil {
		fmt.Printf(
			"SMTP: authentication failed: %v\n",
			err,
		)

		return fmt.Errorf("SMTP authentication failed: %w", err)
	}

	fmt.Println("SMTP: authentication successful")
	from := fmt.Sprintf(
		"%s <%s>",
		sender.fromName,
		sender.from,
	)

	fmt.Printf(
		"SMTP: setting sender: %s\n",
		sender.from,
	)

	if err := client.Mail(sender.from); err != nil {
		return fmt.Errorf("failed to set sender: %w", err)
	}

	fmt.Printf(
		"SMTP: setting recipient: %s\n",
		job.To,
	)

	if err := client.Rcpt(job.To); err != nil {
		return fmt.Errorf("failed to set recipient: %w", err)
	}

	fmt.Println("SMTP: opening DATA connection")
	writer, err := client.Data()

	if err != nil {
		return fmt.Errorf("failed to open SMTP data connection: %w", err)
	}

	message := []byte(
		"From: " + from + "\r\n" +
			"To: " + job.To + "\r\n" +
			"Subject: " + job.Subject + "\r\n" +
			"MIME-Version: 1.0\r\n" +
			"Content-Type: text/html; charset=UTF-8\r\n" +
			"\r\n" +
			html,
	)

	fmt.Println("SMTP: writing email")

	if _, err := writer.Write(message); err != nil {
		writer.Close()
		return fmt.Errorf("failed to write email: %w", err)
	}

	fmt.Println("SMTP: closing DATA writer")

	if err := writer.Close(); err != nil {
		return fmt.Errorf("failed to close SMTP writer: %w", err)
	}

	fmt.Println("SMTP: quitting SMTP connection")

	if err := client.Quit(); err != nil {
		return fmt.Errorf("failed to close SMTP connection: %w", err)
	}

	fmt.Println("SMTP: email sent successfully")
	return nil

}
