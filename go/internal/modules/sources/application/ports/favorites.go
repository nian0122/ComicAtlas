package ports

import (
	"context"

	"comicatlas.local/backend/internal/modules/sources/domain"
)

// FavoriteStore 保存在线收藏快照；同一来源作品重复收藏走幂等 upsert。
type FavoriteStore interface {
	Upsert(ctx context.Context, favorite domain.OnlineFavorite) error
	List(ctx context.Context) ([]domain.FavoriteState, error)
	State(ctx context.Context, sourceID, workKey string) (domain.FavoriteState, error)
	Delete(ctx context.Context, sourceID, workKey string) error
}
