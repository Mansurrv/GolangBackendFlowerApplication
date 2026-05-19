package order_test

import (
	"context"
	"testing"
	"time"

	"FlowerApplication/internal/domain"
	"FlowerApplication/internal/usecase/events"
	"FlowerApplication/internal/usecase/order"
	"FlowerApplication/internal/usecase/order/mocks"
	"FlowerApplication/internal/usecase/tx"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestUseCase_Create(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 5, 19, 0, 0, 0, 123000000, time.UTC) // UnixNano%1000 == 0

	tests := []struct {
		name      string
		in        domain.Order
		stub      func(repo *mocks.MockRepository, flowers *mocks.MockFlowerFloristLookup, clock *mocks.MockClock)
		wantErr   bool
		wantCity  string
		wantTotal float64
		wantStatus string
		wantOrderNumberPrefix string
	}{
		{
			name:    "validation_user",
			in:      domain.Order{UserID: "", Items: []domain.OrderItemInline{{FlowerID: "f1", Quantity: 1, Price: 1}}},
			stub:    func(_ *mocks.MockRepository, _ *mocks.MockFlowerFloristLookup, _ *mocks.MockClock) {},
			wantErr: true,
		},
		{
			name:    "validation_items",
			in:      domain.Order{UserID: "u1", Items: nil},
			stub:    func(_ *mocks.MockRepository, _ *mocks.MockFlowerFloristLookup, _ *mocks.MockClock) {},
			wantErr: true,
		},
		{
			name: "derives_total_city_status_number_and_florist",
			in: domain.Order{
				UserID: "u1",
				Items: []domain.OrderItemInline{
					{FlowerID: "f1", Quantity: 2, Price: 3.5},
				},
			},
			stub: func(repo *mocks.MockRepository, flowers *mocks.MockFlowerFloristLookup, clock *mocks.MockClock) {
				clock.EXPECT().Now().Return(now)
				flowers.EXPECT().FloristIDByFlowerID(mock.Anything, "f1").Return("fl1", nil)
				repo.EXPECT().Create(mock.Anything, mock.MatchedBy(func(o domain.Order) bool {
					return o.City == "Unknown" &&
						o.TotalPrice == 7.0 &&
						o.Status == "pending" &&
						o.FloristID == "fl1" &&
						o.OrderNumber != ""
				})).RunAndReturn(func(_ context.Context, o domain.Order) (domain.Order, error) {
					o.ID = "id1"
					return o, nil
				})
			},
			wantErr: false,
			wantCity: "Unknown",
			wantTotal: 7.0,
			wantStatus: "pending",
			wantOrderNumberPrefix: "ORD-",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			repo := mocks.NewMockRepository(t)
			users := mocks.NewMockUserLiteLookup(t)
			flowers := mocks.NewMockFlowerFloristLookup(t)
			clock := mocks.NewMockClock(t)

			tt.stub(repo, flowers, clock)
			uc := order.New(repo, users, flowers, clock, events.NoopPublisher{}, tx.Manager(nil))

			out, err := uc.Create(context.Background(), tt.in)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			if tt.wantCity != "" {
				require.Equal(t, tt.wantCity, out.City)
			}
			if tt.wantTotal != 0 {
				require.Equal(t, tt.wantTotal, out.TotalPrice)
			}
			if tt.wantStatus != "" {
				require.Equal(t, tt.wantStatus, out.Status)
			}
			if tt.wantOrderNumberPrefix != "" {
				require.Contains(t, out.OrderNumber, tt.wantOrderNumberPrefix)
			}
		})
	}
}

func TestUseCase_PopulateForAPI_ItemsShape(t *testing.T) {
	t.Parallel()

	repo := mocks.NewMockRepository(t)
	users := mocks.NewMockUserLiteLookup(t)
	flowers := mocks.NewMockFlowerFloristLookup(t)
	clock := mocks.NewMockClock(t)

	uc := order.New(repo, users, flowers, clock, events.NoopPublisher{}, tx.Manager(nil))

	orders := []domain.Order{
		{
			ID: "o1", UserID: "u1",
			Items: []domain.OrderItemInline{{FlowerID: "f1", Quantity: 1, Price: 2.5}},
			CreatedAt: time.Now(),
		},
	}
	users.EXPECT().ByIDs(mock.Anything, mock.Anything).Return(map[string]domain.UserLite{
		"u1": {ID: "u1", Name: "N"},
	}, nil)

	out, err := uc.PopulateForAPI(context.Background(), orders, true, false, false)
	require.NoError(t, err)
	require.Len(t, out, 1)

	itemsAny := out[0]["items"]
	items, ok := itemsAny.([]map[string]any)
	require.True(t, ok)
	require.Len(t, items, 1)
	require.Equal(t, "f1", items[0]["flowerId"])
	require.Equal(t, 1, items[0]["quantity"])
	require.Equal(t, 2.5, items[0]["price"])
}
