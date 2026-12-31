package schema

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type ClinicWidget struct {
	ID             bson.ObjectID `bson:"_id,omitempty" json:"id"`
	ClinicID       bson.ObjectID `bson:"clinicId" json:"clinicId"`
	AgentID        bson.ObjectID `bson:"agentId" json:"agentId"`
	Name           string        `bson:"name" json:"name"`
	PublicID       string        `bson:"publicId" json:"publicId"`
	AllowedDomains []string      `bson:"allowedDomains" json:"allowedDomains"`
	IsActive       bool          `bson:"isActive" json:"isActive"`
	CreatedBy      bson.ObjectID `bson:"createdBy" json:"createdBy"`
	DeletedAt      time.Time     `bson:"deletedAt,omitempty" json:"deletedAt,omitempty"`
	CreatedAt      time.Time     `bson:"createdAt" json:"createdAt"`
	UpdatedAt      time.Time     `bson:"updatedAt" json:"updatedAt"`
}
