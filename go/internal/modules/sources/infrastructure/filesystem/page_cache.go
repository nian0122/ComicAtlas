package filesystem

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"comicatlas.local/backend/internal/modules/sources/application/ports"
	sourcesdomain "comicatlas.local/backend/internal/modules/sources/domain"
	"comicatlas.local/backend/internal/platform/imagetype"
)

const (
	defaultPageCacheBytes      = int64(2 << 30)
	defaultPageCacheEntryBytes = int64(64 << 20)
	defaultPageCacheTTL        = 7 * 24 * time.Hour
)

var pageCacheContentTypes = map[string]string{
	".jpg":  "image/jpeg",
	".png":  "image/png",
	".gif":  "image/gif",
	".webp": "image/webp",
	".bmp":  "image/bmp",
	".avif": "image/avif",
	".heic": "image/heic",
	".jxl":  "image/jxl",
}

type PageCacheOptions struct {
	MaxBytes      int64
	MaxEntryBytes int64
	TTL           time.Duration
	Now           func() time.Time
}

type pageCacheEntry struct {
	name        string
	size        int64
	modTime     time.Time
	accessed    time.Time
	contentType string
}

// PageCache 是只保存派生页图的磁盘缓存；key 只参与哈希，文件名不来自请求。
type PageCache struct {
	root          *os.Root
	maxBytes      int64
	maxEntryBytes int64
	ttl           time.Duration
	now           func() time.Time

	mu      sync.Mutex
	entries map[string]pageCacheEntry
	total   int64
}

