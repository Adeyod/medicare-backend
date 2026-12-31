package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Adeyod/medicare-backend/internal/modules/knowledge-base/schema"
)

type KnowledgeBaseRepository struct {
	Sources *mongo.Collection
	Chunks  *mongo.Collection
}

func NewKnowledgeBaseRepository(
	database *mongo.Database,
) *KnowledgeBaseRepository {
	return &KnowledgeBaseRepository{
		Sources: database.Collection("knowledge_sources"),
		Chunks:  database.Collection("knowledge_chunks"),
	}
}

func (repository *KnowledgeBaseRepository) EnsureIndexes(
	ctx context.Context,
) error {

	sourceIndexes := []mongo.IndexModel{
		{
			Keys: bson.D{
				{Key: "clinicId", Value: 1},
				{Key: "createdAt", Value: -1},
			},
		},
		{
			Keys: bson.D{
				{Key: "clinicId", Value: 1},
				{Key: "status", Value: 1},
			},
		},
	}

	_, err := repository.Sources.Indexes().CreateMany(ctx, sourceIndexes)
	if err != nil {
		return fmt.Errorf("create knowledge source indexes: %w", err)
	}

	chunkIndexes := []mongo.IndexModel{
		{
			Keys: bson.D{
				{Key: "clinicId", Value: 1},
				{Key: "sourceId", Value: 1},
				{Key: "chunkIndex", Value: 1},
			},
			Options: options.Index().SetUnique(true),
		},
		{
			Keys: bson.D{
				{Key: "clinicId", Value: 1},
				{Key: "sourceId", Value: 1},
			},
		},
	}

	_, err = repository.Chunks.Indexes().CreateMany(ctx, chunkIndexes)
	if err != nil {
		return fmt.Errorf("create knowledge chunk indexes: %w", err)
	}

	return nil
}

func (repository *KnowledgeBaseRepository) CreateSource(
	ctx context.Context,
	source *schema.KnowledgeSource,
) error {

	_, err := repository.Sources.InsertOne(ctx, source)
	return err
}

func (repository *KnowledgeBaseRepository) UpdateSource(
	ctx context.Context,
	sourceID bson.ObjectID,
	clinicID bson.ObjectID,
	title string,
	description string,
	category string,
	content string,
) error {
	result, err := repository.Sources.UpdateOne(
		ctx,
		bson.M{
			"_id":      sourceID,
			"clinicId": clinicID,
		},
		bson.M{
			"$set": bson.M{
				"title":       title,
				"description": description,
				"category":    category,
				"content":     content,
				"status":      schema.KnowledgeSourceProcessing,
				"chunkCount":  0,
				"error":       "",
				"updatedAt":   time.Now().UTC(),
			},
		},
	)

	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return errors.New("knowledge source not found.")
	}

	return nil
}

func (repository *KnowledgeBaseRepository) UpdateSourceStatus(
	ctx context.Context,
	sourceID bson.ObjectID,
	clinicID bson.ObjectID,
	status schema.KnowledgeSourceStatus,
	chunkCount int,
	message string,
) error {

	filter := bson.M{
		"_id":      sourceID,
		"clinicId": clinicID,
	}

	update := bson.M{
		"$set": bson.M{
			"status":     status,
			"chunkCount": chunkCount,
			"error":      message,
			"updatedAt":  time.Now().UTC(),
		},
	}

	result, err := repository.Sources.UpdateOne(
		ctx,
		filter,
		update,
	)

	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return errors.New("knowledge source not found")
	}

	return nil
}

func (repository *KnowledgeBaseRepository) FindSource(
	ctx context.Context,
	sourceID bson.ObjectID,
	clinicID bson.ObjectID,
) (*schema.KnowledgeSource, error) {

	var source schema.KnowledgeSource

	filter := bson.M{
		"_id":      sourceID,
		"clinicId": clinicID,
	}

	err := repository.Sources.FindOne(ctx, filter).Decode(&source)

	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return &source, nil
}

func (repository *KnowledgeBaseRepository) ListSources(
	ctx context.Context,
	clinicID bson.ObjectID,
	skip int64,
	limit int64,
) ([]schema.KnowledgeSource, int64, error) {

	filter := bson.M{"clinicId": clinicID}

	total, err := repository.Sources.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	opts := options.Find().
		SetSort(bson.D{{Key: "createdAt", Value: -1}}).
		SetSkip(skip).
		SetLimit(limit)

	cursor, err := repository.Sources.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var sources []schema.KnowledgeSource

	if err := cursor.All(ctx, &sources); err != nil {
		return nil, 0, err
	}

	return sources, total, nil
}

func (repository *KnowledgeBaseRepository) InsertChunks(
	ctx context.Context,
	chunks []schema.KnowledgeChunk,
) error {

	if len(chunks) == 0 {
		return nil
	}

	documents := make([]any, len(chunks))

	for i := range chunks {
		documents[i] = chunks[i]
	}

	_, err := repository.Chunks.InsertMany(ctx, documents)
	return err
}

func (repository *KnowledgeBaseRepository) DeleteChunksBySource(
	ctx context.Context,
	sourceID bson.ObjectID,
	clinicID bson.ObjectID,
) error {

	filter := bson.M{
		"sourceId": sourceID,
		"clinicId": clinicID,
	}

	_, err := repository.Chunks.DeleteMany(ctx, filter)

	return err
}

func (repository *KnowledgeBaseRepository) DeleteSource(
	ctx context.Context,
	sourceID bson.ObjectID,
	clinicID bson.ObjectID,
) error {

	filter := bson.M{
		"_id":      sourceID,
		"clinicId": clinicID,
	}

	_, err := repository.Sources.DeleteOne(ctx, filter)

	return err
}

func (repository *KnowledgeBaseRepository) SearchSimilarChunks(
	ctx context.Context,
	clinicID bson.ObjectID,
	embedding []float64,
	limit int,
) ([]schema.RetrievedKnowledgeChunk, error) {

	if len(embedding) == 0 {
		return nil, errors.New("query embedding is empty")
	}

	if limit < 1 || limit > 20 {
		limit = 5
	}

	pipeline := mongo.Pipeline{
		bson.D{
			{
				Key: "$vectorSearch",
				Value: bson.D{
					{Key: "index", Value: "knowledge_chunks_vector_index"},
					{Key: "path", Value: "embedding"},
					{Key: "queryVector", Value: embedding},
					{Key: "numCandidates", Value: limit * 20},
					{Key: "limit", Value: limit},
					{
						Key: "filter",
						Value: bson.D{
							{Key: "clinicId", Value: clinicID},
						},
					},
				},
			},
		},
		bson.D{
			{
				Key: "$addFields",
				Value: bson.D{
					{
						Key: "score",
						Value: bson.D{
							{Key: "$meta", Value: "vectorSearchScore"},
						},
					},
				},
			},
		},
	}

	cursor, err := repository.Chunks.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []schema.RetrievedKnowledgeChunk

	if err := cursor.All(ctx, &results); err != nil {
		return nil, err
	}

	return results, nil
}
