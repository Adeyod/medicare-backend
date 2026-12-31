package repository

import (
	"context"
	"time"

	"github.com/Adeyod/medicare-backend/internal/modules/clinic-patients/schema"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type ClinicPatientRepository struct {
	collection *mongo.Collection
}

func NewClinicPatientRepository(
	database *mongo.Database,
) *ClinicPatientRepository {
	return &ClinicPatientRepository{
		collection: database.Collection("clinic_patients"),
	}
}

func (repository *ClinicPatientRepository) EnsureIndexes(
	ctx context.Context,
) error {
	indexes := []mongo.IndexModel{
		{
			Keys: bson.D{
				{Key: "clinicId", Value: 1},
				{Key: "userId", Value: 1},
			},
			Options: options.Index().SetUnique(true).SetName("unique_registered_patient_per_clinic").SetPartialFilterExpression(
				bson.D{
					{Key: "userId", Value: bson.D{
						{Key: "$type", Value: "objectId"},
					}},
				},
			),
		},
		{
			Keys: bson.D{
				{Key: "clinicId", Value: 1},
				{Key: "status", Value: 1},
			},
			Options: options.Index().SetName("clinic_patient_status_index"),
		},
		{
			Keys: bson.D{
				{Key: "clinicId", Value: 1},
				{Key: "createdAt", Value: -1},
			},
			Options: options.Index().SetName("clinic_patient_created_at_index"),
		},
		{
			Keys: bson.D{
				{Key: "userId", Value: 1},
				{Key: "status", Value: 1},
			},
			Options: options.Index().SetName("clinic_patient_user_status_index"),
		},
	}

	_, err := repository.collection.Indexes().CreateMany(ctx, indexes)

	return err
}

func (repository *ClinicPatientRepository) Create(
	ctx context.Context,
	patient *schema.ClinicPatient,
) (*schema.ClinicPatient, error) {
	result, err := repository.collection.InsertOne(ctx, patient)

	if err != nil {
		return nil, err
	}

	if id, ok := result.InsertedID.(bson.ObjectID); ok {
		patient.ID = id
	}

	return patient, nil
}

func (repository *ClinicPatientRepository) FindByClinicAndUser(
	ctx context.Context,
	clinicID bson.ObjectID,
	userID bson.ObjectID,
) (*schema.ClinicPatient, error) {
	var patient schema.ClinicPatient

	err := repository.collection.FindOne(ctx, bson.M{
		"clinicId": clinicID,
		"userId":   userID,
	}).Decode(&patient)

	if err != nil {
		return nil, err
	}

	return &patient, nil
}

func (repository *ClinicPatientRepository) FindByID(
	ctx context.Context,
	clinicID bson.ObjectID,
	clinicPatientID bson.ObjectID,
) (*schema.ClinicPatient, error) {
	var patient schema.ClinicPatient

	err := repository.collection.FindOne(
		ctx,
		bson.M{
			"_id":      clinicPatientID,
			"clinicId": clinicID,
		},
	).Decode(&patient)

	if err != nil {
		return nil, err
	}

	return &patient, nil
}

func (repository *ClinicPatientRepository) FindByClinicID(
	ctx context.Context,
	clinicID bson.ObjectID,
	page int,
	limit int,
	userID *bson.ObjectID,
) ([]schema.ClinicPatient, int64, error) {
	filter := bson.M{
		"clinicId": clinicID,
	}

	if userID != nil {
		filter["userId"] = userID
	}
	total, err := repository.collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	skip := int64((page - 1) * limit)

	findOptions := options.Find().SetSkip(skip).SetLimit(int64(limit)).SetSort(
		bson.D{
			{Key: "createdAt", Value: -1},
		},
	)

	cursor, err := repository.collection.Find(ctx, filter, findOptions)

	if err != nil {
		return nil, 0, err
	}

	defer cursor.Close(ctx)

	patients := make([]schema.ClinicPatient, 0)

	if err := cursor.All(ctx, &patients); err != nil {
		return nil, 0, err
	}

	if patients == nil {
		patients = []schema.ClinicPatient{}
	}

	return patients, total, nil
}

func (repository *ClinicPatientRepository) UpdateStatus(
	ctx context.Context,
	clinicID bson.ObjectID,
	clinicPatientID bson.ObjectID,
	status schema.ClinicPatientStatus,
) (*schema.ClinicPatient, error) {
	var patient schema.ClinicPatient

	update := bson.M{
		"$set": bson.M{
			"status":    status,
			"updatedAt": time.Now().UTC(),
		},
	}

	findOptions := options.FindOneAndUpdate().SetReturnDocument(options.After)

	err := repository.collection.FindOneAndUpdate(
		ctx, bson.M{
			"_id":      clinicPatientID,
			"clinicId": clinicID,
		},
		update,
		findOptions,
	).Decode(&patient)

	if err != nil {
		return nil, err
	}

	return &patient, nil
}
