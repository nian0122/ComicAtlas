// Package imageproxy 为动漫封面、海报与图标提供同源签名代理：只签发不透明短时 token，并经公共 outbound 抓取真实图片。
// 直连模式校验实际拨号 IP 与每次重定向；配置本机代理时字面私网/环回/保留 IP 目标仍在发出前拒绝，域名目标由受信任代理解析连接。
package imageproxy

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"net/url"
	"strings"
	"sync"
	"time"

	"comicatlas.local/backend/internal/platform/imagecache"
	"comicatlas.local/backend/internal/platform/outbound"
)

const (
	// DefaultImagePath 是动漫图片代理的同源路由前缀。
	DefaultImagePath = "/api/v1/anime/image"
	defaultTTL       = time.Hour
	defaultMaxBytes  = 10 << 20
	defaultTimeout   = 30 * time.Second
	defaultWorkers   = 8
	defaultEntries   = 8192
	maxImageURLLen   = 4096
	tokenVersion     = byte(1)
	tokenKeyBytes    = 16
	tokenPayloadLen  = 1 + 8 + tokenKeyBytes
	tokenMACBytes    = 32
	tokenBytes       = tokenPayloadLen + tokenMACBytes
	maxTokenChars    = 160
)

var (
	errNotFound       = errors.New("图片资源不存在")
	errExpired        = errors.New("图片资源过期")
	errUnsupportedImg = errors.New("图片格式不受支持")
	errUpstreamImage  = errors.New("上游图片请求失败")
)

// Options 是图片代理的显式配置；零值使用安全默认值。
type Options struct {
	Now           func() time.Time
	Path          string
	TTL           time.Duration
	MaxBytes      int64
	Timeout       time.Duration
	MaxConcurrent int
	MaxEntries    int
	// Store 是共享的派生磁盘图片缓存；为空时退化为不缓存的直接返回。
	Store imagecache.Store
	// AllowLoopback 与 TLSConfig 仅用于隔离测试；生产保持 false/nil，由 outbound 拒绝环回与内网。
	AllowLoopback bool
	TLSConfig     *tls.Config
	// Proxy 是本机 HTTP(S) 代理；由 outbound 严格校验并用于全部图片上游请求。字面私网/环回/保留 IP 目标仍会在发出前拒绝；域名由受信任代理解析。
	Proxy *url.URL
}

// Service 是线程安全的图片签名与抓取代理。
type Service struct {
	client     *outbound.Client
	now        func() time.Time
	path       string
	ttl        time.Duration
	timeout    time.Duration
	maxEntries int
	key        []byte
	store      imagecache.Store
	flights    *imagecache.Flights
	mu         sync.Mutex
	entries    map[string]imageEntry
}

type imageEntry struct {
	url     string
	expires time.Time
}

// New 创建图片代理并初始化进程级随机密钥与公共安全出站客户端。
func New(options Options) (*Service, error) {
	if options.Now == nil {
		options.Now = time.Now
	}
	if options.Path == "" {
		options.Path = DefaultImagePath
	}
	options.Path = strings.TrimSuffix(options.Path, "/")
	if !strings.HasPrefix(options.Path, "/") || strings.ContainsAny(options.Path, " ?#\r\n") || len(options.Path) > 200 {
		return nil, errors.New("图片代理路径无效")
	}
	if options.TTL <= 0 {
		options.TTL = defaultTTL
	}
	if options.MaxBytes <= 0 {
		options.MaxBytes = defaultMaxBytes
	}
	if options.Timeout <= 0 {
		options.Timeout = defaultTimeout
	}
	if options.MaxConcurrent <= 0 {
		options.MaxConcurrent = defaultWorkers
	}
	if options.MaxEntries <= 0 {
		options.MaxEntries = defaultEntries
	}
	// 总 deadline 由 Serve 统一控制；单次上游尝试只占三分之一，最多三次尝试才能在上游超时后获得重试机会。
	attemptTimeout := options.Timeout / 3
	if attemptTimeout <= 0 {
		attemptTimeout = options.Timeout
	}
	client, err := outbound.New(outbound.Options{
		AnyHost: true, HTTPSOnly: false, Timeout: attemptTimeout,
		MaxBytes: options.MaxBytes, MaxImageBytes: options.MaxBytes,
		StreamTimeout: attemptTimeout, MaxConcurrent: options.MaxConcurrent,
		// 本机代理下单条停滞的 HTTP/2 连接会同时阻塞多条图片流；图片抓取改用逐请求独立 HTTP/1.1 连接。
		DisableHTTP2: true, DisableKeepAlives: true,
		AllowLoopback: options.AllowLoopback, TLSConfig: options.TLSConfig,
		Proxy: options.Proxy,
	})
	if err != nil {
		return nil, err
	}
	key := make([]byte, 32)
	if _, err = rand.Read(key); err != nil {
		return nil, errors.New("图片代理密钥初始化失败")
	}
	return &Service{
		client: client, now: options.Now, path: options.Path, ttl: options.TTL,
		timeout: options.Timeout, maxEntries: options.MaxEntries, key: key,
		store: options.Store, flights: imagecache.NewFlights(), entries: map[string]imageEntry{},
	}, nil
}

