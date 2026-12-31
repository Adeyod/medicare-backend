package doctorapplications

import (
	"context"
	"errors"
	"math"
	"strings"
	"time"

	"github.com/Adeyod/medicare-backend/internal/modules/doctor-applications/dto"
	"github.com/Adeyod/medicare-backend/internal/modules/doctor-applications/repository"
	"github.com/Adeyod/medicare-backend/internal/modules/doctor-applications/schema"
	usersmodule "github.com/Adeyod/medicare-backend/internal/modules/users"
	userschema "github.com/Adeyod/medicare-backend/internal/modules/users/schema"
	commonfunctions "github.com/Adeyod/medicare-backend/pkg/code"
	"github.com/Adeyod/medicare-backend/pkg/database"
	apperrors "github.com/Adeyod/medicare-backend/pkg/errors"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type DoctorApplicationsService struct {
	repository         *repository.DoctorApplicationRepository
	usersService       *usersmodule.UsersService
	transactionManager *database.TransactionManager
}

func NewDoctorApplicationsService(
	applicationRepository *repository.DoctorApplicationRepository,
	usersService *usersmodule.UsersService,
	transactionManager *database.TransactionManager,
) *DoctorApplicationsService {
	return &DoctorApplicationsService{
		repository:         applicationRepository,
		usersService:       usersService,
		transactionManager: transactionManager,
	}
}

func (service *DoctorApplicationsService) CreateApplication(
	ctx context.Context,
	userID bson.ObjectID,
	input dto.CreateDoctorApplicationDto,
) (*schema.DoctorApplication, error) {
	user, err := service.usersService.FindByID(ctx, userID)

	if err != nil {
		return nil, err
	}

	if !user.IsActive {
		return nil, apperrors.Forbidden("Inactive accounts cannot apply to become a doctor.")
	}

	if !user.IsVerified {
		return nil, apperrors.Forbidden("Verify your email address before applying to become a doctor.")
	}

	if user.Role != userschema.PatientRole {
		return nil, apperrors.Forbidden("Only patient accounts can apply to become a doctor.")
	}

	areasOfPractice := commonfunctions.NormalizeSliceValues(input.AreasOfPractice)

	if len(areasOfPractice) == 0 {
		return nil, apperrors.BadRequest("At least one area of practice is required.")
	}

	existing, err := service.repository.FindByUserID(ctx, userID)

	if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
		return nil, err
	}

	if existing != nil {
		switch existing.Status {
		case schema.ApplicationPending, schema.ApplicationUnderReview:
			return nil, apperrors.Conflict("You already have an application awaiting review")
		case schema.ApplicationApproved:
			return nil, apperrors.Conflict("Your doctor application has already been approved.")
		// case schema.ApplicationRejected:
		// Allow rejected applicants to submit again.
		default:
			return nil, apperrors.Conflict("An application already exists for this account.")

		}
	}

	now := time.Now().UTC()

	application := &schema.DoctorApplication{
		ID:                  bson.NewObjectID(),
		UserID:              userID,
		Qualification:       strings.TrimSpace(input.Qualification),
		Institution:         strings.TrimSpace(input.Institution),
		GraduationYear:      input.GraduationYear,
		RegulatoryBody:      strings.TrimSpace(input.RegulatoryBody),
		RegistrationNumber:  strings.TrimSpace(input.RegistrationNumber),
		AreasOfPractice:     areasOfPractice,
		SupportingDocuments: input.SupportingDocument,
		Status:              schema.ApplicationPending,
		CreatedAt:           now,
		UpdatedAt:           now,
	}

	if existing != nil {
		updateFields := bson.M{
			"qualification":       application.Qualification,
			"institution":         application.Institution,
			"graduationYear":      application.GraduationYear,
			"regulatoryBody":      application.RegulatoryBody,
			"registrationNumber":  application.RegistrationNumber,
			"areasOfPractice":     application.AreasOfPractice,
			"supportingDocuments": application.SupportingDocuments,
			"status":              schema.ApplicationPending,
			"reviewNote":          "",
			"rejectionReason":     "",
			"reviewedBy":          nil,
			"reviewedAt":          nil,
			"updatedAt":           now,
		}

		return service.repository.UpdateByIDWithStatuses(
			ctx,
			existing.ID,
			[]schema.DoctorApplicationStatus{
				schema.ApplicationRejected,
			},
			bson.M{"$set": updateFields},
		)
	}

	created, err := service.repository.Create(ctx, application)

	if mongo.IsDuplicateKeyError(err) {
		return nil, apperrors.Conflict(
			"You already have a doctor application.",
		)
	}

	return created, err
}

func (service *DoctorApplicationsService) FindMyApplication(
	ctx context.Context,
	userID bson.ObjectID,
) (*schema.DoctorApplication, error) {
	application, err := service.repository.FindByUserID(ctx, userID)

	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, apperrors.NotFound("Doctor application not found.")
		}

		return nil, err
	}

	return application, nil
}

func (service *DoctorApplicationsService) FindApplicationByID(
	ctx context.Context,
	applicationID bson.ObjectID,
) (*schema.DoctorApplication, error) {
	application, err := service.repository.FindByID(ctx, applicationID)

	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, apperrors.NotFound("Doctor application not found.")
		}

		return nil, err
	}

	return application, nil
}

