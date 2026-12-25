// Package imagecache 为在线图片提供共享的派生磁盘缓存、同 key 并发回源合并与文件读取元数据。
package imagecache

import (
	"context"
	"errors"
	"io"
	"os"
	"time"
)

var (
	// ErrInvalid 表示待缓存内容不是可识别的完整图片或缓存条目已不可读。
	ErrInvalid = errors.New("图片缓存内容无效")
	// ErrTooLarge 表示单张图片超过缓存配置的条目上限。
	ErrTooLarge = errors.New("图片缓存条目超过上限")
	// ErrUnavailable 表示回源完成后缓存仍不可读取。
	ErrUnavailable = errors.New("图片缓存回源后不可用")
)

// Image 是已落在缓存目录中的图片文件及其 HTTP 校验元数据。
type Image struct {
	File        *os.File
	ContentType string
	Size        int64
	ModTime     time.Time
	ETag        string
	CacheHit    bool
}

func (image Image) Close() error {
	if image.File == nil {
		return nil
	}
	return image.File.Close()
}

// Store 按稳定 key 存取图片字节；实现负责格式校验、单条上限、TTL 与淘汰。
type Store interface {
	Get(ctx context.Context, key string) (Image, bool, error)
	Put(ctx context.Context, key string, body io.Reader) error
}
