package mongo

import (
	"context"
	"strings"

	"FlowerApplication/internal/usecase/errs"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type FlowerFloristLookup struct {
	col *mongo.Collection
}

func NewFlowerFloristLookup(col *mongo.Collection) *FlowerFloristLookup {
	return &FlowerFloristLookup{col: col}
}

func (l *FlowerFloristLookup) FloristIDByFlowerID(ctx context.Context, flowerID string) (string, error) {
	oid, err := primitive.ObjectIDFromHex(strings.TrimSpace(flowerID))
	if err != nil {
		return "", errs.ErrValidation
	}
	var doc struct {
		FloristID primitive.ObjectID `bson:"floristId,omitempty"`
	}
	if err := l.col.FindOne(ctx, bson.M{"_id": oid}).Decode(&doc); err != nil {
		return "", err
	}
	if doc.FloristID == primitive.NilObjectID {
		return "", nil
	}
	return doc.FloristID.Hex(), nil
}

