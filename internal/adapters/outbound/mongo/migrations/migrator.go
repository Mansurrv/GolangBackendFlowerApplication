package migrations

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Migration struct {
	Version int
	Name    string
	Up      func(ctx context.Context, db *mongo.Database) error
}

type Runner struct {
	migrations []Migration
}

func NewRunner(migrations []Migration) *Runner {
	return &Runner{migrations: migrations}
}

// Run applies migrations once and records versions in the "schema_migrations" collection.
func (r *Runner) Run(ctx context.Context, db *mongo.Database) error {
	if db == nil {
		return errors.New("mongo db is nil")
	}
	if len(r.migrations) == 0 {
		return nil
	}

	col := db.Collection("schema_migrations")
	if _, err := col.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "version", Value: 1}},
		Options: options.Index().SetUnique(true),
	}); err != nil {
		return err
	}

	for _, m := range r.migrations {
		var existing bson.M
		err := col.FindOne(ctx, bson.M{"version": m.Version}).Decode(&existing)
		if err == nil {
			continue
		}
		if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
			return err
		}

		stepCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
		if err := m.Up(stepCtx, db); err != nil {
			cancel()
			return fmt.Errorf("migration %04d_%s failed: %w", m.Version, m.Name, err)
		}
		cancel()

		_, err = col.InsertOne(ctx, bson.M{
			"version":   m.Version,
			"name":      m.Name,
			"appliedAt": time.Now().UTC(),
		})
		if err != nil {
			// Another instance may have applied and recorded the migration concurrently.
			if isDuplicateKey(err) {
				continue
			}
			return err
		}
	}
	return nil
}

func isDuplicateKey(err error) bool {
	var we mongo.WriteException
	if errors.As(err, &we) {
		for _, e := range we.WriteErrors {
			if e.Code == 11000 {
				return true
			}
		}
	}
	return false
}
