package repository

import (
	"context"

	"github.com/Adeyod/medicare-backend/internal/modules/clinic-conversations/schema"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type ClinicMessageRepository struct {
	collection *mongo.Collection
}

func NewClinicMessageRepository(
	database *mongo.Database,
) *ClinicMessageRepository {
	return &ClinicMessageRepository{
		collection: database.Collection("clinic_messages"),
	}
}

func (repository *ClinicMessageRepository) EnsureIndexes(
	ctx context.Context,
) error {
	indexes := []mongo.IndexModel{
		{
			Keys: bson.D{
				{Key: "conversationId", Value: 1},
				{Key: "createdAt", Value: 1},
			},
			Options: options.Index().SetName("clinic_messages_conversation_created"),
		},
		{
			Keys: bson.D{
				{Key: "clinicId", Value: 1},
				{Key: "conversationId", Value: 1},
			},
			Options: options.Index().SetName("clinic_messages_clinic_conversation"),
		},
	}

	_, err := repository.collection.Indexes().CreateMany(ctx, indexes)
	return err
}

func (repository *ClinicMessageRepository) Create(
	ctx context.Context,
	message *schema.ClinicMessage,
) (*schema.ClinicMessage, error) {
	result, err := repository.collection.InsertOne(ctx, message)
	if err != nil {
		return nil, err
	}

	if id, ok := result.InsertedID.(bson.ObjectID); ok {
		message.ID = id
	}

	return message, nil
}

func (repository *ClinicMessageRepository) FindRecentByConversationID(
	ctx context.Context,
	clinicID bson.ObjectID,
	conversationID bson.ObjectID,
	limit int64,
) ([]schema.ClinicMessage, error) {
	filter := bson.M{
		"clinicId":       clinicID,
		"conversationId": conversationID,
	}

	findOptions := options.Find().SetSort(
		bson.D{{Key: "createdAt", Value: -1}},
	).SetLimit(limit)

	cursor, err := repository.collection.Find(ctx, filter, findOptions)
	if err != nil {
		return nil, err
	}

	defer cursor.Close(ctx)

	messages := make([]schema.ClinicMessage, 0)

	if err := cursor.All(ctx, &messages); err != nil {
		return nil, err
	}

	// The query returns newest first. Reverse it for AI context.
	for left, right := 0, len(messages)-1; left < right; left, right = left+1, right-1 {
		messages[left], messages[right] = messages[right], messages[left]
	}

	return messages, nil
}
