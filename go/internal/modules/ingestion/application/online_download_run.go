package application

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net"
	"os"
	"path"
	"strings"
	"sync"
	"time"

	"comicatlas.local/backend/internal/modules/ingestion/application/ports"
	ingestiondomain "comicatlas.local/backend/internal/modules/ingestion/domain"
	jobsports "comicatlas.local/backend/internal/modules/jobs/application/ports"
	jobsdomain "comicatlas.local/backend/internal/modules/jobs/domain"
	libraryapp "comicatlas.local/backend/internal/modules/library/application"
	librarydomain "comicatlas.local/backend/internal/modules/library/domain"
	sourcesapp "comicatlas.local/backend/internal/modules/sources/application"
	sourcesdomain "comicatlas.local/backend/internal/modules/sources/domain"
	"comicatlas.local/backend/internal/platform/imagetype"
)

type OnlineDownloadOptions struct {
	PageConcurrency int
	StagingTTL      time.Duration
	MaxChapterBytes int64
	MaxPageBytes    int64
	RetryBase       time.Duration
}

func (options OnlineDownloadOptions) withDefaults() OnlineDownloadOptions {
	if options.PageConcurrency < 1 || options.PageConcurrency > 4 {
		options.PageConcurrency = 2
	}
	if options.StagingTTL <= 0 {
		options.StagingTTL = 168 * time.Hour
	}
	if options.MaxChapterBytes <= 0 {
		options.MaxChapterBytes = 4 << 30
	}
	if options.MaxPageBytes <= 0 {
		options.MaxPageBytes = 64 << 20
	}
	if options.RetryBase <= 0 {
		options.RetryBase = 500 * time.Millisecond
	}
	return options
}

// OnlineDownloader 消费书源页面流，按章暂存并在发布事务内写入本地章节与来源映射。
type OnlineDownloader struct {
	imports    *OnlineImports
	repository ports.OnlineDownloadRepository
	sources    *sourcesapp.Service
	library    *libraryapp.Service
	media      *os.Root
	covers     ports.CoverEnsurer
	progress   ports.ProgressReporter
	options    OnlineDownloadOptions
	metaMu     sync.Mutex
	metaCache  map[string]workMetaEntry
}

type workMetaEntry struct {
	detail   sourcesdomain.MangaDetail
	chapters []sourcesdomain.Chapter
	expires  time.Time
}

const (
	workMetaTTL       = 10 * time.Minute
	workMetaCacheSize = 8
)

func NewOnlineDownloader(mediaRoot string, imports *OnlineImports, repository ports.OnlineDownloadRepository, sources *sourcesapp.Service, library *libraryapp.Service, covers ports.CoverEnsurer, progress ports.ProgressReporter, options OnlineDownloadOptions) (*OnlineDownloader, error) {
	media, err := os.OpenRoot(mediaRoot)
	if err != nil {
		return nil, err
	}
	return &OnlineDownloader{
		imports: imports, repository: repository, sources: sources, library: library, media: media, covers: covers,
		progress: progress, options: options.withDefaults(), metaCache: make(map[string]workMetaEntry),
	}, nil
}

func (downloader *OnlineDownloader) reportProgress(ctx context.Context, taskID, stage string, total, completed int) error {
	if downloader.progress == nil {
		return nil
	}
	return downloader.progress.UpdateProgress(ctx, taskID, stage, total, completed)
}

const onlineRetryAttempts = 4

func (downloader *OnlineDownloader) openPage(ctx context.Context, source sourcesapp.Source, ref sourcesdomain.ChapterRef, index int) (sourcesdomain.PageStream, error) {
	var lastErr error
	for attempt := 1; attempt <= onlineRetryAttempts; attempt++ {
		stream, err := source.OpenPage(ctx, ref, index)
		if err == nil {
			return stream, nil
		}
		if !retryableDownloadError(ctx, err) {
			return sourcesdomain.PageStream{}, err
		}
		lastErr = err
		if attempt == onlineRetryAttempts {
			break
		}
		delay := downloader.options.RetryBase * time.Duration(1<<(attempt-1))
		jitter := time.Duration(rand.Int63n(int64(delay / 5)))
		timer := time.NewTimer(delay - delay/5 + jitter)
		select {
		case <-ctx.Done():
			timer.Stop()
			return sourcesdomain.PageStream{}, ctx.Err()
		case <-timer.C:
		}
	}
	return sourcesdomain.PageStream{}, lastErr
}

