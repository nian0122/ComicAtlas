package application

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"comicatlas.local/backend/internal/modules/sources/domain"
	"comicatlas.local/backend/internal/platform/imagecache"
)

type PageSource interface {
	OpenPage(context.Context, domain.ChapterRef, int) (domain.PageStream, error)
}

// PageImages 把同一页的并发读取合并为一次回源，并优先返回磁盘缓存。
type PageImages struct {
	source  PageSource
	cache   imagecache.Store
	flights *imagecache.Flights
}

func NewPageImages(source PageSource, cache imagecache.Store) *PageImages {
	return &PageImages{source: source, cache: cache, flights: imagecache.NewFlights()}
}

func (images *PageImages) Open(ctx context.Context, ref domain.ChapterRef, index int) (imagecache.Image, error) {
	key := pageImageKey(ref, index)
	image, err := imagecache.OpenCached(ctx, images.cache, images.flights, key, func(ctx context.Context) error {
		return images.fetch(ctx, key, ref, index)
	})
	if errors.Is(err, imagecache.ErrUnavailable) {
		return imagecache.Image{}, ErrUpstream
	}
	return image, err
}

func (images *PageImages) fetch(ctx context.Context, key string, ref domain.ChapterRef, index int) error {
	stream, err := images.source.OpenPage(ctx, ref, index)
	if err != nil {
		return err
	}
	defer stream.Content.Close()
	if err = images.cache.Put(ctx, key, stream.Content); err != nil {
		if errors.Is(err, imagecache.ErrInvalid) {
			return fmt.Errorf("%w: %v", domain.ErrPageInvalid, err)
		}
		if errors.Is(err, imagecache.ErrTooLarge) {
			return fmt.Errorf("%w: %v", domain.ErrPageTooLarge, err)
		}
		return err
	}
	return nil
}

func pageImageKey(ref domain.ChapterRef, index int) string {
	return "page\x00" + ref.SourceID + "\x00" + ref.WorkKey + "\x00" + ref.ChapterKey + "\x00" + strconv.Itoa(index)
}
