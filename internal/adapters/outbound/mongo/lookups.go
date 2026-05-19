package mongo

import (
	"context"
	"time"

	"FlowerApplication/internal/domain"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type CategoryLookup struct {
	col *mongo.Collection
}

func NewCategoryLookup(col *mongo.Collection) *CategoryLookup {
	return &CategoryLookup{col: col}
}

func (l *CategoryLookup) ByIDs(ctx context.Context, ids []string) (map[string]domain.Category, error) {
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

	out := make(map[string]domain.Category, len(objIDs))
	if len(objIDs) == 0 {
		return out, nil
	}

	cur, err := l.col.Find(ctx, bson.M{"_id": bson.M{"$in": objIDs}})
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	var docs []struct {
		ID   primitive.ObjectID `bson:"_id,omitempty"`
		Name string             `bson:"name,omitempty"`
	}
	if err := cur.All(ctx, &docs); err != nil {
		return nil, err
	}
	for _, d := range docs {
		out[d.ID.Hex()] = domain.Category{ID: d.ID.Hex(), Name: d.Name}
	}
	return out, nil
}

type UserLiteLookup struct {
	col *mongo.Collection
}

func NewUserLiteLookup(col *mongo.Collection) *UserLiteLookup {
	return &UserLiteLookup{col: col}
}

func (l *UserLiteLookup) ByIDs(ctx context.Context, ids []string) (map[string]domain.UserLite, error) {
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

	out := make(map[string]domain.UserLite, len(objIDs))
	if len(objIDs) == 0 {
		return out, nil
	}

	projection := bson.M{
		"name":         1,
		"email":        1,
		"phone":        1,
		"city":         1,
		"shopName":     1,
		"profileImage": 1,
		"lastActivity": 1,
		"vehicleType":  1,
	}

	cur, err := l.col.Find(ctx, bson.M{"_id": bson.M{"$in": objIDs}}, options.Find().SetProjection(projection))
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	var docs []struct {
		ID           primitive.ObjectID `bson:"_id,omitempty"`
		Name         string             `bson:"name,omitempty"`
		Email        string             `bson:"email,omitempty"`
		Phone        string             `bson:"phone,omitempty"`
		City         string             `bson:"city,omitempty"`
		ShopName     string             `bson:"shopName,omitempty"`
		ProfileImage string             `bson:"profileImage,omitempty"`
		LastActivity *time.Time         `bson:"lastActivity,omitempty"`
		VehicleType  string             `bson:"vehicleType,omitempty"`
	}
	if err := cur.All(ctx, &docs); err != nil {
		return nil, err
	}
	for _, d := range docs {
		out[d.ID.Hex()] = domain.UserLite{
			ID:           d.ID.Hex(),
			Name:         d.Name,
			Email:        d.Email,
			Phone:        d.Phone,
			City:         d.City,
			ShopName:     d.ShopName,
			ProfileImage: d.ProfileImage,
			LastActivity: d.LastActivity,
			VehicleType:  d.VehicleType,
		}
	}
	return out, nil
}

