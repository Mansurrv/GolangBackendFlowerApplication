package flower_test

import (
	"context"
	"testing"
	"time"

	"FlowerApplication/internal/domain"
	"FlowerApplication/internal/usecase/flower"
	"FlowerApplication/internal/usecase/flower/mocks"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestUseCase_PopulateForAPI(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 5, 19, 0, 0, 0, 0, time.UTC)
	flowers := []domain.Flower{
		{ID: "f1", Name: "A", CategoryID: "c1", FloristID: "u1", CreatedAt: now, UpdatedAt: now},
		{ID: "f2", Name: "B", CategoryID: "", FloristID: "", CreatedAt: now, UpdatedAt: now},
	}

	t.Run("with_lookups", func(t *testing.T) {
		t.Parallel()

		repo := mocks.NewMockRepository(t)
		cats := mocks.NewMockCategoryLookup(t)
		users := mocks.NewMockUserLiteLookup(t)

		cats.EXPECT().ByIDs(mock.Anything, mock.Anything).Return(map[string]domain.Category{
			"c1": {ID: "c1", Name: "Roses"},
		}, nil)
		users.EXPECT().ByIDs(mock.Anything, mock.Anything).Return(map[string]domain.UserLite{
			"u1": {ID: "u1", Name: "Florist"},
		}, nil)

		uc := flower.New(repo, cats, users)
		out, err := uc.PopulateForAPI(context.Background(), flowers, true, true)
		require.NoError(t, err)
		require.Len(t, out, 2)

		require.Equal(t, "f1", out[0]["_id"])
		require.IsType(t, map[string]any{}, out[0]["categoryId"])
		require.IsType(t, map[string]any{}, out[0]["floristId"])
		require.Equal(t, "f2", out[1]["_id"])
		require.Nil(t, out[1]["categoryId"])
		require.Nil(t, out[1]["floristId"])
	})

	t.Run("without_lookups", func(t *testing.T) {
		t.Parallel()

		repo := mocks.NewMockRepository(t)
		uc := flower.New(repo, nil, nil)
		out, err := uc.PopulateForAPI(context.Background(), flowers, true, true)
		require.NoError(t, err)
		require.Len(t, out, 2)

		// stays as ids (strings) when no lookups
		require.Equal(t, "c1", out[0]["categoryId"])
		require.Equal(t, "u1", out[0]["floristId"])
		require.Nil(t, out[1]["categoryId"])
		require.Nil(t, out[1]["floristId"])
	})
}

