package mongo

import (
	"context"
	"errors"
	"strings"
	"time"

	"FlowerApplication/internal/domain"
	"FlowerApplication/internal/usecase/errs"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type RouteRepository struct {
	col *mongo.Collection
}

func NewRouteRepository(col *mongo.Collection) *RouteRepository {
	return &RouteRepository{col: col}
}

type routeDoc struct {
	ID         primitive.ObjectID `bson:"_id,omitempty"`
	OrderID    primitive.ObjectID `bson:"orderId,omitempty"`
	StartPoint string             `bson:"startPoint,omitempty"`
	EndPoint   string             `bson:"endPoint,omitempty"`
	CreatedAt  time.Time          `bson:"createdAt,omitempty"`
	UpdatedAt  time.Time          `bson:"updatedAt,omitempty"`
}

func (r *RouteRepository) Create(ctx context.Context, rt domain.Route) (domain.Route, error) {
	oid, err := primitive.ObjectIDFromHex(strings.TrimSpace(rt.OrderID))
	if err != nil {
		return domain.Route{}, errs.ErrValidation
	}
	doc := routeDoc{
		OrderID:    oid,
		StartPoint: rt.StartPoint,
		EndPoint:   rt.EndPoint,
		CreatedAt:  rt.CreatedAt,
		UpdatedAt:  rt.UpdatedAt,
	}
	res, err := r.col.InsertOne(ctx, doc)
	if err != nil {
		return domain.Route{}, err
	}
	if id, ok := res.InsertedID.(primitive.ObjectID); ok {
		doc.ID = id
	}
	rt.ID = doc.ID.Hex()
	return rt, nil
}

func (r *RouteRepository) GetByOrderID(ctx context.Context, orderID string) (domain.Route, error) {
	oid, err := primitive.ObjectIDFromHex(strings.TrimSpace(orderID))
	if err != nil {
		return domain.Route{}, errs.ErrValidation
	}
	var doc routeDoc
	err = r.col.FindOne(ctx, bson.M{"orderId": oid}).Decode(&doc)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return domain.Route{}, errs.ErrNotFound
		}
		return domain.Route{}, err
	}
	return domain.Route{
		ID:         doc.ID.Hex(),
		OrderID:    doc.OrderID.Hex(),
		StartPoint: doc.StartPoint,
		EndPoint:   doc.EndPoint,
		CreatedAt:  doc.CreatedAt,
		UpdatedAt:  doc.UpdatedAt,
	}, nil
}

