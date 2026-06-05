package domain

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Student struct {
	// ID maps to MongoDB's generated ObjectID, while the rest of the fields describe the document itself.
	ID            primitive.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
	StudentNumber string             `json:"studentNumber" bson:"studentNumber"`
	FirstName     string             `json:"firstName" bson:"firstName"`
	LastName      string             `json:"lastName" bson:"lastName"`
	Email         string             `json:"email" bson:"email"`
	Course        string             `json:"course" bson:"course"`
	YearLevel     int                `json:"yearLevel" bson:"yearLevel"`
	CreatedAt     time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt     time.Time          `json:"updatedAt" bson:"updatedAt"`
}
