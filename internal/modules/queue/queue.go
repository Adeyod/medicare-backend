package queue

import "context"

type JobOptions struct {
	MaxRetry int
	Queue    string
}

type Job struct {
	Type    string
	Payload any
	Options JobOptions
}

type QueueService interface {
	Add(
		ctx context.Context,
		job Job,
	) error

	AddBulk(
		ctx context.Context,
		jobs []Job,
	) error
}
