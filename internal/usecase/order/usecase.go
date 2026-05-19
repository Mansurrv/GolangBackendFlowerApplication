package order

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"FlowerApplication/internal/domain"
	"FlowerApplication/internal/usecase/events"
	"FlowerApplication/internal/usecase/errs"
	"FlowerApplication/internal/usecase/tx"
)

type Repository interface {
	Create(ctx context.Context, o domain.Order) (domain.Order, error)
	List(ctx context.Context, q ListQuery) ([]domain.Order, error)
	UpdateFields(ctx context.Context, id string, fields UpdateFields) (domain.Order, error)
	Delete(ctx context.Context, id string) error
	ListMissingFlorist(ctx context.Context) ([]domain.Order, error)
	SetFlorist(ctx context.Context, id string, floristID string) error
}

type UserLiteLookup interface {
	ByIDs(ctx context.Context, ids []string) (map[string]domain.UserLite, error)
}

type FlowerFloristLookup interface {
	FloristIDByFlowerID(ctx context.Context, flowerID string) (string, error)
}

type Clock interface {
	Now() time.Time
}

type UseCase struct {
	repo    Repository
	users   UserLiteLookup
	flowers FlowerFloristLookup
	clock   Clock
	events  events.Publisher
	tx      tx.Manager
}

func New(repo Repository, users UserLiteLookup, flowers FlowerFloristLookup, clock Clock, eventsPublisher events.Publisher, txManager tx.Manager) *UseCase {
	if eventsPublisher == nil {
		eventsPublisher = events.NoopPublisher{}
	}
	return &UseCase{repo: repo, users: users, flowers: flowers, clock: clock, events: eventsPublisher, tx: txManager}
}

type ListQuery struct {
	Status    string
	UserID    string
	FloristID string
	DeliverID string
	FlowerID  string
	AvailableOnly bool // for handleAvailableOrders
	Sort      string
	Fields    string
}

type UpdateFields struct {
	Status    *string
	DeliverID *string
	FloristID *string
}

func (uc *UseCase) Create(ctx context.Context, o domain.Order) (domain.Order, error) {
	if strings.TrimSpace(o.UserID) == "" {
		return domain.Order{}, errs.ErrValidation
	}
	if len(o.Items) == 0 {
		return domain.Order{}, errs.ErrValidation
	}
	if strings.TrimSpace(o.City) == "" {
		o.City = "Unknown"
	}

	if o.TotalPrice <= 0 {
		total := 0.0
		for _, item := range o.Items {
			if item.Quantity > 0 && item.Price > 0 {
				total += float64(item.Quantity) * item.Price
			}
		}
		if total > 0 {
			o.TotalPrice = total
		}
	}

	if o.FloristID == "" && len(o.Items) > 0 && uc.flowers != nil {
		firstFlowerID := strings.TrimSpace(o.Items[0].FlowerID)
		if firstFlowerID != "" {
			if floristID, err := uc.flowers.FloristIDByFlowerID(ctx, firstFlowerID); err == nil && floristID != "" {
				o.FloristID = floristID
			}
		}
	}

	if o.Status == "" {
		o.Status = "pending"
	}
	if o.OrderNumber == "" {
		randomSuffix := uc.clock.Now().UnixNano() % 1000
		o.OrderNumber = "ORD-" + uc.clock.Now().Format("20060102150405") + "-" + strconv.FormatInt(randomSuffix, 10)
	}
	if o.CreatedAt.IsZero() {
		o.CreatedAt = uc.clock.Now()
	}

	var created domain.Order
	var err error
	if uc.tx != nil {
		err = uc.tx.WithinTx(ctx, func(txCtx context.Context) error {
			var c domain.Order
			c, err = uc.repo.Create(txCtx, o)
			if err != nil {
				return err
			}
			created = c
			return nil
		})
	} else {
		created, err = uc.repo.Create(ctx, o)
	}
	if err != nil {
		return domain.Order{}, err
	}

	// Best-effort: publishing must not affect the business result.
	if uc.events != nil {
		if payload, mErr := json.Marshal(map[string]any{
			"orderId":    created.ID,
			"userId":     created.UserID,
			"floristId":  created.FloristID,
			"deliverId":  created.DeliverID,
			"status":     created.Status,
			"totalPrice": created.TotalPrice,
			"city":       created.City,
			"createdAt":  created.CreatedAt.Unix(),
		}); mErr == nil {
			_ = uc.events.Publish(ctx, "flowerapp.order.created", payload)
		}
	}

	return created, nil
}

