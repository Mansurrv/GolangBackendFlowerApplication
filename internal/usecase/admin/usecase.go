package admin

import (
	"context"
	"strings"
	"time"

	"FlowerApplication/internal/domain"
	"FlowerApplication/internal/usecase/errs"
)

type UserRepository interface {
	AdminList(ctx context.Context, q ListQuery) ([]domain.User, error)
	AdminUpdate(ctx context.Context, id string, updates map[string]any) (domain.User, error)
	DeleteByID(ctx context.Context, id string) (deleted bool, err error)
}

type Clock interface{ Now() time.Time }

type UseCase struct {
	users UserRepository
	clock Clock
}

func New(users UserRepository, clock Clock) *UseCase {
	return &UseCase{users: users, clock: clock}
}

type ListQuery struct {
	Role   string
	Status string
	Q      string
	Sort   string
	Fields string
}

func (uc *UseCase) ListUsers(ctx context.Context, q ListQuery) ([]domain.User, error) {
	q.Role = strings.TrimSpace(q.Role)
	q.Status = strings.TrimSpace(q.Status)
	q.Q = strings.TrimSpace(q.Q)
	return uc.users.AdminList(ctx, q)
}

func (uc *UseCase) UpdateUser(ctx context.Context, id string, updates map[string]any) (domain.User, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return domain.User{}, errs.ErrValidation
	}

	allowed := map[string]bool{
		"name":        true,
		"email":       true,
		"city":        true,
		"phone":       true,
		"shopName":    true,
		"address":     true,
		"description": true,
		"status":      true,
		"role":        true,
	}

	clean := map[string]any{}
	for k, v := range updates {
		if !allowed[k] {
			continue
		}
		clean[k] = v
	}
	if role, ok := clean["role"].(string); ok {
		validRoles := map[string]bool{"user": true, "admin": true, "florist": true, "deliver": true}
		if !validRoles[role] {
			return domain.User{}, errs.ErrValidation
		}
	}
	if status, ok := clean["status"].(string); ok {
		validStatuses := map[string]bool{"active": true, "inactive": true}
		if !validStatuses[status] {
			return domain.User{}, errs.ErrValidation
		}
	}
	if len(clean) == 0 {
		return domain.User{}, errs.ErrValidation
	}
	clean["updatedAt"] = uc.clock.Now()
	return uc.users.AdminUpdate(ctx, id, clean)
}

func (uc *UseCase) DeleteUser(ctx context.Context, id string) (bool, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return false, errs.ErrValidation
	}
	return uc.users.DeleteByID(ctx, id)
}

