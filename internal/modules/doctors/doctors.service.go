package doctors

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Adeyod/medicare-backend/internal/modules/doctors/dto"
	"github.com/Adeyod/medicare-backend/internal/modules/doctors/repository"
	schema "github.com/Adeyod/medicare-backend/internal/modules/doctors/schema"
	"github.com/Adeyod/medicare-backend/internal/modules/users"
	userschema "github.com/Adeyod/medicare-backend/internal/modules/users/schema"
	commonfunctions "github.com/Adeyod/medicare-backend/pkg/code"
	apperrors "github.com/Adeyod/medicare-backend/pkg/errors"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type DoctorsService struct {
	repository   *repository.DoctorProfileRepository
	usersService *users.UsersService
}

func NewDoctorsService(
	doctorRepository *repository.DoctorProfileRepository,
	usersService *users.UsersService,
) *DoctorsService {
	return &DoctorsService{
		repository:   doctorRepository,
		usersService: usersService,
	}
}

func containsSpecialization(
	specializations []string,
	target string,
) bool {
	for _, specialization := range specializations {
		if strings.EqualFold(specialization, target) {
			return true
		}

	}
	return false
}

func normalizeProfessionalTitle(title string) string {
	return strings.Join(strings.Fields(title), " ")
}

func (service *DoctorsService) CreateProfile(
	ctx context.Context,
	userID bson.ObjectID,
	input dto.CreateDoctorProfileDto,
) (*schema.DoctorProfile, error) {
	user, err := service.usersService.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if !user.IsVerified {
		return nil, apperrors.Forbidden(
			"Please verify your email address to proceed.",
		)
	}

	if user.Role != userschema.DoctorRole {
		return nil, apperrors.Forbidden(
			"Only doctor accounts can create a doctor profile.",
		)
	}

	if !user.IsActive {
		return nil, apperrors.Forbidden(
			"Inactive users cannot create a doctor profile.",
		)
	}

	professionalTitle := normalizeProfessionalTitle(input.ProfessionalTitle)

	specializations := commonfunctions.NormalizeSliceValues(input.Specializations)
	primarySpecialization := strings.Join(strings.Fields(input.PrimarySpecialization), " ")

	fmt.Printf("primarySpecialization: %s", primarySpecialization)

	if professionalTitle == "" {
		return nil, apperrors.BadRequest(
			"Professional title is required.",
		)
	}

	if len(specializations) == 0 {
		return nil, apperrors.BadRequest(
			"At least one specialization is required.",
		)
	}

	if !containsSpecialization(specializations, primarySpecialization) {
		return nil, apperrors.BadRequest(
			"Primary specialization must be included in the specializations list",
		)
	}

	existing, err := service.repository.FindByUserID(ctx, user.ID)

	if err == nil && existing != nil {
		return nil, apperrors.Conflict(
			"A doctor profile already exists for this account.",
		)
	}

	if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
		return nil, err
	}

	now := time.Now().UTC()

	profile := &schema.DoctorProfile{
		ID:                    bson.NewObjectID(),
		UserID:                user.ID,
		ProfessionalTitle:     professionalTitle,
		Specializations:       specializations,
		PrimarySpecialization: primarySpecialization,
		Bio:                   strings.TrimSpace(input.Bio),
		CreatedAt:             now,
		UpdatedAt:             now,
	}

	created, err := service.repository.Create(ctx, profile)
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return nil, apperrors.Conflict(
				"A doctor profile already exists for this account.",
			)
		}

		return nil, err
	}

	return created, nil
}

func (service *DoctorsService) FindMyProfile(
	ctx context.Context,
	userID bson.ObjectID,
) (*schema.DoctorProfile, error) {
	return service.FindProfileByUserID(ctx, userID)
}

func (service *DoctorsService) FindProfileByID(
	ctx context.Context,
	profileID bson.ObjectID,
) (*schema.DoctorProfile, error) {
	profile, err := service.repository.FindByID(ctx, profileID)

	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, apperrors.NotFound("Doctor profile not found.")
		}

		return nil, err
	}

	return profile, nil
}

func (service *DoctorsService) FindProfileByUserID(
	ctx context.Context,
	userID bson.ObjectID,
) (*schema.DoctorProfile, error) {
	profile, err := service.repository.FindByUserID(ctx, userID)

	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, apperrors.NotFound("Doctor profile not found.")
		}

		return nil, err
	}

	return profile, nil
}

