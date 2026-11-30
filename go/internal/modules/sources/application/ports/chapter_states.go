package ports

import (
	"context"

	"comicatlas.local/backend/internal/modules/sources/domain"
)

// ChapterStateStore 保存在线章节的已读与书签状态，按来源工作区隔离。
type ChapterStateStore interface {
	List(ctx context.Context, sourceID, workKey string) ([]domain.OnlineChapterState, error)
	SetRead(ctx context.Context, ref domain.ChapterRef, readAt string) (domain.OnlineChapterState, error)
	SetBookmarked(ctx context.Context, ref domain.ChapterRef, bookmarkedAt string) (domain.OnlineChapterState, error)
	MarkRead(ctx context.Context, refs []domain.ChapterRef, readAt string) error
}
