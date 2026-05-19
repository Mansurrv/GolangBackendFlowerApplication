package mongo

import (
	"context"
	"strings"

	"FlowerApplication/internal/domain"
	"FlowerApplication/internal/usecase/errs"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type NotificationRepository struct {
	col *mongo.Collection
}

func NewNotificationRepository(col *mongo.Collection) *NotificationRepository {
	return &NotificationRepository{col: col}
}

type notificationDoc struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"`
	FromUser  primitive.ObjectID `bson:"from_user"`
	ToUser    primitive.ObjectID `bson:"to_user"`
	Message   string             `bson:"message"`
	CreatedAt int64              `bson:"created_at"`
}

func (r *NotificationRepository) Create(ctx context.Context, n domain.Notification) (domain.Notification, error) {
	from, err := primitive.ObjectIDFromHex(strings.TrimSpace(n.FromUser))
	if err != nil {
		return domain.Notification{}, errs.ErrValidation
	}
	to, err := primitive.ObjectIDFromHex(strings.TrimSpace(n.ToUser))
	if err != nil {
		return domain.Notification{}, errs.ErrValidation
	}
	doc := notificationDoc{FromUser: from, ToUser: to, Message: n.Message, CreatedAt: n.CreatedAt}
	res, err := r.col.InsertOne(ctx, doc)
	if err != nil {
		return domain.Notification{}, err
	}
	if oid, ok := res.InsertedID.(primitive.ObjectID); ok {
		doc.ID = oid
	}
	n.ID = doc.ID.Hex()
	return n, nil
}

func (r *NotificationRepository) ListByToUser(ctx context.Context, toUserID string) ([]domain.Notification, error) {
	to, err := primitive.ObjectIDFromHex(strings.TrimSpace(toUserID))
	if err != nil {
		return nil, errs.ErrValidation
	}
	cur, err := r.col.Find(ctx, bson.M{"to_user": to})
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	out := make([]domain.Notification, 0)
	for cur.Next(ctx) {
		var doc notificationDoc
		if err := cur.Decode(&doc); err == nil {
			out = append(out, domain.Notification{
				ID:        doc.ID.Hex(),
				FromUser:  doc.FromUser.Hex(),
				ToUser:    doc.ToUser.Hex(),
				Message:   doc.Message,
				CreatedAt: doc.CreatedAt,
			})
		}
	}
	return out, cur.Err()
}

func (r *NotificationRepository) Delete(ctx context.Context, id string) (bool, error) {
	raw := strings.TrimSpace(id)
	if raw == "" {
		return false, errs.ErrValidation
	}
	if oid, err := primitive.ObjectIDFromHex(raw); err == nil {
		res, err := r.col.DeleteOne(ctx, bson.M{"_id": oid})
		if err != nil {
			return false, err
		}
		if res.DeletedCount > 0 {
			return true, nil
		}
	}

	res, err := r.col.DeleteOne(ctx, bson.M{"_id": raw})
	if err != nil {
		return false, err
	}
	return res.DeletedCount > 0, nil
}
