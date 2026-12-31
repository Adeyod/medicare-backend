package schema

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type TokenPurpose string

const (
	TokenPurposeEmailVerification TokenPurpose = "EMAIL_VERIFICATION"
	TokenPurposePasswordReset     TokenPurpose = "PASSWORD_RESET"
)

type Token struct {
	ID        bson.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID    bson.ObjectID `bson:"userId" json:"userId"`
	Purpose   TokenPurpose  `bson:"purpose" json:"purpose"`
	Token     string        `bson:"token" json:"-"`
	ExpiresAt time.Time     `bson:"expiresAt" json:"expiresAt"`
	UsedAt    *time.Time    `bson:"usedAt,omitempty" json:"usedAt,omitempty"`
	CreatedAt time.Time     `bson:"createdAt" json:"createdAt"`
}
