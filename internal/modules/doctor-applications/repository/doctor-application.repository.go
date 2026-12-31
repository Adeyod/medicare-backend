package repository

import (
	"context"
	"regexp"
	"strings"

	"github.com/Adeyod/medicare-backend/internal/modules/doctor-applications/schema"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type DoctorApplicationRepository struct {
	collection *mongo.Collection
}

func NewDoctorApplicationRepository(
	database *mongo.Database,
) *DoctorApplicationRepository {
	return &DoctorApplicationRepository{
		collection: database.Collection("doctor_applications"),
	}
}

func (repository *DoctorApplicationRepository) EnsureIndexes(
	ctx context.Context,
) error {
	indexes := []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "userId", Value: 1}},
			Options: options.Index().SetUnique(true).SetName("unique_doctor_application_user"),
		},
		{
			Keys:    bson.D{{Key: "status", Value: 1}},
			Options: options.Index().SetName("doctor_application_status_index"),
		},
		{
			Keys: bson.D{
				{Key: "registrationNumber", Value: 1},
				{Key: "regulatoryBody", Value: 1},
			},
			Options: options.Index().SetName("doctor_registration_lookup_index"),
		},
	}

	_, err := repository.collection.Indexes().CreateMany(ctx, indexes)

	return err
}

func (repository *DoctorApplicationRepository) Create(
	ctx context.Context,
	application *schema.DoctorApplication,
) (*schema.DoctorApplication, error) {
	result, err := repository.collection.InsertOne(ctx, application)

	if err != nil {
		return nil, err
	}

	insertedID, ok := result.InsertedID.(bson.ObjectID)

	if !ok {
		return nil, mongo.ErrNoDocuments
	}

	application.ID = insertedID
	return application, nil
}

func (repository *DoctorApplicationRepository) FindByID(
	ctx context.Context,
	applicationID bson.ObjectID,
) (*schema.DoctorApplication, error) {
	var application schema.DoctorApplication

	err := repository.collection.FindOne(
		ctx, bson.M{
			"_id": applicationID,
		},
	).Decode(&application)

	if err != nil {
		return nil, err
	}

	return &application, nil

}

func (repository *DoctorApplicationRepository) FindByUserID(
	ctx context.Context,
	userID bson.ObjectID,
) (*schema.DoctorApplication, error) {
	var application schema.DoctorApplication

	err := repository.collection.FindOne(
		ctx,
		bson.M{
			"userId": userID,
		},
	).Decode(&application)

	if err != nil {
		return nil, err
	}

	return &application, nil
}

func (repository *DoctorApplicationRepository) UpdateByID(
	ctx context.Context,
	applicationID bson.ObjectID,
	update bson.M,
) (*schema.DoctorApplication, error) {
	var application schema.DoctorApplication

	filter := bson.M{
		"_id": applicationID,
	}

	err := repository.collection.FindOneAndUpdate(
		ctx, filter, update, options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&application)

	if err != nil {
		return nil, err
	}

	return &application, nil
}

func (repository *DoctorApplicationRepository) UpdateByUserID(
	ctx context.Context,
	userID bson.ObjectID,
	update bson.M,
) (*schema.DoctorApplication, error) {
	var application schema.DoctorApplication

	filter := bson.M{
		"userId": userID,
	}

	err := repository.collection.FindOneAndUpdate(
		ctx, filter, update, options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&application)

	if err != nil {
		return nil, err
	}

	return &application, nil
}

func (repository *DoctorApplicationRepository) FindAll(
	ctx context.Context,
	page int,
	limit int,
	status string,
	searchParams string,
) ([]schema.DoctorApplication, int64, error) {
	filter := bson.M{}

	if status != "" {
		filter["status"] = status
	}

	searchParams = strings.TrimSpace(searchParams)

	if searchParams != "" {
		searchRegex := bson.M{
			"$regex":   regexp.QuoteMeta(searchParams),
			"$options": "i",
		}

		filter["$or"] = []bson.M{
			{"qualification": searchRegex},
			{"institution": searchRegex},
			{"regulatoryBody": searchRegex},
			{"registrationNumber": searchRegex},
			{"areasOfPractice": searchRegex},
		}
	}

	total, err := repository.collection.CountDocuments(ctx, filter)

	if err != nil {
		return nil, 0, err
	}

	skip := int64((page - 1) * limit)

	cursor, err := repository.collection.Find(
		ctx, filter,
		options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}}).SetSkip(skip).SetLimit(int64(limit)),
	)

	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	applications := make([]schema.DoctorApplication, 0)

	if err := cursor.All(ctx, &applications); err != nil {
		return nil, 0, err
	}

	return applications, total, nil
}

func (repository *DoctorApplicationRepository) UpdateByIDWithStatuses(
	ctx context.Context,
	applicationID bson.ObjectID,
	allowedStatuses []schema.DoctorApplicationStatus,
	update bson.M,
) (*schema.DoctorApplication, error) {
	var application schema.DoctorApplication

	filter := bson.M{
		"_id": applicationID,
		"status": bson.M{
			"$in": allowedStatuses,
		},
	}

	err := repository.collection.FindOneAndUpdate(
		ctx,
		filter,
		update,
		options.FindOneAndUpdate().
			SetReturnDocument(options.After),
	).Decode(&application)

	if err != nil {
		return nil, err
	}

	return &application, nil
}
