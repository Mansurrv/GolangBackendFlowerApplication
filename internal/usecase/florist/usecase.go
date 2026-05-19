package florist

import (
	"context"
	"fmt"
	"strings"
	"time"

	"FlowerApplication/internal/domain"
	"FlowerApplication/internal/usecase/errs"
)

type UserRepository interface {
	GetByID(ctx context.Context, id string) (domain.User, error)
	UpdateFloristProfile(ctx context.Context, id string, patch ProfilePatch) (domain.User, error)
}

type FlowerStatsRepository interface {
	CountByFlorist(ctx context.Context, floristID string, available *bool) (int64, error)
	ListByFlorist(ctx context.Context, floristID string) ([]domain.Flower, error)
}

type OrderStatsRepository interface {
	CountByFlorist(ctx context.Context, floristID string, status *string) (int64, error)
	ListByFlorist(ctx context.Context, floristID string, status *string) ([]domain.Order, error)
}

type Clock interface{ Now() time.Time }

type UseCase struct {
	users  UserRepository
	flowers FlowerStatsRepository
	orders OrderStatsRepository
	clock  Clock
}

func New(users UserRepository, flowers FlowerStatsRepository, orders OrderStatsRepository, clock Clock) *UseCase {
	return &UseCase{users: users, flowers: flowers, orders: orders, clock: clock}
}

type ProfilePatch struct {
	ShopName    *string
	Phone       *string
	Address     *string
	Description *string
}

func (uc *UseCase) Profile(ctx context.Context, userID string) (domain.User, error) {
	u, err := uc.users.GetByID(ctx, strings.TrimSpace(userID))
	if err != nil {
		return domain.User{}, err
	}
	if string(u.Role) != "florist" {
		return domain.User{}, errs.ErrUnauthorized
	}
	return u, nil
}

func (uc *UseCase) UpdateProfile(ctx context.Context, userID string, patch ProfilePatch) (domain.User, error) {
	u, err := uc.users.GetByID(ctx, strings.TrimSpace(userID))
	if err != nil {
		return domain.User{}, err
	}
	if string(u.Role) != "florist" {
		return domain.User{}, errs.ErrUnauthorized
	}
	return uc.users.UpdateFloristProfile(ctx, userID, patch)
}

func (uc *UseCase) Statistics(ctx context.Context, userID string) (map[string]any, error) {
	u, err := uc.users.GetByID(ctx, strings.TrimSpace(userID))
	if err != nil {
		return nil, err
	}
	if string(u.Role) != "florist" {
		return nil, errs.ErrUnauthorized
	}
	floristID := u.ID

	totalFlowers, _ := uc.flowers.CountByFlorist(ctx, floristID, nil)
	avail := true
	availableFlowers, _ := uc.flowers.CountByFlorist(ctx, floristID, &avail)
	unavail := false
	soldOutFlowers, _ := uc.flowers.CountByFlorist(ctx, floristID, &unavail)

	totalOrders, _ := uc.orders.CountByFlorist(ctx, floristID, nil)
	pending := "pending"
	pendingOrders, _ := uc.orders.CountByFlorist(ctx, floristID, &pending)
	completed := "completed"
	completedOrders, _ := uc.orders.CountByFlorist(ctx, floristID, &completed)

	completedList, _ := uc.orders.ListByFlorist(ctx, floristID, &completed)
	totalRevenue := 0.0
	for _, o := range completedList {
		totalRevenue += o.TotalPrice
	}

	// сохраняем старый "плейсхолдер" контент
	return map[string]any{
		"success":             true,
		"totalFlowers":        totalFlowers,
		"availableFlowers":    availableFlowers,
		"soldOutFlowers":      soldOutFlowers,
		"totalOrders":         totalOrders,
		"pendingOrders":       pendingOrders,
		"completedOrders":     completedOrders,
		"totalRevenue":        fmt.Sprintf("%.2f", totalRevenue),
		"popularCategory":     "Roses",
		"mostExpensiveFlower": "Premium Orchid",
		"cheapestFlower":      "Basic Daisy",
	}, nil
}

func (uc *UseCase) Orders(ctx context.Context, userID string) ([]domain.Order, error) {
	u, err := uc.users.GetByID(ctx, strings.TrimSpace(userID))
	if err != nil {
		return nil, err
	}
	if string(u.Role) != "florist" {
		return nil, errs.ErrUnauthorized
	}
	return uc.orders.ListByFlorist(ctx, u.ID, nil)
}

func (uc *UseCase) Flowers(ctx context.Context, userID string) ([]domain.Flower, error) {
	u, err := uc.users.GetByID(ctx, strings.TrimSpace(userID))
	if err != nil {
		return nil, err
	}
	if string(u.Role) != "florist" {
		return nil, errs.ErrUnauthorized
	}
	return uc.flowers.ListByFlorist(ctx, u.ID)
}

