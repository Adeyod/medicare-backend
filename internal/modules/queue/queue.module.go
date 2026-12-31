package queue

import (
	"time"

	"github.com/hibiken/asynq"
)

const WorkerShutdownTimeout = 20 * time.Second

type QueueModule struct {
	Service *AsynqQueueService
	Worker  *QueueWorker
	Client  *asynq.Client
	Server  *asynq.Server
}

func NewModule(
	redisUrl string,
) (*QueueModule, error) {
	redisOpt, err := asynq.ParseRedisURI(redisUrl)

	if err != nil {
		return nil, err
	}

	client := asynq.NewClient(redisOpt)

	server := asynq.NewServer(
		redisOpt,
		asynq.Config{
			Concurrency: 10,
			Queues: map[string]int{
				"mail": 1,
			},

			RetryDelayFunc: RetryDelay,

			ShutdownTimeout: WorkerShutdownTimeout,
		},
	)

	service := NewQueueService(client)
	worker := NewQueueWorker(server)

	return &QueueModule{
		Service: service,
		Worker:  worker,
		Client:  client,
		Server:  server,
	}, nil
}
