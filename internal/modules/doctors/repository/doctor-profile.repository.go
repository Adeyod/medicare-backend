package repository

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"github.com/Adeyod/medicare-backend/internal/modules/doctors/schema"
	doctorschema "github.com/Adeyod/medicare-backend/internal/modules/doctors/schema"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type DoctorProfileRepository struct {
	collection *mongo.Collection
}

func NewDoctorProfileRepository(
	database *mongo.Database,
) *DoctorProfileRepository {
	return &DoctorProfileRepository{
		collection: database.Collection("doctor_profiles"),
	}
}

func (repository *DoctorProfileRepository) EnsureIndexes(
	ctx context.Context,
) error {
	indexes := []mongo.IndexModel{
		{
			Keys: bson.D{
				{Key: "userId", Value: 1},
			},
			Options: options.Index().SetUnique(true).SetName("unique_doctor_profile_user"),
		},
		{
			Keys: bson.D{
				{Key: "specializations", Value: 1},
			},
			Options: options.Index().SetName("doctor_specializations_index"),
		},
		{
			Keys: bson.D{
				{Key: "primarySpecialization", Value: 1},
			},
			Options: options.Index().SetName("doctor_primary_specialization_index"),
		},
	}

	_, err := repository.collection.Indexes().CreateMany(
		ctx,
		indexes,
	)

	return err
}

func (repository *DoctorProfileRepository) Create(
	ctx context.Context,
	profile *doctorschema.DoctorProfile,
) (*doctorschema.DoctorProfile, error) {
	result, err := repository.collection.InsertOne(ctx, profile)

	if err != nil {
		return nil, err
	}

	insertedID, ok := result.InsertedID.(bson.ObjectID)

	if !ok {
		return nil, errors.New("failed to retrieve doctor profile ID.")
	}

	profile.ID = insertedID

	return profile, nil
}

func (repository *DoctorProfileRepository) FindByUserID(
	ctx context.Context,
	userID bson.ObjectID,
) (*doctorschema.DoctorProfile, error) {
	var profile doctorschema.DoctorProfile

	err := repository.collection.FindOne(
		ctx,
		bson.M{
			"userId": userID,
		},
	).Decode(&profile)

	if err != nil {
		return nil, err
	}

	return &profile, nil
}

func (repository *DoctorProfileRepository) FindByID(
	ctx context.Context,
	profileID bson.ObjectID,
) (*doctorschema.DoctorProfile, error) {
	var profile doctorschema.DoctorProfile

	err := repository.collection.FindOne(
		ctx, bson.M{"_id": profileID},
	).Decode(&profile)

	if err != nil {
		return nil, err
	}

	return &profile, nil
}

func (repository *DoctorProfileRepository) Update(
	ctx context.Context,
	userID bson.ObjectID,
	update bson.M,
) (*doctorschema.DoctorProfile, error) {
	var profile doctorschema.DoctorProfile

	err := repository.collection.FindOneAndUpdate(
		ctx,
		bson.M{"userId": userID},
		update,
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&profile)

	if err != nil {
		return nil, err
	}

	return &profile, nil
}