func (uc *UseCase) List(ctx context.Context, q ListQuery) ([]domain.Order, error) {
	q.Status = strings.TrimSpace(q.Status)
	q.UserID = strings.TrimSpace(q.UserID)
	q.FloristID = strings.TrimSpace(q.FloristID)
	q.DeliverID = strings.TrimSpace(q.DeliverID)
	q.FlowerID = strings.TrimSpace(q.FlowerID)
	return uc.repo.List(ctx, q)
}

func (uc *UseCase) Update(ctx context.Context, id string, fields UpdateFields) (domain.Order, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return domain.Order{}, errs.ErrValidation
	}
	return uc.repo.UpdateFields(ctx, id, fields)
}

func (uc *UseCase) Delete(ctx context.Context, id string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return errs.ErrValidation
	}
	return uc.repo.Delete(ctx, id)
}

func (uc *UseCase) ListMissingFlorist(ctx context.Context) ([]domain.Order, error) {
	return uc.repo.ListMissingFlorist(ctx)
}

func (uc *UseCase) FixMissingFlorist(ctx context.Context) (updated int, errsOut []map[string]any, err error) {
	orders, err := uc.repo.ListMissingFlorist(ctx)
	if err != nil {
		return 0, nil, err
	}

	errorsList := make([]map[string]any, 0)
	updatedCount := 0
	for _, o := range orders {
		if len(o.Items) == 0 {
			continue
		}
		firstFlowerID := strings.TrimSpace(o.Items[0].FlowerID)
		if firstFlowerID == "" {
			errorsList = append(errorsList, map[string]any{"orderId": o.ID, "error": "invalid flowerId"})
			continue
		}
		floristID, err := uc.flowers.FloristIDByFlowerID(ctx, firstFlowerID)
		if err != nil {
			errorsList = append(errorsList, map[string]any{"orderId": o.ID, "error": err.Error()})
			continue
		}
		if floristID == "" {
			continue
		}
		if err := uc.repo.SetFlorist(ctx, o.ID, floristID); err != nil {
			errorsList = append(errorsList, map[string]any{"orderId": o.ID, "error": err.Error()})
			continue
		}
		updatedCount++
	}

	return updatedCount, errorsList, nil
}

// PopulateForAPI matches existing HTTP contract: userId/floristId/deliverId are populated with user lite objects when available.
func (uc *UseCase) PopulateForAPI(ctx context.Context, orders []domain.Order, withUser bool, withFlorist bool, withDeliver bool) ([]map[string]any, error) {
	idList := make([]string, 0)
	if withUser || withFlorist || withDeliver {
		for _, o := range orders {
			if withUser && strings.TrimSpace(o.UserID) != "" {
				idList = append(idList, o.UserID)
			}
			if withFlorist && strings.TrimSpace(o.FloristID) != "" {
				idList = append(idList, o.FloristID)
			}
			if withDeliver && strings.TrimSpace(o.DeliverID) != "" {
				idList = append(idList, o.DeliverID)
			}
		}
	}

	userMap := map[string]domain.UserLite{}
	var err error
	if len(idList) > 0 && uc.users != nil {
		userMap, err = uc.users.ByIDs(ctx, idList)
		if err != nil {
			return nil, err
		}
	}

	out := make([]map[string]any, 0, len(orders))
	for _, o := range orders {
		userValue := any(o.UserID)
		if withUser {
			if u, ok := userMap[o.UserID]; ok {
				userValue = map[string]any{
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

		floristValue := any(o.FloristID)
		if withFlorist {
			if u, ok := userMap[o.FloristID]; ok {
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

		deliverValue := any(o.DeliverID)
		if withDeliver {
			if u, ok := userMap[o.DeliverID]; ok {
				deliverValue = map[string]any{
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
			"_id":             o.ID,
			"userId":          userValue,
			"floristId":       floristValue,
			"deliverId":       deliverValue,
			"status":          o.Status,
			"totalPrice":      o.TotalPrice,
			"city":            o.City,
			"orderNumber":     o.OrderNumber,
			"deliveryAddress": o.DeliveryAddress,
			"items": func() any {
				items := make([]map[string]any, 0, len(o.Items))
				for _, it := range o.Items {
					items = append(items, map[string]any{
						"flowerId":  it.FlowerID,
						"quantity":  it.Quantity,
						"price":     it.Price,
					})
				}
				return items
			}(),
			"createdAt":       o.CreatedAt,
		})
	}
	return out, nil
}
