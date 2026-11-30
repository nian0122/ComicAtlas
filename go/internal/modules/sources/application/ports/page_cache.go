package ports

import (
	"context"
	"io"
	"os"
	"time"
)

// PageImage 是已落在缓存目录中的页图文件及其 HTTP 校验元数据。
type PageImage struct {
	File        *os.File
	ContentType string
	Size        int64
	ModTime     time.Time
	ETag        string
	CacheHit    bool
}

func (image PageImage) Close() error {
	if image.File == nil {
		return nil
	}
	return image.File.Close()
}

// PageCache 按稳定 key 存取在线页图字节；实现负责校验格式、单页上限、TTL 与淘汰。
type PageCache interface {
	Get(ctx context.Context, key string) (PageImage, bool, error)
	Put(ctx context.Context, key, contentTypeHint string, body io.Reader) error
}
