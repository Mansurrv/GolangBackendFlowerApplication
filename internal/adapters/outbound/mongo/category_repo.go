package mongo

import (
	"context"
	"errors"
	"strings"

	"FlowerApplication/internal/domain"
	"FlowerApplication/internal/usecase/category"
	"FlowerApplication/internal/usecase/errs"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type CategoryRepository struct {
	col *mongo.Collection
}

func NewCategoryRepository(col *mongo.Collection) *CategoryRepository {
	return &CategoryRepository{col: col}
}

type categoryDoc struct {
	ID   primitive.ObjectID `bson:"_id,omitempty"`
	Name string             `bson:"name,omitempty"`
}

func (r *CategoryRepository) Create(ctx context.Context, name string) (domain.Category, error) {
	res, err := r.col.InsertOne(ctx, bson.M{"name": name})
	if err != nil {
		return domain.Category{}, err
	}
	oid, _ := res.InsertedID.(primitive.ObjectID)
	return domain.Category{ID: oid.Hex(), Name: name}, nil
}

func (r *CategoryRepository) List(ctx context.Context, opts category.ListOptions) ([]domain.Category, error) {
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

	var docs []categoryDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, err
	}
	out := make([]domain.Category, 0, len(docs))
	for _, d := range docs {
		out = append(out, domain.Category{ID: d.ID.Hex(), Name: d.Name})
	}
	return out, nil
}

func (r *CategoryRepository) GetByID(ctx context.Context, id string) (domain.Category, error) {
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return domain.Category{}, errs.ErrValidation
	}
	var doc categoryDoc
	err = r.col.FindOne(ctx, bson.M{"_id": oid}).Decode(&doc)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return domain.Category{}, errs.ErrNotFound
		}
		return domain.Category{}, err
	}
	return domain.Category{ID: doc.ID.Hex(), Name: doc.Name}, nil
}

func (r *CategoryRepository) DeleteByID(ctx context.Context, id string) error {
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return errs.ErrValidation
	}
	_, err = r.col.DeleteOne(ctx, bson.M{"_id": oid})
	return err
}
