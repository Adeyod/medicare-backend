package refreshtoken

import (
	"context"
	"errors"
	"time"

	"github.com/Adeyod/medicare-backend/internal/modules/refresh-token/repository"
	"github.com/Adeyod/medicare-backend/internal/modules/refresh-token/schema"
	usersschema "github.com/Adeyod/medicare-backend/internal/modules/users/schema"
	"github.com/Adeyod/medicare-backend/pkg/crypto"
	apperrors "github.com/Adeyod/medicare-backend/pkg/errors"
	jwt "github.com/Adeyod/medicare-backend/pkg/jwt"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type RefreshTokenService struct {
	jwtService             *jwt.JwtService
	refreshTokenRepository *repository.RefreshTokenRepository
}

func NewRefreshTokenService(
	jwtService *jwt.JwtService,
	refreshTokenRepository *repository.RefreshTokenRepository,
) *RefreshTokenService {
	return &RefreshTokenService{
		jwtService:             jwtService,
		refreshTokenRepository: refreshTokenRepository,
	}
}

func (service *RefreshTokenService) GenerateRefreshToken(
	ctx context.Context,
	email string,
	role usersschema.Role,
	userID bson.ObjectID,
) (string, error) {
	payload := map[string]any{
		"sub":   userID.Hex(),
		"email": email,
	}

	refreshToken, err := service.jwtService.Sign(
		payload,
		7*24*time.Hour,
	)

	if err != nil {
		return "", err
	}

	hashedRefreshToken := crypto.Hash(refreshToken)

	expire := time.Now().UTC().Add(7 * 24 * time.Hour)

	_, err = service.refreshTokenRepository.DeleteRefreshTokenByUserID(
		ctx,
		userID,
	)

	if err != nil {
		return "", err
	}

	refreshTokenDocument := &schema.RefreshToken{
		Token:     hashedRefreshToken,
		UserID:    userID,
		Role:      role,
		ExpiresAt: expire,
		CreatedAt: time.Now().UTC(),
	}

	_, err = service.refreshTokenRepository.CreateRefreshToken(
		ctx,
		refreshTokenDocument,
	)

	if err != nil {
		return "", err
	}

	return refreshToken, nil
}

func (service *RefreshTokenService) FindRefreshTokenByUserID(
	ctx context.Context,
	userID bson.ObjectID,
) (*schema.RefreshToken, error) {
	refreshToken, err := service.refreshTokenRepository.FindRefreshTokenByUserID(
		ctx, userID,
	)

	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, apperrors.NotFound("Refresh token not found or has expired.")
		}

		return nil, err
	}

	if refreshToken.RevokedAt != nil {
		return nil, apperrors.Unauthorized("Refresh token is no longer valid")
	}

	if time.Now().UTC().After(refreshToken.ExpiresAt) {
		return nil, apperrors.NotFound("Refresh token not found or has expired.")
	}

	return refreshToken, nil
}

func (service *RefreshTokenService) DeleteRefreshToken(
	ctx context.Context,
	refreshToken string,
	userID bson.ObjectID,
) (string, error) {

	refreshTokenDocument, err := service.FindRefreshTokenByUserID(
		ctx,
		userID,
	)

	if err != nil {
		if apperrors.IsNotFound(err) {
			return "Token deleted successfully.", nil
		}
		return "", err
	}

	if !crypto.CompareHash(refreshToken, refreshTokenDocument.Token) {
		return "", apperrors.Unauthorized("Invalid token.")
	}

	deletedCount, err := service.refreshTokenRepository.DeleteRefreshTokenByID(
		ctx, refreshTokenDocument.ID,
	)

	if err != nil {
		return "", err
	}

	if deletedCount == 0 {
		return "", apperrors.NotFound("Refresh token not found.")
	}

	return "Token deleted successfully.", nil
}

func (service *RefreshTokenService) RevokeRefreshTokenByUserID(
	ctx context.Context,
	userID bson.ObjectID,
) (string, error) {
	revoked, err := service.refreshTokenRepository.RevokeRefreshTokenByUserID(
		ctx,
		userID,
	)

	if err != nil {
		return "", err
	}

	if !revoked {
		return "", apperrors.BadRequest("Unable to revoke refresh token")
	}

	message := "Refresh token revoked successfully."

	return message, nil
}
