package application

import (
	"context"
	"strconv"
	"sync"

	"comicatlas.local/backend/internal/modules/sources/application/ports"
	"comicatlas.local/backend/internal/modules/sources/domain"
)

type PageSource interface {
	OpenPage(context.Context, domain.ChapterRef, int) (domain.PageStream, error)
}

type pageFlight struct {
	done chan struct{}
	err  error
}

// PageImages 把同一页的并发读取合并为一次回源，并优先返回磁盘缓存。
type PageImages struct {
	source  PageSource
	cache   ports.PageCache
	mu      sync.Mutex
	flights map[string]*pageFlight
}

func NewPageImages(source PageSource, cache ports.PageCache) *PageImages {
	return &PageImages{source: source, cache: cache, flights: make(map[string]*pageFlight)}
}

func (images *PageImages) Open(ctx context.Context, ref domain.ChapterRef, index int) (ports.PageImage, error) {
	if images.cache == nil {
		return ports.PageImage{}, ErrUpstream
	}
	key := pageImageKey(ref, index)
	image, ok, err := images.cache.Get(ctx, key)
	if err != nil {
		return ports.PageImage{}, err
	}
	if ok {
		return image, nil
	}
	if err = images.fill(ctx, key, ref, index); err != nil {
		return ports.PageImage{}, err
	}
	image, ok, err = images.cache.Get(ctx, key)
	if err != nil {
		return ports.PageImage{}, err
	}
	if !ok {
		return ports.PageImage{}, ErrUpstream
	}
	image.CacheHit = false
	return image, nil
}

func (images *PageImages) fill(ctx context.Context, key string, ref domain.ChapterRef, index int) error {
	images.mu.Lock()
	if flight, ok := images.flights[key]; ok {
		images.mu.Unlock()
		select {
		case <-flight.done:
			return flight.err
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	flight := &pageFlight{done: make(chan struct{})}
	images.flights[key] = flight
	images.mu.Unlock()

	err := images.fetch(ctx, key, ref, index)

	images.mu.Lock()
	flight.err = err
	delete(images.flights, key)
	close(flight.done)
	images.mu.Unlock()
	return err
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
