package repository

import (
	"context"
	"time"

	"github.com/Adeyod/medicare-backend/internal/modules/clinic-conversations/schema"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type ClinicConversationRepository struct {
	collection *mongo.Collection
}

func NewClinicConversationRepository(
	database *mongo.Database,
) *ClinicConversationRepository {
	return &ClinicConversationRepository{
		collection: database.Collection("clinic_conversations"),
	}
}

func (repository *ClinicConversationRepository) EnsureIndexes(
	ctx context.Context,
) error {
	indexes := []mongo.IndexModel{
		{
			Keys: bson.D{
				{Key: "clinicId", Value: 1},
				{Key: "createdAt", Value: -1},
			},
			Options: options.Index().SetName("clinic_conversations_created_at"),
		},
		{
			Keys: bson.D{
				{Key: "clinicId", Value: 1},
				{Key: "_id", Value: 1},
			},
			Options: options.Index().SetName("clinic_conversations_clinic_id"),
		},
	}
	_, err := repository.collection.Indexes().CreateMany(ctx, indexes)
	return err
}

func (repository *ClinicConversationRepository) Create(
	ctx context.Context,
	conversation *schema.ClinicConversation,
) (*schema.ClinicConversation, error) {
	result, err := repository.collection.InsertOne(ctx, conversation)
	if err != nil {
		return nil, err
	}

	if id, ok := result.InsertedID.(bson.ObjectID); ok {
		conversation.ID = id
	}

	return conversation, nil
}

func (repository *ClinicConversationRepository) FindByID(
	ctx context.Context,
	clinicID bson.ObjectID,
	conversationID bson.ObjectID,
) (*schema.ClinicConversation, error) {
	var conversation schema.ClinicConversation

	err := repository.collection.FindOne(ctx,
		bson.M{
			"_id":      conversationID,
			"clinicId": clinicID,
		},
	).Decode(&conversation)

	if err != nil {
		return nil, err
	}

	return &conversation, nil
}

func (repository *ClinicConversationRepository) UpdateLastMessageAt(
	ctx context.Context,
	conversationID bson.ObjectID,
	now time.Time,
) error {

	filter := bson.M{"_id": conversationID}

	update := bson.M{
		"$set": bson.M{
			"lastMessageAt": now,
			"updatedAt":     now,
		},
	}
	_, err := repository.collection.UpdateOne(
		ctx,
		filter,
		update,
	)

	return err
}

func (repository *ClinicConversationRepository) UpdateConversationState(
	ctx context.Context, conversationID bson.ObjectID, assessment *schema.ConversationServiceAssessment, progress schema.BookingProgress, now time.Time,
) error {
	update := bson.M{
		"$set": bson.M{
			"serviceAssessment": assessment,
			"bookingProgress":   progress,
			"updatedAt":         now,
		},
	}

	_, err := repository.collection.UpdateOne(ctx, bson.M{"_id": conversationID}, update)

	return err
}

func (repository *ClinicConversationRepository) UpdateBookingDraft(
	ctx context.Context,
	conversationID bson.ObjectID,
	draft *schema.BookingDraft,
	progress schema.BookingProgress,
	now time.Time,
) error {
	if draft != nil {
		draft.UpdatedAt = now
	}

	update := bson.M{
		"$set": bson.M{
			"bookingDraft":    draft,
			"bookingProgress": progress,
			"updatedAt":       now,
		},
	}

	_, err := repository.collection.UpdateOne(
		ctx, bson.M{"_id": conversationID}, update,
	)

	return err
}
