package user

import (
	"context"
	"strings"
	"time"

	"FlowerApplication/internal/domain"
	"FlowerApplication/internal/usecase/errs"
)

type Repository interface {
	List(ctx context.Context, q ListQuery) ([]domain.User, error)
	GetByID(ctx context.Context, id string) (domain.User, error)
	UpdateProfile(ctx context.Context, id string, patch ProfilePatch) (domain.User, error)
}

type Clock interface{ Now() time.Time }

type UseCase struct {
	repo  Repository
	clock Clock
}

func New(repo Repository, clock Clock) *UseCase {
	return &UseCase{repo: repo, clock: clock}
}

type ListQuery struct {
	Q     string
	Email string
	Role  string
	Sort  string
	Fields string
}

type ProfilePatch struct {
	Name  *string
	City  *string
	Phone *string
}

func (uc *UseCase) List(ctx context.Context, q ListQuery) ([]domain.User, error) {
	q.Q = strings.TrimSpace(q.Q)
	q.Email = strings.TrimSpace(q.Email)
	q.Role = strings.TrimSpace(q.Role)
	return uc.repo.List(ctx, q)
}

func (uc *UseCase) Get(ctx context.Context, id string) (domain.User, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return domain.User{}, errs.ErrValidation
	}
	return uc.repo.GetByID(ctx, id)
}

func (uc *UseCase) UpdateProfile(ctx context.Context, id string, patch ProfilePatch) (domain.User, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return domain.User{}, errs.ErrValidation
	}
	if patch.Name != nil {
		n := strings.TrimSpace(*patch.Name)
		patch.Name = &n
	}
	if patch.City != nil {
		c := strings.TrimSpace(*patch.City)
		patch.City = &c
	}
	if patch.Phone != nil {
		p := strings.TrimSpace(*patch.Phone)
		patch.Phone = &p
	}
	return uc.repo.UpdateProfile(ctx, id, patch)
}