func (service *DoctorApplicationsService) FindAllApplications(
	ctx context.Context,
	query dto.DoctorApplicationQueryDto,
) (*dto.DoctorApplicationListResponse, error) {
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

	applications, total, err := service.repository.FindAll(
		ctx, page, limit, query.Status, query.SearchParams,
	)

	if err != nil {
		return nil, err
	}

	result := make([]*schema.DoctorApplication, 0, len(applications))

	for i := range applications {
		result = append(result, &applications[i])
	}

	totalPages := int64(math.Ceil(float64(total) / float64(limit)))

	return &dto.DoctorApplicationListResponse{
		Applications: result,
		TotalCounts:  total,
		TotalPages:   totalPages,
	}, nil
}

func (service *DoctorApplicationsService) ReviewApplication(
	ctx context.Context,
	applicationID bson.ObjectID,
	reviewerID bson.ObjectID,
	input dto.ReviewDoctorApplicationDto,
) (*schema.DoctorApplication, error) {
	reviewer, err := service.usersService.FindByID(ctx, reviewerID)

	if err != nil {
		return nil, err
	}

	if reviewer.Role != userschema.AdminRole {
		return nil, apperrors.Forbidden(
			"Only platform administrators can review doctor applications",
		)
	}

	application, err := service.FindApplicationByID(ctx, applicationID)

	if err != nil {
		return nil, err
	}

	if application.Status == schema.ApplicationApproved {
		return nil, apperrors.Conflict("This doctor application has already been approved.")
	}

	if application.Status == schema.ApplicationRejected {
		return nil, apperrors.Conflict("This doctor application has already been rejected. The applicant must submit a new application.")
	}

	status := schema.DoctorApplicationStatus(input.Status)
	if status == schema.ApplicationRejected && strings.TrimSpace(input.RejectionReason) == "" {
		return nil, apperrors.BadRequest("A rejection reason is required.")
	}

	now := time.Now().UTC()

	updateFields := bson.M{
		"status":     status,
		"reviewNote": strings.TrimSpace(input.ReviewNote),
		"reviewedBy": reviewerID,
		"reviewedAt": now,
		"updatedAt":  now,
	}

	if status == schema.ApplicationRejected {
		updateFields["rejectionReason"] = strings.TrimSpace(input.RejectionReason)
	}

	allowedStatuses := []schema.DoctorApplicationStatus{
		schema.ApplicationPending, schema.ApplicationUnderReview,
	}

	if status == schema.ApplicationUnderReview {
		underReviewUpdate, err := service.repository.UpdateByIDWithStatuses(
			ctx,
			applicationID,
			allowedStatuses,
			bson.M{
				"$set": updateFields,
			},
		)

		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, apperrors.Conflict(
				"This application has already been reviewed or its status has changed.",
			)

		}
		return underReviewUpdate, err
	}

	// Rejection only updates the application.
	if status == schema.ApplicationRejected {
		updated, err := service.repository.UpdateByIDWithStatuses(
			ctx,
			applicationID,
			allowedStatuses,
			bson.M{
				"$set": updateFields,
			},
		)

		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, apperrors.Conflict(
				"This application has already been reviewed or its status has changed.",
			)
		}

		return updated, err
	}

	// Approval must update both the application and user
	// inside the same database transaction.
	if status != schema.ApplicationApproved {
		return nil, apperrors.BadRequest("Invalid application review status.")
	}

	if service.transactionManager == nil {
		return nil, apperrors.Internal(
			"Doctor application transaction service is not configured.",
		)
	}

	var approvedApplication *schema.DoctorApplication

	err = service.transactionManager.Execute(
		ctx,
		func(txCtx context.Context) error {
			// Retrieve the applicant within the transaction.
			applicant, err := service.usersService.FindByID(
				txCtx,
				application.UserID,
			)
			if err != nil {
				return err
			}

			if !applicant.IsActive {
				return apperrors.Forbidden(
					"An inactive user account cannot be approved as a doctor.",
				)
			}

			if !applicant.IsVerified {
				return apperrors.Forbidden(
					"The applicant must verify their email before approval.",
				)
			}

			if applicant.Role != userschema.PatientRole &&
				applicant.Role != userschema.DoctorRole {
				return apperrors.Conflict(
					"The applicant's account role cannot be changed to DOCTOR.",
				)
			}

			// Update application status inside the transaction.
			updated, err := service.repository.UpdateByIDWithStatuses(
				txCtx,
				applicationID,
				allowedStatuses,
				bson.M{
					"$set": updateFields,
				},
			)

			if errors.Is(err, mongo.ErrNoDocuments) {
				return apperrors.Conflict(
					"This application has already been reviewed or its status has changed.",
				)
			}

			if err != nil {
				return err
			}

			// Promote the applicant to DOCTOR.
			if applicant.Role != userschema.DoctorRole {
				_, err = service.usersService.Update(
					txCtx,
					application.UserID,
					bson.M{
						"$set": bson.M{
							"role":      userschema.DoctorRole,
							"updatedAt": now,
						},
					},
				)

				if err != nil {
					return err
				}
			}

			approvedApplication = updated

			return nil
		},
	)

	if err != nil {
		return nil, err
	}

	return approvedApplication, nil

}
