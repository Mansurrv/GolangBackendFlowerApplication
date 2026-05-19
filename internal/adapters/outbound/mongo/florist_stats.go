package mongo

import (
	"context"
	"strings"

	"FlowerApplication/internal/domain"
	"FlowerApplication/internal/usecase/errs"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type FloristFlowerStats struct {
	col *mongo.Collection
}

func NewFloristFlowerStats(col *mongo.Collection) *FloristFlowerStats {
	return &FloristFlowerStats{col: col}
}

func (s *FloristFlowerStats) CountByFlorist(ctx context.Context, floristID string, available *bool) (int64, error) {
	oid, err := primitive.ObjectIDFromHex(strings.TrimSpace(floristID))
	if err != nil {
		return 0, errs.ErrValidation
	}
	filter := bson.M{"floristId": oid}
	if available != nil {
		filter["available"] = *available
	}
	return s.col.CountDocuments(ctx, filter)
}

func (s *FloristFlowerStats) ListByFlorist(ctx context.Context, floristID string) ([]domain.Flower, error) {
	oid, err := primitive.ObjectIDFromHex(strings.TrimSpace(floristID))
	if err != nil {
		return nil, errs.ErrValidation
	}
	cur, err := s.col.Find(ctx, bson.M{"floristId": oid}, options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}}))
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var docs []flowerDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, err
	}
	out := make([]domain.Flower, 0, len(docs))
	for _, d := range docs {
		out = append(out, toDomainFlower(d))
	}
	return out, nil
}

type FloristOrderStats struct {
	col *mongo.Collection
}

func NewFloristOrderStats(col *mongo.Collection) *FloristOrderStats {
	return &FloristOrderStats{col: col}
}

func (s *FloristOrderStats) CountByFlorist(ctx context.Context, floristID string, status *string) (int64, error) {
	filter := bson.M{"floristId": strings.TrimSpace(floristID)}
	if status != nil && strings.TrimSpace(*status) != "" {
		filter["status"] = strings.TrimSpace(*status)
	}
	return s.col.CountDocuments(ctx, filter)
}

func (s *FloristOrderStats) ListByFlorist(ctx context.Context, floristID string, status *string) ([]domain.Order, error) {
	filter := bson.M{"floristId": strings.TrimSpace(floristID)}
	if status != nil && strings.TrimSpace(*status) != "" {
		filter["status"] = strings.TrimSpace(*status)
	}
	cur, err := s.col.Find(ctx, filter, options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}}))
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var docs []orderDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, err
	}
	out := make([]domain.Order, 0, len(docs))
	for _, d := range docs {
		out = append(out, toDomainOrder(d))
	}
	return out, nil
}

