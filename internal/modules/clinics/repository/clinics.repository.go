package repository

import (
	"context"
	"errors"
	"regexp"
	"time"

	"github.com/Adeyod/medicare-backend/internal/modules/clinics/schema"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type ClinicRepository struct {
	collection *mongo.Collection
}

func NewClinicRepository(database *mongo.Database) *ClinicRepository {
	return &ClinicRepository{
		collection: database.Collection("clinics"),
	}
}

func (repository *ClinicRepository) EnsureIndexes(ctx context.Context) error {
	models := []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "slug", Value: 1}},
			Options: options.Index().SetUnique(true).SetName("unique_clinic_slug"),
		},
		{
			Keys:    bson.D{{Key: "ownerId", Value: 1}},
			Options: options.Index().SetName("clinic_owner_index"),
		},
		{
			Keys:    bson.D{{Key: "status", Value: 1}},
			Options: options.Index().SetName("clinic_status_index"),
		},
		{
			Keys: bson.D{
				{Key: "deletedAt", Value: 1},
			},
			Options: options.Index().SetName("clinic_deleted_at_index"),
		},
	}

	_, err := repository.collection.Indexes().CreateMany(ctx, models)

	return err
}

func (repository *ClinicRepository) Create(
	ctx context.Context,
	clinic *schema.Clinic,
) (*schema.Clinic, error) {
	result, err := repository.collection.InsertOne(
		ctx, clinic,
	)

	if err != nil {
		return nil, err
	}

	id, ok := result.InsertedID.(bson.ObjectID)

	if !ok {
		return nil, errors.New("failed to retrieve clinic ID")
	}

	clinic.ID = id

	return clinic, nil
}

func (repository *ClinicRepository) FindByID(
	ctx context.Context,
	clinicID bson.ObjectID,
) (*schema.Clinic, error) {
	var clinic schema.Clinic

	filter := bson.M{
		"_id":       clinicID,
		"deletedAt": nil,
	}

	err := repository.collection.FindOne(
		ctx,
		filter,
	).Decode(&clinic)

	if err != nil {
		return nil, err
	}

	return &clinic, nil
}

func (repository *ClinicRepository) FindBySlug(
	ctx context.Context,
	slug string,
) (*schema.Clinic, error) {
	var clinic schema.Clinic

	filter := bson.M{
		"slug":      slug,
		"deletedAt": nil,
		"status":    schema.ClinicActive,
	}

	err := repository.collection.FindOne(
		ctx,
		filter,
	).Decode(&clinic)

	if err != nil {
		return nil, err
	}

	return &clinic, nil
}

func (repository *ClinicRepository) FindByOwnerID(
	ctx context.Context,
	ownerID bson.ObjectID,
	page int,
	limit int,
	searchParams string,
) ([]schema.Clinic, int64, error) {
	filter := bson.M{
		"ownerId":   ownerID,
		"deletedAt": nil,
	}

	if searchParams != "" {
		search := regexp.QuoteMeta(searchParams)

		filter["$or"] = []bson.M{
			{
				"name": bson.M{
					"$regex":   search,
					"$options": "i",
				},
			},
			{
				"slug": bson.M{
					"$regex":   search,
					"$options": "i",
				},
			},
		}
	}

	total, err := repository.collection.CountDocuments(ctx, filter)

	if err != nil {
		return nil, 0, err
	}

	skip := int64((page - 1) * limit)

	findOptions := options.Find().SetSort(
		bson.D{
			{Key: "createdAt", Value: -1},
		},
	).SetSkip(skip).SetLimit(int64(limit))

	cursor, err := repository.collection.Find(
		ctx,
		filter,
		findOptions,
	)

	if err != nil {
		return nil, 0, err
	}

	defer cursor.Close(ctx)

	clinics := make([]schema.Clinic, 0)

	if err := cursor.All(ctx, &clinics); err != nil {
		return nil, 0, err
	}

	return clinics, total, nil
}

func (repository *ClinicRepository) Update(
	ctx context.Context,
	clinicID bson.ObjectID,
	update bson.M,
) (*schema.Clinic, error) {
	var clinic schema.Clinic

	filter := bson.M{
		"_id":       clinicID,
		"deletedAt": nil,
	}
	err := repository.collection.FindOneAndUpdate(
		ctx,
		filter,
		update,
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&clinic)

	if err != nil {
		return nil, err
	}

	return &clinic, nil
}

func (repository *ClinicRepository) SoftDelete(
	ctx context.Context,
	clinicID bson.ObjectID,
) error {
	now := time.Now().UTC()

	filter := bson.M{
		"_id":       clinicID,
		"deletedAt": nil,
	}

	update := bson.M{
		"$set": bson.M{
			"deletedAt": now,
			"updatedAt": now,
			"status":    schema.ClinicInactive,
		},
	}

	result, err := repository.collection.UpdateOne(
		ctx,
		filter, update,
	)

	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return mongo.ErrNoDocuments
	}

	return nil
}

func (repository *ClinicRepository) SlugExists(
	ctx context.Context,
	slug string,
) (bool, error) {
	err := repository.collection.FindOne(
		ctx,
		bson.M{
			"slug": slug,
		},
	).Err()

	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return false, nil
		}

		return false, err
	}

	return true, nil
}

func (repository *ClinicRepository) FIndAllByOwnerID(
	ctx context.Context, ownerID bson.ObjectID,
) ([]schema.Clinic, error) {
	filter := bson.M{
		"ownerId":   ownerID,
		"deletedAt": nil,
	}

	findOptions := options.Find().SetSort(
		bson.D{{Key: "createdAt", Value: -1}},
	)

	cursor, err := repository.collection.Find(ctx, filter, findOptions)
	if err != nil {
		return nil, err
	}

	defer cursor.Close(ctx)

	clinics := make([]schema.Clinic, 0)

	if err := cursor.All(ctx, &clinics); err != nil {
		return nil, err
	}

	return clinics, nil
}

func (repository *ClinicRepository) FindByIDs(
	ctx context.Context, clinicIDs []bson.ObjectID,
) ([]schema.Clinic, error) {
	if len(clinicIDs) == 0 {
		return []schema.Clinic{}, nil
	}

	filter := bson.M{
		"_id": bson.M{
			"$in": clinicIDs,
		},
		"deletedAt": nil,
	}

	findOptions := options.Find().SetSort(
		bson.D{{Key: "createdAt", Value: -1}},
	)

	cursor, err := repository.collection.Find(ctx, filter, findOptions)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	clinics := make([]schema.Clinic, 0)

	if err := cursor.All(ctx, &clinics); err != nil {
		return nil, err
	}

	return clinics, nil
}
