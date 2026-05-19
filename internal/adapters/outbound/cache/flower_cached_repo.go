package cache

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"

	"FlowerApplication/internal/domain"
	"FlowerApplication/internal/usecase/flower"

	redislib "FlowerApplication/internal/adapters/outbound/cache/redis"
	"github.com/redis/go-redis/v9"
)

type FlowerCachedRepository struct {
	next flower.Repository
	redis *redislib.Client

	versionKey string
}

type FlowerCacheConfig struct {
	Namespace string
	ListTTL   time.Duration
	SearchTTL time.Duration
	PopularTTL time.Duration
}

func NewFlowerCachedRepository(next flower.Repository, redisClient *redislib.Client, cfg FlowerCacheConfig) *FlowerCachedRepository {
	ns := cfg.Namespace
	if ns == "" {
		ns = "flowerapp"
	}
	return &FlowerCachedRepository{
		next:       next,
		redis:      redisClient,
		versionKey: ns + ":flower:ver",
	}
}

func (r *FlowerCachedRepository) Create(ctx context.Context, f domain.Flower) (domain.Flower, error) {
	out, err := r.next.Create(ctx, f)
	if err == nil {
		if r.redis != nil {
			_, _ = r.redis.Incr(ctx, r.versionKey)
		}
	}
	return out, err
}

func (r *FlowerCachedRepository) Update(ctx context.Context, id string, patch flower.UpdatePatch) (domain.Flower, error) {
	out, err := r.next.Update(ctx, id, patch)
	if err == nil {
		if r.redis != nil {
			_, _ = r.redis.Incr(ctx, r.versionKey)
		}
	}
	return out, err
}

func (r *FlowerCachedRepository) Delete(ctx context.Context, id string) error {
	err := r.next.Delete(ctx, id)
	if err == nil {
		if r.redis != nil {
			_, _ = r.redis.Incr(ctx, r.versionKey)
		}
	}
	return err
}

func (r *FlowerCachedRepository) GetByID(ctx context.Context, id string) (domain.Flower, error) {
	// пока без кэша: сильно зависит от частоты обновлений; добавим позже при необходимости
	return r.next.GetByID(ctx, id)
}

func (r *FlowerCachedRepository) List(ctx context.Context, q flower.ListQuery) ([]domain.Flower, error) {
	return r.cached(ctx, "list", q, 30*time.Second, func(ctx context.Context) ([]domain.Flower, error) {
		return r.next.List(ctx, q)
	})
}

func (r *FlowerCachedRepository) AdvancedSearch(ctx context.Context, q flower.AdvancedSearchQuery) ([]domain.Flower, error) {
	return r.cached(ctx, "adv", q, 30*time.Second, func(ctx context.Context) ([]domain.Flower, error) {
		return r.next.AdvancedSearch(ctx, q)
	})
}

func (r *FlowerCachedRepository) Search(ctx context.Context, q flower.SearchQuery) ([]domain.Flower, error) {
	return r.cached(ctx, "search", q, 30*time.Second, func(ctx context.Context) ([]domain.Flower, error) {
		return r.next.Search(ctx, q)
	})
}

func (r *FlowerCachedRepository) Popular(ctx context.Context, limit int64) ([]domain.Flower, error) {
	type req struct {
		Limit int64 `json:"limit"`
	}
	return r.cached(ctx, "popular", req{Limit: limit}, 60*time.Second, func(ctx context.Context) ([]domain.Flower, error) {
		return r.next.Popular(ctx, limit)
	})
}

func (r *FlowerCachedRepository) ByCategory(ctx context.Context, categoryID string, q flower.ListQuery) ([]domain.Flower, error) {
	type req struct {
		CategoryID string        `json:"categoryId"`
		Q          flower.ListQuery `json:"q"`
	}
	return r.cached(ctx, "bycat", req{CategoryID: categoryID, Q: q}, 30*time.Second, func(ctx context.Context) ([]domain.Flower, error) {
		return r.next.ByCategory(ctx, categoryID, q)
	})
}

func (r *FlowerCachedRepository) ByCity(ctx context.Context, city string, q flower.ListQuery) ([]domain.Flower, error) {
	type req struct {
		City string         `json:"city"`
		Q    flower.ListQuery `json:"q"`
	}
	return r.cached(ctx, "bycity", req{City: city, Q: q}, 30*time.Second, func(ctx context.Context) ([]domain.Flower, error) {
		return r.next.ByCity(ctx, city, q)
	})
}

func (r *FlowerCachedRepository) cached(ctx context.Context, prefix string, req any, ttl time.Duration, fetch func(context.Context) ([]domain.Flower, error)) ([]domain.Flower, error) {
	if r.redis == nil {
		return fetch(ctx)
	}

	ver, err := r.redis.Get(ctx, r.versionKey)
	if err != nil {
		if !errors.Is(err, redis.Nil) {
			return fetch(ctx)
		}
		_, _ = r.redis.Incr(ctx, r.versionKey)
		ver = "1"
	}

	b, _ := json.Marshal(req)
	sum := sha256.Sum256(b)
	key := r.versionKey + ":" + ver + ":" + prefix + ":" + hex.EncodeToString(sum[:])

	if raw, err := r.redis.Get(ctx, key); err == nil {
		var out []domain.Flower
		if json.Unmarshal([]byte(raw), &out) == nil {
			return out, nil
		}
	}

	out, err := fetch(ctx)
	if err != nil {
		return nil, err
	}
	if data, err := json.Marshal(out); err == nil {
		_ = r.redis.Set(ctx, key, data, ttl)
	}
	return out, nil
}
