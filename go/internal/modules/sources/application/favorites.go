package application

import (
	"context"
	"time"

	"comicatlas.local/backend/internal/modules/sources/application/ports"
	"comicatlas.local/backend/internal/modules/sources/domain"
)

// Favorites 是在线收藏服务：来源必须仍注册；重复收藏刷新快照但不改首次收藏时间。
type Favorites struct {
	store    ports.FavoriteStore
	tracking ports.TrackingStore
	sources  *Service
}

func NewFavorites(store ports.FavoriteStore, tracking ports.TrackingStore, sources *Service) *Favorites {
	return &Favorites{store: store, tracking: tracking, sources: sources}
}

// Add 校验并保存在线收藏；来源不存在时拒绝，避免收藏不可打开的作品。
func (service *Favorites) Add(ctx context.Context, favorite domain.OnlineFavorite) (domain.FavoriteState, error) {
	if !domain.ValidFavorite(favorite) {
		return domain.FavoriteState{}, ErrInvalidReference
	}
	if !service.sourceExists(favorite.SourceID) {
		return domain.FavoriteState{}, ErrUnknownSource
	}
	if favorite.CreatedAt == "" {
		favorite.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	}
	if err := service.store.Upsert(ctx, favorite); err != nil {
		return domain.FavoriteState{}, err
	}
	return service.store.State(ctx, favorite.SourceID, favorite.WorkKey)
}

// List 返回全部在线收藏视图；排序由存储按首次收藏时间倒序保证。
func (service *Favorites) List(ctx context.Context) ([]domain.FavoriteState, error) {
	return service.store.List(ctx)
}

// Updates 返回全部收藏的新章节动态；按首次发现时间倒序、分页读取。
func (service *Favorites) Updates(ctx context.Context, page, pageSize int) (domain.FavoriteUpdatePage, error) {
	if page < 1 || page > 1000000 || pageSize < 1 || pageSize > 100 {
		return domain.FavoriteUpdatePage{}, ErrInvalidReference
	}
	items, total, err := service.tracking.ListNewChapters(ctx, page, pageSize)
	if err != nil {
		return domain.FavoriteUpdatePage{}, err
	}
	if items == nil {
		items = []domain.FavoriteUpdate{}
	}
	return domain.FavoriteUpdatePage{Items: items, Page: page, PageSize: pageSize, Total: total}, nil
}

// SetTracking 写入自动下载开关；收藏不存在时返回 ports.ErrFavoriteNotFound。
func (service *Favorites) SetTracking(ctx context.Context, sourceID, workKey string, autoDownload bool) (domain.FavoriteState, error) {
	if !domain.ValidFavoriteKey(sourceID, workKey) {
		return domain.FavoriteState{}, ErrInvalidReference
	}
	if _, err := service.store.State(ctx, sourceID, workKey); err != nil {
		return domain.FavoriteState{}, err
	}
	if _, err := service.tracking.SaveAutoDownload(ctx, sourceID, workKey, autoDownload, time.Now().UTC().Format(time.RFC3339)); err != nil {
		return domain.FavoriteState{}, err
	}
	return service.store.State(ctx, sourceID, workKey)
}

// Seen 清除该作品的新章节标记；收藏不存在时返回 ports.ErrFavoriteNotFound。
func (service *Favorites) Seen(ctx context.Context, sourceID, workKey string) error {
	if !domain.ValidFavoriteKey(sourceID, workKey) {
		return ErrInvalidReference
	}
	if _, err := service.store.State(ctx, sourceID, workKey); err != nil {
		return err
	}
	return service.tracking.Seen(ctx, sourceID, workKey)
}

// Remove 取消在线收藏；引用无效时拒绝，目标不存在也视为成功。
func (service *Favorites) Remove(ctx context.Context, sourceID, workKey string) error {
	if !domain.ValidFavoriteKey(sourceID, workKey) {
		return ErrInvalidReference
	}
	return service.store.Delete(ctx, sourceID, workKey)
}

func (service *Favorites) sourceExists(sourceID string) bool {
	for _, info := range service.sources.AllSources() {
		if info.ID == sourceID {
			return true
		}
	}
	return false
}
