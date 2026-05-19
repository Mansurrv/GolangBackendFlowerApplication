package mongo

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"FlowerApplication/internal/domain"
	"FlowerApplication/internal/usecase/errs"
	"FlowerApplication/internal/usecase/flower"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type FlowerRepository struct {
	col *mongo.Collection
}

func NewFlowerRepository(col *mongo.Collection) *FlowerRepository {
	return &FlowerRepository{col: col}
}

type flowerDoc struct {
	ID          primitive.ObjectID `bson:"_id,omitempty"`
	Name        string             `bson:"name,omitempty"`
	Price       float64            `bson:"price,omitempty"`
	Description string             `bson:"description,omitempty"`
	ImageURL    string             `bson:"image_url,omitempty"`
	Available   bool               `bson:"available,omitempty"`
	CategoryID  primitive.ObjectID `bson:"categoryId,omitempty"`
	FloristID   primitive.ObjectID `bson:"floristId,omitempty"`
	City        string             `bson:"city,omitempty"`
	CreatedAt   time.Time          `bson:"createdAt,omitempty"`
	UpdatedAt   time.Time          `bson:"updatedAt,omitempty"`
}

func toDomainFlower(d flowerDoc) domain.Flower {
	f := domain.Flower{
		ID:          d.ID.Hex(),
		Name:        d.Name,
		Price:       d.Price,
		Description: d.Description,
		ImageURL:    d.ImageURL,
		Available:   d.Available,
		City:        d.City,
		CreatedAt:   d.CreatedAt,
		UpdatedAt:   d.UpdatedAt,
	}
	if d.CategoryID != primitive.NilObjectID {
		f.CategoryID = d.CategoryID.Hex()
	}
	if d.FloristID != primitive.NilObjectID {
		f.FloristID = d.FloristID.Hex()
	}
	return f
}

func parseSort(sort string, defaultSort string) bson.D {
	value := strings.TrimSpace(sort)
	if value == "" {
		value = strings.TrimSpace(defaultSort)
	}
	if value == "" {
		return nil
	}
	parts := strings.FieldsFunc(value, func(r rune) bool { return r == ',' || r == ' ' })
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
	if len(sortDoc) == 0 {
		return nil
	}
	return sortDoc
}

func parseFields(fields string) bson.M {
	value := strings.TrimSpace(fields)
	if value == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	projection := bson.M{}
	useExclude := false
	for _, part := range parts {
		field := strings.TrimSpace(part)
		if field == "" {
			continue
		}
		if strings.HasPrefix(field, "-") {
			useExclude = true
			field = strings.TrimPrefix(field, "-")
		}
		projection[field] = 1
	}
	if useExclude {
		for k := range projection {
			projection[k] = 0
		}
	}
	if len(projection) == 0 {
		return nil
	}
	return projection
}

func buildFindOptions(sort string, defaultSort string, fields string) *options.FindOptions {
	findOptions := options.Find()
	if sd := parseSort(sort, defaultSort); sd != nil {
		findOptions.SetSort(sd)
	}
	if proj := parseFields(fields); proj != nil {
		findOptions.SetProjection(proj)
	}
	return findOptions
}

func (r *FlowerRepository) Create(ctx context.Context, f domain.Flower) (domain.Flower, error) {
	doc := flowerDoc{
		Name:        strings.TrimSpace(f.Name),
		Price:       f.Price,
		Description: strings.TrimSpace(f.Description),
		ImageURL:    strings.TrimSpace(f.ImageURL),
		Available:   f.Available,
		City:        strings.TrimSpace(f.City),
		CreatedAt:   f.CreatedAt,
		UpdatedAt:   f.UpdatedAt,
	}
	if f.CategoryID != "" {
		if oid, err := primitive.ObjectIDFromHex(f.CategoryID); err == nil {
			doc.CategoryID = oid
		}
	}
	if f.FloristID != "" {
		if oid, err := primitive.ObjectIDFromHex(f.FloristID); err == nil {
			doc.FloristID = oid
		}
	}
	res, err := r.col.InsertOne(ctx, doc)
	if err != nil {
		return domain.Flower{}, err
	}
	if oid, ok := res.InsertedID.(primitive.ObjectID); ok {
		doc.ID = oid
	}
	return toDomainFlower(doc), nil
}

