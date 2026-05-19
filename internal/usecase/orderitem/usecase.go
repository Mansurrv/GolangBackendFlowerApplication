package orderitem

import (
	"context"
	"strings"
	"time"

	"FlowerApplication/internal/domain"
	"FlowerApplication/internal/usecase/errs"
)

type Repository interface {
	Create(ctx context.Context, item domain.OrderItem) (domain.OrderItem, error)
	ListByOrder(ctx context.Context, orderID string) ([]domain.OrderItem, error)
}

type FlowerLookup interface {
	ByIDs(ctx context.Context, ids []string) (map[string]domain.Flower, error)
}

type Clock interface{ Now() time.Time }

type UseCase struct {
	repo   Repository
	flowers FlowerLookup
	clock  Clock
}

func New(repo Repository, flowers FlowerLookup, clock Clock) *UseCase {
	return &UseCase{repo: repo, flowers: flowers, clock: clock}
}

func (uc *UseCase) Create(ctx context.Context, orderID, flowerID string, qty int, price float64) (domain.OrderItem, error) {
	orderID = strings.TrimSpace(orderID)
	flowerID = strings.TrimSpace(flowerID)
	if orderID == "" || flowerID == "" {
		return domain.OrderItem{}, errs.ErrValidation
	}
	now := uc.clock.Now()
	return uc.repo.Create(ctx, domain.OrderItem{
		OrderID:   orderID,
		FlowerID:  flowerID,
		Quantity:  qty,
		Price:     price,
		CreatedAt: now,
		UpdatedAt: now,
	})
}

func (uc *UseCase) ListByOrder(ctx context.Context, orderID string) ([]domain.OrderItem, error) {
	orderID = strings.TrimSpace(orderID)
	if orderID == "" {
		return nil, errs.ErrValidation
	}
	return uc.repo.ListByOrder(ctx, orderID)
}

func (uc *UseCase) PopulateForAPI(ctx context.Context, items []domain.OrderItem) ([]map[string]any, error) {
	flowerIDs := make([]string, 0, len(items))
	for _, it := range items {
		if it.FlowerID != "" {
			flowerIDs = append(flowerIDs, it.FlowerID)
		}
	}
	flowerMap := map[string]domain.Flower{}
	var err error
	if uc.flowers != nil && len(flowerIDs) > 0 {
		flowerMap, err = uc.flowers.ByIDs(ctx, flowerIDs)
		if err != nil {
			return nil, err
		}
	}

	out := make([]map[string]any, 0, len(items))
	for _, it := range items {
		flowerValue := any(it.FlowerID)
		if fl, ok := flowerMap[it.FlowerID]; ok {
			flowerValue = map[string]any{
				"_id":         fl.ID,
				"name":        fl.Name,
				"price":       fl.Price,
				"description": fl.Description,
				"image_url":   fl.ImageURL,
				"available":   fl.Available,
				"categoryId":  fl.CategoryID,
				"floristId":   fl.FloristID,
				"city":        fl.City,
				"createdAt":   fl.CreatedAt,
				"updatedAt":   fl.UpdatedAt,
			}
		}
		out = append(out, map[string]any{
			"_id":       it.ID,
			"orderId":   it.OrderID,
			"flowerId":  flowerValue,
			"quantity":  it.Quantity,
			"price":     it.Price,
			"createdAt": it.CreatedAt,
			"updatedAt": it.UpdatedAt,
		})
	}
	return out, nil
}

