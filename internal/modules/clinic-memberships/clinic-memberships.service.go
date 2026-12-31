package clinicmemberships

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Adeyod/medicare-backend/internal/modules/clinic-memberships/dto"
	"github.com/Adeyod/medicare-backend/internal/modules/clinic-memberships/repository"
	"github.com/Adeyod/medicare-backend/internal/modules/clinic-memberships/schema"
	"github.com/Adeyod/medicare-backend/internal/modules/clinics"
	"github.com/Adeyod/medicare-backend/internal/modules/doctors"
	doctorschema "github.com/Adeyod/medicare-backend/internal/modules/doctors/schema"
	"github.com/Adeyod/medicare-backend/internal/modules/users"
	userschema "github.com/Adeyod/medicare-backend/internal/modules/users/schema"
	commondto "github.com/Adeyod/medicare-backend/pkg/common/dto"
	apperrors "github.com/Adeyod/medicare-backend/pkg/errors"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type ClinicMembershipService struct {
	repository     *repository.ClinicMembershipRepository
	usersService   *users.UsersService
	clinicsService *clinics.ClinicsService
	doctorsService *doctors.DoctorsService
}

func NewClinicMembershipService(
	membershipRepository *repository.ClinicMembershipRepository,
	usersService *users.UsersService,
	clinicsService *clinics.ClinicsService,
	doctorsService *doctors.DoctorsService,
) *ClinicMembershipService {
	return &ClinicMembershipService{
		repository:     membershipRepository,
		usersService:   usersService,
		clinicsService: clinicsService,
		doctorsService: doctorsService,
	}
}

func (service *ClinicMembershipService) Create(
	ctx context.Context,
	clinicID bson.ObjectID,
	actorID bson.ObjectID,
	input dto.CreateClinicMembershipDto,
) (*schema.ClinicMembership, error) {
	if actorID.IsZero() {
		return nil, apperrors.Unauthorized("Authentication is required.")
	}

	if !schema.IsValidClinicMemberRole(input.Role) {
		return nil, apperrors.BadRequest("Invalid clinic membership role.")
	}

	userID, err := bson.ObjectIDFromHex(input.UserID)
	if err != nil {
		return nil, apperrors.BadRequest("Invalid user ID.")
	}

	clinic, err := service.clinicsService.FindActiveByID(ctx, clinicID)
	if err != nil {
		return nil, err
	}

	if userID == clinic.OwnerID {
		return nil, apperrors.BadRequest(
			"The clinic owner does not need a membership record.",
		)
	}

	user, err := service.usersService.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if !user.IsActive {
		return nil, apperrors.BadRequest(
			"Inactive users cannot be added to a clinic.",
		)
	}

	if input.Role == schema.DoctorRole {
		if user.Role != userschema.DoctorRole {
			return nil, apperrors.Forbidden(
				"Only approved doctors can be added as doctors to a clinic.",
			)
		}

		_, err := service.doctorsService.FindProfileByUserID(ctx, user.ID)
		if err != nil {
			return nil, apperrors.Forbidden(
				"Doctor must complete their professional profile before joining a clinic.",
			)
		}
	}

	status := schema.MembershipActive
	if !user.IsVerified {
		status = schema.MembershipPending
	}

	existing, err := service.repository.FindByClinicAndUser(
		ctx,
		clinicID,
		userID,
	)

	if err == nil {
		switch existing.Status {
		case schema.MembershipActive, schema.MembershipPending:
			return nil, apperrors.Conflict(
				"This user already has a clinic membership.",
			)

		case schema.MembershipRevoked:
			return service.repository.Reactivate(
				ctx,
				existing.ID,
				input.Role,
				status,
			)
		}
	} else if !errors.Is(err, mongo.ErrNoDocuments) {
		return nil, err
	}

	now := time.Now().UTC()

	membership := &schema.ClinicMembership{
		ID:        bson.NewObjectID(),
		ClinicID:  clinicID,
		UserID:    userID,
		Role:      input.Role,
		Status:    status,
		CreatedBy: actorID,
		CreatedAt: now,
		UpdatedAt: now,
	}

	created, err := service.repository.Create(ctx, membership)
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return nil, apperrors.Conflict(
				"This user already has a clinic membership.",
			)
		}
		return nil, err
	}

	return created, nil
}

