package queue

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hibiken/asynq"
)

type AsynqQueueService struct {
	client *asynq.Client
}

func NewQueueService(
	client *asynq.Client,
) *AsynqQueueService {
	return &AsynqQueueService{
		client: client,
	}
}

func (service *AsynqQueueService) Add(
	ctx context.Context,
	job Job,
) error {
	payload, err := json.Marshal(job.Payload)

	if err != nil {
		return fmt.Errorf("failed to encode queue payload: %w", err)
	}

	task := asynq.NewTask(
		job.Type,
		payload,
	)

	// options := []asynq.Option{
	// 	asynq.MaxRetry(job.Options.MaxRetry),
	// }

	options := []asynq.Option{}

	if job.Options.Queue != "" {
		options = append(options, asynq.Queue(job.Options.Queue))
	}

	if job.Options.MaxRetry > 0 {
		options = append(
			options,
			asynq.MaxRetry(job.Options.MaxRetry),
		)
	}

	_, err = service.client.EnqueueContext(ctx, task, options...)

	if err != nil {
		return fmt.Errorf("failed to enqueue job: %w", err)
	}

	return nil
}

func (service *AsynqQueueService) AddBulk(
	ctx context.Context,
	jobs []Job,
) error {
	for _, job := range jobs {
		err := service.Add(
			ctx, job,
		)

		if err != nil {
			return err
		}

	}

	return nil
}