func (repository *DoctorProfileRepository) FindBySpecialization(
	ctx context.Context,
	specialization string,
	page int,
	limit int,
) ([]doctorschema.DoctorProfile, int64, error) {
	filter := bson.M{
		"specializations": specialization,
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

	profiles := make([]doctorschema.DoctorProfile, 0)

	if err := cursor.All(ctx, &profiles); err != nil {
		return nil, 0, err
	}

	return profiles, total, nil
}

func (repository *DoctorProfileRepository) FindUserIDsBySpecialization(
	ctx context.Context,
	searchParams string,
) ([]bson.ObjectID, error) {
	variants := buildSearchVariants(searchParams)

	if len(variants) == 0 {
		return []bson.ObjectID{}, nil
	}

	orConditions := make([]bson.M, 0, len(variants)*3)

	for _, variant := range variants {
		search := regexp.QuoteMeta(variant)

		orConditions = append(orConditions,
			bson.M{
				"professionalTitle": bson.M{
					"$regex":   search,
					"$options": "i",
				},
			},
			bson.M{
				"primarySpecialization": bson.M{
					"$regex":   search,
					"$options": "i",
				},
			},
			bson.M{
				"specializations": bson.M{
					"$regex":   search,
					"$options": "i",
				},
			},
		)
	}

	filter := bson.M{
		"$or": orConditions,
	}

	cursor, err := repository.collection.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	profiles := make([]doctorschema.DoctorProfile, 0)

	if err := cursor.All(ctx, &profiles); err != nil {
		return nil, err
	}

	userIDs := make([]bson.ObjectID, 0, len(profiles))

	for _, profile := range profiles {
		userIDs = append(userIDs, profile.UserID)
	}

	return userIDs, nil
}

func (repository *DoctorProfileRepository) FindUserIDsBySpecializations(
	ctx context.Context,
	specializations []string,
) ([]bson.ObjectID, error) {
	seen := make(map[string]struct{})
	orConditions := make([]bson.M, 0)

	for _, specialization := range specializations {
		specialization = strings.TrimSpace(specialization)
		if specialization == "" {
			continue
		}

		variants := buildSearchVariants(specialization)

		for _, variant := range variants {
			variant = strings.TrimSpace(variant)
			if variant == "" {
				continue
			}

			key := strings.ToLower(variant)
			if _, exists := seen[key]; exists {
				continue
			}
			seen[key] = struct{}{}

			search := regexp.QuoteMeta(variant)

			orConditions = append(orConditions,
				bson.M{
					"primarySpecialization": bson.M{
						"$regex":   search,
						"$options": "i",
					},
				},
				bson.M{
					"specializations": bson.M{
						"$regex":   search,
						"$options": "i",
					},
				},
			)
		}
	}

	if len(orConditions) == 0 {
		return []bson.ObjectID{}, nil
	}

	filter := bson.M{"$or": orConditions}

	cursor, err := repository.collection.Find(ctx, filter)
	if err != nil {
		return nil, err
	}

	defer cursor.Close(ctx)

	profiles := make([]doctorschema.DoctorProfile, 0)

	if err := cursor.All(ctx, &profiles); err != nil {
		return nil, err
	}

	userIDs := make([]bson.ObjectID, 0, len(profiles))
	seenUsers := make(map[bson.ObjectID]struct{})

	for _, profile := range profiles {
		if profile.UserID.IsZero() {
			continue
		}

		if _, exists := seenUsers[profile.UserID]; exists {
			continue
		}

		seenUsers[profile.UserID] = struct{}{}
		userIDs = append(userIDs, profile.UserID)

	}

	return userIDs, nil
}

func (repository *DoctorProfileRepository) FindByUserIDs(
	ctx context.Context,
	userIDs []bson.ObjectID,
) ([]doctorschema.DoctorProfile, error) {
	profiles := make([]schema.DoctorProfile, 0)

	if len(userIDs) == 0 {
		return profiles, nil
	}

	filter := bson.M{
		"userId": bson.M{
			"$in": userIDs,
		},
	}

	cursor, err := repository.collection.Find(
		ctx, filter,
		options.Find().SetSort(
			bson.D{{Key: "createdAt", Value: -1}},
		),
	)

	if err != nil {
		return nil, err
	}

	defer cursor.Close(ctx)

	if err := cursor.All(ctx, &profiles); err != nil {
		return nil, err
	}

	return profiles, nil
}

func buildSearchVariants(search string) []string {
	search = strings.TrimSpace(search)
	if search == "" {
		return []string{}
	}

	variants := []string{search}

	lower := strings.ToLower(search)

	if strings.HasSuffix(lower, "s") &&
		!strings.HasSuffix(lower, "ss") {
		variants = append(variants, search[:len(search)-1])
	}

	if strings.HasSuffix(lower, "ies") && len(search) > 3 {
		variants = append(variants, search[:len(search)-3]+"y")
	}

	return variants
}
