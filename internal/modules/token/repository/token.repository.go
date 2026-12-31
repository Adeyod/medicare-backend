package repository

import (
	"context"

	"github.com/Adeyod/medicare-backend/internal/modules/token/schema"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type TokenRepository struct {
	collection *mongo.Collection
}

func NewTokenRepository(
	database *mongo.Database,
) *TokenRepository {
	return &TokenRepository{
		collection: database.Collection("tokens"),
	}
}

func (repository *TokenRepository) CreateToken(
	ctx context.Context,
	token *schema.Token,
) (*schema.Token, error) {
	result, err := repository.collection.InsertOne(ctx, token)

	if err != nil {
		return nil, err
	}

	token.ID = result.InsertedID.(bson.ObjectID)

	return token, nil
}

func (repository *TokenRepository) FindToken(
	ctx context.Context,
	token string,
	purpose schema.TokenPurpose,
) (*schema.Token, error) {
	var tokenDocument schema.Token

	err := repository.collection.FindOne(ctx, bson.M{
		"token":   token,
		"purpose": purpose,
	}).Decode(&tokenDocument)

	if err != nil {
		return nil, err
	}

	return &tokenDocument, nil
}

func (repository *TokenRepository) FindByUserIDPurpose(
	ctx context.Context,
	userID bson.ObjectID,
	purpose schema.TokenPurpose,
) (*schema.Token, error) {
	var tokenDocument schema.Token

	err := repository.collection.FindOne(ctx, bson.M{
		"userId":  userID,
		"purpose": purpose,
	}).Decode(&tokenDocument)

	if err != nil {
		return nil, err
	}

	return &tokenDocument, nil
}

func (repository *TokenRepository) DeleteTokenByToken(
	ctx context.Context,
	token string,
) (string, error) {
	_, err := repository.collection.DeleteOne(
		ctx, bson.M{
			"token": token,
		},
	)

	if err != nil {
		return "", err
	}

	message := "Token deleted successfully."

	return message, nil

}
