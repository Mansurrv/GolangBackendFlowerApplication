package mongo

import (
	"context"

	"FlowerApplication/internal/domain"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type FlowerLookup struct {
	col *mongo.Collection
}

func NewFlowerLookup(col *mongo.Collection) *FlowerLookup {
	return &FlowerLookup{col: col}
}

func (l *FlowerLookup) ByIDs(ctx context.Context, ids []string) (map[string]domain.Flower, error) {
	objIDs := make([]primitive.ObjectID, 0, len(ids))
	seen := map[primitive.ObjectID]struct{}{}
	for _, id := range ids {
		oid, err := primitive.ObjectIDFromHex(id)
		if err != nil || oid == primitive.NilObjectID {
			continue
		}
		if _, ok := seen[oid]; ok {
			continue
		}
		seen[oid] = struct{}{}
		objIDs = append(objIDs, oid)
	}

	out := make(map[string]domain.Flower, len(objIDs))
	if len(objIDs) == 0 {
		return out, nil
	}

	cur, err := l.col.Find(ctx, bson.M{"_id": bson.M{"$in": objIDs}})
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	var docs []flowerDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, err
	}
	for _, d := range docs {
		f := toDomainFlower(d)
		out[f.ID] = f
	}
	return out, nil
}

