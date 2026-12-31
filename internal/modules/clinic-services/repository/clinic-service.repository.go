package repository

import (
	"context"
	"time"

	"github.com/Adeyod/medicare-backend/internal/modules/clinic-services/schema"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type ClinicServiceRepository struct {
	collection *mongo.Collection
}

func NewClinicServiceRepository(
	database *mongo.Database,
) *ClinicServiceRepository {
	return &ClinicServiceRepository{
		collection: database.Collection("clinic_services"),
	}
}

func (repository *ClinicServiceRepository) EnsureIndexes(
	ctx context.Context,
) error {
	indexes := []mongo.IndexModel{
		{
			Keys: bson.D{
				{Key: "clinicId", Value: 1},
				{Key: "createdAt", Value: -1},
			},
			Options: options.Index().SetName("clinic_services_created_at_index"),
		},
		{
			Keys: bson.D{
				{Key: "clinicId", Value: 1},
				{Key: "isActive", Value: 1},
				{Key: "deletedAt", Value: 1},
			},
			Options: options.Index().SetName("clinic_services_active_index"),
		},
		{
			Keys: bson.D{
				{Key: "clinicId", Value: 1},
				{Key: "name", Value: 1},
			},
			Options: options.Index().SetName("clinic_services_name_index"),
		},
	}

	_, err := repository.collection.Indexes().CreateMany(ctx, indexes)

	return err
}

func (repository *ClinicServiceRepository) Create(
	ctx context.Context,
	service *schema.ClinicService,
) (*schema.ClinicService, error) {
	result, err := repository.collection.InsertOne(ctx, service)
	if err != nil {
		return nil, err
	}

	if id, ok := result.InsertedID.(bson.ObjectID); ok {
		service.ID = id
	}
	return service, nil
}

func (repository *ClinicServiceRepository) FindActiveByID(
	ctx context.Context,
	clinicID bson.ObjectID,
	serviceID bson.ObjectID,
) (*schema.ClinicService, error) {
	var service schema.ClinicService

	filter := bson.M{
		"_id":       serviceID,
		"clinicId":  clinicID,
		"isActive":  true,
		"deletedAt": bson.M{"$exists": false},
	}

	err := repository.collection.FindOne(ctx, filter).Decode(&service)
	if err != nil {
		return nil, err
	}

	return &service, nil
}
func (repository *ClinicServiceRepository) FindByID(
	ctx context.Context,
	clinicID bson.ObjectID,
	serviceID bson.ObjectID,
) (*schema.ClinicService, error) {
	var service schema.ClinicService

	filter := bson.M{
		"_id":       serviceID,
		"clinicId":  clinicID,
		"deletedAt": bson.M{"$exists": false},
	}

	err := repository.collection.FindOne(ctx, filter).Decode(&service)
	if err != nil {
		return nil, err
	}

	return &service, nil
}

func (repository *ClinicServiceRepository) FindByClinicID(
	ctx context.Context,
	clinicID bson.ObjectID,
	page int,
	limit int,
) ([]schema.ClinicService, int64, error) {
	filter := bson.M{
		"clinicId":  clinicID,
		"deletedAt": bson.M{"$exists": false},
	}

	total, err := repository.collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	skip := int64((page - 1) * limit)

	findOptions := options.Find().SetSkip(skip).SetLimit(int64(limit)).SetSort(bson.D{{Key: "createdAt", Value: -1}})

	cursor, err := repository.collection.Find(ctx, filter, findOptions)
	if err != nil {
		return nil, 0, err
	}

	defer cursor.Close(ctx)

	services := make([]schema.ClinicService, 0)

	if err := cursor.All(ctx, &services); err != nil {
		return nil, 0, err
	}

	return services, total, nil
}

func (repository *ClinicServiceRepository) FindActiveByClinicID(
	ctx context.Context, clinicID bson.ObjectID,
) ([]schema.ClinicService, error) {
	filter := bson.M{
		"clinicId":  clinicID,
		"isActive":  true,
		"deletedAt": bson.M{"$exists": false},
	}

	sortOption := bson.D{{Key: "name", Value: 1}}

	findOptions := options.Find().SetSort(sortOption)

	cursor, err := repository.collection.Find(ctx, filter, findOptions)
	if err != nil {
		return nil, err
	}

	defer cursor.Close(ctx)

	services := make([]schema.ClinicService, 0)

	if err := cursor.All(ctx, &services); err != nil {
		return nil, err
	}

	return services, nil
}

func (repository *ClinicServiceRepository) Update(
	ctx context.Context,
	clinicID bson.ObjectID,
	serviceID bson.ObjectID,
	update bson.M,
) (*schema.ClinicService, error) {
	var service schema.ClinicService

	filter := bson.M{
		"_id":       serviceID,
		"clinicId":  clinicID,
		"deletedAt": bson.M{"$exists": false},
	}
	err := repository.collection.FindOneAndUpdate(ctx, filter, update, options.FindOneAndUpdate().SetReturnDocument(options.After)).Decode(&service)
	if err != nil {
		return nil, err
	}

	return &service, nil
}

func (repository *ClinicServiceRepository) SoftDelete(
	ctx context.Context,
	clinicID bson.ObjectID,
	serviceID bson.ObjectID,
) error {
	now := time.Now().UTC()

	filter := bson.M{
		"_id":       serviceID,
		"clinicId":  clinicID,
		"deletedAt": bson.M{"$exists": false},
	}

	update := bson.M{
		"$set": bson.M{
			"deletedAt": now,
			"updatedAt": now,
			"isActive":  false,
		},
	}

	result, err := repository.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return mongo.ErrNoDocuments
	}

	return nil
}
