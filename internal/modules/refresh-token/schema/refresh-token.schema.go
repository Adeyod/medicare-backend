package schema

import (
	"time"

	usersschema "github.com/Adeyod/medicare-backend/internal/modules/users/schema"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type RefreshToken struct {
	ID        bson.ObjectID    `bson:"_id,omitempty" json:"id"`
	Token     string           `bson:"token" json:"-"`
	UserID    bson.ObjectID    `bson:"userId" json:"userId"`
	Role      usersschema.Role `bson:"role" json:"role"`
	ExpiresAt time.Time        `bson:"expiresAt" json:"expiresAt"`
	RevokedAt *time.Time       `bson:"revokedAt,omitempty" json:"revokedAt,omitempty"`
	CreatedAt time.Time        `bson:"createdAt" json:"createdAt"`
}
