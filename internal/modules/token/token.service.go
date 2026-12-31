package token

import (
	"context"
	"errors"
	"time"

	"github.com/Adeyod/medicare-backend/internal/modules/token/interfaces"
	"github.com/Adeyod/medicare-backend/internal/modules/token/repository"
	"github.com/Adeyod/medicare-backend/internal/modules/token/schema"
	"github.com/Adeyod/medicare-backend/pkg/code"
	apperrors "github.com/Adeyod/medicare-backend/pkg/errors"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type TokenService struct {
	tokenRepository *repository.TokenRepository
}

func NewTokenService(tokenRepository *repository.TokenRepository) *TokenService {
	return &TokenService{
		tokenRepository: tokenRepository,
	}
}

func (service *TokenService) CreateToken(
	ctx context.Context,
	payload interfaces.TokenCreation,
) (*schema.Token, error) {
	tokenCode, err := code.GenerateNumericCode(6)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()

	token := &schema.Token{
		UserID:    payload.UserID,
		Purpose:   payload.Purpose,
		Token:     tokenCode,
		ExpiresAt: now.Add(15 * time.Minute),
		CreatedAt: now,
	}

	return service.tokenRepository.CreateToken(ctx, token)
}

func (service *TokenService) FindToken(
	ctx context.Context,
	token string,
	purpose schema.TokenPurpose,
) (*schema.Token, error) {
	tokenDocument, err := service.tokenRepository.FindToken(ctx, token, purpose)

	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, apperrors.NotFound("Token not found.")
		}

		return nil, err
	}

	return tokenDocument, nil
}

func (service *TokenService) FindTokenByUserIDAndPurpose(
	ctx context.Context,
	userID bson.ObjectID,
	purpose schema.TokenPurpose,
) (*schema.Token, error) {
	tokenDocument, err := service.tokenRepository.FindByUserIDPurpose(
		ctx, userID, purpose,
	)

	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, apperrors.NotFound("Token not found.")
		}

		return nil, err
	}

	return tokenDocument, nil
}

func (service *TokenService) DeleteToken(
	ctx context.Context,
	token string,
) error {
	_, err := service.tokenRepository.DeleteTokenByToken(
		ctx,
		token,
	)

	if err != nil {
		return err
	}

	return nil
}
