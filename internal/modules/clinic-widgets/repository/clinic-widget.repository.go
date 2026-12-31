package repository

import (
	"context"
	"time"

	"github.com/Adeyod/medicare-backend/internal/modules/clinic-widgets/schema"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type ClinicWidgetRepository struct {
	collection *mongo.Collection
}

func NewClinicWidgetRepository(database *mongo.Database) *ClinicWidgetRepository {
	return &ClinicWidgetRepository{
		collection: database.Collection("clinic_widgets"),
	}
}

func (repository *ClinicWidgetRepository) EnsureIndexes(ctx context.Context) error {
	indexes := []mongo.IndexModel{
		{
			Keys: bson.D{
				{Key: "publicId", Value: 1},
			},
			Options: options.Index().SetUnique(true),
		},
		{
			Keys: bson.D{
				{Key: "clinicId", Value: 1},
				{Key: "createdAt", Value: -1},
			},
		},
		{
			Keys: bson.D{
				{Key: "clinicId", Value: 1},
				{Key: "isActive", Value: 1},
			},
		},
		{
			Keys: bson.D{
				{Key: "agentId", Value: 1},
			},
		},
	}
	_, err := repository.collection.Indexes().CreateMany(ctx, indexes)

	return err
}

func (repository *ClinicWidgetRepository) Create(
	ctx context.Context,
	widget *schema.ClinicWidget,
) (*schema.ClinicWidget, error) {
	result, err := repository.collection.InsertOne(
		ctx,
		widget,
	)

	if err != nil {
		return nil, err
	}

	if id, ok := result.InsertedID.(bson.ObjectID); ok {
		widget.ID = id
	}

	return widget, nil
}

func (repository *ClinicWidgetRepository) FindByID(
	ctx context.Context,
	clinicID bson.ObjectID,
	widgetID bson.ObjectID,
) (*schema.ClinicWidget, error) {
	var widget schema.ClinicWidget

	filter := bson.M{
		"_id":       widgetID,
		"clinicId":  clinicID,
		"deletedAt": bson.M{"$exists": false},
	}

	err := repository.collection.FindOne(ctx, filter).Decode(&widget)

	if err != nil {
		return nil, err
	}

	return &widget, nil
}

func (repository *ClinicWidgetRepository) FindByPublicID(
	ctx context.Context,
	publicID string,
) (*schema.ClinicWidget, error) {
	var widget schema.ClinicWidget

	filter := bson.M{
		"publicId":  publicID,
		"isActive":  true,
		"deletedAt": bson.M{"$exists": false},
	}

	err := repository.collection.FindOne(ctx, filter).Decode(&widget)

	if err != nil {
		return nil, err
	}

	return &widget, nil
}

func (repository *ClinicWidgetRepository) FindByClinicID(
	ctx context.Context,
	clinicID bson.ObjectID,
	page int,
	limit int,
) ([]schema.ClinicWidget, int64, error) {
	filter := bson.M{
		"clinicId": clinicID,
		"deletedAt": bson.M{
			"$exists": false,
		},
	}

	total, err := repository.collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	skip := int64((page - 1) * limit)

	findOptions := options.Find().SetSkip(skip).SetLimit(int64(limit)).SetSort(bson.D{
		{Key: "createdAt", Value: -1},
	})

	cursor, err := repository.collection.Find(ctx, filter, findOptions)
	if err != nil {
		return nil, 0, err
	}

	defer cursor.Close(ctx)

	// var widgets []schema.ClinicWidget
	widgets := make([]schema.ClinicWidget, 0)

	if err := cursor.All(ctx, &widgets); err != nil {
		return nil, 0, err
	}

	return widgets, total, nil
}

func (repository *ClinicWidgetRepository) Update(
	ctx context.Context,
	clinicID bson.ObjectID,
	widgetID bson.ObjectID,
	updateFields bson.M,
) (*schema.ClinicWidget, error) {
	updateFields["updatedAt"] = time.Now().UTC()

	var widget schema.ClinicWidget

	filter := bson.M{
		"_id":       widgetID,
		"clinicId":  clinicID,
		"deletedAt": bson.M{"$exists": false},
	}

	update := bson.M{
		"$set": updateFields,
	}

	err := repository.collection.FindOneAndUpdate(
		ctx,
		filter,
		update,
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&widget)
	if err != nil {
		return nil, err
	}

	return &widget, nil
}

func (repository *ClinicWidgetRepository) Delete(
	ctx context.Context,
	clinicID bson.ObjectID,
	widgetID bson.ObjectID,
) error {
	now := time.Now().UTC()

	filter := bson.M{
		"_id":       widgetID,
		"clinicId":  clinicID,
		"deletedAt": bson.M{"$exists": false},
	}

	update := bson.M{
		"$set": bson.M{
			"deletedAt": now,
			"isActive":  false,
			"updatedAt": now,
		},
	}

	result, err := repository.collection.UpdateOne(
		ctx, filter, update,
	)
	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return mongo.ErrNoDocuments
	}

	return nil
}
