package main

import (
	"context"
	"errors"

	ingestionapp "comicatlas.local/backend/internal/modules/ingestion/application"
	ingestiondomain "comicatlas.local/backend/internal/modules/ingestion/domain"
	jobsdomain "comicatlas.local/backend/internal/modules/jobs/domain"
	sourcesports "comicatlas.local/backend/internal/modules/sources/application/ports"
)

type onlineDownloadSubmitter func(context.Context, ingestiondomain.OnlineChapterRef, string) (ingestiondomain.OnlineSaveResult, error)

type onlineDownloadQueue struct{ submit onlineDownloadSubmitter }

func newOnlineDownloadQueue(downloads *ingestionapp.OnlineDownloads) onlineDownloadQueue {
	return onlineDownloadQueue{submit: func(ctx context.Context, ref ingestiondomain.OnlineChapterRef, key string) (ingestiondomain.OnlineSaveResult, error) {
		return downloads.Submit(ctx, ref, key, "")
	}}
}

func (queue onlineDownloadQueue) EnsureChapter(ctx context.Context, sourceID, workKey, chapterKey, key string) error {
	_, err := queue.submit(ctx, ingestiondomain.OnlineChapterRef{SourceID: sourceID, WorkKey: workKey, ChapterKey: chapterKey}, key)
	switch {
	case err == nil:
		return nil
	case errors.Is(err, jobsdomain.ErrTargetActive):
		return sourcesports.ErrAlreadyQueued
	case errors.Is(err, jobsdomain.ErrFull):
		return sourcesports.ErrQueueFull
	default:
		return err
	}
}
