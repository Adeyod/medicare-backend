package repository

import (
	"context"
	"time"

	"github.com/Adeyod/medicare-backend/internal/modules/clinic-agents/schema"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type ClinicAgentRepository struct {
	collection *mongo.Collection
}

func NewClinicAgentRepository(
	database *mongo.Database,
) *ClinicAgentRepository {
	return &ClinicAgentRepository{
		collection: database.Collection("clinic_agents"),
	}
}

func (repository *ClinicAgentRepository) EnsureIndexes(
	ctx context.Context,
) error {
	indexes := []mongo.IndexModel{
		{
			Keys: bson.D{
				{Key: "clinicId", Value: 1},
				{Key: "createdAt", Value: -1},
			},
			Options: options.Index().SetName("clinic_agent_created_at_index"),
		},
		{
			Keys: bson.D{
				{Key: "clinicId", Value: 1},
				{Key: "status", Value: 1},
			},
			Options: options.Index().SetName("clinic_agents_status_index"),
		},
	}

	_, err := repository.collection.Indexes().CreateMany(ctx, indexes)

	return err
}

func (repository *ClinicAgentRepository) Create(
	ctx context.Context,
	agent *schema.ClinicAgent,
) (*schema.ClinicAgent, error) {
	result, err := repository.collection.InsertOne(ctx, agent)
	if err != nil {
		return nil, err
	}

	if id, ok := result.InsertedID.(bson.ObjectID); ok {
		agent.ID = id
	}

	return agent, nil
}

func (repository *ClinicAgentRepository) FindByID(
	ctx context.Context,
	clinicID bson.ObjectID,
	agentID bson.ObjectID,
) (*schema.ClinicAgent, error) {
	var agent schema.ClinicAgent

	filter := bson.M{
		"_id":       agentID,
		"clinicId":  clinicID,
		"deletedAt": bson.M{"$exists": false},
	}

	err := repository.collection.FindOne(
		ctx,
		filter,
	).Decode(&agent)

	if err != nil {
		return nil, err
	}

	return &agent, nil
}

func (repository *ClinicAgentRepository) FindByClinicID(
	ctx context.Context,
	clinicID bson.ObjectID,
	page int,
	limit int,
) ([]schema.ClinicAgent, int64, error) {
	filter := bson.M{
		"clinicId":  clinicID,
		"deletedAt": bson.M{"$exists": false},
	}

	total, err := repository.collection.CountDocuments(
		ctx, filter,
	)

	if err != nil {
		return nil, 0, err
	}

	findOptions := options.Find().SetSkip(int64((page - 1) * limit)).SetLimit(int64(limit)).SetSort(bson.D{
		{Key: "createdAt", Value: -1},
	})

	cursor, err := repository.collection.Find(ctx, filter, findOptions)
	if err != nil {
		return nil, 0, err
	}

	defer cursor.Close(ctx)

	agents := make([]schema.ClinicAgent, 0)

	if err := cursor.All(ctx, &agents); err != nil {
		return nil, 0, err
	}

	return agents, total, nil
}

func (repository *ClinicAgentRepository) Update(
	ctx context.Context,
	clinicID bson.ObjectID,
	agentID bson.ObjectID,
	update bson.M,
) (*schema.ClinicAgent, error) {
	var agent schema.ClinicAgent

	filter := bson.M{
		"_id":       agentID,
		"clinicId":  clinicID,
		"deletedAt": bson.M{"$exists": false},
	}

	err := repository.collection.FindOneAndUpdate(
		ctx,
		filter,
		update,
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&agent)

	if err != nil {
		return nil, err
	}

	return &agent, nil
}

func (repository *ClinicAgentRepository) SoftDelete(
	ctx context.Context,
	clinicID bson.ObjectID,
	agentID bson.ObjectID,
) error {
	now := time.Now().UTC()

	filter := bson.M{
		"_id":       agentID,
		"clinicId":  clinicID,
		"deletedAt": bson.M{"$exists": false},
	}

	update := bson.M{
		"$set": bson.M{
			"deletedAt": now,
			"status":    schema.AgentInactive,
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
