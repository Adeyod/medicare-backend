package repository

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/Adeyod/medicare-backend/internal/modules/clinic-memberships/schema"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type ClinicMembershipRepository struct {
	collection *mongo.Collection
}

func NewClinicMembershipRepository(
	database *mongo.Database,
) *ClinicMembershipRepository {
	return &ClinicMembershipRepository{
		collection: database.Collection("clinic_memberships"),
	}
}

func (repository *ClinicMembershipRepository) EnsureIndexes(ctx context.Context) error {
	indexes := []mongo.IndexModel{
		{
			Keys: bson.D{
				{Key: "clinicId", Value: 1},
				{Key: "userId", Value: 1},
			},
			Options: options.Index().SetUnique(true).SetName("unique_clinic_membership"),
		},
		{
			Keys: bson.D{
				{Key: "clinicId", Value: 1},
				{Key: "status", Value: 1},
			},
			Options: options.Index().SetName("clinic_membership_status_index"),
		},
		{
			Keys: bson.D{
				{Key: "userId", Value: 1},
				{Key: "status", Value: 1},
			},
			Options: options.Index().SetName("user_membership_status_index"),
		},
	}

	_, err := repository.collection.Indexes().CreateMany(ctx, indexes)

	return err
}

func (repository *ClinicMembershipRepository) Create(
	ctx context.Context,
	membership *schema.ClinicMembership,
) (*schema.ClinicMembership, error) {
	result, err := repository.collection.InsertOne(
		ctx, membership,
	)

	if err != nil {
		return nil, err
	}

	insertedID, ok := result.InsertedID.(bson.ObjectID)

	if !ok {
		return nil, errors.New("failed to retrieve clinic membership ID.")
	}

	membership.ID = insertedID
	return membership, nil
}

func (repository *ClinicMembershipRepository) FindByID(
	ctx context.Context,
	membershipID bson.ObjectID,
) (*schema.ClinicMembership, error) {
	var membership schema.ClinicMembership

	err := repository.collection.FindOne(
		ctx,
		bson.M{
			"_id": membershipID,
		},
	).Decode(&membership)

	if err != nil {
		return nil, err
	}

	return &membership, nil
}

func (repository *ClinicMembershipRepository) FindByClinicAndUser(
	ctx context.Context,
	clinicID bson.ObjectID,
	userID bson.ObjectID,
) (*schema.ClinicMembership, error) {
	var membership schema.ClinicMembership

	err := repository.collection.FindOne(
		ctx,
		bson.M{
			"clinicId": clinicID,
			"userId":   userID,
		},
	).Decode(&membership)

	if err != nil {
		return nil, err
	}

	return &membership, nil
}

func (repository *ClinicMembershipRepository) FindActiveByClinicAndUser(
	ctx context.Context,
	clinicID bson.ObjectID,
	userID bson.ObjectID,
) (*schema.ClinicMembership, error) {
	var membership schema.ClinicMembership

	err := repository.collection.FindOne(
		ctx,
		bson.M{
			"clinicId": clinicID,
			"userId":   userID,
			"status":   schema.MembershipActive,
		},
	).Decode(&membership)

	if err != nil {
		return nil, err
	}

	return &membership, nil
}

func (repository *ClinicMembershipRepository) FindByClinicID(
	ctx context.Context,
	clinicID bson.ObjectID,
	page int,
	limit int,
) ([]schema.ClinicMembership, int64, error) {
	filter := bson.M{
		"clinicId": clinicID,
		"status": bson.M{
			"$ne": schema.MembershipRevoked,
		},
	}

	total, err := repository.collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	skip := int64((page - 1) * limit)

	cursor, err := repository.collection.Find(
		ctx,
		filter,
		options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}}).SetSkip(skip).SetLimit(int64(limit)),
	)

	if err != nil {
		return nil, 0, err
	}

	defer cursor.Close(ctx)

	memberships := make([]schema.ClinicMembership, 0)

	if err := cursor.All(ctx, &memberships); err != nil {
		return nil, 0, err
	}

	return memberships, total, nil
}

func (repository *ClinicMembershipRepository) Reactivate(
	ctx context.Context,
	membershipID bson.ObjectID,
	role schema.ClinicMemberRole,
	status schema.MembershipStatus,
) (*schema.ClinicMembership, error) {
	var membership schema.ClinicMembership

	now := time.Now().UTC()

	update := bson.M{
		"$set": bson.M{
			"role":      role,
			"status":    status,
			"revokedAt": nil,
			"updatedAt": now,
		},
	}

	err := repository.collection.FindOneAndUpdate(
		ctx,
		bson.M{
			"_id":    membershipID,
			"status": schema.MembershipRevoked,
		},
		update,
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&membership)

	if err != nil {
		return nil, err
	}

	return &membership, nil
}