func (service *ClinicMembershipService) FindActiveByClinicAndUser(
	ctx context.Context,
	clinicID bson.ObjectID,
	userID bson.ObjectID,
) (*schema.ClinicMembership, error) {
	membership, err := service.repository.FindActiveByClinicAndUser(
		ctx,
		clinicID,
		userID,
	)

	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, apperrors.Forbidden(
				"You do not have access to this clinic.",
			)
		}
		return nil, err
	}

	return membership, nil
}

func (service *ClinicMembershipService) FindByClinicID(
	ctx context.Context,
	clinicID bson.ObjectID,
	query commondto.QueryWithPaginationDto,
) (*dto.ClinicMembershipListResponse, error) {
	if query.Page < 1 {
		query.Page = 1
	}

	if query.Limit < 1 {
		query.Limit = 10
	}

	if query.Limit > 100 {
		query.Limit = 100
	}
	memberships, totalCounts, err := service.repository.FindByClinicID(
		ctx, clinicID, query.Page, query.Limit)

	if err != nil {
		return nil, err
	}

	response := &dto.ClinicMembershipListResponse{
		Memberships: make([]dto.ClinicMember, 0, len(memberships)),
		TotalCounts: totalCounts,
		TotalPages:  (totalCounts + int64(query.Limit) - 1) / int64(query.Limit),
	}

	if len(memberships) == 0 {
		return response, nil
	}

	userIDs := make([]bson.ObjectID, 0, len(memberships))

	for _, membership := range memberships {
		userIDs = append(userIDs, membership.UserID)
	}

	users, err := service.usersService.FindByIDs(ctx, userIDs)
	if err != nil {
		return nil, err
	}

	usersByID := make(map[bson.ObjectID]userschema.User, len(users))

	for _, user := range users {
		usersByID[user.ID] = user
	}

	for _, membership := range memberships {
		user, exists := usersByID[membership.UserID]
		if !exists {
			continue
		}

		response.Memberships = append(response.Memberships, dto.ClinicMember{
			ClinicMembership: membership,
			User:             user,
		})
	}

	return response, nil
}

func (service *ClinicMembershipService) Revoke(
	ctx context.Context,
	clinicID bson.ObjectID,
	membershipID bson.ObjectID,
) error {
	membership, err := service.repository.FindByID(ctx, membershipID)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return apperrors.NotFound("Membership not found.")
		}
		return err
	}

	if membership.ClinicID != clinicID {
		return apperrors.NotFound("Membership not found.")
	}

	if membership.Status == schema.MembershipRevoked {
		return apperrors.Conflict(
			"This membership has already been revoked.",
		)
	}

	_, err = service.repository.UpdateStatus(
		ctx,
		membershipID,
		schema.MembershipRevoked,
	)

	return err
}

func (service *ClinicMembershipService) Activate(
	ctx context.Context,
	clinicID bson.ObjectID,
	membershipID bson.ObjectID,
) (*schema.ClinicMembership, error) {
	membership, err := service.repository.FindByID(ctx, membershipID)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, apperrors.NotFound("Membership not found.")
		}
		return nil, err
	}

	if membership.ClinicID != clinicID {
		return nil, apperrors.NotFound("Membership not found.")
	}

	if membership.Status != schema.MembershipPending {
		return nil, apperrors.Conflict(
			"Only pending memberships can be activated.",
		)
	}

	user, err := service.usersService.FindByID(
		ctx,
		membership.UserID,
	)
	if err != nil {
		return nil, err
	}

	if !user.IsActive {
		return nil, apperrors.BadRequest(
			"Inactive users cannot access a clinic.",
		)
	}

	if !user.IsVerified {
		return nil, apperrors.BadRequest(
			"The user must verify their email before activation.",
		)
	}

	return service.repository.UpdateStatus(
		ctx,
		membershipID,
		schema.MembershipActive,
	)
}

