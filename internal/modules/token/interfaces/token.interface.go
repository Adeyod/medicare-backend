package interfaces

import (
	"github.com/Adeyod/medicare-backend/internal/modules/token/schema"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type TokenCreation struct {
	UserID  bson.ObjectID
	Purpose schema.TokenPurpose
}
