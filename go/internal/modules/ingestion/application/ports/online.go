package ports

import (
	"context"

	ingestiondomain "comicatlas.local/backend/internal/modules/ingestion/domain"
	jobsports "comicatlas.local/backend/internal/modules/jobs/application/ports"
)

// OnlineRepository 读取在线来源映射；保存动作据此判断章节是否已入库、目标是否存在。
type OnlineRepository interface {
	OnlineChapter(ctx context.Context, sourceID, workKey, chapterKey string) (string, error)
	OnlineWorkComic(ctx context.Context, sourceID, workKey string) (string, error)
	ImportedChapters(ctx context.Context, sourceID, workKey string) (map[string]string, error)
	ComicExists(ctx context.Context, comicID string) (bool, error)
}

// OnlineAdmission 在任务创建事务内复核来源章节尚未入库、目标可写且未绑定其他作品。
type OnlineAdmission func(ref ingestiondomain.OnlineChapterRef, targetComicID string) jobsports.Admission