func (service *ClinicMembershipService) FindActiveDoctorsByClinicID(
	ctx context.Context,
	clinicID bson.ObjectID,
	query commondto.QueryWithPaginationDto,
) (*dto.ClinicDoctorListResponse, error) {
	page := query.Page
	limit := query.Limit

	if page < 1 {
		page = 1
	}

	if limit < 1 {
		limit = 10
	}

	if limit > 100 {
		limit = 100
	}

	searchParams := strings.TrimSpace(query.SearchParams)

	var matchingUserIDs []bson.ObjectID

	if searchParams != "" {
		var err error

		matchingUserIDs, err = service.doctorsService.FindUserIDsBySpecialization(
			ctx, searchParams,
		)
		if err != nil {
			return nil, err
		}
	}

	memberships, total, err := service.repository.FindActiveDoctorsByClinicID(
		ctx, clinicID, page, limit, searchParams, matchingUserIDs,
	)

	if err != nil {
		return nil, err
	}

	userIDs := make([]bson.ObjectID, 0, len(memberships))

	for _, membership := range memberships {
		userIDs = append(userIDs, membership.UserID)
	}

	profiles, err := service.doctorsService.FindProfilesByUserIDs(ctx, userIDs)
	if err != nil {
		return nil, err
	}

	profilesByUserID := make(map[bson.ObjectID]*doctorschema.DoctorProfile)

	for i := range profiles {
		profile := profiles[i]
		profilesByUserID[profile.UserID] = &profile
	}

	clinicDoctors := make([]dto.ClinicDoctor, 0, len(memberships))

	users, err := service.usersService.FindByIDs(ctx, userIDs)
	if err != nil {
		return nil, err
	}

	usersByID := make(map[bson.ObjectID]userschema.User, len(users))

	for _, user := range users {
		usersByID[user.ID] = user
	}

	for _, membership := range memberships {
		profile, exists := profilesByUserID[membership.UserID]

		if !exists {
			return nil, fmt.Errorf(
				"active doctor membership %s has no doctor profile", membership.ID.Hex(),
			)
		}

		user, exists := usersByID[membership.UserID]
		if !exists {
			continue
		}

		clinicDoctors = append(clinicDoctors, dto.ClinicDoctor{
			Membership: membership,
			User:       user,
			Profile:    profile,
		})
	}

	totalPages := int64(0)
	if total > 0 {
		totalPages = (total + int64(limit) - 1) / int64(limit)
	}

	return &dto.ClinicDoctorListResponse{
		Doctors:     clinicDoctors,
		TotalCounts: total,
		TotalPages:  totalPages,
	}, nil
}

func (service *ClinicMembershipService) FindActiveDoctorsForPublicBooking(
	ctx context.Context,
	clinicID bson.ObjectID,
	page int,
	limit int,
	searchParams string,
) (*dto.ClinicDoctorListResponse, error) {
	query := commondto.QueryWithPaginationDto{
		Page:         page,
		Limit:        limit,
		SearchParams: searchParams,
	}

	return service.FindActiveDoctorsByClinicID(ctx, clinicID, query)
}

