package favorite

import (
	"context"
	"strings"
	"time"

	"FlowerApplication/internal/domain"
	"FlowerApplication/internal/usecase/errs"
)

type Repository interface {
	Create(ctx context.Context, f domain.Favorite) (domain.Favorite, error)
	ListByUser(ctx context.Context, userID string) ([]domain.Favorite, error)
	Delete(ctx context.Context, id string) error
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

func (uc *UseCase) Create(ctx context.Context, userID, flowerID string) (domain.Favorite, error) {
	userID = strings.TrimSpace(userID)
	flowerID = strings.TrimSpace(flowerID)
	if userID == "" || flowerID == "" {
		return domain.Favorite{}, errs.ErrValidation
	}
	now := uc.clock.Now()
	return uc.repo.Create(ctx, domain.Favorite{UserID: userID, FlowerID: flowerID, CreatedAt: now, UpdatedAt: now})
}

func (uc *UseCase) ListByUser(ctx context.Context, userID string) ([]domain.Favorite, error) {
	return uc.repo.ListByUser(ctx, strings.TrimSpace(userID))
}

func (uc *UseCase) Delete(ctx context.Context, id string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return errs.ErrValidation
	}
	return uc.repo.Delete(ctx, id)
}

func (uc *UseCase) PopulateForAPI(ctx context.Context, favorites []domain.Favorite) ([]map[string]any, error) {
	flowerIDs := make([]string, 0, len(favorites))
	for _, f := range favorites {
		if f.FlowerID != "" {
			flowerIDs = append(flowerIDs, f.FlowerID)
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

	out := make([]map[string]any, 0, len(favorites))
	for _, fav := range favorites {
		flowerValue := any(fav.FlowerID)
		if fl, ok := flowerMap[fav.FlowerID]; ok {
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
			"_id":       fav.ID,
			"userId":    fav.UserID,
			"flowerId":  flowerValue,
			"createdAt": fav.CreatedAt,
			"updatedAt": fav.UpdatedAt,
		})
	}
	return out, nil
}

