package repository

import (
	"context"
	"time"

	"github.com/Adeyod/medicare-backend/internal/modules/appointments/schema"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type AppointmentRepository struct {
	collection *mongo.Collection
}

func NewAppointmentRepository(
	database *mongo.Database,
) *AppointmentRepository {
	return &AppointmentRepository{
		collection: database.Collection("appointments"),
	}
}

func (repository *AppointmentRepository) EnsureIndexes(
	ctx context.Context,
) error {
	indexes := []mongo.IndexModel{
		{
			Keys: bson.D{
				{Key: "clinicId", Value: 1},
				{Key: "startAt", Value: 1},
			},
			Options: options.Index().SetName("clinic_appointment_start_index"),
		},
		{
			Keys: bson.D{
				{Key: "clinicId", Value: 1},
				{Key: "clinicPatientId", Value: 1},
				{Key: "createdAt", Value: -1},
			},
			Options: options.Index().SetName("clinic_patient_appointments_index"),
		},
		{
			Keys: bson.D{
				{Key: "clinicId", Value: 1},
				{Key: "doctorUserId", Value: 1},
				{Key: "startAt", Value: 1},
			},
			Options: options.Index().SetName("doctor_appointments_index"),
		},
		{
			Keys: bson.D{
				{Key: "clinicId", Value: 1},
				{Key: "status", Value: 1},
			},
			Options: options.Index().SetName("clinic_appointment_status_index"),
		},
	}

	_, err := repository.collection.Indexes().CreateMany(ctx, indexes)

	return err
}

func (repository *AppointmentRepository) Create(
	ctx context.Context,
	appointment *schema.Appointment,
) (*schema.Appointment, error) {
	result, err := repository.collection.InsertOne(ctx, appointment)
	if err != nil {
		return nil, err
	}

	if id, ok := result.InsertedID.(bson.ObjectID); ok {
		appointment.ID = id
	}

	return appointment, nil
}

func (repository *AppointmentRepository) FindByID(
	ctx context.Context,
	clinicID bson.ObjectID,
	appointmentID bson.ObjectID,
) (*schema.Appointment, error) {
	var appointment schema.Appointment

	filter := bson.M{
		"_id":      appointmentID,
		"clinicId": clinicID,
	}

	err := repository.collection.FindOne(ctx, filter).Decode(&appointment)
	if err != nil {
		return nil, err
	}

	return &appointment, nil
}

func (repository *AppointmentRepository) HasConflict(
	ctx context.Context,
	clinicID bson.ObjectID,
	doctorUserID *bson.ObjectID,
	startAt time.Time,
	endAt time.Time,
	excludeAppointmentID *bson.ObjectID,
) (bool, error) {
	filter := bson.M{
		"clinicId": clinicID,
		"status": bson.M{
			"$in": []schema.AppointmentStatus{
				schema.AppointmentPending,
				schema.AppointmentConfirmed,
			},
		},
		"startAt":       bson.M{"$lt": endAt},
		"reservedEndAt": bson.M{"$gt": startAt},
	}

	if doctorUserID != nil {
		filter["$or"] = []bson.M{
			{"doctorUserId": *doctorUserID},
			{"doctorUserId": bson.M{"$exists": false}},
			{"doctorUserId": nil},
		}
	}

	if excludeAppointmentID != nil {
		filter["_id"] = bson.M{"$ne": *excludeAppointmentID}
	}

	count, err := repository.collection.CountDocuments(ctx, filter)
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (repository *AppointmentRepository) FindByClinicID(
	ctx context.Context,
	clinicID bson.ObjectID,
	page int,
	limit int,
	status schema.AppointmentStatus,
) ([]schema.Appointment, int64, error) {
	filter := bson.M{"clinicId": clinicID}

	if status != "" {
		filter["status"] = status
	}

	total, err := repository.collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	findOptions := options.Find().
		SetSkip(int64((page - 1) * limit)).
		SetLimit(int64(limit)).
		SetSort(bson.D{
			{Key: "startAt", Value: 1},
		})

	cursor, err := repository.collection.Find(ctx, filter, findOptions)
	if err != nil {
		return nil, 0, err
	}

	defer cursor.Close(ctx)

	appointments := make([]schema.Appointment, 0)

	if err := cursor.All(ctx, &appointments); err != nil {
		return nil, 0, err
	}

	return appointments, total, nil
}

func (repository *AppointmentRepository) Update(
	ctx context.Context,
	clinicID bson.ObjectID,
	appointmentID bson.ObjectID,
	update bson.M,
) (*schema.Appointment, error) {
	var appointment schema.Appointment

	filter := bson.M{
		"_id":      appointmentID,
		"clinicId": clinicID,
	}

	err := repository.collection.FindOneAndUpdate(
		ctx, filter, bson.M{"$set": update},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&appointment)
	if err != nil {
		return nil, err
	}

	return &appointment, nil
}