func (service *ClinicMembershipService) FindAccessibleClinics(
	ctx context.Context, userID bson.ObjectID,
) (*dto.AccessibleClinicsResponse, error) {
	ownedClinics, err := service.clinicsService.FindAllByOwnerID(ctx, userID)

	if err != nil {
		return nil, fmt.Errorf("failed to find owned clinics: %w", err)
	}

	memberships, err := service.repository.FindActiveByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to find clinic memberships: %w", err)
	}

	clinicIDs := make([]bson.ObjectID, 0)
	roles := make(map[bson.ObjectID]string)

	for _, clinic := range ownedClinics {
		clinicIDs = append(clinicIDs, clinic.ID)
		roles[clinic.ID] = "OWNER"
	}

	for _, membership := range memberships {
		if _, exists := roles[membership.ClinicID]; !exists {
			clinicIDs = append(clinicIDs, membership.ClinicID)
			roles[membership.ClinicID] = string(membership.Role)
		}
	}

	clinics, err := service.clinicsService.FindByIDs(ctx, clinicIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve accessible clinics: %w", err)
	}

	result := &dto.AccessibleClinicsResponse{
		Clinics: make([]dto.AccessibleClinicDto, 0, len(clinics)),
	}

	for _, clinic := range clinics {
		role, exists := roles[clinic.ID]
		if !exists {
			continue
		}

		result.Clinics = append(result.Clinics,
			dto.AccessibleClinicDto{
				ID:                        clinic.ID,
				Name:                      clinic.Name,
				Slug:                      clinic.Slug,
				BusinessType:              clinic.BusinessType,
				Timezone:                  clinic.Timezone,
				DefaultAppointmentType:    clinic.DefaultAppointmentType,
				SupportedAppointmentTypes: clinic.SupportedAppointmentTypes,
				Status:                    clinic.Status,
				Role:                      role,
				CreatedAt:                 clinic.CreatedAt,
				UpdatedAt:                 clinic.UpdatedAt,
			},
		)
	}

	return result, nil
}

func (service *ClinicMembershipService) SearchUsers(
	ctx context.Context, clinicID bson.ObjectID, search string, page int64, limit int64,
) (*dto.ClinicUserSearchResponse, error) {
	if page < 1 {
		page = 1
	}

	if limit < 1 {
		limit = 10
	}

	if limit > 100 {
		limit = 100
	}

	clinic, err := service.clinicsService.FindActiveByID(ctx, clinicID)
	if err != nil {
		return nil, err
	}

	excludedUserIDs, err := service.repository.FindNonRevokedUserIDsByClinicID(
		ctx, clinicID,
	)
	if err != nil {
		return nil, err
	}

	excludedUserIDs = append(excludedUserIDs, clinic.OwnerID)

	users, totalCounts, err := service.usersService.SearchActiveUsers(
		ctx, search, excludedUserIDs, page, limit,
	)
	if err != nil {
		return nil, err
	}

	totalPages := int64(0)

	if limit > 0 && totalCounts > 0 {
		totalPages = (totalCounts + limit - 1) / limit
	}

	return &dto.ClinicUserSearchResponse{
		Users:       users,
		TotalCounts: totalCounts,
		TotalPages:  totalPages,
	}, nil
}

func (service *ClinicMembershipService) FindClinicDoctorByID(
	ctx context.Context, clinicID bson.ObjectID, doctorProfileID bson.ObjectID,
) (*dto.ClinicDoctor, error) {
	profile, err := service.doctorsService.FindProfileByID(ctx, doctorProfileID)
	if err != nil {
		return nil, err
	}

	membership, err := service.FindActiveByClinicAndUser(ctx, clinicID, profile.UserID)
	if err != nil {
		return nil, err
	}

	user, err := service.usersService.FindByID(ctx, profile.UserID)
	if err != nil {
		return nil, err
	}

	return &dto.ClinicDoctor{
		Membership: *membership,
		User:       *user,
		Profile:    profile,
	}, nil
}

func (service *ClinicMembershipService) FindMemberByID(
	ctx context.Context, clinicID bson.ObjectID, membershipID bson.ObjectID,
) (*dto.ClinicMember, error) {
	membership, err := service.repository.FindByID(ctx, membershipID)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, apperrors.NotFound("Clinic member not found.")
		}
		return nil, err
	}

	if membership.ClinicID != clinicID {
		return nil, apperrors.NotFound("Clinic member not found")
	}

	user, err := service.usersService.FindByID(ctx, membership.UserID)
	if err != nil {
		return nil, err
	}

	return &dto.ClinicMember{
		ClinicMembership: *membership,
		User:             *user,
	}, nil
}

