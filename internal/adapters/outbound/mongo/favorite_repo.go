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

type FavoriteRepository struct {
	col *mongo.Collection
}

func NewFavoriteRepository(col *mongo.Collection) *FavoriteRepository {
	return &FavoriteRepository{col: col}
}

type favoriteDoc struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"`
	UserID    primitive.ObjectID `bson:"userId,omitempty"`
	FlowerID  primitive.ObjectID `bson:"flowerId,omitempty"`
	CreatedAt time.Time          `bson:"createdAt,omitempty"`
	UpdatedAt time.Time          `bson:"updatedAt,omitempty"`
}

func (r *FavoriteRepository) Create(ctx context.Context, f domain.Favorite) (domain.Favorite, error) {
	uid, err := primitive.ObjectIDFromHex(strings.TrimSpace(f.UserID))
	if err != nil {
		return domain.Favorite{}, errs.ErrValidation
	}
	fid, err := primitive.ObjectIDFromHex(strings.TrimSpace(f.FlowerID))
	if err != nil {
		return domain.Favorite{}, errs.ErrValidation
	}
	doc := favoriteDoc{
		UserID:    uid,
		FlowerID:  fid,
		CreatedAt: f.CreatedAt,
		UpdatedAt: f.UpdatedAt,
	}
	res, err := r.col.InsertOne(ctx, doc)
	if err != nil {
		return domain.Favorite{}, err
	}
	if oid, ok := res.InsertedID.(primitive.ObjectID); ok {
		doc.ID = oid
	}
	f.ID = doc.ID.Hex()
	return f, nil
}

func (r *FavoriteRepository) ListByUser(ctx context.Context, userID string) ([]domain.Favorite, error) {
	uid, err := primitive.ObjectIDFromHex(strings.TrimSpace(userID))
	if err != nil {
		return nil, errs.ErrValidation
	}
	cur, err := r.col.Find(ctx, bson.M{"userId": uid})
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var docs []favoriteDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, err
	}
	out := make([]domain.Favorite, 0, len(docs))
	for _, d := range docs {
		out = append(out, domain.Favorite{
			ID:        d.ID.Hex(),
			UserID:    d.UserID.Hex(),
			FlowerID:  d.FlowerID.Hex(),
			CreatedAt: d.CreatedAt,
			UpdatedAt: d.UpdatedAt,
		})
	}
	return out, nil
}

func (r *FavoriteRepository) Delete(ctx context.Context, id string) error {
	oid, err := primitive.ObjectIDFromHex(strings.TrimSpace(id))
	if err != nil {
		return errs.ErrValidation
	}
	_, err = r.col.DeleteOne(ctx, bson.M{"_id": oid})
	return err
}

