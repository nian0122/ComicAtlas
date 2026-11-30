package application

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"comicatlas.local/backend/internal/modules/ingestion/application/ports"
	ingestiondomain "comicatlas.local/backend/internal/modules/ingestion/domain"
	jobsapp "comicatlas.local/backend/internal/modules/jobs/application"
	jobsdomain "comicatlas.local/backend/internal/modules/jobs/domain"
	librarydomain "comicatlas.local/backend/internal/modules/library/domain"
	"comicatlas.local/backend/internal/platform/stableid"
)

// OnlineDownloads 受理在线章节保存：已入库直接返回本地章节，否则创建下载任务。
type OnlineDownloads struct {
	imports   *OnlineImports
	jobs      *jobsapp.Store
	admission ports.OnlineAdmission
}

func NewOnlineDownloads(imports *OnlineImports, jobs *jobsapp.Store, admission ports.OnlineAdmission) *OnlineDownloads {
	return &OnlineDownloads{imports: imports, jobs: jobs, admission: admission}
}

// Submit 受理一次保存。targetComicID 为空表示沿用绑定或新建作品；
// 已绑定其他作品时返回冲突并携带当前目标，不自动改绑。
func (service *OnlineDownloads) Submit(ctx context.Context, ref ingestiondomain.OnlineChapterRef, key, targetComicID string) (ingestiondomain.OnlineSaveResult, error) {
	if !ingestiondomain.ValidOnlineRef(ref) {
		return ingestiondomain.OnlineSaveResult{}, librarydomain.ErrValidation
	}
	chapterID, found, err := service.imports.ImportedChapter(ctx, ref)
	if err != nil {
		return ingestiondomain.OnlineSaveResult{}, err
	}
	if found {
		return ingestiondomain.OnlineSaveResult{ChapterID: chapterID}, nil
	}
	targetComicID = strings.TrimSpace(targetComicID)
	bound, boundFound, err := service.imports.WorkComic(ctx, ref.SourceID, ref.WorkKey)
	if err != nil {
		return ingestiondomain.OnlineSaveResult{}, err
	}
	switch {
	case boundFound && targetComicID != "" && targetComicID != bound:
		return ingestiondomain.OnlineSaveResult{}, &ingestiondomain.OnlineWorkConflictError{ComicID: bound}
	case boundFound:
		active, err := service.imports.ComicExists(ctx, bound)
		if err != nil {
			return ingestiondomain.OnlineSaveResult{}, err
		}
		if !active {
			return ingestiondomain.OnlineSaveResult{}, ingestiondomain.ErrBoundComicTrashed
		}
		targetComicID = bound
	case targetComicID != "":
		exists, err := service.imports.ComicExists(ctx, targetComicID)
		if err != nil {
			return ingestiondomain.OnlineSaveResult{}, err
		}
		if !exists {
			return ingestiondomain.OnlineSaveResult{}, librarydomain.ErrNotFound
		}
	}
	targetID := stableid.Hex("online\x00" + ref.SourceID + "\x00" + ref.WorkKey + "\x00" + ref.ChapterKey)
	if key == "" {
		key = targetID
	}
	payload, err := json.Marshal(ingestiondomain.OnlineDownloadRequest{OnlineChapterRef: ref, TargetComicID: targetComicID})
	if err != nil {
		return ingestiondomain.OnlineSaveResult{}, err
	}
	task, err := service.jobs.CreateResource(ctx, jobsdomain.ResourceTask{
		Type: "online_download", TargetType: "online_chapter", TargetID: targetID,
		Title: "下载章节 " + ref.WorkKey + " " + ref.ChapterKey, Payload: string(payload),
	}, key, service.admission(ref, targetComicID))
	if err != nil {
		if errors.Is(err, jobsdomain.ErrTargetActive) {
			active, activeErr := service.jobs.ActiveResourceTask(ctx, "online_download", "online_chapter", targetID)
			if activeErr == nil {
				return ingestiondomain.OnlineSaveResult{TaskID: active.ID}, nil
			}
		}
		return ingestiondomain.OnlineSaveResult{}, err
	}
	return ingestiondomain.OnlineSaveResult{TaskID: task.ID}, nil
}