// NewPageCache 打开缓存根目录并清理上次中断留下的 .part 文件与过期项。
func NewPageCache(path string, options PageCacheOptions) (*PageCache, error) {
	if path == "" {
		return nil, sourcesdomain.ErrPageInvalid
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	if err = os.MkdirAll(absolute, 0750); err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(absolute)
	if err != nil {
		return nil, err
	}
	if options.MaxBytes <= 0 {
		options.MaxBytes = defaultPageCacheBytes
	}
	if options.MaxEntryBytes <= 0 {
		options.MaxEntryBytes = defaultPageCacheEntryBytes
	}
	if options.MaxBytes < options.MaxEntryBytes {
		options.MaxBytes = options.MaxEntryBytes
	}
	if options.TTL <= 0 {
		options.TTL = defaultPageCacheTTL
	}
	now := options.Now
	if now == nil {
		now = time.Now
	}
	cache := &PageCache{
		root:          root,
		maxBytes:      options.MaxBytes,
		maxEntryBytes: options.MaxEntryBytes,
		ttl:           options.TTL,
		now:           now,
		entries:       make(map[string]pageCacheEntry),
	}
	if err = cache.load(); err != nil {
		_ = root.Close()
		return nil, err
	}
	return cache, nil
}

func (cache *PageCache) Close() error { return cache.root.Close() }

var _ ports.PageCache = (*PageCache)(nil)

// Get 命中时只更新内存访问时间，不改文件 mtime，保证 ETag 在缓存生命周期内稳定。
func (cache *PageCache) Get(ctx context.Context, key string) (ports.PageImage, bool, error) {
	if err := ctx.Err(); err != nil {
		return ports.PageImage{}, false, err
	}
	hash := pageCacheHash(key)
	cache.mu.Lock()
	entry, ok := cache.entries[hash]
	if !ok {
		cache.mu.Unlock()
		return ports.PageImage{}, false, nil
	}
	if cache.expired(entry) {
		cache.removeLocked(hash, entry)
		cache.mu.Unlock()
		return ports.PageImage{}, false, nil
	}
	file, err := cache.root.Open(entry.name)
	if err != nil {
		cache.removeLocked(hash, entry)
		cache.mu.Unlock()
		return ports.PageImage{}, false, nil
	}
	info, statErr := file.Stat()
	if statErr != nil || !info.Mode().IsRegular() || info.Size() != entry.size {
		_ = file.Close()
		cache.removeLocked(hash, entry)
		cache.mu.Unlock()
		return ports.PageImage{}, false, nil
	}
	entry.accessed = cache.now()
	cache.entries[hash] = entry
	cache.mu.Unlock()
	return ports.PageImage{
		File:        file,
		ContentType: entry.contentType,
		Size:        entry.size,
		ModTime:     entry.modTime,
		ETag:        pageImageETag(entry.size, entry.modTime),
		CacheHit:    true,
	}, true, nil
}

// Put 先写同目录临时文件，按魔数校验并限制单页体积，成功后原子改名。
func (cache *PageCache) Put(ctx context.Context, key, contentTypeHint string, body io.Reader) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if body == nil {
		return sourcesdomain.ErrPageInvalid
	}
	hash := pageCacheHash(key)
	cache.mu.Lock()
	if entry, ok := cache.entries[hash]; ok && !cache.expired(entry) {
		cache.mu.Unlock()
		return nil
	}
	cache.mu.Unlock()

	bucket := hash[:2]
	if err := cache.root.MkdirAll(bucket, 0750); err != nil {
		return err
	}
	suffix, err := randomSuffix()
	if err != nil {
		return err
	}
	temporary := bucket + "/" + hash + "." + suffix + ".part"
	file, err := cache.root.OpenFile(temporary, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	extension, cleanupErr := cache.writeTemporary(ctx, file, body)
	if cleanupErr != nil {
		_ = cache.root.Remove(temporary)
		return cleanupErr
	}
	finalName := bucket + "/" + hash + extension
	cache.mu.Lock()
	if previous, ok := cache.entries[hash]; ok {
		if err = cache.root.Remove(previous.name); err != nil && !errors.Is(err, os.ErrNotExist) {
			_ = cache.root.Remove(temporary)
			cache.mu.Unlock()
			return err
		}
		delete(cache.entries, hash)
		cache.total -= previous.size
	}
	if err = cache.root.Rename(temporary, finalName); err != nil {
		if errors.Is(err, os.ErrExist) {
			_ = cache.root.Remove(finalName)
			err = cache.root.Rename(temporary, finalName)
		}
		if err != nil {
			_ = cache.root.Remove(temporary)
			cache.mu.Unlock()
			return err
		}
	}
	info, statErr := cache.root.Lstat(finalName)
	if statErr != nil {
		cache.mu.Unlock()
		return statErr
	}
	contentType := pageCacheContentTypes[filepath.Ext(finalName)]
	if contentType == "" {
		contentType = strings.TrimSpace(contentTypeHint)
	}
	now := cache.now()
	cache.entries[hash] = pageCacheEntry{
		name:        finalName,
		size:        info.Size(),
		modTime:     info.ModTime(),
		accessed:    now,
		contentType: contentType,
	}
	cache.total += info.Size()
	cache.evictLocked(now)
	cache.mu.Unlock()
	return nil
}

func (cache *PageCache) writeTemporary(ctx context.Context, file *os.File, body io.Reader) (string, error) {
	head := make([]byte, 512)
	n, readErr := io.ReadFull(body, head)
	if readErr != nil && !errors.Is(readErr, io.ErrUnexpectedEOF) && !errors.Is(readErr, io.EOF) {
		_ = file.Close()
		return "", readErr
	}
	if n == 0 {
		_ = file.Close()
		return "", sourcesdomain.ErrPageInvalid
	}
	extension, _, ok := imagetype.Detect(head[:n])
	if !ok {
		_ = file.Close()
		return "", sourcesdomain.ErrPageInvalid
	}
	written, err := file.Write(head[:n])
	if err != nil || written != n {
		_ = file.Close()
		return "", sourcesdomain.ErrPageInvalid
	}
	remaining := cache.maxEntryBytes - int64(n) + 1
	if remaining < 1 {
		_ = file.Close()
		return "", sourcesdomain.ErrPageTooLarge
	}
	copied, err := io.Copy(file, io.LimitReader(contextReader{ctx: ctx, reader: body}, remaining))
	if err != nil {
		_ = file.Close()
		return "", err
	}
	total := int64(n) + copied
	if total > cache.maxEntryBytes {
		_ = file.Close()
		return "", sourcesdomain.ErrPageTooLarge
	}
	// 派生缓存不需要 fsync；避免每张页图都等落盘再返回。
	if err = file.Close(); err != nil {
		return "", err
	}
	return extension, nil
}

func (cache *PageCache) load() error {
	directory, err := cache.root.Open(".")
	if err != nil {
		return err
	}
	rootEntries, err := directory.ReadDir(-1)
	_ = directory.Close()
	if err != nil {
		return err
	}
	now := cache.now()
	for _, rootEntry := range rootEntries {
		if !rootEntry.IsDir() {
			continue
		}
		bucket := rootEntry.Name()
		if len(bucket) != 2 || !isHex(bucket) {
			continue
		}
		bucketDirectory, openErr := cache.root.Open(bucket)
		if openErr != nil {
			continue
		}
		entries, readErr := bucketDirectory.ReadDir(-1)
		_ = bucketDirectory.Close()
		if readErr != nil {
			continue
		}
		for _, entry := range entries {
			name := bucket + "/" + entry.Name()
			if strings.HasSuffix(entry.Name(), ".part") {
				_ = cache.root.Remove(name)
				continue
			}
			hash, extension, ok := parsePageCacheName(entry.Name())
			if !ok {
				continue
			}
			// 目录枚举已带回文件属性，不能再逐文件 Lstat：移动盘冷启动时几千次元数据
			// 查询与启动快照等写入争用，会让缓存加载从亚秒级拖到数分钟，阻塞监听入口。
			info, statErr := entry.Info()
			if statErr != nil || !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
				continue
			}
			if cache.ttl > 0 && now.Sub(info.ModTime()) > cache.ttl {
				_ = cache.root.Remove(name)
				continue
			}
			contentType, known := pageCacheContentTypes[extension]
			if !known {
				continue
			}
			cache.entries[hash] = pageCacheEntry{
				name:        name,
				size:        info.Size(),
				modTime:     info.ModTime(),
				accessed:    info.ModTime(),
				contentType: contentType,
			}
			cache.total += info.Size()
		}
	}
	cache.evictLocked(now)
	return nil
}

