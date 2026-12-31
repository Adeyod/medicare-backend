package repository

import (
	"context"
	"regexp"
	"strings"

	"github.com/Adeyod/medicare-backend/internal/modules/users/schema"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type UsersRepository struct {
	collection *mongo.Collection
}

func NewUsersRepository(database *mongo.Database) *UsersRepository {
	return &UsersRepository{
		collection: database.Collection("users"),
	}
}

func (repository *UsersRepository) EnsureIndexes(ctx context.Context) error {
	_, err := repository.collection.Indexes().CreateOne(
		ctx,
		mongo.IndexModel{
			Keys: bson.D{
				{Key: "email", Value: 1},
			},
			Options: options.Index().SetUnique(true).SetName("unique_email_index"),
		},
	)

	return err
}

func (repository *UsersRepository) CreateUser(ctx context.Context, user *schema.User) (*schema.User, error) {
	result, err := repository.collection.InsertOne(ctx, user)

	if err != nil {
		return nil, err
	}

	if oid, ok := result.InsertedID.(bson.ObjectID); ok {
		user.ID = oid
	}

	return user, nil

}

func (repository *UsersRepository) FindByEmail(ctx context.Context, email string) (*schema.User, error) {
	var user schema.User

	err := repository.collection.FindOne(ctx, bson.M{
		"email": email,
	}).Decode(&user)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (repository *UsersRepository) FindByID(
	ctx context.Context,
	userID bson.ObjectID,
) (*schema.User, error) {
	var user schema.User

	err := repository.collection.FindOne(
		ctx, bson.M{
			"_id": userID,
		},
	).Decode(&user)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (repository *UsersRepository) Update(
	ctx context.Context,
	userID bson.ObjectID,
	update bson.M,
) (*schema.User, error) {
	var user schema.User

	err := repository.collection.FindOneAndUpdate(
		ctx,
		bson.M{
			"_id": userID,
		},
		update,
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&user)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (repository *UsersRepository) FindByIDs(
	ctx context.Context,
	userIDs []bson.ObjectID,
) ([]schema.User, error) {
	if len(userIDs) == 0 {
		return []schema.User{}, nil
	}

	cursor, err := repository.collection.Find(
		ctx,
		bson.M{
			"_id": bson.M{
				"$in": userIDs,
			},
		},
		options.Find().SetProjection(
			bson.M{
				"password": 0,
			},
		),
	)

	if err != nil {
		return nil, err
	}

	defer cursor.Close(ctx)
	users := make([]schema.User, 0)

	if err := cursor.All(ctx, &users); err != nil {
		return nil, err
	}

	return users, nil
}

func (repository *UsersRepository) SearchActiveUsers(
	ctx context.Context, search string, excludedUserIDs []bson.ObjectID, page int64, limit int64,
) ([]schema.User, int64, error) {
	if page < 1 {
		page = 1
	}

	if limit < 1 {
		limit = 10
	}

	if limit > 100 {
		limit = 100
	}

	filter := bson.M{
		"isActive": true,
	}

	if search = strings.TrimSpace(search); search != "" {
		pattern := regexp.QuoteMeta(search)

		filter["$or"] = bson.A{
			bson.M{"firstName": bson.M{"$regex": pattern, "$options": "i"}},
			bson.M{"lastName": bson.M{"$regex": pattern, "$options": "i"}},
			bson.M{"email": bson.M{"$regex": pattern, "$options": "i"}},
			bson.M{"phone": bson.M{"$regex": pattern, "$options": "i"}},
		}
	}

	if len(excludedUserIDs) > 0 {
		filter["_id"] = bson.M{
			"$nin": excludedUserIDs,
		}
	}

	totalCount, err := repository.collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	findOption := options.Find().
		SetProjection(bson.M{"password": 0}).
		SetSkip((page - 1) * limit).
		SetLimit(limit).
		SetSort(bson.D{
			{Key: "firstName", Value: 1},
			{Key: "lastName", Value: 1},
		})

	cursor, err := repository.collection.Find(ctx, filter, findOption)
	if err != nil {
		return nil, 0, err
	}

	defer cursor.Close(ctx)

	users := make([]schema.User, 0)

	if err := cursor.All(ctx, &users); err != nil {
		return nil, 0, err
	}

	return users, totalCount, nil
}
