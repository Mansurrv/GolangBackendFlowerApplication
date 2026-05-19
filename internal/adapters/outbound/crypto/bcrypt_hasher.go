package crypto

import (
	"context"

	"FlowerApplication/internal/usecase/errs"
	"golang.org/x/crypto/bcrypt"
)

type BcryptHasher struct {
	cost int
}

func NewBcryptHasher(cost int) *BcryptHasher {
	if cost == 0 {
		cost = 10
	}
	return &BcryptHasher{cost: cost}
}

func (h *BcryptHasher) Hash(ctx context.Context, password string) (string, error) {
	_ = ctx
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), h.cost)
	if err != nil {
		return "", errs.ErrHashFailed
	}
	return string(hashed), nil
}

func (h *BcryptHasher) Compare(ctx context.Context, passwordHash string, password string) error {
	_ = ctx
	return bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(password))
}
