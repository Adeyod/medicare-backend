package repository

import (
	"context"
	"time"

	"github.com/Adeyod/medicare-backend/internal/modules/refresh-token/schema"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type RefreshTokenRepository struct {
	collection *mongo.Collection
}

func NewRefreshTokenRepository(
	database *mongo.Database,
) *RefreshTokenRepository {
	return &RefreshTokenRepository{
		collection: database.Collection("refresh_tokens"),
	}
}

func (repository *RefreshTokenRepository) CreateRefreshToken(
	ctx context.Context,
	refreshToken *schema.RefreshToken,
) (*schema.RefreshToken, error) {
	result, err := repository.collection.InsertOne(
		ctx,
		refreshToken,
	)

	if err != nil {
		return nil, err
	}

	refreshToken.ID = result.InsertedID.(bson.ObjectID)

	return refreshToken, nil
}

func (repository *RefreshTokenRepository) FindRefreshTokenByUserID(
	ctx context.Context,
	userID bson.ObjectID,
) (*schema.RefreshToken, error) {

	var refreshToken schema.RefreshToken

	err := repository.collection.FindOne(
		ctx,
		bson.M{
			"userId": userID,
		},
	).Decode(&refreshToken)

	if err != nil {
		return nil, err
	}

	return &refreshToken, nil
}

func (repository *RefreshTokenRepository) DeleteRefreshTokenByUserID(
	ctx context.Context,
	userID bson.ObjectID,
) (int64, error) {
	result, err := repository.collection.DeleteOne(
		ctx,
		bson.M{
			"userId": userID,
		},
	)

	if err != nil {
		return 0, err
	}

	return result.DeletedCount, nil
}

func (repository *RefreshTokenRepository) DeleteRefreshTokenByID(
	ctx context.Context,
	refreshTokenID bson.ObjectID,
) (int64, error) {
	result, err := repository.collection.DeleteOne(
		ctx,
		bson.M{
			"_id": refreshTokenID,
		},
	)

	if err != nil {
		return 0, err
	}

	return result.DeletedCount, nil
}

func (repository *RefreshTokenRepository) RevokeRefreshTokenByUserID(
	ctx context.Context,
	userID bson.ObjectID,
) (bool, error) {
	now := time.Now().UTC()

	result, err := repository.collection.UpdateOne(
		ctx,
		bson.M{
			"userId":    userID,
			"revokedAt": bson.M{"$exists": false},
		},
		bson.M{
			"$set": bson.M{
				"revokedAt": now,
			},
		},
	)

	if err != nil {
		return false, err
	}

	return result.MatchedCount > 0, nil
}
