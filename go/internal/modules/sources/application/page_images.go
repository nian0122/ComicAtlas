package application

import (
	"context"
	"strconv"

	"comicatlas.local/backend/internal/modules/sources/application/ports"
	"comicatlas.local/backend/internal/modules/sources/domain"
)

type PageSource interface {
	OpenPage(context.Context, domain.ChapterRef, int) (domain.PageStream, error)
}

// PageImages 把同一页的并发读取合并为一次回源，并优先返回磁盘缓存。
type PageImages struct {
	source  PageSource
	cache   ports.PageCache
	flights *imageFlights
}

func NewPageImages(source PageSource, cache ports.PageCache) *PageImages {
	return &PageImages{source: source, cache: cache, flights: newImageFlights()}
}

func (images *PageImages) Open(ctx context.Context, ref domain.ChapterRef, index int) (ports.PageImage, error) {
	key := pageImageKey(ref, index)
	return openCached(ctx, images.cache, images.flights, key, func(ctx context.Context) error {
		return images.fetch(ctx, key, ref, index)
	})
}

func (images *PageImages) fetch(ctx context.Context, key string, ref domain.ChapterRef, index int) error {
	stream, err := images.source.OpenPage(ctx, ref, index)
	if err != nil {
		return err
	}
	defer stream.Content.Close()
	return images.cache.Put(ctx, key, stream.ContentType, stream.Content)
}

func pageImageKey(ref domain.ChapterRef, index int) string {
	return ref.SourceID + "\x00" + ref.WorkKey + "\x00" + ref.ChapterKey + "\x00" + strconv.Itoa(index)
}
