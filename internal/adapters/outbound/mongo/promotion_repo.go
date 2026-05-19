package mongo

import (
	"context"
	"strings"
	"time"

	"FlowerApplication/internal/domain"
	"FlowerApplication/internal/usecase/errs"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type PromotionRepository struct {
	col *mongo.Collection
}

func NewPromotionRepository(col *mongo.Collection) *PromotionRepository {
	return &PromotionRepository{col: col}
}

type promotionDoc struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"`
	Title     string             `bson:"title,omitempty"`
	Subtitle  string             `bson:"subtitle,omitempty"`
	ImageURL  string             `bson:"imageUrl,omitempty"`
	IsActive  bool               `bson:"isActive,omitempty"`
	SortOrder int                `bson:"sortOrder,omitempty"`
	CreatedAt time.Time          `bson:"createdAt,omitempty"`
	UpdatedAt time.Time          `bson:"updatedAt,omitempty"`
}

func (r *PromotionRepository) List(ctx context.Context, includeAll bool, sort string, fields string) ([]domain.Promotion, error) {
	filter := bson.M{}
	if !includeAll {
		filter["isActive"] = true
	}
	cur, err := r.col.Find(ctx, filter, buildFindOptions(sort, "sortOrder -createdAt", fields))
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var docs []promotionDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, err
	}
	out := make([]domain.Promotion, 0, len(docs))
	for _, d := range docs {
		out = append(out, domain.Promotion{
			ID:        d.ID.Hex(),
			Title:     d.Title,
			Subtitle:  d.Subtitle,
			ImageURL:  d.ImageURL,
			IsActive:  d.IsActive,
			SortOrder: d.SortOrder,
			CreatedAt: d.CreatedAt,
			UpdatedAt: d.UpdatedAt,
		})
	}
	return out, nil
}

func (r *PromotionRepository) Create(ctx context.Context, p domain.Promotion) (domain.Promotion, error) {
	doc := promotionDoc{
		Title:     strings.TrimSpace(p.Title),
		Subtitle:  strings.TrimSpace(p.Subtitle),
		ImageURL:  strings.TrimSpace(p.ImageURL),
		IsActive:  p.IsActive,
		SortOrder: p.SortOrder,
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
	}
	res, err := r.col.InsertOne(ctx, doc)
	if err != nil {
		return domain.Promotion{}, err
	}
	if oid, ok := res.InsertedID.(primitive.ObjectID); ok {
		doc.ID = oid
	}
	p.ID = doc.ID.Hex()
	return p, nil
}

func (r *PromotionRepository) Delete(ctx context.Context, id string) (bool, error) {
	oid, err := primitive.ObjectIDFromHex(strings.TrimSpace(id))
	if err != nil {
		return false, errs.ErrValidation
	}
	res, err := r.col.DeleteOne(ctx, bson.M{"_id": oid})
	if err != nil {
		return false, err
	}
	return res.DeletedCount > 0, nil
}
