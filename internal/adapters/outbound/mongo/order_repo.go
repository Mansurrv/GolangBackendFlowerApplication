package mongo

import (
	"context"
	"errors"
	"strings"
	"time"

	"FlowerApplication/internal/domain"
	"FlowerApplication/internal/usecase/errs"
	"FlowerApplication/internal/usecase/order"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type OrderRepository struct {
	col *mongo.Collection
}

func NewOrderRepository(col *mongo.Collection) *OrderRepository {
	return &OrderRepository{col: col}
}

type orderItemInlineDoc struct {
	FlowerID string  `bson:"flowerId,omitempty"`
	Quantity int     `bson:"quantity,omitempty"`
	Price    float64 `bson:"price,omitempty"`
}

type orderDoc struct {
	ID              primitive.ObjectID    `bson:"_id,omitempty"`
	UserID          string                `bson:"userId,omitempty"`
	FloristID       string                `bson:"floristId,omitempty"`
	DeliverID       string                `bson:"deliverId,omitempty"`
	Status          string                `bson:"status,omitempty"`
	TotalPrice      float64               `bson:"totalPrice,omitempty"`
	City            string                `bson:"city,omitempty"`
	OrderNumber     string                `bson:"orderNumber,omitempty"`
	DeliveryAddress string                `bson:"deliveryAddress,omitempty"`
	Items           []orderItemInlineDoc  `bson:"items,omitempty"`
	CreatedAt       time.Time             `bson:"createdAt,omitempty"`
}

func toDomainOrder(d orderDoc) domain.Order {
	items := make([]domain.OrderItemInline, 0, len(d.Items))
	for _, it := range d.Items {
		items = append(items, domain.OrderItemInline{FlowerID: it.FlowerID, Quantity: it.Quantity, Price: it.Price})
	}
	return domain.Order{
		ID:              d.ID.Hex(),
		UserID:          d.UserID,
		FloristID:       d.FloristID,
		DeliverID:       d.DeliverID,
		Status:          d.Status,
		TotalPrice:      d.TotalPrice,
		City:            d.City,
		OrderNumber:     d.OrderNumber,
		DeliveryAddress: d.DeliveryAddress,
		Items:           items,
		CreatedAt:       d.CreatedAt,
	}
}

func (r *OrderRepository) Create(ctx context.Context, o domain.Order) (domain.Order, error) {
	doc := orderDoc{
		UserID:          o.UserID,
		FloristID:       o.FloristID,
		DeliverID:       o.DeliverID,
		Status:          o.Status,
		TotalPrice:      o.TotalPrice,
		City:            o.City,
		OrderNumber:     o.OrderNumber,
		DeliveryAddress: o.DeliveryAddress,
		CreatedAt:       o.CreatedAt,
	}
	doc.Items = make([]orderItemInlineDoc, 0, len(o.Items))
	for _, it := range o.Items {
		doc.Items = append(doc.Items, orderItemInlineDoc{FlowerID: it.FlowerID, Quantity: it.Quantity, Price: it.Price})
	}

	res, err := r.col.InsertOne(ctx, doc)
	if err != nil {
		return domain.Order{}, err
	}
	if oid, ok := res.InsertedID.(primitive.ObjectID); ok {
		doc.ID = oid
	}
	return toDomainOrder(doc), nil
}

func (r *OrderRepository) List(ctx context.Context, q order.ListQuery) ([]domain.Order, error) {
	filter := bson.M{}
	if q.Status != "" {
		filter["status"] = q.Status
	}
	if q.UserID != "" {
		filter["userId"] = q.UserID
	}
	if q.FloristID != "" {
		filter["floristId"] = q.FloristID
	}
	if q.DeliverID != "" {
		filter["deliverId"] = q.DeliverID
	}
	if q.FlowerID != "" {
		filter["items.flowerId"] = q.FlowerID
	}
	if q.AvailableOnly {
		filter = bson.M{
			"status": bson.M{"$in": []string{"confirmed", "preparing", "delivering"}},
			"$or": []bson.M{
				{"deliverId": bson.M{"$exists": false}},
				{"deliverId": nil},
				{"deliverId": ""},
			},
		}
	}

	cur, err := r.col.Find(ctx, filter, buildFindOptions(q.Sort, "-createdAt", q.Fields))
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

func (r *OrderRepository) UpdateFields(ctx context.Context, id string, fields order.UpdateFields) (domain.Order, error) {
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return domain.Order{}, errs.ErrValidation
	}

	set := bson.M{}
	if fields.Status != nil {
		set["status"] = *fields.Status
	}
	if fields.DeliverID != nil {
		set["deliverId"] = *fields.DeliverID
	}
	if fields.FloristID != nil {
		set["floristId"] = *fields.FloristID
	}
	if len(set) == 0 {
		return r.getByOID(ctx, oid)
	}

	var updated orderDoc
	err = r.col.FindOneAndUpdate(ctx, bson.M{"_id": oid}, bson.M{"$set": set}, options.FindOneAndUpdate().SetReturnDocument(options.After)).Decode(&updated)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return domain.Order{}, errs.ErrNotFound
		}
		return domain.Order{}, err
	}
	return toDomainOrder(updated), nil
}

func (r *OrderRepository) Delete(ctx context.Context, id string) error {
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return errs.ErrValidation
	}
	_, err = r.col.DeleteOne(ctx, bson.M{"_id": oid})
	return err
}

func (r *OrderRepository) ListMissingFlorist(ctx context.Context) ([]domain.Order, error) {
	filter := bson.M{
		"$or": []bson.M{
			{"floristId": bson.M{"$exists": false}},
			{"floristId": nil},
			{"floristId": ""},
		},
	}
	cur, err := r.col.Find(ctx, filter, options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}}))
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

func (r *OrderRepository) SetFlorist(ctx context.Context, id string, floristID string) error {
	oid, err := primitive.ObjectIDFromHex(strings.TrimSpace(id))
	if err != nil {
		return errs.ErrValidation
	}
	_, err = r.col.UpdateByID(ctx, oid, bson.M{"$set": bson.M{"floristId": floristID}})
	return err
}

func (r *OrderRepository) getByOID(ctx context.Context, oid primitive.ObjectID) (domain.Order, error) {
	var doc orderDoc
	err := r.col.FindOne(ctx, bson.M{"_id": oid}).Decode(&doc)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return domain.Order{}, errs.ErrNotFound
		}
		return domain.Order{}, err
	}
	return toDomainOrder(doc), nil
}

