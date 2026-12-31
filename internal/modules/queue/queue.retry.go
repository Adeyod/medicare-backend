package queue

import (
	"time"

	"github.com/hibiken/asynq"
)

func RetryDelay(
	retryCount int,
	err error,
	task *asynq.Task,
) time.Duration {
	delay := 5 * time.Second

	for i := 1; i < retryCount; i++ {
		delay *= 2
	}

	return delay
}
