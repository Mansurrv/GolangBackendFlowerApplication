package flower

import (
	"context"
	"strings"

	"FlowerApplication/internal/domain"
)

type Repository interface {
	Create(ctx context.Context, f domain.Flower) (domain.Flower, error)
	List(ctx context.Context, q ListQuery) ([]domain.Flower, error)
	AdvancedSearch(ctx context.Context, q AdvancedSearchQuery) ([]domain.Flower, error)
	Search(ctx context.Context, q SearchQuery) ([]domain.Flower, error)
	Popular(ctx context.Context, limit int64) ([]domain.Flower, error)
	ByCategory(ctx context.Context, categoryID string, q ListQuery) ([]domain.Flower, error)
	ByCity(ctx context.Context, city string, q ListQuery) ([]domain.Flower, error)
	Update(ctx context.Context, id string, patch UpdatePatch) (domain.Flower, error)
	Delete(ctx context.Context, id string) error
	GetByID(ctx context.Context, id string) (domain.Flower, error)
}

type CategoryLookup interface {
	ByIDs(ctx context.Context, ids []string) (map[string]domain.Category, error)
}

type UserLiteLookup interface {
	ByIDs(ctx context.Context, ids []string) (map[string]domain.UserLite, error)
}

type UseCase struct {
	repo      Repository
	categories CategoryLookup
	users     UserLiteLookup
}

func New(repo Repository, categories CategoryLookup, users UserLiteLookup) *UseCase {
	return &UseCase{repo: repo, categories: categories, users: users}
}

type ListQuery struct {
	Q         string
	CategoryID string
	FloristID string
	City      string
	Available *bool
	MinPrice  *float64
	MaxPrice  *float64
	Sort      string
	Fields    string
}

type AdvancedSearchQuery struct {
	Q        string
	Category string
	Available *bool
	MinPrice *float64
	MaxPrice *float64
}

type SearchQuery struct {
	Q string
}

type UpdatePatch struct {
	Name        *string
	Price       *float64
	Description *string
	ImageURL    *string
	Available   *bool
	CategoryID  *string
	FloristID   *string
	City        *string
}

func (uc *UseCase) Create(ctx context.Context, f domain.Flower) (domain.Flower, error) {
	return uc.repo.Create(ctx, f)
}

func (uc *UseCase) List(ctx context.Context, q ListQuery) ([]domain.Flower, error) {
	q.Q = strings.TrimSpace(q.Q)
	q.City = strings.TrimSpace(q.City)
	return uc.repo.List(ctx, q)
}

func (uc *UseCase) AdvancedSearch(ctx context.Context, q AdvancedSearchQuery) ([]domain.Flower, error) {
	q.Q = strings.TrimSpace(q.Q)
	q.Category = strings.TrimSpace(q.Category)
	return uc.repo.AdvancedSearch(ctx, q)
}

func (uc *UseCase) Search(ctx context.Context, q SearchQuery) ([]domain.Flower, error) {
	q.Q = strings.TrimSpace(q.Q)
	return uc.repo.Search(ctx, q)
}

func (uc *UseCase) Popular(ctx context.Context, limit int64) ([]domain.Flower, error) {
	if limit <= 0 {
		limit = 10
	}
	return uc.repo.Popular(ctx, limit)
}

func (uc *UseCase) ByCategory(ctx context.Context, categoryID string, q ListQuery) ([]domain.Flower, error) {
	return uc.repo.ByCategory(ctx, strings.TrimSpace(categoryID), q)
}

func (uc *UseCase) ByCity(ctx context.Context, city string, q ListQuery) ([]domain.Flower, error) {
	return uc.repo.ByCity(ctx, strings.TrimSpace(city), q)
}

func (uc *UseCase) Update(ctx context.Context, id string, patch UpdatePatch) (domain.Flower, error) {
	return uc.repo.Update(ctx, strings.TrimSpace(id), patch)
}

func (uc *UseCase) Delete(ctx context.Context, id string) error {
	return uc.repo.Delete(ctx, strings.TrimSpace(id))
}

func (uc *UseCase) Get(ctx context.Context, id string) (domain.Flower, error) {
	return uc.repo.GetByID(ctx, strings.TrimSpace(id))
}

// PopulateForAPI returns a map slice matching the existing HTTP JSON contract (categoryId/floristId populated).
func (uc *UseCase) PopulateForAPI(ctx context.Context, flowers []domain.Flower, withCategory bool, withFlorist bool) ([]map[string]any, error) {
	categoryIDs := make([]string, 0)
	floristIDs := make([]string, 0)

	if withCategory || withFlorist {
		for _, f := range flowers {
			if withCategory && f.CategoryID != "" {
				categoryIDs = append(categoryIDs, f.CategoryID)
			}
			if withFlorist && f.FloristID != "" {
				floristIDs = append(floristIDs, f.FloristID)
			}
		}
	}

	categoryMap := map[string]domain.Category{}
	floristMap := map[string]domain.UserLite{}
	var err error
	if withCategory && len(categoryIDs) > 0 && uc.categories != nil {
		categoryMap, err = uc.categories.ByIDs(ctx, categoryIDs)
		if err != nil {
			return nil, err
		}
	}
	if withFlorist && len(floristIDs) > 0 && uc.users != nil {
		floristMap, err = uc.users.ByIDs(ctx, floristIDs)
		if err != nil {
			return nil, err
		}
	}

	out := make([]map[string]any, 0, len(flowers))
	for _, f := range flowers {
		var categoryValue any = f.CategoryID
		if f.CategoryID == "" {
			categoryValue = nil
		}
		if withCategory {
			if c, ok := categoryMap[f.CategoryID]; ok {
				categoryValue = map[string]any{
					"_id":  c.ID,
					"name": c.Name,
				}
			}
		}

		var floristValue any = f.FloristID
		if f.FloristID == "" {
			floristValue = nil
		}
		if withFlorist {
			if u, ok := floristMap[f.FloristID]; ok {
				floristValue = map[string]any{
					"_id":          u.ID,
					"name":         u.Name,
					"email":        u.Email,
					"phone":        u.Phone,
					"city":         u.City,
					"shopName":     u.ShopName,
					"profileImage": u.ProfileImage,
					"lastActivity": u.LastActivity,
					"vehicleType":  u.VehicleType,
				}
			}
		}

		out = append(out, map[string]any{
			"_id":         f.ID,
			"name":        f.Name,
			"price":       f.Price,
			"description": f.Description,
			"image_url":   f.ImageURL,
			"available":   f.Available,
			"categoryId":  categoryValue,
			"floristId":   floristValue,
			"city":        f.City,
			"createdAt":   f.CreatedAt,
			"updatedAt":   f.UpdatedAt,
		})
	}
	return out, nil
}