// normalizeImageURL 只接受绝对 HTTP(S) 地址；语法非法、带凭据或非 HTTP(S) 一律返回空。
func normalizeImageURL(raw string) (string, bool) {
	if raw == "" || len(raw) > maxImageURLLen || strings.TrimSpace(raw) != raw || strings.ContainsAny(raw, "\r\n\x00") {
		return "", false
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Opaque != "" || parsed.User != nil || parsed.Hostname() == "" {
		return "", false
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return "", false
	}
	return raw, true
}

func (service *Service) resourceKey(rawURL string) []byte {
	mac := hmac.New(sha256.New, service.key)
	mac.Write([]byte("image-url\x00"))
	mac.Write([]byte(rawURL))
	return mac.Sum(nil)[:tokenKeyBytes]
}

func (service *Service) signToken(resourceKey []byte, expires time.Time) string {
	payload := make([]byte, tokenPayloadLen)
	payload[0] = tokenVersion
	binary.BigEndian.PutUint64(payload[1:9], uint64(expires.UnixNano()))
	copy(payload[9:25], resourceKey)
	mac := hmac.New(sha256.New, service.key)
	mac.Write(payload)
	token := append(payload, mac.Sum(nil)...)
	return base64.RawURLEncoding.EncodeToString(token)
}

func (service *Service) verifyToken(token string, now time.Time) ([]byte, error) {
	if token == "" || len(token) > maxTokenChars {
		return nil, errNotFound
	}
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(raw) != tokenBytes {
		return nil, errNotFound
	}
	payload, signature := raw[:tokenPayloadLen], raw[tokenPayloadLen:]
	mac := hmac.New(sha256.New, service.key)
	mac.Write(payload)
	if !hmac.Equal(signature, mac.Sum(nil)) || payload[0] != tokenVersion {
		return nil, errNotFound
	}
	expires := time.Unix(0, int64(binary.BigEndian.Uint64(payload[1:9])))
	resourceKey := append([]byte(nil), payload[9:25]...)
	if !now.Before(expires) {
		return resourceKey, errExpired
	}
	return resourceKey, nil
}

func (service *Service) pruneLocked(now time.Time) {
	for key, entry := range service.entries {
		if !now.Before(entry.expires) {
			delete(service.entries, key)
		}
	}
}

func (service *Service) prune(now time.Time) {
	service.mu.Lock()
	service.pruneLocked(now)
	service.mu.Unlock()
}

// URL 为合法 HTTP(S) 图片地址签发同源代理路径；空值、非法或非 HTTP(S) 地址返回空。
// 签发只做语法与本地条目管理，不访问网络。
func (service *Service) URL(raw string) string {
	normalized, ok := normalizeImageURL(raw)
	if !ok {
		return ""
	}
	resourceKey := service.resourceKey(normalized)
	mapKey := hex.EncodeToString(resourceKey)
	now := service.now()
	service.mu.Lock()
	service.pruneLocked(now)
	entry, exists := service.entries[mapKey]
	if exists {
		entry.expires = now.Add(service.ttl)
		service.entries[mapKey] = entry
	} else {
		if len(service.entries) >= service.maxEntries {
			service.mu.Unlock()
			return ""
		}
		entry = imageEntry{url: normalized, expires: now.Add(service.ttl)}
		service.entries[mapKey] = entry
	}
	expires := entry.expires
	service.mu.Unlock()
	return service.path + "/" + service.signToken(resourceKey, expires)
}