func retryableDownloadError(ctx context.Context, err error) bool {
	if ctx.Err() != nil {
		return false
	}
	if errors.Is(err, sourcesapp.ErrTransient) || errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	var networkError net.Error
	return errors.As(err, &networkError) && networkError.Timeout()
}

func onlinePageFailure(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return err
	}
	if errors.Is(err, sourcesapp.ErrRateLimited) {
		return jobsdomain.NewFailure(jobsdomain.FailureOnlineRateLimited, err)
	}
	if errors.Is(err, sourcesdomain.ErrPageTooLarge) {
		return jobsdomain.NewFailure(jobsdomain.FailureOnlinePageTooLarge, err)
	}
	return jobsdomain.NewFailure(jobsdomain.FailureOnlineSource, err)
}

func onlineWriteFailure(err error) error {
	if errors.Is(err, sourcesdomain.ErrPageTooLarge) {
		return jobsdomain.NewFailure(jobsdomain.FailureOnlinePageTooLarge, err)
	}
	if errors.Is(err, sourcesdomain.ErrPageInvalid) {
		return jobsdomain.NewFailure(jobsdomain.FailureOnlinePageInvalid, err)
	}
	return jobsdomain.NewFailure(jobsdomain.FailureWrite, err)
}

var errChapterTooLarge = errors.New("章节累计体积超过上限")

func (downloader *OnlineDownloader) Close() error { return downloader.media.Close() }

// ensureCover 在提交成功后确保作品有封面；已有封面时不覆盖用户选择。
func (downloader *OnlineDownloader) ensureCover(comicID string) func(context.Context) error {
	return func(ctx context.Context) error {
		return downloader.covers.EnsureCover(ctx, comicID)
	}
}

func (downloader *OnlineDownloader) workMeta(ctx context.Context, source sourcesapp.Source, ref ingestiondomain.OnlineChapterRef) (sourcesdomain.MangaDetail, []sourcesdomain.Chapter, int, error) {
	key := ref.SourceID + "\x00" + source.Info().Version + "\x00" + ref.WorkKey
	if entry, ok := downloader.cachedWorkMeta(key); ok {
		if index := onlineChapterIndex(entry.chapters, ref.ChapterKey); index >= 0 {
			return entry.detail, entry.chapters, index, nil
		}
	}
	detail, err := source.Detail(ctx, ref.WorkKey)
	if err != nil {
		return sourcesdomain.MangaDetail{}, nil, -1, err
	}
	chapters, err := source.Chapters(ctx, ref.WorkKey)
	if err != nil {
		return sourcesdomain.MangaDetail{}, nil, -1, err
	}
	downloader.rememberWorkMeta(key, detail, chapters)
	index := onlineChapterIndex(chapters, ref.ChapterKey)
	if index < 0 {
		return sourcesdomain.MangaDetail{}, nil, -1, errors.New("章节不在当前作品")
	}
	return detail, chapters, index, nil
}

func (downloader *OnlineDownloader) cachedWorkMeta(key string) (workMetaEntry, bool) {
	downloader.metaMu.Lock()
	defer downloader.metaMu.Unlock()
	entry, ok := downloader.metaCache[key]
	if !ok {
		return workMetaEntry{}, false
	}
	if time.Now().After(entry.expires) {
		delete(downloader.metaCache, key)
		return workMetaEntry{}, false
	}
	entry.chapters = append([]sourcesdomain.Chapter(nil), entry.chapters...)
	return entry, true
}

func (downloader *OnlineDownloader) rememberWorkMeta(key string, detail sourcesdomain.MangaDetail, chapters []sourcesdomain.Chapter) {
	downloader.metaMu.Lock()
	defer downloader.metaMu.Unlock()
	if len(downloader.metaCache) >= workMetaCacheSize {
		clear(downloader.metaCache)
	}
	downloader.metaCache[key] = workMetaEntry{
		detail: detail, chapters: append([]sourcesdomain.Chapter(nil), chapters...),
		expires: time.Now().Add(workMetaTTL),
	}
}

func onlineChapterIndex(chapters []sourcesdomain.Chapter, key string) int {
	for index := range chapters {
		if chapters[index].Key == key {
			return index
		}
	}
	return -1
}

func onlineMedia(ref ingestiondomain.OnlineChapterRef, comicID, chapterID string, page int, fileName, contentType string, size int64) librarydomain.Media {
	return librarydomain.Media{
		ID:        ingestiondomain.OnlineMediaID(ref.SourceID, ref.WorkKey, ref.ChapterKey, page),
		ChapterID: chapterID, PageNumber: page + 1, FileName: fileName,
		RelativePath: path.Join("hq", comicID, chapterID, fileName),
		MediaType:    "image", ContentType: contentType, Size: size,
	}
}

