package cache

import (
	"context"
	"testing"

	"FlowerApplication/internal/adapters/outbound/cache/redis"
	"FlowerApplication/internal/domain"
	"FlowerApplication/internal/usecase/flower"

	"github.com/alicebob/miniredis/v2"
	"github.com/stretchr/testify/require"
)

type fakeFlowerRepo struct {
	listCalls int
	out       []domain.Flower
}

func (f *fakeFlowerRepo) Create(ctx context.Context, fl domain.Flower) (domain.Flower, error) {
	_ = ctx
	return fl, nil
}
func (f *fakeFlowerRepo) Update(ctx context.Context, id string, patch flower.UpdatePatch) (domain.Flower, error) {
	_ = ctx
	_ = id
	_ = patch
	return domain.Flower{ID: id}, nil
}
func (f *fakeFlowerRepo) Delete(ctx context.Context, id string) error {
	_ = ctx
	_ = id
	return nil
}
func (f *fakeFlowerRepo) GetByID(ctx context.Context, id string) (domain.Flower, error) {
	_ = ctx
	return domain.Flower{ID: id}, nil
}
func (f *fakeFlowerRepo) List(ctx context.Context, q flower.ListQuery) ([]domain.Flower, error) {
	_ = ctx
	_ = q
	f.listCalls++
	return f.out, nil
}
func (f *fakeFlowerRepo) AdvancedSearch(ctx context.Context, q flower.AdvancedSearchQuery) ([]domain.Flower, error) {
	_ = ctx
	_ = q
	return f.out, nil
}
func (f *fakeFlowerRepo) Search(ctx context.Context, q flower.SearchQuery) ([]domain.Flower, error) {
	_ = ctx
	_ = q
	return f.out, nil
}
func (f *fakeFlowerRepo) Popular(ctx context.Context, limit int64) ([]domain.Flower, error) {
	_ = ctx
	_ = limit
	return f.out, nil
}
func (f *fakeFlowerRepo) ByCategory(ctx context.Context, categoryID string, q flower.ListQuery) ([]domain.Flower, error) {
	_ = ctx
	_ = categoryID
	_ = q
	return f.out, nil
}
func (f *fakeFlowerRepo) ByCity(ctx context.Context, city string, q flower.ListQuery) ([]domain.Flower, error) {
	_ = ctx
	_ = city
	_ = q
	return f.out, nil
}

func TestFlowerCachedRepository_ListCaches(t *testing.T) {
	s, err := miniredis.Run()
	require.NoError(t, err)
	t.Cleanup(s.Close)

	t.Setenv("REDIS_URL", "redis://"+s.Addr())
	rc, err := redis.NewFromEnv()
	require.NoError(t, err)
	require.NotNil(t, rc)

	next := &fakeFlowerRepo{out: []domain.Flower{{ID: "f1", Name: "Rose"}}}
	repo := NewFlowerCachedRepository(next, rc, FlowerCacheConfig{Namespace: "test"})

	ctx := context.Background()
	q := flower.ListQuery{Sort: "-createdAt", Q: "rose"}

	out1, err := repo.List(ctx, q)
	require.NoError(t, err)
	out2, err := repo.List(ctx, q)
	require.NoError(t, err)

	require.Equal(t, out1, out2)
	require.Equal(t, 1, next.listCalls, "expected cached second call")
}

func TestFlowerCachedRepository_InvalidatesOnCreate(t *testing.T) {
	s, err := miniredis.Run()
	require.NoError(t, err)
	t.Cleanup(s.Close)

	t.Setenv("REDIS_URL", "redis://"+s.Addr())
	rc, err := redis.NewFromEnv()
	require.NoError(t, err)
	require.NotNil(t, rc)

	next := &fakeFlowerRepo{out: []domain.Flower{{ID: "f1", Name: "Rose"}}}
	repo := NewFlowerCachedRepository(next, rc, FlowerCacheConfig{Namespace: "test"})

	ctx := context.Background()
	q := flower.ListQuery{Q: "rose"}

	_, err = repo.List(ctx, q)
	require.NoError(t, err)
	require.Equal(t, 1, next.listCalls)

	_, err = repo.Create(ctx, domain.Flower{ID: "f2", Name: "Tulip"})
	require.NoError(t, err)

	// Let the version increment propagate; miniredis is in-process so it's immediate.
	_, err = repo.List(ctx, q)
	require.NoError(t, err)
	require.Equal(t, 2, next.listCalls, "expected cache miss after create invalidation")
}
