package category

import (
	"context"

	"FlowerApplication/internal/domain"
	"FlowerApplication/internal/usecase/errs"
)

type Repository interface {
	Create(ctx context.Context, name string) (domain.Category, error)
	List(ctx context.Context, opts ListOptions) ([]domain.Category, error)
	GetByID(ctx context.Context, id string) (domain.Category, error)
	DeleteByID(ctx context.Context, id string) error
}

type UseCase struct {
	repo Repository
}

func New(repo Repository) *UseCase {
	return &UseCase{repo: repo}
}

type ListOptions struct {
	Sort string
	Skip int64
	Limit int64
}

func (uc *UseCase) Create(ctx context.Context, name string) (domain.Category, error) {
	c := domain.Category{Name: name}
	if err := c.Validate(); err != nil {
		return domain.Category{}, errs.ErrValidation
	}
	return uc.repo.Create(ctx, c.Name)
}

func (uc *UseCase) List(ctx context.Context, opts ListOptions) ([]domain.Category, error) {
	return uc.repo.List(ctx, opts)
}

func (uc *UseCase) Get(ctx context.Context, id string) (domain.Category, error) {
	if id == "" {
		return domain.Category{}, errs.ErrValidation
	}
	return uc.repo.GetByID(ctx, id)
}

func (uc *UseCase) Delete(ctx context.Context, id string) error {
	if id == "" {
		return errs.ErrValidation
	}
	return uc.repo.DeleteByID(ctx, id)
}