func decodeOnlineDownload(request *string) (ingestiondomain.OnlineDownloadRequest, error) {
	if request == nil {
		return ingestiondomain.OnlineDownloadRequest{}, librarydomain.ErrValidation
	}
	var decoded ingestiondomain.OnlineDownloadRequest
	if err := json.Unmarshal([]byte(*request), &decoded); err != nil || !ingestiondomain.ValidOnlineRef(decoded.OnlineChapterRef) {
		return ingestiondomain.OnlineDownloadRequest{}, librarydomain.ErrValidation
	}
	return decoded, nil
}

func (downloader *OnlineDownloader) Run(ctx context.Context, task jobsdomain.Task) (jobsports.Completion, error) {
	request, err := decodeOnlineDownload(task.RequestJSON)
	if err != nil {
		return jobsports.Completion{}, err
	}
	ref := request.OnlineChapterRef
	// 发布后进程退出：来源映射已提交即视为成功，不重复下载。
	if _, found, err := downloader.imports.ImportedChapter(ctx, ref); err != nil {
		return jobsports.Completion{}, err
	} else if found {
		comicID, bound, err := downloader.imports.WorkComic(ctx, ref.SourceID, ref.WorkKey)
		if err != nil {
			return jobsports.Completion{}, err
		}
		completion := jobsports.Completion{Persist: downloader.repository.Noop()}
		if bound {
			completion.AfterCommit = downloader.ensureCover(comicID)
		}
		return completion, nil
	}
	chapterRef := sourcesdomain.ChapterRef{SourceID: ref.SourceID, WorkKey: ref.WorkKey, ChapterKey: ref.ChapterKey}
	source, err := downloader.sources.Source(ref.SourceID)
	if err != nil {
		return jobsports.Completion{}, err
	}
	detail, chapters, index, err := downloader.workMeta(ctx, source, ref)
	if err != nil {
		return jobsports.Completion{}, onlinePageFailure(ctx, err)
	}
	comicID := ingestiondomain.OnlineComicID(ref.SourceID, ref.WorkKey)
	bound, boundFound, err := downloader.imports.WorkComic(ctx, ref.SourceID, ref.WorkKey)
	if err != nil {
		return jobsports.Completion{}, err
	}
	// 任务固定了首次选择的本地目标；与当前绑定不一致时拒绝发布，不自动改绑。
	switch {
	case boundFound && request.TargetComicID != "" && request.TargetComicID != bound:
		return jobsports.Completion{}, &ingestiondomain.OnlineWorkConflictError{ComicID: bound}
	case boundFound:
		active, err := downloader.imports.ComicExists(ctx, bound)
		if err != nil {
			return jobsports.Completion{}, err
		}
		if !active {
			return jobsports.Completion{}, ingestiondomain.ErrBoundComicTrashed
		}
		comicID = bound
	case request.TargetComicID != "":
		comicID = request.TargetComicID
	}
	chapterID := ingestiondomain.OnlineChapterID(ref.SourceID, ref.WorkKey, ref.ChapterKey)
	staging := stagingTaskDir(task.ID)
	pages, err := source.Pages(ctx, chapterRef)
	if err != nil {
		return jobsports.Completion{}, onlinePageFailure(ctx, err)
	}
	if len(pages) == 0 {
		return jobsports.Completion{}, jobsdomain.NewFailure(jobsdomain.FailureOnlinePageMismatch, errors.New("章节没有可下载页面"))
	}
	if err = downloader.reportProgress(ctx, task.ID, "downloading", len(pages), 0); err != nil {
		return jobsports.Completion{}, err
	}
	target := path.Join("hq", comicID, chapterID)
	stageDir := path.Join(staging, "hq", comicID, chapterID)
	manifest, manifestFound, err := readStagingManifest(downloader.media, task.ID)
	if err != nil {
		return jobsports.Completion{}, jobsdomain.NewFailure(jobsdomain.FailureManifest, err)
	}
	if manifestFound && (manifest.PageCount != len(pages) || !manifestMatches(manifest, ref, comicID, chapterID)) {
		if err = downloader.media.RemoveAll(staging); err != nil {
			return jobsports.Completion{}, err
		}
		manifest, manifestFound = stagingManifest{}, false
	}
	_, targetErr := downloader.media.Stat(target)
	targetExists := targetErr == nil
	if targetErr != nil && !errors.Is(targetErr, os.ErrNotExist) {
		return jobsports.Completion{}, targetErr
	}
	switch {
	case !manifestFound && targetExists:
		return jobsports.Completion{}, jobsdomain.NewFailure(jobsdomain.FailureOnlineTargetResidue, errTargetResidue)
	case manifestFound && targetExists:
		if err = downloader.media.RemoveAll(staging); err != nil {
			return jobsports.Completion{}, err
		}
		if err = downloader.media.MkdirAll(path.Dir(stageDir), 0o750); err != nil {
			return jobsports.Completion{}, err
		}
		if err = downloader.media.Rename(target, stageDir); err != nil {
			return jobsports.Completion{}, err
		}
	case !manifestFound:
		if err = downloader.media.RemoveAll(staging); err != nil {
			return jobsports.Completion{}, err
		}
		manifest = stagingManifest{
			Version: stagingManifestVersion, SourceID: ref.SourceID, WorkKey: ref.WorkKey,
			ChapterKey: ref.ChapterKey, ComicID: comicID, ChapterID: chapterID, PageCount: len(pages),
		}
	}
	if err = downloader.media.MkdirAll(stageDir, 0o750); err != nil {
		return jobsports.Completion{}, err
	}
	if err = writeStagingManifest(downloader.media, task.ID, manifest); err != nil {
		return jobsports.Completion{}, jobsdomain.NewFailure(jobsdomain.FailureWrite, err)
	}
	media := make([]librarydomain.Media, len(pages))
	completed := 0
	pageCtx, cancelPages := context.WithCancel(ctx)
	defer cancelPages()
	var pageErr error
	var pageErrOnce sync.Once
	var stateMu sync.Mutex
	var progressMu sync.Mutex
	fail := func(err error) {
		pageErrOnce.Do(func() {
			pageErr = err
			cancelPages()
		})
	}
	var bytesMu sync.Mutex
	chapterBytes := int64(0)
	accountPage := func(size int64) bool {
		bytesMu.Lock()
		defer bytesMu.Unlock()
		chapterBytes += size
		return chapterBytes > downloader.options.MaxChapterBytes
	}
	process := func(position int, page sourcesdomain.Page) {
		if pageCtx.Err() != nil {
			return
		}
		stateMu.Lock()
		entry, reused := manifest.page(page.Index)
		stateMu.Unlock()
		if reused {
			if info, statErr := downloader.media.Stat(path.Join(stageDir, entry.FileName)); statErr == nil && info.Size() == entry.Size && info.Size() > 0 {
				if accountPage(entry.Size) {
					fail(jobsdomain.NewFailure(jobsdomain.FailureOnlineChapterTooLarge, errChapterTooLarge))
					return
				}
				media[position] = onlineMedia(ref, comicID, chapterID, page.Index, entry.FileName, entry.ContentType, entry.Size)
				progressMu.Lock()
				completed++
				progressErr := downloader.reportProgress(pageCtx, task.ID, "downloading", len(pages), completed)
				progressMu.Unlock()
				if progressErr != nil {
					fail(progressErr)
				}
				return
			}
		}
		stream, openErr := downloader.openPage(pageCtx, source, chapterRef, page.Index)
		if openErr != nil {
			fail(onlinePageFailure(pageCtx, openErr))
			return
		}
		reader := bufio.NewReader(stream.Content)
		head, _ := reader.Peek(12)
		extension, contentType, valid := imagetype.Detect(head)
		if !valid {
			stream.Content.Close()
			fail(jobsdomain.NewFailure(jobsdomain.FailureOnlinePageInvalid, sourcesdomain.ErrPageInvalid))
			return
		}
		fileName := fmt.Sprintf("%05d%s", page.Index+1, extension)
		size, writeErr := downloader.writePage(stageDir, fileName, reader)
		stream.Content.Close()
		if writeErr != nil {
			fail(onlineWriteFailure(writeErr))
			return
		}
		stateMu.Lock()
		if previous, ok := manifest.page(page.Index); ok && previous.FileName != fileName {
			_ = downloader.media.Remove(path.Join(stageDir, previous.FileName))
		}
		manifest.set(stagingPage{Index: page.Index, FileName: fileName, ContentType: contentType, Size: size})
		manifestErr := writeStagingManifest(downloader.media, task.ID, manifest)
		stateMu.Unlock()
		if manifestErr != nil {
			fail(jobsdomain.NewFailure(jobsdomain.FailureWrite, manifestErr))
			return
		}
		if accountPage(size) {
			fail(jobsdomain.NewFailure(jobsdomain.FailureOnlineChapterTooLarge, errChapterTooLarge))
			return
		}
		media[position] = onlineMedia(ref, comicID, chapterID, page.Index, fileName, contentType, size)
		progressMu.Lock()
		completed++
		progressErr := downloader.reportProgress(pageCtx, task.ID, "downloading", len(pages), completed)
		progressMu.Unlock()
		if progressErr != nil {
			fail(progressErr)
		}
	}
	type pageJob struct {
		position int
		page     sourcesdomain.Page
	}
	jobs := make(chan pageJob)
	var producer sync.WaitGroup
	producer.Add(1)
	go func() {
		defer producer.Done()
		defer close(jobs)
		for position, page := range pages {
			select {
			case jobs <- pageJob{position: position, page: page}:
			case <-pageCtx.Done():
				return
			}
		}
	}()
	var wait sync.WaitGroup
	wait.Add(downloader.options.PageConcurrency)
	for worker := 0; worker < downloader.options.PageConcurrency; worker++ {
		go func() {
			defer wait.Done()
			for job := range jobs {
				if pageCtx.Err() != nil {
					return
				}
				process(job.position, job.page)
			}
		}()
	}
	wait.Wait()
	producer.Wait()
	if pageErr == nil {
		pageErr = ctx.Err()
	}
	if pageErr != nil {
		return jobsports.Completion{}, pageErr
	}
	if err = downloader.reportProgress(ctx, task.ID, "publishing", len(pages), len(pages)); err != nil {
		return jobsports.Completion{}, err
	}
	if targetExists {
		if _, statErr := downloader.media.Stat(target); statErr == nil {
			return jobsports.Completion{}, jobsdomain.NewFailure(jobsdomain.FailureOnlineTargetResidue, errTargetResidue)
		} else if !errors.Is(statErr, os.ErrNotExist) {
			return jobsports.Completion{}, statErr
		}
	}
	if err = downloader.media.MkdirAll(path.Dir(target), 0o750); err != nil {
		return jobsports.Completion{}, err
	}
	if err = downloader.media.Rename(stageDir, target); err != nil {
		return jobsports.Completion{}, err
	}
	now := time.Now().UTC().Format("2006-01-02T15:04:05.000000000Z")
	plan := librarydomain.Plan{
		Comic:    librarydomain.Comic{ID: comicID, Title: strings.TrimSpace(detail.Title), CreatedAt: now},
		Chapters: []librarydomain.Chapter{{ID: chapterID, Title: chapters[index].Title, GlobalOrder: index + 1, SortOrder: index + 1, MediaVersion: 1}},
		Media:    media,
	}
	publish := ports.OnlinePublish{
		Work:    ingestiondomain.OnlineWorkMap{SourceID: ref.SourceID, WorkKey: ref.WorkKey, ComicID: comicID, CreatedAt: now},
		Chapter: ingestiondomain.OnlineChapterMap{SourceID: ref.SourceID, WorkKey: ref.WorkKey, ChapterKey: ref.ChapterKey, ComicID: comicID, ChapterID: chapterID, CreatedAt: now},
	}
	after := func(ctx context.Context) error {
		_ = downloader.media.RemoveAll(staging)
		return downloader.covers.EnsureCover(ctx, comicID)
	}
	return jobsports.Completion{Persist: downloader.repository.Publish(downloader.library.AppendPlanWriter(plan), publish), AfterCommit: after}, nil
}

func (downloader *OnlineDownloader) writePage(directory, name string, content io.Reader) (int64, error) {
	temporary := path.Join(directory, name+".part")
	final := path.Join(directory, name)
	limit := downloader.options.MaxPageBytes
	file, err := downloader.media.Create(temporary)
	if err != nil {
		return 0, err
	}
	written, copyErr := io.Copy(file, io.LimitReader(content, limit+1))
	if copyErr == nil && written > limit {
		_ = file.Close()
		_ = downloader.media.Remove(temporary)
		return 0, sourcesdomain.ErrPageTooLarge
	}
	if copyErr == nil && !imagetype.Complete(file, path.Ext(name), written) {
		_ = file.Close()
		_ = downloader.media.Remove(temporary)
		return 0, sourcesdomain.ErrPageInvalid
	}
	closeErr := file.Close()
	if copyErr != nil || closeErr != nil {
		_ = downloader.media.Remove(temporary)
		if copyErr != nil {
			return 0, copyErr
		}
		return 0, closeErr
	}
	if err = downloader.media.Rename(temporary, final); err != nil {
		_ = downloader.media.Remove(temporary)
		return 0, err
	}
	return written, nil
}