func (service *DoctorsService) UpdateMyProfile(
	ctx context.Context,
	userID bson.ObjectID,
	input dto.UpdateDoctorProfileDto,
) (*schema.DoctorProfile, error) {
	current, err := service.FindProfileByUserID(ctx, userID)

	if err != nil {
		return nil, err
	}

	professionalTitle := current.ProfessionalTitle
	specializations := current.Specializations
	primarySpecialization := current.PrimarySpecialization

	if input.ProfessionalTitle != nil {
		professionalTitle = normalizeProfessionalTitle(*input.ProfessionalTitle)

		if professionalTitle == "" {
			return nil, apperrors.BadRequest(
				"Professional title is required.",
			)
		}
	}

	// if input.Specializations != nil {
	// 	combinedSpecializations := append(specializations, *input.Specializations...)
	// 	specializations = commonfunctions.NormalizeSliceValues(combinedSpecializations)

	// 	if len(specializations) == 0 {
	// 		return nil, apperrors.BadRequest(
	// 			"At least one specializations is required.",
	// 		)
	// 	}
	// }

	if input.Specializations != nil {
		combinedSpecializations := append(
			[]string{},
			specializations...,
		)

		combinedSpecializations = append(
			combinedSpecializations,
			(*input.Specializations)...,
		)

		specializations = commonfunctions.NormalizeSliceValues(
			combinedSpecializations,
		)

		if len(specializations) == 0 {
			return nil, apperrors.BadRequest(
				"At least one specialization is required.",
			)
		}

	}

	if input.PrimarySpecialization != nil {
		primarySpecialization = strings.Join(
			strings.Fields(*input.PrimarySpecialization), " ",
		)
	}

	if !containsSpecialization(specializations, primarySpecialization) {
		return nil, apperrors.BadRequest(
			"Primary specialization must be included in the specializations list",
		)
	}

	updateFields := bson.M{
		"professionalTitle":     professionalTitle,
		"specializations":       specializations,
		"primarySpecialization": primarySpecialization,
		"updatedAt":             time.Now().UTC(),
	}

	if input.Bio != nil {
		updateFields["bio"] = strings.TrimSpace(*input.Bio)
	}

	return service.repository.Update(ctx, userID, bson.M{
		"$set": updateFields,
	})
}

func (service *DoctorsService) RemoveSpecialization(
	ctx context.Context,
	userID bson.ObjectID,
	specialization string,
) (*schema.DoctorProfile, error) {
	current, err := service.FindProfileByUserID(ctx, userID)

	if err != nil {
		return nil, err
	}

	specialization = strings.Join(
		strings.Fields(specialization), " ",
	)

	if specialization == "" {
		return nil, apperrors.BadRequest(
			"Specialization is required.",
		)
	}

	if strings.EqualFold(current.PrimarySpecialization, specialization) {
		return nil, apperrors.BadRequest(
			"You cannot remove your primary specialization. Change your primary specialization first.",
		)
	}

	updatedSpecializations := make([]string, 0, len(current.Specializations))
	found := false

	for _, existing := range current.Specializations {
		if strings.EqualFold(existing, specialization) {
			found = true
			continue
		}

		updatedSpecializations = append(updatedSpecializations, existing)

	}

	if !found {
		return nil, apperrors.NotFound(
			"Specialization not found in your doctor profile.",
		)
	}

	if len(updatedSpecializations) == 0 {
		return nil, apperrors.BadRequest(
			"A doctor must have at least one specialization.",
		)
	}

	return service.repository.Update(
		ctx, userID, bson.M{
			"$set": bson.M{
				"specializations": updatedSpecializations,
				"updatedAt":       time.Now().UTC(),
			},
		},
	)
}

func (service *DoctorsService) FindProfilesByUserIDs(
	ctx context.Context,
	userIDs []bson.ObjectID,
) ([]schema.DoctorProfile, error) {
	if len(userIDs) == 0 {
		return []schema.DoctorProfile{}, nil
	}

	return service.repository.FindByUserIDs(ctx, userIDs)
}

func (service *DoctorsService) FindUserIDsBySpecialization(
	ctx context.Context,
	searchParams string,
) ([]bson.ObjectID, error) {
	searchParams = strings.TrimSpace(searchParams)

	if searchParams == "" {
		return []bson.ObjectID{}, nil
	}

	return service.repository.FindUserIDsBySpecialization(ctx, searchParams)
}

func (service *DoctorsService) FindUserIDsBySpecializations(ctx context.Context, specializations []string) ([]bson.ObjectID, error) {
	return service.repository.FindUserIDsBySpecializations(ctx, specializations)
}
