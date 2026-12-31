package users

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/Adeyod/medicare-backend/internal/modules/users/dto"
	"github.com/Adeyod/medicare-backend/internal/modules/users/repository"
	"github.com/Adeyod/medicare-backend/internal/modules/users/schema"
	"github.com/Adeyod/medicare-backend/pkg/bcrypt"
	apperrors "github.com/Adeyod/medicare-backend/pkg/errors"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type UsersService struct {
	usersRepository *repository.UsersRepository
}

func NewUsersService(usersRepository *repository.UsersRepository) *UsersService {
	return &UsersService{
		usersRepository: usersRepository,
	}
}

func (service *UsersService) CreateUser(
	ctx context.Context,
	payload dto.CreateUserDto,
) (*schema.User, error) {
	passwordHash, err := bcrypt.HashPassword(payload.Password)

	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()

	user := &schema.User{
		FirstName:  strings.TrimSpace(payload.FirstName),
		LastName:   strings.TrimSpace(payload.LastName),
		Email:      strings.ToLower(strings.TrimSpace(payload.Email)),
		Phone:      strings.TrimSpace(payload.Phone),
		Password:   passwordHash,
		Role:       schema.PatientRole,
		IsActive:   true,
		IsVerified: false,
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	result, err := service.usersRepository.CreateUser(ctx, user)

	if err != nil {
		return nil, err
	}

	return result, nil

}

func (service *UsersService) FindByEmail(ctx context.Context, email string) (*schema.User, error) {
	email = strings.ToLower(
		strings.TrimSpace(email),
	)

	return service.usersRepository.FindByEmail(ctx, email)
}

func (service *UsersService) FindByID(
	ctx context.Context,
	userID bson.ObjectID,
) (*schema.User, error) {

	user, err := service.usersRepository.FindByID(
		ctx,
		userID,
	)

	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, apperrors.NotFound("User not found.")
		}

		return nil, err
	}

	return user, nil
}

func (service *UsersService) VerifyUser(
	ctx context.Context,
	userID bson.ObjectID,
) (*schema.User, error) {
	now := time.Now().UTC()

	return service.Update(
		ctx,
		userID,
		bson.M{
			"$set": bson.M{
				"isVerified":      true,
				"emailVerifiedAt": now,
				"updatedAt":       now,
			},
		},
	)
}

func (service *UsersService) ChangePassword(
	ctx context.Context,
	userID bson.ObjectID,
	newPassword string,
) (*schema.User, error) {
	now := time.Now().UTC()

	return service.Update(
		ctx,
		userID,
		bson.M{
			"$set": bson.M{
				"password":  newPassword,
				"updatedAt": now,
			},
		},
	)
}

func (service *UsersService) Update(
	ctx context.Context,
	userID bson.ObjectID,
	update bson.M,
) (*schema.User, error) {
	user, err := service.usersRepository.Update(
		ctx,
		userID,
		update,
	)

	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, apperrors.NotFound(
				"User not found.",
			)
		}

		return nil, err
	}

	return user, nil
}

func (service *UsersService) SearchActiveUsers(
	ctx context.Context, search string, excludedUserIDs []bson.ObjectID, page int64, limit int64,
) ([]schema.User, int64, error) {
	return service.usersRepository.SearchActiveUsers(
		ctx, search, excludedUserIDs, page, limit,
	)
}

func (service *UsersService) FindByIDs(ctx context.Context, userIDs []bson.ObjectID) ([]schema.User, error) {
	return service.usersRepository.FindByIDs(ctx, userIDs)
}
