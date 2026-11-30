package application

import (
	"context"
	"time"

	"comicatlas.local/backend/internal/modules/sources/application/ports"
	"comicatlas.local/backend/internal/modules/sources/domain"
)

const chapterStateBatchLimit = 1000

// ChapterStates 管理在线章节的已读与书签；状态只属于来源作品，不要求已经入库。
type ChapterStates struct {
	store   ports.ChapterStateStore
	sources *Service
}

func NewChapterStates(store ports.ChapterStateStore, sources *Service) *ChapterStates {
	return &ChapterStates{store: store, sources: sources}
}

func (service *ChapterStates) List(ctx context.Context, sourceID, workKey string) ([]domain.OnlineChapterState, error) {
	if !domain.ValidChapterStateRef(domain.ChapterRef{SourceID: sourceID, WorkKey: workKey, ChapterKey: "chapter"}) {
		return nil, ErrInvalidReference
	}
	return service.store.List(ctx, sourceID, workKey)
}

func (service *ChapterStates) SetRead(ctx context.Context, ref domain.ChapterRef, read bool) (domain.OnlineChapterState, error) {
	if !domain.ValidChapterStateRef(ref) {
		return domain.OnlineChapterState{}, ErrInvalidReference
	}
	if !service.sourceExists(ref.SourceID) {
		return domain.OnlineChapterState{}, ErrUnknownSource
	}
	readAt := ""
	if read {
		readAt = time.Now().UTC().Format(time.RFC3339)
	}
	return service.store.SetRead(ctx, ref, readAt)
}

func (service *ChapterStates) SetBookmarked(ctx context.Context, ref domain.ChapterRef, bookmarked bool) (domain.OnlineChapterState, error) {
	if !domain.ValidChapterStateRef(ref) {
		return domain.OnlineChapterState{}, ErrInvalidReference
	}
	if !service.sourceExists(ref.SourceID) {
		return domain.OnlineChapterState{}, ErrUnknownSource
	}
	bookmarkedAt := ""
	if bookmarked {
		bookmarkedAt = time.Now().UTC().Format(time.RFC3339)
	}
	return service.store.SetBookmarked(ctx, ref, bookmarkedAt)
}

// MarkRead 批量标记当前作品的一组章节为已读；顺序由调用方保持，存储只写状态。
func (service *ChapterStates) MarkRead(ctx context.Context, sourceID, workKey string, chapterKeys []string) ([]domain.OnlineChapterState, error) {
	if len(chapterKeys) == 0 || len(chapterKeys) > chapterStateBatchLimit {
		return nil, ErrInvalidReference
	}
	refs := make([]domain.ChapterRef, 0, len(chapterKeys))
	seen := map[string]bool{}
	for _, chapterKey := range chapterKeys {
		ref := domain.ChapterRef{SourceID: sourceID, WorkKey: workKey, ChapterKey: chapterKey}
		if !domain.ValidChapterStateRef(ref) || seen[chapterKey] {
			return nil, ErrInvalidReference
		}
		seen[chapterKey] = true
		refs = append(refs, ref)
	}
	if !service.sourceExists(sourceID) {
		return nil, ErrUnknownSource
	}
	if err := service.store.MarkRead(ctx, refs, time.Now().UTC().Format(time.RFC3339)); err != nil {
		return nil, err
	}
	return service.store.List(ctx, sourceID, workKey)
}

func (service *ChapterStates) sourceExists(sourceID string) bool {
	for _, info := range service.sources.AllSources() {
		if info.ID == sourceID {
			return true
		}
	}
	return false
}
