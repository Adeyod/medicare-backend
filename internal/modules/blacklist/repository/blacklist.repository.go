package repository

import (
	"context"
	"errors"
	"time"

	"github.com/Adeyod/medicare-backend/internal/modules/blacklist/schema"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type BlacklistRepository struct {
	collection *mongo.Collection
}

func NewBlacklistRepository(database *mongo.Database) *BlacklistRepository {
	return &BlacklistRepository{
		collection: database.Collection("blacklisted_tokens"),
	}
}

func (repository *BlacklistRepository) EnsureIndexes(ctx context.Context) error {
	_, err := repository.collection.Indexes().CreateOne(
		ctx,
		mongo.IndexModel{
			Keys: bson.D{
				{Key: "expiresAt", Value: 1},
			},
			Options: options.Index().SetExpireAfterSeconds(0).SetName("blacklist_expiry_ttl_index"),
		},
	)

	return err
}

func (repository *BlacklistRepository) Create(
	ctx context.Context,
	token *schema.BlacklistToken,
) (*schema.BlacklistToken, error) {
	result, err := repository.collection.InsertOne(
		ctx,
		token,
	)

	if err != nil {
		return nil, err
	}
	objectID, ok := result.InsertedID.(bson.ObjectID)

	if !ok {
		return nil, errors.New("failed to retrieve inserted blacklist token ID")
	}

	token.ID = objectID

	return token, nil
}

func (repository *BlacklistRepository) IsBlacklisted(
	ctx context.Context,
	token string,
) (bool, error) {
	var blacklistedToken schema.BlacklistToken

	err := repository.collection.FindOne(
		ctx,
		bson.M{
			"token": token,
			"expiresAt": bson.M{
				"$gt": time.Now(),
			},
		},
	).Decode(&blacklistedToken)

	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return false, nil
		}

		return false, err
	}

	return true, nil
}
