package repository

import (
	"context"

	"github.com/Adeyod/medicare-backend/internal/modules/patients/schema"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type PatientProfileRepository struct {
	collection *mongo.Collection
}

func NewPatientProfileRepository(
	database *mongo.Database,
) *PatientProfileRepository {
	return &PatientProfileRepository{
		collection: database.Collection("patient_profiles"),
	}
}

func (repository *PatientProfileRepository) EnsureIndexes(
	ctx context.Context,
) error {

	index := mongo.IndexModel{
		Keys: bson.D{
			{Key: "userId", Value: 1},
		},
		Options: options.Index().
			SetUnique(true).
			SetName("unique_patient_user_index"),
	}

	_, err := repository.collection.Indexes().CreateOne(
		ctx, index,
	)

	return err
}

func (repository *PatientProfileRepository) Create(
	ctx context.Context,
	profile *schema.PatientProfile,
) (*schema.PatientProfile, error) {
	result, err := repository.collection.InsertOne(
		ctx, profile,
	)

	if err != nil {
		return nil, err
	}

	if id, ok := result.InsertedID.(bson.ObjectID); ok {
		profile.ID = id
	}

	return profile, nil
}

func (repository *PatientProfileRepository) FindByUserID(
	ctx context.Context,
	userID bson.ObjectID,
) (*schema.PatientProfile, error) {
	var profile schema.PatientProfile

	if err := repository.collection.FindOne(
		ctx, bson.M{
			"userId": userID,
		},
	).Decode(&profile); err != nil {
		return nil, err
	}

	return &profile, nil
}

func (repository *PatientProfileRepository) Update(
	ctx context.Context,
	userID bson.ObjectID,
	update bson.M,
) (*schema.PatientProfile, error) {
	var profile schema.PatientProfile

	filter := bson.M{
		"userId": userID,
	}

	if err := repository.collection.FindOneAndUpdate(
		ctx, filter, update, options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&profile); err != nil {
		return nil, err
	}

	return &profile, nil
}
