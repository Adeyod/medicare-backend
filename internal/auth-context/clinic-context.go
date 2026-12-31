package authcontext

import "go.mongodb.org/mongo-driver/v2/bson"

type ClinicContext struct {
	ClinicID     bson.ObjectID
	UserID       bson.ObjectID
	MembershipID bson.ObjectID
	Role         string
}
