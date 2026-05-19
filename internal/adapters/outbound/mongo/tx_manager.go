package mongo

import (
	"context"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
)

type TxManager struct {
	client *mongo.Client
}

func NewTxManager(client *mongo.Client) *TxManager {
	return &TxManager{client: client}
}

func (m *TxManager) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	// Mongo transactions require replica set; if unsupported, caller should not use this manager.
	session, err := m.client.StartSession()
	if err != nil {
		return err
	}
	defer session.EndSession(ctx)

	txCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	return mongo.WithSession(txCtx, session, func(sc mongo.SessionContext) error {
		if err := session.StartTransaction(); err != nil {
			if isTxUnsupported(err) {
				// Render/local dev often runs standalone Mongo; keep business behavior unchanged.
				return fn(ctx)
			}
			return err
		}

		if err := fn(sc); err != nil {
			_ = session.AbortTransaction(sc)
			if isTxUnsupported(err) {
				// Some standalone Mongo instances accept StartTransaction but reject subsequent ops.
				return fn(ctx)
			}
			return err
		}

		if err := session.CommitTransaction(sc); err != nil {
			_ = session.AbortTransaction(sc)
			if isTxUnsupported(err) {
				return fn(ctx)
			}
			return err
		}
		return nil
	})
}

func isTxUnsupported(err error) bool {
	if err == nil {
		return false
	}
	s := strings.ToLower(err.Error())
	return strings.Contains(s, "transaction numbers are only allowed on a replica set member") ||
		strings.Contains(s, "transactions are not supported") ||
		strings.Contains(s, "replica set") ||
		strings.Contains(s, "mongos")
}
