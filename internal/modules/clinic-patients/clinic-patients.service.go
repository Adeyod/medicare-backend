package clinicpatients

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/Adeyod/medicare-backend/internal/modules/clinic-patients/dto"
	"github.com/Adeyod/medicare-backend/internal/modules/clinic-patients/repository"
	"github.com/Adeyod/medicare-backend/internal/modules/clinic-patients/schema"
	clinic "github.com/Adeyod/medicare-backend/internal/modules/clinics"
	users "github.com/Adeyod/medicare-backend/internal/modules/users"
	userschema "github.com/Adeyod/medicare-backend/internal/modules/users/schema"
	apperrors "github.com/Adeyod/medicare-backend/pkg/errors"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type ClinicPatientsService struct {
	repository     *repository.ClinicPatientRepository
	usersService   *users.UsersService
	clinicsService *clinic.ClinicsService
}

func NewClinicPatientsService(
	clinicPatientRepository *repository.ClinicPatientRepository,
	usersService *users.UsersService,
	clinicsService *clinic.ClinicsService,
) *ClinicPatientsService {
	return &ClinicPatientsService{
		repository:     clinicPatientRepository,
		usersService:   usersService,
		clinicsService: clinicsService,
	}
}

func (service *ClinicPatientsService) AddRegisteredPatient(
	ctx context.Context,
	clinicID bson.ObjectID,
	userID bson.ObjectID,
	addedBy bson.ObjectID,
) (*schema.ClinicPatient, error) {
	if _, err := service.clinicsService.FindActiveByID(ctx, clinicID); err != nil {
		return nil, err
	}

	user, err := service.usersService.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if !user.IsActive {
		return nil, apperrors.BadRequest("The patient account is inactive.")
	}

	if user.Role != userschema.PatientRole {
		return nil, apperrors.BadRequest("The selected user is not a patient.")
	}

	existing, err := service.repository.FindByClinicAndUser(
		ctx, clinicID, userID,
	)

	if err == nil {
		if existing.Status == schema.ClinicPatientActive {
			return nil, apperrors.Conflict("Patient is already associated with this clinic.")
		}

		return service.repository.UpdateStatus(
			ctx, clinicID, existing.ID, schema.ClinicPatientActive,
		)
	}

	if err != mongo.ErrNoDocuments {
		return nil, err
	}

	now := time.Now()

	patient := &schema.ClinicPatient{
		ID:        bson.NewObjectID(),
		ClinicID:  clinicID,
		UserID:    &userID,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Phone:     user.Phone,
		Email:     user.Email,
		Status:    schema.ClinicPatientActive,
		Source:    schema.ClinicPatientSourceClinicAdmin,
		AddedBy:   &addedBy,
		CreatedAt: now,
		UpdatedAt: now,
	}

	created, err := service.repository.Create(ctx, patient)

	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return nil, apperrors.Conflict(
				"This patient is already associated with this clinic.",
			)
		}

		return nil, err
	}

	return created, nil
}

func (service *ClinicPatientsService) CreateGuestPatient(
	ctx context.Context,
	clinicID bson.ObjectID,
	input dto.CreateGuestClinicPatientDto,
	source schema.ClinicPatientSource,
	addedBy *bson.ObjectID,
) (*schema.ClinicPatient, error) {
	if _, err := service.clinicsService.FindActiveByID(ctx, clinicID); err != nil {
		return nil, err
	}

	firstName := strings.TrimSpace(input.FirstName)
	lastName := strings.TrimSpace(input.LastName)
	phone := strings.TrimSpace(input.Phone)
	email := strings.TrimSpace(input.Email)

	if len(firstName) < 2 || len(lastName) < 2 {
		return nil, apperrors.BadRequest(
			"First name and last name must contain at least 2 characters",
		)
	}

	if len(phone) < 7 {
		return nil, apperrors.BadRequest(
			"A valid phone number is required",
		)
	}

	if source != schema.ClinicPatientSourceClinicAdmin &&
		source != schema.ClinicPatientSourceWebsiteBooking &&
		source != schema.ClinicPatientSourceExternalWidget {
		return nil, apperrors.BadRequest(
			"Invalid clinic patient creation source.",
		)
	}

	now := time.Now().UTC()

	patient := &schema.ClinicPatient{
		ID:        bson.NewObjectID(),
		ClinicID:  clinicID,
		UserID:    nil,
		FirstName: firstName,
		LastName:  lastName,
		Phone:     phone,
		Email:     email,
		Status:    schema.ClinicPatientActive,
		Source:    source,
		AddedBy:   addedBy,
		CreatedAt: now,
		UpdatedAt: now,
	}

	return service.repository.Create(ctx, patient)
}

func (service *ClinicPatientsService) FindByID(
	ctx context.Context,
	clinicID bson.ObjectID,
	clinicPatientID bson.ObjectID,
) (*schema.ClinicPatient, error) {
	patient, err := service.repository.FindByID(
		ctx, clinicID, clinicPatientID,
	)

	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, apperrors.NotFound("Clinic patient record not found.")
	}

	return patient, nil
}

func (service *ClinicPatientsService) FindByClinicID(
	ctx context.Context,
	clinicID bson.ObjectID,
	page int,
	limit int,
) ([]schema.ClinicPatient, int64, error) {
	if _, err := service.clinicsService.FindActiveByID(ctx, clinicID); err != nil {
		return nil, 0, err
	}

	if page < 1 {
		page = 1
	}

	if limit < 1 {
		limit = 10
	}

	if limit > 100 {
		limit = 100
	}

	return service.repository.FindByClinicID(
		ctx, clinicID, page, limit, nil,
	)
}

func (service *ClinicPatientsService) RemovePatient(
	ctx context.Context,
	clinicID bson.ObjectID,
	clinicPatientID bson.ObjectID,
) (*schema.ClinicPatient, error) {
	patient, err := service.FindByID(ctx, clinicID, clinicPatientID)

	if err != nil {
		return nil, err
	}

	if patient.Status == schema.ClinicPatientInactive {
		return nil, apperrors.Conflict("This patient is alreadt inactive in this clinic")
	}

	return service.repository.UpdateStatus(
		ctx, clinicID, clinicPatientID, schema.ClinicPatientInactive,
	)
}