func (cache *PageCache) evictLocked(now time.Time) {
	if cache.total <= cache.maxBytes {
		return
	}
	target := cache.maxBytes * 9 / 10
	if target < 0 {
		target = 0
	}
	hashes := make([]string, 0, len(cache.entries))
	for hash := range cache.entries {
		hashes = append(hashes, hash)
	}
	sort.Slice(hashes, func(left, right int) bool {
		return cache.entries[hashes[left]].accessed.Before(cache.entries[hashes[right]].accessed)
	})
	for _, hash := range hashes {
		if cache.total <= target {
			return
		}
		entry := cache.entries[hash]
		if err := cache.root.Remove(entry.name); err != nil {
			entry.accessed = now
			cache.entries[hash] = entry
			continue
		}
		delete(cache.entries, hash)
		cache.total -= entry.size
	}
}

func (cache *PageCache) removeLocked(hash string, entry pageCacheEntry) {
	if err := cache.root.Remove(entry.name); err != nil {
		entry.accessed = cache.now()
		cache.entries[hash] = entry
		return
	}
	delete(cache.entries, hash)
	cache.total -= entry.size
}

func (cache *PageCache) expired(entry pageCacheEntry) bool {
	return cache.ttl > 0 && cache.now().Sub(entry.modTime) > cache.ttl
}

func pageCacheHash(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:16])
}

func parsePageCacheName(name string) (string, string, bool) {
	dot := strings.LastIndexByte(name, '.')
	if dot != 32 {
		return "", "", false
	}
	hash := name[:dot]
	extension := name[dot:]
	if !isHex(hash) {
		return "", "", false
	}
	if _, ok := pageCacheContentTypes[extension]; !ok {
		return "", "", false
	}
	return hash, extension, true
}

func pageImageETag(size int64, modTime time.Time) string {
	return fmt.Sprintf(`"%x-%x"`, size, modTime.UnixNano())
}

func randomSuffix() (string, error) {
	var value [8]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(value[:]), nil
}

func isHex(value string) bool {
	for _, char := range value {
		if (char < '0' || char > '9') && (char < 'a' || char > 'f') {
			return false
		}
	}
	return true
}

type contextReader struct {
	ctx    context.Context
	reader io.Reader
}

func (reader contextReader) Read(buffer []byte) (int, error) {
	if err := reader.ctx.Err(); err != nil {
		return 0, err
	}
	return reader.reader.Read(buffer)
}
