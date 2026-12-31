package database

import (
	"context"
	"errors"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/mongo"
)

type TransactionManager struct {
	client *mongo.Client
}

func NewTransactionManager(
	client *mongo.Client,
) *TransactionManager {
	return &TransactionManager{
		client: client,
	}
}

func (manager *TransactionManager) Execute(
	ctx context.Context,
	callback func(txCtx context.Context) error,
) error {

	if manager == nil || manager.client == nil {
		return errors.New("transaction manager is not initialized")
	}

	if callback == nil {
		return errors.New("transaction callback cannot be nil")
	}

	session, err := manager.client.StartSession()
	if err != nil {
		return fmt.Errorf(
			"failed to start MongoDB session: %w",
			err,
		)
	}

	// defer session.EndSession(ctx)
	defer session.EndSession(context.Background())

	_, err = session.WithTransaction(
		ctx,
		func(txCtx context.Context) (any, error) {

			if err := callback(txCtx); err != nil {
				return nil, err
			}

			return nil, nil
		},
	)

	if err != nil {
		return fmt.Errorf(
			"transaction execution failed: %w",
			err,
		)
	}

	return nil
}
