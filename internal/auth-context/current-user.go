package authcontext

import "go.mongodb.org/mongo-driver/v2/bson"

type CurrentUser struct {
	Sub   bson.ObjectID
	Role  string
	Email string
}
