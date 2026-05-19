package mongo

import (
	"context"
	"errors"
	"strings"
	"time"

	"FlowerApplication/internal/domain"
	"FlowerApplication/internal/usecase/city"
	"FlowerApplication/internal/usecase/errs"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type CityRepository struct {
	col *mongo.Collection
}

func NewCityRepository(col *mongo.Collection) *CityRepository {
	return &CityRepository{col: col}
}

type cityDoc struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"`
	Name      string             `bson:"name,omitempty"`
	CreatedAt time.Time          `bson:"createdAt,omitempty"`
	UpdatedAt time.Time          `bson:"updatedAt,omitempty"`
}

func (r *CityRepository) GetByName(ctx context.Context, name string) (domain.City, error) {
	var doc cityDoc
	err := r.col.FindOne(ctx, bson.M{"name": name}).Decode(&doc)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return domain.City{}, errs.ErrNotFound
		}
		return domain.City{}, err
	}
	return domain.City{ID: doc.ID.Hex(), Name: doc.Name, CreatedAt: doc.CreatedAt, UpdatedAt: doc.UpdatedAt}, nil
}

func (r *CityRepository) Create(ctx context.Context, c domain.City) (domain.City, error) {
	doc := cityDoc{Name: c.Name, CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt}
	res, err := r.col.InsertOne(ctx, doc)
	if err != nil {
		return domain.City{}, err
	}
	if oid, ok := res.InsertedID.(primitive.ObjectID); ok {
		c.ID = oid.Hex()
	}
	return c, nil
}

func (r *CityRepository) List(ctx context.Context, opts city.ListOptions) ([]domain.City, error) {
	findOpts := options.Find()
	if opts.Sort != "" {
		parts := strings.FieldsFunc(opts.Sort, func(r rune) bool { return r == ',' || r == ' ' })
		var sortDoc bson.D
		for _, part := range parts {
			field := strings.TrimSpace(part)
			if field == "" {
				continue
			}
			direction := int32(1)
			if strings.HasPrefix(field, "-") {
				direction = -1
				field = strings.TrimPrefix(field, "-")
			}
			sortDoc = append(sortDoc, bson.E{Key: field, Value: direction})
		}
		if len(sortDoc) > 0 {
			findOpts.SetSort(sortDoc)
		}
	}
	if opts.Skip > 0 {
		findOpts.SetSkip(opts.Skip)
	}
	if opts.Limit > 0 {
		findOpts.SetLimit(opts.Limit)
	}
	cur, err := r.col.Find(ctx, bson.M{}, findOpts)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	var docs []cityDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, err
	}
	out := make([]domain.City, 0, len(docs))
	for _, d := range docs {
		out = append(out, domain.City{ID: d.ID.Hex(), Name: d.Name, CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt})
	}
	return out, nil
}

