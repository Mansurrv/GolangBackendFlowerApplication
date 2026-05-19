package city

import (
	"context"
	"strings"
	"time"

	"FlowerApplication/internal/domain"
	"FlowerApplication/internal/usecase/errs"
)

type Repository interface {
	GetByName(ctx context.Context, name string) (domain.City, error)
	Create(ctx context.Context, city domain.City) (domain.City, error)
	List(ctx context.Context, opts ListOptions) ([]domain.City, error)
}

type Clock interface {
	Now() time.Time
}

type UseCase struct {
	repo  Repository
	clock Clock
}

func New(repo Repository, clock Clock) *UseCase {
	return &UseCase{repo: repo, clock: clock}
}

type ListOptions struct {
	Sort  string
	Skip  int64
	Limit int64
}

func (uc *UseCase) List(ctx context.Context, opts ListOptions) ([]domain.City, error) {
	return uc.repo.List(ctx, opts)
}

func (uc *UseCase) Create(ctx context.Context, name string) (domain.City, error) {
	name = strings.TrimSpace(name)
	c := domain.City{Name: name}
	if err := c.Validate(); err != nil {
		return domain.City{}, errs.ErrValidation
	}

	_, err := uc.repo.GetByName(ctx, name)
	if err == nil {
		return domain.City{}, errs.ErrAlreadyExists
	}
	if err != nil && err != errs.ErrNotFound {
		return domain.City{}, err
	}

	now := uc.clock.Now()
	c.CreatedAt = now
	c.UpdatedAt = now
	return uc.repo.Create(ctx, c)
}