func (r *FlowerRepository) List(ctx context.Context, q flower.ListQuery) ([]domain.Flower, error) {
	filter := bson.M{}
	if q.Q != "" {
		filter["$or"] = []bson.M{
			{"name": bson.M{"$regex": q.Q, "$options": "i"}},
			{"description": bson.M{"$regex": q.Q, "$options": "i"}},
		}
	}
	if q.CategoryID != "" {
		if oid, err := primitive.ObjectIDFromHex(q.CategoryID); err == nil {
			filter["categoryId"] = oid
		} else {
			return nil, errs.ErrValidation
		}
	}
	if q.FloristID != "" {
		if oid, err := primitive.ObjectIDFromHex(q.FloristID); err == nil {
			filter["floristId"] = oid
		} else {
			return nil, errs.ErrValidation
		}
	}
	if q.City != "" {
		filter["city"] = q.City
	}
	if q.Available != nil {
		filter["available"] = *q.Available
	}
	if q.MinPrice != nil || q.MaxPrice != nil {
		priceFilter := bson.M{}
		if q.MinPrice != nil {
			priceFilter["$gte"] = *q.MinPrice
		}
		if q.MaxPrice != nil {
			priceFilter["$lte"] = *q.MaxPrice
		}
		if len(priceFilter) > 0 {
			filter["price"] = priceFilter
		}
	}

	cur, err := r.col.Find(ctx, filter, buildFindOptions(q.Sort, "-createdAt", q.Fields))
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

func (r *FlowerRepository) AdvancedSearch(ctx context.Context, q flower.AdvancedSearchQuery) ([]domain.Flower, error) {
	filter := bson.M{}
	if q.Q != "" {
		filter["$or"] = []bson.M{
			{"name": bson.M{"$regex": q.Q, "$options": "i"}},
			{"description": bson.M{"$regex": q.Q, "$options": "i"}},
		}
	}
	if q.Category != "" {
		var category struct {
			ID primitive.ObjectID `bson:"_id,omitempty"`
		}
		err := r.col.Database().Collection("categories").FindOne(ctx, bson.M{
			"name": bson.M{"$regex": primitive.Regex{Pattern: "^" + q.Category + "$", Options: "i"}},
		}).Decode(&category)
		if err == nil {
			filter["categoryId"] = category.ID
		}
	}
	if q.MinPrice != nil || q.MaxPrice != nil {
		priceFilter := bson.M{}
		if q.MinPrice != nil {
			priceFilter["$gte"] = *q.MinPrice
		}
		if q.MaxPrice != nil {
			priceFilter["$lte"] = *q.MaxPrice
		}
		if len(priceFilter) > 0 {
			filter["price"] = priceFilter
		}
	}
	if q.Available != nil {
		filter["available"] = *q.Available
	}

	cur, err := r.col.Find(ctx, filter)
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

func (r *FlowerRepository) Search(ctx context.Context, q flower.SearchQuery) ([]domain.Flower, error) {
	filter := bson.M{}
	if q.Q != "" {
		filter["$or"] = []bson.M{
			{"name": bson.M{"$regex": q.Q, "$options": "i"}},
			{"description": bson.M{"$regex": q.Q, "$options": "i"}},
		}
	}
	cur, err := r.col.Find(ctx, filter)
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

func (r *FlowerRepository) Popular(ctx context.Context, limit int64) ([]domain.Flower, error) {
	findOptions := options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}}).SetLimit(limit)
	cur, err := r.col.Find(ctx, bson.M{"available": true}, findOptions)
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

func (r *FlowerRepository) ByCategory(ctx context.Context, categoryID string, q flower.ListQuery) ([]domain.Flower, error) {
	q.CategoryID = categoryID
	return r.List(ctx, q)
}

func (r *FlowerRepository) ByCity(ctx context.Context, city string, q flower.ListQuery) ([]domain.Flower, error) {
	q.City = city
	return r.List(ctx, q)
}

func (r *FlowerRepository) Update(ctx context.Context, id string, patch flower.UpdatePatch) (domain.Flower, error) {
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return domain.Flower{}, errs.ErrValidation
	}
	update := bson.M{}
	set := bson.M{}
	if patch.Name != nil {
		set["name"] = strings.TrimSpace(*patch.Name)
	}
	if patch.Price != nil {
		set["price"] = *patch.Price
	}
	if patch.Description != nil {
		set["description"] = strings.TrimSpace(*patch.Description)
	}
	if patch.ImageURL != nil {
		set["image_url"] = strings.TrimSpace(*patch.ImageURL)
	}
	if patch.Available != nil {
		set["available"] = *patch.Available
	}
	if patch.CategoryID != nil {
		if *patch.CategoryID == "" {
			set["categoryId"] = primitive.NilObjectID
		} else if coid, err := primitive.ObjectIDFromHex(*patch.CategoryID); err == nil {
			set["categoryId"] = coid
		} else {
			return domain.Flower{}, errs.ErrValidation
		}
	}
	if patch.FloristID != nil {
		if *patch.FloristID == "" {
			set["floristId"] = primitive.NilObjectID
		} else if foid, err := primitive.ObjectIDFromHex(*patch.FloristID); err == nil {
			set["floristId"] = foid
		} else {
			return domain.Flower{}, errs.ErrValidation
		}
	}
	if patch.City != nil {
		set["city"] = strings.TrimSpace(*patch.City)
	}
	if len(set) > 0 {
		set["updatedAt"] = time.Now()
		update["$set"] = set
	}

	if len(update) == 0 {
		return r.GetByID(ctx, id)
	}

	_, err = r.col.UpdateByID(ctx, oid, update)
	if err != nil {
		return domain.Flower{}, err
	}
	return r.GetByID(ctx, id)
}

func (r *FlowerRepository) Delete(ctx context.Context, id string) error {
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return errs.ErrValidation
	}
	_, err = r.col.DeleteOne(ctx, bson.M{"_id": oid})
	return err
}

func (r *FlowerRepository) GetByID(ctx context.Context, id string) (domain.Flower, error) {
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return domain.Flower{}, errs.ErrValidation
	}
	var doc flowerDoc
	err = r.col.FindOne(ctx, bson.M{"_id": oid}).Decode(&doc)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return domain.Flower{}, errs.ErrNotFound
		}
		return domain.Flower{}, err
	}
	return toDomainFlower(doc), nil
}

// Utility used by orders to derive florist from first flower item; kept to preserve behaviour without leaking bson outside adapter.
func (r *FlowerRepository) GetFloristIDHexByFlowerID(ctx context.Context, flowerID string) (string, error) {
	oid, err := primitive.ObjectIDFromHex(strings.TrimSpace(flowerID))
	if err != nil {
		return "", errs.ErrValidation
	}
	var doc struct {
		FloristID primitive.ObjectID `bson:"floristId,omitempty"`
	}
	err = r.col.FindOne(ctx, bson.M{"_id": oid}).Decode(&doc)
	if err != nil {
		return "", err
	}
	if doc.FloristID == primitive.NilObjectID {
		return "", nil
	}
	return doc.FloristID.Hex(), nil
}

func parseFloatPtr(v string) *float64 {
	v = strings.TrimSpace(v)
	if v == "" {
		return nil
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return nil
	}
	return &f
}

