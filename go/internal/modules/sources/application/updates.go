package application

import (
	"context"
	"errors"
	"sync"
	"time"

	"comicatlas.local/backend/internal/modules/sources/application/ports"
	"comicatlas.local/backend/internal/modules/sources/domain"
	"comicatlas.local/backend/internal/platform/stableid"
)

var ErrAllChecksFailed = errors.New("全部收藏检查失败")

const (
	maxCheckConcurrency = 4
	checkTimeout        = 60 * time.Second
	maxAutoSubmissions  = 8
	checkErrorSource    = "来源不可用"
	checkErrorChapters  = "章节列表读取失败"
	checkErrorEmpty     = "来源没有返回章节"
	checkErrorInternal  = "检查失败"
	submitErrorText     = "自动下载提交失败"
)

type chapterSource interface {
	Chapters(ctx context.Context, ref domain.WorkRef) ([]domain.Chapter, error)
	Sources() []domain.SourceInfo
}

type Updates struct {
	tracking  ports.TrackingStore
	sources   chapterSource
	downloads ports.DownloadQueue
}

func NewUpdates(tracking ports.TrackingStore, sources chapterSource, downloads ports.DownloadQueue) *Updates {
	return &Updates{tracking: tracking, sources: sources, downloads: downloads}
}

// Check 检查全部收藏；单条失败只记录在该收藏上，全部失败才返回错误。
func (service *Updates) Check(ctx context.Context) (int, error) {
	targets, err := service.tracking.ListCheckTargets(ctx)
	if err != nil {
		return 0, err
	}
	if len(targets) == 0 {
		return 0, nil
	}
	enabled := map[string]bool{}
	for _, info := range service.sources.Sources() {
		enabled[info.ID] = true
	}
	runKey := time.Now().UTC().Format("20060102T150405.000000000")
	var (
		mutex sync.Mutex
		fails int
		wg    sync.WaitGroup
	)
	slots := make(chan struct{}, maxCheckConcurrency)
	for _, target := range targets {
		wg.Add(1)
		go func(target ports.CheckTarget) {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			if err := service.checkTarget(ctx, target, enabled, runKey); err != nil {
				mutex.Lock()
				fails++
				mutex.Unlock()
			}
		}(target)
	}
	wg.Wait()
	if fails == len(targets) {
		return 0, ErrAllChecksFailed
	}
	return len(targets), nil
}

func (service *Updates) checkTarget(ctx context.Context, target ports.CheckTarget, enabled map[string]bool, runKey string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	if !enabled[target.SourceID] {
		return service.fail(ctx, target, checkErrorSource, now)
	}
	sourceCtx, cancel := context.WithTimeout(ctx, checkTimeout)
	chapters, err := service.sources.Chapters(sourceCtx, domain.WorkRef{SourceID: target.SourceID, WorkKey: target.WorkKey})
	cancel()
	if err != nil {
		return service.fail(ctx, target, checkErrorChapters, now)
	}
	if len(chapters) == 0 {
		return service.fail(ctx, target, checkErrorEmpty, now)
	}
	known, err := service.tracking.KnownChapterKeys(ctx, target.SourceID, target.WorkKey)
	if err != nil {
		return service.fail(ctx, target, checkErrorInternal, now)
	}
	baseline := !target.BaselineDone
	records := make([]ports.ChapterRecord, 0, len(chapters))
	knownNow := map[string]bool{}
	for _, chapter := range chapters {
		if knownNow[chapter.Key] {
			continue
		}
		knownNow[chapter.Key] = true
		records = append(records, ports.ChapterRecord{
			ChapterKey: chapter.Key,
			Title:      domain.TruncateChapterTitle(chapter.Title),
			IsNew:      !baseline && !known[chapter.Key],
		})
	}
	if len(records) == 0 {
		return service.fail(ctx, target, checkErrorEmpty, now)
	}
	latest := records[len(records)-1]
	if baseline {
		if err = service.tracking.RecordBaseline(ctx, target.SourceID, target.WorkKey, records, latest.ChapterKey, latest.Title, now); err != nil {
			return service.fail(ctx, target, checkErrorInternal, now)
		}
		return nil
	}
	oldPending, err := service.tracking.PendingChapterKeys(ctx, target.SourceID, target.WorkKey)
	if err != nil {
		return service.fail(ctx, target, checkErrorInternal, now)
	}
	pending := map[string]bool{}
	if target.AutoDownload {
		for _, record := range records {
			if record.IsNew || oldPending[record.ChapterKey] {
				pending[record.ChapterKey] = true
			}
		}
	}
	if err = service.tracking.RecordCheck(ctx, target.SourceID, target.WorkKey, records, pending, latest.ChapterKey, latest.Title, now); err != nil {
		return service.fail(ctx, target, checkErrorInternal, now)
	}
	if !target.AutoDownload || len(pending) == 0 {
		return nil
	}
	binding, err := service.tracking.Binding(ctx, target.SourceID, target.WorkKey)
	if err != nil {
		return service.fail(ctx, target, checkErrorInternal, now)
	}
	if binding == domain.BindingTrashed {
		return nil
	}
	attempts := 0
	for _, record := range records {
		if attempts == maxAutoSubmissions {
			break
		}
		if !pending[record.ChapterKey] {
			continue
		}
		attempts++
		key := stableid.Hex("online-auto\x00" + target.SourceID + "\x00" + target.WorkKey + "\x00" + record.ChapterKey + "\x00" + runKey)
		err = service.downloads.EnsureChapter(ctx, target.SourceID, target.WorkKey, record.ChapterKey, key)
		switch {
		case err == nil, errors.Is(err, ports.ErrAlreadyQueued):
			continue
		case errors.Is(err, ports.ErrQueueFull):
			return nil
		default:
			_ = service.tracking.RecordSubmissionError(ctx, target.SourceID, target.WorkKey, submitErrorText)
			return nil
		}
	}
	return nil
}

func (service *Updates) fail(ctx context.Context, target ports.CheckTarget, message, checkedAt string) error {
	_ = service.tracking.RecordFailure(ctx, target.SourceID, target.WorkKey, message, checkedAt)
	return errors.New(message)
}
