package queue

import (
	"fmt"
	"sync"

	"github.com/hibiken/asynq"
)

type QueueWorker struct {
	server *asynq.Server
	mux    *asynq.ServeMux

	mu               sync.Mutex
	started          bool
	shutdown         bool
	startedAttempted bool
}

func NewQueueWorker(
	server *asynq.Server,
) *QueueWorker {
	return &QueueWorker{
		server: server,
		mux:    asynq.NewServeMux(),
	}
}

func (worker *QueueWorker) RegisterHandler(
	taskType string,
	handler asynq.Handler,
) {
	worker.mu.Lock()
	defer worker.mu.Unlock()

	if worker.startedAttempted || worker.shutdown {
		panic("cannot register handlers after worker startup")
	}

	worker.mux.Handle(
		taskType, handler,
	)
}

func (worker *QueueWorker) Start() error {
	worker.mu.Lock()
	defer worker.mu.Unlock()

	if worker.shutdown {
		return fmt.Errorf("cannot start a worker after shutdown")
	}

	if worker.startedAttempted {
		return fmt.Errorf("worker startup has already been attempted.")
	}

	worker.startedAttempted = true

	if err := worker.server.Start(worker.mux); err != nil {
		return fmt.Errorf("start Asynq worker: %w", err)
	}

	worker.started = true

	return nil
}

func (worker *QueueWorker) Shutdown() {
	worker.mu.Lock()

	if worker.shutdown {
		worker.mu.Unlock()
		return
	}
	worker.shutdown = true
	started := worker.started

	worker.mu.Unlock()

	if started {
		worker.server.Shutdown()
	}
}
