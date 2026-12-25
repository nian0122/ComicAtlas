package ports

import (
	"context"

	"comicatlas.local/backend/internal/modules/anime/domain"
)

// SourceSettings 使用领域默认值与存储解耦；SourceSettingsStore 持久化来源自身设置。

// SourceSettingsStore 持久化来源自身的启停、隐藏、分组与排序元数据。
type SourceSettingsStore interface {
	ListSourceSettings(ctx context.Context) (map[string]domain.SourceSettings, error)
	GetSourceSettings(ctx context.Context, sourceID string) (domain.SourceSettings, bool, error)
	SaveSourceSettings(ctx context.Context, settings domain.SourceSettings) error
	SetSourceGroups(ctx context.Context, sourceIDs []string, group, updatedAt string) error
}

// WorkStore 持久化成功加载详情后的作品快照。
type WorkStore interface {
	UpsertWork(ctx context.Context, work domain.Work) error
	GetWork(ctx context.Context, sourceID, workKey string) (domain.Work, error)
}

// FavoriteStore 持久化收藏、追更基线/新增剧集、更新动态与检查状态。
type FavoriteStore interface {
	AddFavorite(ctx context.Context, favorite domain.Favorite, track domain.FavoriteTrack, episodes []domain.FavoriteEpisode) (bool, error)
	GetFavoriteView(ctx context.Context, sourceID, workKey string) (domain.FavoriteView, error)
	ListFavorites(ctx context.Context) ([]domain.FavoriteView, error)
	RemoveFavorite(ctx context.Context, sourceID, workKey string) error
	MarkFavoriteSeen(ctx context.Context, sourceID, workKey string) error
	ListFavoriteChecks(ctx context.Context) ([]domain.FavoriteCheck, error)
	ApplyFavoriteCheck(ctx context.Context, sourceID, workKey, checkedAt, latestKey, latestTitle string, episodes []domain.FavoriteEpisode) error
	RecordFavoriteCheckFailure(ctx context.Context, sourceID, workKey, message, checkedAt string) error
	ListUpdates(ctx context.Context, page, pageSize int) (domain.UpdatesPage, error)
}

// ProgressStore 持久化观看进度并在完成时清除对应新剧集标记。
type ProgressStore interface {
	ListProgress(ctx context.Context, sourceID, workKey string) ([]domain.ProgressItem, error)
	SaveProgress(ctx context.Context, item domain.ProgressItem) error
}

// ParityStore 汇总收藏、追更、进度与作品快照所需存储能力。
type ParityStore interface {
	WorkStore
	FavoriteStore
	ProgressStore
}
