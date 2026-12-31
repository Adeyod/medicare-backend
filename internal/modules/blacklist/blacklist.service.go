package blacklist

import (
	"context"
	"time"

	"github.com/Adeyod/medicare-backend/internal/modules/blacklist/repository"
	"github.com/Adeyod/medicare-backend/internal/modules/blacklist/schema"
)

type BlacklistService struct {
	blacklistRepository *repository.BlacklistRepository
}

func NewBlacklistService(
	blacklistRepository *repository.BlacklistRepository,
) *BlacklistService {
	return &BlacklistService{
		blacklistRepository: blacklistRepository,
	}
}

func (service *BlacklistService) BlacklistToken(
	ctx context.Context,
	token string,
	expiresAt time.Time,
) error {
	blacklistedToken := &schema.BlacklistToken{
		Token:     token,
		ExpiresAt: expiresAt,
		CreatedAt: time.Now().UTC(),
	}

	_, err := service.blacklistRepository.Create(
		ctx,
		blacklistedToken,
	)

	if err != nil {
		return err
	}

	return nil
}

func (service *BlacklistService) IsBlacklisted(
	ctx context.Context,
	accessToken string,
) (bool, error) {
	return service.blacklistRepository.IsBlacklisted(
		ctx,
		accessToken,
	)

}
