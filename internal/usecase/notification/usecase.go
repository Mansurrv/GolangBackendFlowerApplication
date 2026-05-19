package notification

import (
	"context"
	"strings"
	"time"

	"FlowerApplication/internal/domain"
	"FlowerApplication/internal/usecase/errs"
)

type Repository interface {
	Create(ctx context.Context, n domain.Notification) (domain.Notification, error)
	ListByToUser(ctx context.Context, toUserID string) ([]domain.Notification, error)
	Delete(ctx context.Context, id string) (bool, error)
}

type UserLiteLookup interface {
	ByIDs(ctx context.Context, ids []string) (map[string]domain.UserLite, error)
}

type Clock interface{ Now() time.Time }

type UseCase struct {
	repo  Repository
	users UserLiteLookup
	clock Clock
}

func New(repo Repository, users UserLiteLookup, clock Clock) *UseCase {
	return &UseCase{repo: repo, users: users, clock: clock}
}

func (uc *UseCase) Create(ctx context.Context, toUser, fromUser, message string) (domain.Notification, error) {
	message = strings.TrimSpace(message)
	toUser = strings.TrimSpace(toUser)
	fromUser = strings.TrimSpace(fromUser)
	if message == "" || toUser == "" || fromUser == "" {
		return domain.Notification{}, errs.ErrValidation
	}
	return uc.repo.Create(ctx, domain.Notification{
		ToUser:    toUser,
		FromUser:  fromUser,
		Message:   message,
		CreatedAt: uc.clock.Now().Unix(),
	})
}

func (uc *UseCase) List(ctx context.Context, toUser string) ([]domain.Notification, error) {
	toUser = strings.TrimSpace(toUser)
	if toUser == "" {
		return nil, errs.ErrValidation
	}
	return uc.repo.ListByToUser(ctx, toUser)
}

func (uc *UseCase) Delete(ctx context.Context, id string) (bool, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return false, errs.ErrValidation
	}
	return uc.repo.Delete(ctx, id)
}

func (uc *UseCase) PopulateForAPI(ctx context.Context, notifications []domain.Notification) ([]map[string]any, error) {
	fromIDs := make([]string, 0, len(notifications))
	for _, n := range notifications {
		if n.FromUser != "" {
			fromIDs = append(fromIDs, n.FromUser)
		}
	}

	userMap := map[string]domain.UserLite{}
	var err error
	if uc.users != nil && len(fromIDs) > 0 {
		userMap, err = uc.users.ByIDs(ctx, fromIDs)
		if err != nil {
			return nil, err
		}
	}

	out := make([]map[string]any, 0, len(notifications))
	for _, n := range notifications {
		fromValue := any(n.FromUser)
		if u, ok := userMap[n.FromUser]; ok {
			fromValue = map[string]any{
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
		out = append(out, map[string]any{
			"_id":        n.ID,
			"from_user":  fromValue,
			"to_user":    n.ToUser,
			"message":    n.Message,
			"created_at": n.CreatedAt,
		})
	}
	return out, nil
}

