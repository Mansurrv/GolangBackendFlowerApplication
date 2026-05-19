package route

import (
	"context"
	"strings"
	"time"

	"FlowerApplication/internal/domain"
	"FlowerApplication/internal/usecase/errs"
)

type Repository interface {
	Create(ctx context.Context, r domain.Route) (domain.Route, error)
	GetByOrderID(ctx context.Context, orderID string) (domain.Route, error)
}

type Clock interface{ Now() time.Time }

type UseCase struct {
	repo  Repository
	clock Clock
}

func New(repo Repository, clock Clock) *UseCase {
	return &UseCase{repo: repo, clock: clock}
}

func (uc *UseCase) Create(ctx context.Context, orderID, startPoint, endPoint string) (domain.Route, error) {
	orderID = strings.TrimSpace(orderID)
	if orderID == "" {
		return domain.Route{}, errs.ErrValidation
	}
	now := uc.clock.Now()
	return uc.repo.Create(ctx, domain.Route{
		OrderID:    orderID,
		StartPoint: startPoint,
		EndPoint:   endPoint,
		CreatedAt:  now,
		UpdatedAt:  now,
	})
}

func (uc *UseCase) GetByOrderID(ctx context.Context, orderID string) (domain.Route, error) {
	orderID = strings.TrimSpace(orderID)
	if orderID == "" {
		return domain.Route{}, errs.ErrValidation
	}
	return uc.repo.GetByOrderID(ctx, orderID)
}

