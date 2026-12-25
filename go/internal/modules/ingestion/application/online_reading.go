package application

import (
	"context"

	ingestiondomain "comicatlas.local/backend/internal/modules/ingestion/domain"
	libraryapp "comicatlas.local/backend/internal/modules/library/application"
	librarydomain "comicatlas.local/backend/internal/modules/library/domain"
)

// OnlineReading 让来源阅读复用已下载的本地章节。
type OnlineReading struct {
	imports *OnlineImports
	library *libraryapp.Service
}

func NewOnlineReading(imports *OnlineImports, library *libraryapp.Service) *OnlineReading {
	return &OnlineReading{imports: imports, library: library}
}

// LocalChapter 返回来源章节对应的活动本地章节；未下载时 found 为 false。
func (reading *OnlineReading) LocalChapter(ctx context.Context, ref ingestiondomain.OnlineChapterRef) (librarydomain.Reader, bool, error) {
	chapterID, found, err := reading.imports.ImportedChapter(ctx, ref)
	if err != nil || !found {
		return librarydomain.Reader{}, false, err
	}
	chapter, err := reading.library.Reader(ctx, chapterID)
	if err != nil {
		return librarydomain.Reader{}, false, err
	}
	return chapter, true, nil
}