func (service *ClinicMembershipService) FindActiveDoctorsBySpecializations(
	ctx context.Context,
	clinicID bson.ObjectID,
	specializations []string,
	page int,
	limit int,
) (*dto.ClinicDoctorListResponse, error) {
	if page < 1 {
		page = 1
	}

	if limit < 1 {
		limit = 10
	}

	if limit > 100 {
		limit = 100
	}

	specializations = compactSpecializations(specializations)

	if len(specializations) == 0 {
		return &dto.ClinicDoctorListResponse{
			Doctors:     []dto.ClinicDoctor{},
			TotalCounts: 0,
			TotalPages:  0,
		}, nil
	}

	matchingUserIDs, err := service.doctorsService.FindUserIDsBySpecializations(ctx, specializations)
	if err != nil {
		return nil, err
	}

	memberships, total, err := service.repository.FindActiveDoctorsByUserIDs(
		ctx, clinicID, matchingUserIDs, page, limit,
	)

	if err != nil {
		return nil, err
	}

	userIDs := make([]bson.ObjectID, 0, len(memberships))
	for _, membership := range memberships {
		userIDs = append(userIDs, membership.UserID)
	}

	profiles, err := service.doctorsService.FindProfilesByUserIDs(ctx, userIDs)
	if err != nil {
		return nil, err
	}

	profilesByUserID := make(map[bson.ObjectID]*doctorschema.DoctorProfile)
	for i := range profiles {
		profile := profiles[i]
		profilesByUserID[profile.UserID] = &profile
	}

	users, err := service.usersService.FindByIDs(ctx, userIDs)
	if err != nil {
		return nil, err
	}

	usersByID := make(map[bson.ObjectID]userschema.User, len(users))
	for _, user := range users {
		usersByID[user.ID] = user
	}

	clinicDoctors := make([]dto.ClinicDoctor, 0, len(memberships))

	for _, membership := range memberships {
		profile, exists := profilesByUserID[membership.UserID]
		if !exists {
			return nil, fmt.Errorf(
				"active doctor membership %s has no doctor profile", membership.ID.Hex(),
			)
		}

		user, exists := usersByID[membership.UserID]
		if !exists {
			continue
		}

		clinicDoctors = append(clinicDoctors, dto.ClinicDoctor{
			Membership: membership,
			User:       user,
			Profile:    profile,
		})
	}

	totalPages := int64(0)
	if total > 0 {
		totalPages = (total + int64(limit) - 1) / int64(limit)
	}

	return &dto.ClinicDoctorListResponse{
		Doctors:     clinicDoctors,
		TotalCounts: total,
		TotalPages:  totalPages,
	}, nil
}

func compactSpecializations(values []string) []string {
	result := make([]string, 0, len(values))
	seen := make(map[string]struct{})

	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}

		key := strings.ToLower(value)
		if _, exists := seen[key]; exists {
			continue
		}

		seen[key] = struct{}{}
		result = append(result, value)

	}

	return result
}

func (service *ClinicMembershipService) ValidateActiveDoctorForSpecializations(
	ctx context.Context,
	clinicID bson.ObjectID,
	doctorUserID bson.ObjectID,
	specializations []string,
) error {
	if clinicID.IsZero() || doctorUserID.IsZero() {
		return apperrors.BadRequest("Invalid clinic or doctor ID.")
	}

	specializations = compactSpecializations(specializations)
	if len(specializations) == 0 {
		return apperrors.BadRequest("No required specializations are configured for this service.")
	}

	matchingUserIDs, err := service.doctorsService.FindUserIDsBySpecializations(
		ctx, specializations,
	)
	if err != nil {
		return err
	}

	qualified := false

	for _, userID := range matchingUserIDs {
		if userID == doctorUserID {
			qualified = true
			break
		}
	}

	if !qualified {
		return apperrors.BadRequest("The selected doctor is not qualified for this clinic service.")
	}

	membership, err := service.FindActiveByClinicAndUser(
		ctx, clinicID, doctorUserID,
	)
	if err != nil {
		return err
	}

	if membership.Role != schema.DoctorRole {
		return apperrors.BadRequest("The selected clinic member is not a doctor")
	}

	return nil
}
