package patients

import (
	"context"
	"errors"
	"time"

	"github.com/Adeyod/medicare-backend/internal/modules/patients/dto"
	"github.com/Adeyod/medicare-backend/internal/modules/patients/repository"
	"github.com/Adeyod/medicare-backend/internal/modules/patients/schema"
	"github.com/Adeyod/medicare-backend/internal/modules/users"
	userschema "github.com/Adeyod/medicare-backend/internal/modules/users/schema"
	apperrors "github.com/Adeyod/medicare-backend/pkg/errors"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type PatientsService struct {
	patientProfileRepository *repository.PatientProfileRepository
	usersService             *users.UsersService
}

func NewPatientsService(
	patientProfileRepository *repository.PatientProfileRepository,
	usersService *users.UsersService,
) *PatientsService {
	return &PatientsService{
		patientProfileRepository: patientProfileRepository,
		usersService:             usersService,
	}
}

func (service *PatientsService) CreateMyProfile(
	ctx context.Context,
	userID bson.ObjectID,
	input dto.CreatePatientProfileDto,
) (*schema.PatientProfile, error) {
	if userID.IsZero() {
		return nil, apperrors.Unauthorized(
			"Authentication is required.",
		)
	}

	user, err := service.usersService.FindByID(ctx, userID)

	if err != nil {
		return nil, err
	}

	if !user.IsActive {
		return nil, apperrors.Forbidden(
			"Inactive users cannot create patient profiles.",
		)
	}

	if user.Role != userschema.PatientRole {
		return nil, apperrors.Forbidden(
			"Only patients can create patient profiles.",
		)
	}

	if err := validateDateOfBirth(input.DateOfBirth); err != nil {
		return nil, err
	}

	existing, err := service.patientProfileRepository.FindByUserID(
		ctx, user.ID,
	)

	if err == nil && existing != nil {
		return nil, apperrors.Conflict(
			"Patient profile already exists.",
		)
	}

	if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
		return nil, err
	}

	now := time.Now().UTC()

	profile := &schema.PatientProfile{
		ID:               bson.NewObjectID(),
		UserID:           userID,
		DateOfBirth:      input.DateOfBirth,
		Gender:           input.Gender,
		Address:          input.Address,
		EmergencyContact: input.EmergencyContact,
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	created, err := service.patientProfileRepository.Create(ctx, profile)

	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return nil, apperrors.Conflict(
				"Patient profile already exists.",
			)
		}

		return nil, err
	}

	return created, nil
}

func (service *PatientsService) FindMyProfile(
	ctx context.Context,
	userID bson.ObjectID,
) (*schema.PatientProfile, error) {
	if userID.IsZero() {
		return nil, apperrors.Unauthorized(
			"Authentication is required.",
		)
	}

	profile, err := service.patientProfileRepository.FindByUserID(
		ctx, userID,
	)

	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, apperrors.NotFound(
				"Patient profile not found.",
			)
		}

		return nil, err
	}

	return profile, nil
}

func (service *PatientsService) UpdateMyProfile(
	ctx context.Context,
	userID bson.ObjectID,
	input dto.UpdatePatientProfileDto,
) (*schema.PatientProfile, error) {
	if userID.IsZero() {
		return nil, apperrors.Unauthorized(
			"Authentication is required.",
		)
	}

	if err := validateDateOfBirth(input.DateOfBirth); err != nil {
		return nil, err
	}

	updateFields := bson.M{}

	if input.DateOfBirth != nil {
		updateFields["dateOfBirth"] = input.DateOfBirth
	}

	if input.Gender != nil {
		updateFields["gender"] = input.Gender
	}

	if input.Address != nil {
		updateFields["address"] = input.Address
	}

	if input.EmergencyContact != nil {
		updateFields["emergencyContact"] = input.EmergencyContact
	}

	if len(updateFields) == 0 {
		return nil, apperrors.BadRequest(
			"Provide at least one fiels to update.",
		)
	}

	updateFields["updatedAt"] = time.Now().UTC()

	profile, err := service.patientProfileRepository.Update(
		ctx, userID, bson.M{
			"$set": updateFields,
		},
	)

	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, apperrors.NotFound(
				"Patient profile not found.",
			)
		}

		return nil, err
	}

	return profile, nil
}

func validateDateOfBirth(dateOfBirth *time.Time) error {
	if dateOfBirth == nil {
		return nil
	}

	if dateOfBirth.After(time.Now().UTC()) {
		return apperrors.BadRequest(
			"Date of birth cannot be in the future",
		)
	}

	return nil
}
