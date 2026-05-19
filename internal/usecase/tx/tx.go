package tx

import "context"

// Manager defines a transaction boundary at the usecase level without exposing DB types.
type Manager interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}