func (repository *ClinicMembershipRepository) UpdateStatus(
	ctx context.Context,
	membershipID bson.ObjectID,
	status schema.MembershipStatus,
) (*schema.ClinicMembership, error) {
	var membership schema.ClinicMembership
	now := time.Now().UTC()
	updateFields := bson.M{
		"status":    status,
		"updatedAt": now,
	}

	if status == schema.MembershipRevoked {
		updateFields["revokedAt"] = now
	} else {
		updateFields["revokedAt"] = nil
	}

	err := repository.collection.FindOneAndUpdate(
		ctx,
		bson.M{"_id": membershipID},
		bson.M{"$set": updateFields},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&membership)

	if err != nil {
		return nil, err
	}

	return &membership, nil
}

func (repository *ClinicMembershipRepository) FindActiveDoctorsByClinicID(
	ctx context.Context,
	clinicID bson.ObjectID,
	page int,
	limit int,
	searchParams string,
	matchingUserIDs []bson.ObjectID,
) ([]schema.ClinicMembership, int64, error) {
	filter := bson.M{
		"clinicId": clinicID,
		"role":     schema.DoctorRole,
		"status":   schema.MembershipActive,
	}

	if strings.TrimSpace(searchParams) != "" {
		if len(matchingUserIDs) == 0 {
			return []schema.ClinicMembership{}, 0, nil
		}

		filter["userId"] = bson.M{
			"$in": matchingUserIDs,
		}
	}

	total, err := repository.collection.CountDocuments(ctx, filter)

	if err != nil {
		return nil, 0, err
	}

	skip := int64((page - 1) * limit)

	cursor, err := repository.collection.Find(
		ctx, filter,
		options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}}).SetSkip(skip).SetLimit(int64(limit)),
	)

	if err != nil {
		return nil, 0, err
	}

	defer cursor.Close(ctx)

	memberships := make([]schema.ClinicMembership, 0)

	if err := cursor.All(ctx, &memberships); err != nil {
		return nil, 0, err
	}

	return memberships, total, nil
}

func (repository *ClinicMembershipRepository) FindActiveByUserID(
	ctx context.Context, userID bson.ObjectID,
) ([]schema.ClinicMembership, error) {
	filter := bson.M{
		"userId": userID,
		"status": schema.MembershipActive,
	}

	findOptions := options.Find().SetSort(
		bson.D{{Key: "createdAt", Value: -1}},
	)

	cursor, err := repository.collection.Find(
		ctx, filter, findOptions,
	)
	if err != nil {
		return nil, err
	}

	defer cursor.Close(ctx)

	memberships := make([]schema.ClinicMembership, 0)

	if err := cursor.All(ctx, &memberships); err != nil {
		return nil, err
	}

	return memberships, nil
}

func (repository *ClinicMembershipRepository) FindNonRevokedUserIDsByClinicID(
	ctx context.Context, clinicID bson.ObjectID,
) ([]bson.ObjectID, error) {
	filter := bson.M{
		"clinicId": clinicID,
		"status": bson.M{
			"$ne": schema.MembershipRevoked,
		},
	}
	findOptions := options.Find().SetProjection(
		bson.M{
			"userId": 1,
			"_id":    0,
		},
	)

	cursor, err := repository.collection.Find(
		ctx, filter, findOptions,
	)
	if err != nil {
		return nil, err
	}

	defer cursor.Close(ctx)

	var memberships []struct {
		UserID bson.ObjectID `bson:"userId"`
	}

	if err := cursor.All(ctx, &memberships); err != nil {
		return nil, err
	}

	userIDs := make([]bson.ObjectID, 0, len(memberships))

	for _, membership := range memberships {
		userIDs = append(userIDs, membership.UserID)
	}

	return userIDs, nil
}

func (repository *ClinicMembershipRepository) FindActiveDoctorsByUserIDs(
	ctx context.Context,
	clinicID bson.ObjectID,
	userIDs []bson.ObjectID,
	page int,
	limit int,
) ([]schema.ClinicMembership, int64, error) {
	if len(userIDs) == 0 {
		return []schema.ClinicMembership{}, 0, nil
	}

	filter := bson.M{
		"clinicId": clinicID,
		"role":     schema.DoctorRole,
		"status":   schema.MembershipActive,
		"userId": bson.M{
			"$in": userIDs,
		},
	}

	total, err := repository.collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	skip := int64((page - 1) * limit)

	findOptions := options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}}).
		SetSkip(skip).
		SetLimit(int64(limit))

	cursor, err := repository.collection.Find(
		ctx, filter, findOptions,
	)
	if err != nil {
		return nil, 0, err
	}

	defer cursor.Close(ctx)

	memberships := make([]schema.ClinicMembership, 0)

	if err := cursor.All(ctx, &memberships); err != nil {
		return nil, 0, err
	}

	return memberships, total, nil
}
