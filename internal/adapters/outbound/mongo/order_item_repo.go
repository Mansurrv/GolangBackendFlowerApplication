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

type OrderItemRepository struct {
	col *mongo.Collection
}

func NewOrderItemRepository(col *mongo.Collection) *OrderItemRepository {
	return &OrderItemRepository{col: col}
}

type orderItemDoc struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"`
	OrderID   primitive.ObjectID `bson:"orderId,omitempty"`
	FlowerID  primitive.ObjectID `bson:"flowerId,omitempty"`
	Quantity  int                `bson:"quantity,omitempty"`
	Price     float64            `bson:"price,omitempty"`
	CreatedAt time.Time          `bson:"createdAt,omitempty"`
	UpdatedAt time.Time          `bson:"updatedAt,omitempty"`
}

func (r *OrderItemRepository) Create(ctx context.Context, item domain.OrderItem) (domain.OrderItem, error) {
	oid, err := primitive.ObjectIDFromHex(strings.TrimSpace(item.OrderID))
	if err != nil {
		return domain.OrderItem{}, errs.ErrValidation
	}
	fid, err := primitive.ObjectIDFromHex(strings.TrimSpace(item.FlowerID))
	if err != nil {
		return domain.OrderItem{}, errs.ErrValidation
	}
	doc := orderItemDoc{
		OrderID:   oid,
		FlowerID:  fid,
		Quantity:  item.Quantity,
		Price:     item.Price,
		CreatedAt: item.CreatedAt,
		UpdatedAt: item.UpdatedAt,
	}
	res, err := r.col.InsertOne(ctx, doc)
	if err != nil {
		return domain.OrderItem{}, err
	}
	if id, ok := res.InsertedID.(primitive.ObjectID); ok {
		doc.ID = id
	}
	item.ID = doc.ID.Hex()
	return item, nil
}

func (r *OrderItemRepository) ListByOrder(ctx context.Context, orderID string) ([]domain.OrderItem, error) {
	oid, err := primitive.ObjectIDFromHex(strings.TrimSpace(orderID))
	if err != nil {
		return nil, errs.ErrValidation
	}
	cur, err := r.col.Find(ctx, bson.M{"orderId": oid})
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var docs []orderItemDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, err
	}
	out := make([]domain.OrderItem, 0, len(docs))
	for _, d := range docs {
		out = append(out, domain.OrderItem{
			ID:        d.ID.Hex(),
			OrderID:   d.OrderID.Hex(),
			FlowerID:  d.FlowerID.Hex(),
			Quantity:  d.Quantity,
			Price:     d.Price,
			CreatedAt: d.CreatedAt,
			UpdatedAt: d.UpdatedAt,
		})
	}
	return out, nil
}

