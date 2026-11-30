package ports

import "context"

// MihonRefStore 保存扩展来源内作品与章节的不透明稳定键。
type MihonRefStore interface {
	EnsureWork(ctx context.Context, sourceID, workKey, raw string) error
	WorkRaw(ctx context.Context, sourceID, workKey string) (string, error)
	EnsureChapter(ctx context.Context, sourceID, workKey, chapterKey, raw string) error
	ChapterRaw(ctx context.Context, sourceID, workKey, chapterKey string) (string, error)
}
