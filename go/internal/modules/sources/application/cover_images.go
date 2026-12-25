package application

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"comicatlas.local/backend/internal/modules/sources/domain"
	"comicatlas.local/backend/internal/platform/imagecache"
)

// rateLimitWindow 是上游限流的负缓存窗口：窗口内同一地址直接返回限流错误，不再回源。
const rateLimitWindow = 30 * time.Second

// CoverSource 按来源 ID 取回单张来源图片（在线封面等）。
type CoverSource interface {
	OpenImage(context.Context, string, string) (domain.PageStream, error)
}

// CoverImages 将同一张来源图片的并发取图合并为一次回源，并落盘缓存；
// 上游限流结果保留短暂窗口，避免重试持续回源。
type CoverImages struct {
	source       CoverSource
	cache        imagecache.Store
	flights      *imagecache.Flights
	mutex        sync.Mutex
	rateLimited  map[string]rateLimitFailure
	now          func() time.Time
	rateLimitTTL time.Duration
}

// rateLimitFailure 记录一张封面的限流结果与失效时间。
type rateLimitFailure struct {
	err     error
	expires time.Time
}

func NewCoverImages(source CoverSource, cache imagecache.Store) *CoverImages {
	return &CoverImages{
		source: source, cache: cache, flights: imagecache.NewFlights(),
		rateLimited: make(map[string]rateLimitFailure), now: time.Now, rateLimitTTL: rateLimitWindow,
	}
}

func (images *CoverImages) Open(ctx context.Context, sourceID, target string) (imagecache.Image, error) {
	key := coverImageKey(sourceID, target)
	if err := images.recentRateLimit(key); err != nil {
		return imagecache.Image{}, err
	}
	image, err := imagecache.OpenCached(ctx, images.cache, images.flights, key, func(ctx context.Context) error {
		err := images.fetch(ctx, key, sourceID, target)
		images.recordRateLimit(key, err)
		return err
	})
	if errors.Is(err, imagecache.ErrUnavailable) {
		return imagecache.Image{}, ErrUpstream
	}
	return image, err
}

func (images *CoverImages) fetch(ctx context.Context, key, sourceID, target string) error {
	stream, err := images.source.OpenImage(ctx, sourceID, target)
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

// recentRateLimit 返回窗口内记录的限流错误；过期记录顺带清理。
func (images *CoverImages) recentRateLimit(key string) error {
	images.mutex.Lock()
	defer images.mutex.Unlock()
	failure, ok := images.rateLimited[key]
	if !ok {
		return nil
	}
	if images.now().Before(failure.expires) {
		return failure.err
	}
	delete(images.rateLimited, key)
	return nil
}

// recordRateLimit 只缓存限流失败；成功或其他错误都会清除旧记录。
func (images *CoverImages) recordRateLimit(key string, err error) {
	images.mutex.Lock()
	defer images.mutex.Unlock()
	if !errors.Is(err, ErrRateLimited) {
		delete(images.rateLimited, key)
		return
	}
	images.rateLimited[key] = rateLimitFailure{err: err, expires: images.now().Add(images.rateLimitTTL)}
}

func coverImageKey(sourceID, target string) string {
	return "cover\x00" + sourceID + "\x00" + target
}
