package models

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
	"time"
)

type InteractionType string

const (
	View     InteractionType = "view"
	Like     InteractionType = "like"
	Purchase InteractionType = "purchase"
)

type Interaction struct {
	ID        primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	UserID    primitive.ObjectID `json:"user_id" bson:"user_id"`
	ProductID primitive.ObjectID `json:"product_id" bson:"product_id"`
	Type      InteractionType    `json:"type" bson:"type"`
	Rating    float64            `json:"rating" bson:"rating"`
	Timestamp time.Time          `json:"timestamp" bson:"timestamp"`
}

type UserProductMatrix struct {
	UserID         primitive.ObjectID
	ProductRatings map[primitive.ObjectID]float64
}
