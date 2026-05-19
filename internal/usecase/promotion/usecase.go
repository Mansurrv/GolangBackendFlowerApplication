package promotion

import (
	"context"
	"strings"
	"time"

	"FlowerApplication/internal/domain"
	"FlowerApplication/internal/usecase/errs"
)

type Repository interface {
	List(ctx context.Context, includeAll bool, sort string, fields string) ([]domain.Promotion, error)
	Create(ctx context.Context, p domain.Promotion) (domain.Promotion, error)
	Delete(ctx context.Context, id string) (deleted bool, err error)
}

type Clock interface{ Now() time.Time }

type UseCase struct {
	repo  Repository
	clock Clock
}

func New(repo Repository, clock Clock) *UseCase {
	return &UseCase{repo: repo, clock: clock}
}

func (uc *UseCase) List(ctx context.Context, includeAll bool, sort string, fields string) ([]domain.Promotion, error) {
	return uc.repo.List(ctx, includeAll, sort, fields)
}

func (uc *UseCase) Create(ctx context.Context, title, subtitle, imageURL string, isActive bool, sortOrder int) (domain.Promotion, error) {
	title = strings.TrimSpace(title)
	imageURL = strings.TrimSpace(imageURL)
	if title == "" || imageURL == "" {
		return domain.Promotion{}, errs.ErrValidation
	}
	now := uc.clock.Now()
	p := domain.Promotion{
		Title:     title,
		Subtitle:  strings.TrimSpace(subtitle),
		ImageURL:  imageURL,
		IsActive:  isActive,
		SortOrder: sortOrder,
		CreatedAt: now,
		UpdatedAt: now,
	}
	return uc.repo.Create(ctx, p)
}

func (uc *UseCase) Delete(ctx context.Context, id string) (bool, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return false, errs.ErrValidation
	}
	return uc.repo.Delete(ctx, id)
}

