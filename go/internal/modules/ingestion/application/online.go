package application

import (
	"context"
	"errors"

	"comicatlas.local/backend/internal/modules/ingestion/application/ports"
	ingestiondomain "comicatlas.local/backend/internal/modules/ingestion/domain"
	librarydomain "comicatlas.local/backend/internal/modules/library/domain"
)

// OnlineImports 判断在线章节是否已经入库；保存动作据此直接返回本地章节。
type OnlineImports struct{ repository ports.OnlineRepository }

func NewOnlineImports(repository ports.OnlineRepository) *OnlineImports {
	return &OnlineImports{repository: repository}
}

func (service *OnlineImports) ImportedChapter(ctx context.Context, ref ingestiondomain.OnlineChapterRef) (string, bool, error) {
	if !ingestiondomain.ValidOnlineRef(ref) {
		return "", false, librarydomain.ErrValidation
	}
	chapterID, err := service.repository.OnlineChapter(ctx, ref.SourceID, ref.WorkKey, ref.ChapterKey)
	if errors.Is(err, librarydomain.ErrNotFound) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return chapterID, true, nil
}

// WorkComic 返回来源作品对应的本地作品；尚未入库时 found 为 false。
func (service *OnlineImports) WorkComic(ctx context.Context, sourceID, workKey string) (string, bool, error) {
	comicID, err := service.repository.OnlineWorkComic(ctx, sourceID, workKey)
	if errors.Is(err, librarydomain.ErrNotFound) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return comicID, true, nil
}

// ImportedChapters 返回来源作品已入库章节的映射；无映射返回空映射，不视为未找到。
// 复用章节引用校验，保证整部状态与单章查询使用同一来源、作品键范围。
func (service *OnlineImports) ImportedChapters(ctx context.Context, sourceID, workKey string) (map[string]string, error) {
	ref := ingestiondomain.OnlineChapterRef{SourceID: sourceID, WorkKey: workKey, ChapterKey: "x"}
	if !ingestiondomain.ValidOnlineRef(ref) {
		return nil, librarydomain.ErrValidation
	}
	return service.repository.ImportedChapters(ctx, sourceID, workKey)
}

// ComicExists 报告本地作品是否存在且可写；目标校验与任务创建在同一事务内复查。
func (service *OnlineImports) ComicExists(ctx context.Context, comicID string) (bool, error) {
	if comicID == "" {
		return false, nil
	}
	return service.repository.ComicExists(ctx, comicID)
}
