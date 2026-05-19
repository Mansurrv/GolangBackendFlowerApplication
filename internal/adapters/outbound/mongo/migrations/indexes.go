package migrations

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func Default() []Migration {
	return []Migration{
		{
			Version: 1,
			Name:    "indexes",
			Up:      ensureIndexes,
		},
	}
}

func ensureIndexes(ctx context.Context, db *mongo.Database) error {
	type idx struct {
		col  string
		keys bson.D
	}
	indexes := []idx{
		// users
		{col: "users", keys: bson.D{{Key: "email", Value: 1}}},
		{col: "users", keys: bson.D{{Key: "role", Value: 1}}},
		{col: "users", keys: bson.D{{Key: "city", Value: 1}}},

		// flowers
		{col: "flowers", keys: bson.D{{Key: "categoryId", Value: 1}}},
		{col: "flowers", keys: bson.D{{Key: "floristId", Value: 1}}},
		{col: "flowers", keys: bson.D{{Key: "city", Value: 1}}},
		{col: "flowers", keys: bson.D{{Key: "available", Value: 1}}},
		{col: "flowers", keys: bson.D{{Key: "createdAt", Value: -1}}},
		{col: "flowers", keys: bson.D{{Key: "price", Value: 1}}},

		// orders
		{col: "orders", keys: bson.D{{Key: "userId", Value: 1}}},
		{col: "orders", keys: bson.D{{Key: "floristId", Value: 1}}},
		{col: "orders", keys: bson.D{{Key: "deliverId", Value: 1}}},
		{col: "orders", keys: bson.D{{Key: "status", Value: 1}}},
		{col: "orders", keys: bson.D{{Key: "createdAt", Value: -1}}},

		// favorites
		{col: "favorites", keys: bson.D{{Key: "userId", Value: 1}}},
		{col: "favorites", keys: bson.D{{Key: "flowerId", Value: 1}}},

		// notifications
		{col: "notifications", keys: bson.D{{Key: "to_user", Value: 1}}},
		{col: "notifications", keys: bson.D{{Key: "created_at", Value: -1}}},

		// routes
		{col: "routes", keys: bson.D{{Key: "orderId", Value: 1}}},

		// promotions
		{col: "promotions", keys: bson.D{{Key: "createdAt", Value: -1}}},
	}

	for _, it := range indexes {
		_, err := db.Collection(it.col).Indexes().CreateOne(ctx, mongo.IndexModel{
			Keys:    it.keys,
			Options: options.Index().SetBackground(true),
		})
		if err != nil {
			return err
		}
	}
	return nil
}

