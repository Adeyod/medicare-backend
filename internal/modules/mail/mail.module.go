package mail

import (
	"github.com/Adeyod/medicare-backend/internal/modules/queue"
)

type MailModule struct {
	Service *MailService
	Worker  *MailWorker
}

func NewModule(
	queueService queue.QueueService,
	mailSender MailSender,
) *MailModule {
	mailService := NewMailService(queueService)

	mailWorker := NewMailWorker(mailSender)

	return &MailModule{
		Service: mailService,
		Worker:  mailWorker,
	}
}
