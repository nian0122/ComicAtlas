package ports

import (
	"context"
	"errors"

	"comicatlas.local/backend/internal/modules/sources/domain"
)

var (
	ErrAlreadyQueued    = errors.New("章节已在下载队列")
	ErrQueueFull        = errors.New("下载队列已满")
	ErrFavoriteNotFound = errors.New("收藏不存在")
)

type CheckTarget struct {
	SourceID      string
	WorkKey       string
	AutoDownload  bool
	BaselineDone  bool
	LastCheckedAt string
}

type ChapterRecord struct {
	ChapterKey string
	Title      string
	IsNew      bool
}

type TrackingStore interface {
	ListCheckTargets(ctx context.Context) ([]CheckTarget, error)
	KnownChapterKeys(ctx context.Context, sourceID, workKey string) (map[string]bool, error)
	PendingChapterKeys(ctx context.Context, sourceID, workKey string) (map[string]bool, error)
	RecordBaseline(ctx context.Context, sourceID, workKey string, chapters []ChapterRecord, latestKey, latestTitle, checkedAt string) error
	RecordCheck(ctx context.Context, sourceID, workKey string, chapters []ChapterRecord, pending map[string]bool, latestKey, latestTitle, checkedAt string) error
	RecordFailure(ctx context.Context, sourceID, workKey, message, checkedAt string) error
	RecordSubmissionError(ctx context.Context, sourceID, workKey, message string) error
	Binding(ctx context.Context, sourceID, workKey string) (domain.Binding, error)
	SaveAutoDownload(ctx context.Context, sourceID, workKey string, value bool, now string) (domain.FavoriteTrack, error)
	Seen(ctx context.Context, sourceID, workKey string) error
	ListNewChapters(ctx context.Context, page, pageSize int) ([]domain.FavoriteUpdate, int, error)
}

type DownloadQueue interface {
	EnsureChapter(ctx context.Context, sourceID, workKey, chapterKey, key string) error
}
