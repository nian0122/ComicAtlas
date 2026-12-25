// Package playbackproxy 提供动漫线路候选探活、内存播放会话、HMAC 令牌与安全媒体代理。
// 上游访问统一经公共 outbound：直连模式校验实际拨号 IP 与每次重定向；配置本机代理时仍在发出前拒绝字面私网/环回/保留 IP 目标，
// 但域名目标由用户信任的本机代理解析与连接（Go 无法校验代理侧解析结果），不在此重复 SSRF 实现。
package playbackproxy

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"comicatlas.local/backend/internal/platform/outbound"
)

var (
	// ErrNotFound 表示候选、会话、子资源或令牌签名无效。
	ErrNotFound = errors.New("播放资源不存在")
	// ErrExpired 表示候选或会话已过期。
	ErrExpired = errors.New("播放资源已过期")
	// ErrNotPlayable 表示候选不在可播范围。
	ErrNotPlayable = errors.New("候选不可播放")
	// ErrLimit 表示播放代理的全局活跃会话或资源数量达到上限。
	ErrLimit       = errors.New("播放资源数量超出上限")
	errUpstream    = errors.New("上游媒体请求失败")
	errUnsupported = errors.New("不支持的媒体资源")
)

const (
	// DefaultPlaybackPath 是播放代理同源路由前缀。
	DefaultPlaybackPath = "/api/v1/anime/playback"
	// defaultStreamUserAgent 用于插件未提供 UA 的媒体请求，避免上游按非浏览器客户端拒绝探活或播放。
	defaultStreamUserAgent   = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
	maxSessionResources      = 32768
	defaultMaxSessions       = 256
	defaultMaxTotalResources = 131072
)

// Options 是播放代理的显式依赖与限制；零值使用安全默认值。
type Options struct {
	Now              func() time.Time
	PlaybackPath     string
	CandidateTTL     time.Duration
	SessionTTL       time.Duration
	ProbeTimeout     time.Duration
	IdleTimeout      time.Duration
	HeaderTimeout    time.Duration
	UpstreamTimeout  time.Duration
	PlaylistTimeout  time.Duration
	SubtitleTimeout  time.Duration
	MaxConcurrency   int
	ParallelProbes   int
	MaxPlaylistBytes int64
	// MaxSessions 与 MaxTotalResources 是全局内存上限，防止重复创建会话或直播资源表无限增长。
	MaxSessions       int
	MaxTotalResources int
	// AllowLoopback 仅用于隔离测试；生产必须保持 false，由 outbound 拒绝环回与内网。
	AllowLoopback bool
	// Proxy 是本机 HTTP(S) 代理；由 outbound 严格校验并用于全部媒体上游请求。字面私网/环回/保留 IP 目标仍会在发出前拒绝；域名由受信任代理解析。
	Proxy *url.URL
}

// Service 是线程安全的播放代理与内存会话服务。
type Service struct {
	client            *outbound.Client
	now               func() time.Time
	playbackPath      string
	candidateTTL      time.Duration
	sessionTTL        time.Duration
	probeTimeout      time.Duration
	idleTimeout       time.Duration
	upstreamTimeout   time.Duration
	playlistTimeout   time.Duration
	subtitleTimeout   time.Duration
	maxConcurrency    int
	parallelProbes    int
	maxPlaylist       int64
	maxSessions       int
	maxTotalResources int
	totalResources    int
	key               []byte
	mu                sync.Mutex
	candidates        map[string]*candidate
	sessions          map[string]*session
}

// New 创建播放代理；使用公共 outbound 公网模式（允许公网 HTTP 与 HTTPS）并校验实际拨号地址。
func New(options Options) (*Service, error) {
	if options.Now == nil {
		options.Now = time.Now
	}
	if options.PlaybackPath == "" {
		options.PlaybackPath = DefaultPlaybackPath
	}
	options.PlaybackPath = strings.TrimSuffix(options.PlaybackPath, "/")
	if !strings.HasPrefix(options.PlaybackPath, "/") || strings.ContainsAny(options.PlaybackPath, "?#\r\n ") || len(options.PlaybackPath) > 200 {
		return nil, errors.New("播放代理路径无效")
	}
	if options.CandidateTTL <= 0 {
		options.CandidateTTL = 10 * time.Minute
	}
	if options.SessionTTL <= 0 {
		options.SessionTTL = 2 * time.Hour
	}
	if options.ProbeTimeout <= 0 {
		options.ProbeTimeout = 5 * time.Second
	}
	if options.IdleTimeout <= 0 {
		options.IdleTimeout = 60 * time.Second
	}
	if options.HeaderTimeout <= 0 {
		options.HeaderTimeout = 1200 * time.Millisecond
	}
	if options.UpstreamTimeout <= 0 {
		options.UpstreamTimeout = 10 * time.Second
	}
	if options.PlaylistTimeout <= 0 {
		options.PlaylistTimeout = 15 * time.Second
	}
	if options.SubtitleTimeout <= 0 {
		options.SubtitleTimeout = 15 * time.Second
	}
	if options.MaxConcurrency <= 0 {
		options.MaxConcurrency = 8
	}
	if options.ParallelProbes <= 0 {
		options.ParallelProbes = 4
	}
	if options.MaxPlaylistBytes <= 0 {
		options.MaxPlaylistBytes = 8 << 20
	}
	if options.MaxSessions <= 0 {
		options.MaxSessions = defaultMaxSessions
	}
	if options.MaxTotalResources <= 0 {
		options.MaxTotalResources = defaultMaxTotalResources
	}
	client, err := outbound.New(outbound.Options{
		AnyHost: true, HTTPSOnly: false, Timeout: options.UpstreamTimeout,
		MaxBytes: options.MaxPlaylistBytes, MaxImageBytes: 64 << 20,
		StreamTimeout: options.SessionTTL, MaxConcurrent: 64,
		// 保留 HTTP/1.1 长连接复用以降低分片握手延迟；响应头短超时后由流式重试自动换新连接。
		DisableHTTP2: true, HeaderTimeout: options.HeaderTimeout,
		IdleTimeout: options.IdleTimeout, AllowLoopback: options.AllowLoopback,
		Proxy: options.Proxy,
	})
	if err != nil {
		return nil, err
	}
	key := make([]byte, 32)
	if _, err = rand.Read(key); err != nil {
		return nil, errors.New("播放令牌密钥初始化失败")
	}
	return &Service{
		client: client, now: options.Now, playbackPath: options.PlaybackPath,
		candidateTTL: options.CandidateTTL, sessionTTL: options.SessionTTL,
		probeTimeout: options.ProbeTimeout, idleTimeout: options.IdleTimeout,
		upstreamTimeout: options.UpstreamTimeout, playlistTimeout: options.PlaylistTimeout,
		subtitleTimeout: options.SubtitleTimeout, maxConcurrency: options.MaxConcurrency,
		parallelProbes: options.ParallelProbes, maxPlaylist: options.MaxPlaylistBytes,
		maxSessions: options.MaxSessions, maxTotalResources: options.MaxTotalResources,
		key: key, candidates: map[string]*candidate{}, sessions: map[string]*session{},
	}, nil
}

// WriteError 输出与统一 API 错误信封一致的安全错误；不包含上游地址、请求头或内部原因。
func WriteError(response http.ResponseWriter, status int, code, message string) {
	response.Header().Set("Content-Type", "application/json; charset=utf-8")
	response.Header().Set("Cache-Control", "no-store")
	response.Header().Set("X-Content-Type-Options", "nosniff")
	response.WriteHeader(status)
	_ = json.NewEncoder(response).Encode(apiErrorEnvelope{Error: apiError{Code: code, Message: message, Details: []string{}}})
}

func writePlaybackError(response http.ResponseWriter, err error) int {
	switch {
	case errors.Is(err, ErrExpired):
		WriteError(response, http.StatusGone, "ANIME_PLAYBACK_EXPIRED", "播放资源已过期")
		return http.StatusGone
	case errors.Is(err, ErrNotFound):
		WriteError(response, http.StatusNotFound, "ANIME_PLAYBACK_NOT_FOUND", "播放资源不存在或已失效")
		return http.StatusNotFound
	case errors.Is(err, ErrLimit):
		WriteError(response, http.StatusServiceUnavailable, "ANIME_PLAYBACK_BUSY", "播放资源数量已达上限")
		return http.StatusServiceUnavailable
	default:
		WriteError(response, http.StatusBadGateway, "ANIME_PLAYBACK_UPSTREAM", "播放资源暂时不可用")
		return http.StatusBadGateway
	}
}

func cloneHeaders(headers map[string]string) map[string]string {
	cloned := make(map[string]string, len(headers)+1)
	for name, value := range headers {
		cloned[name] = value
	}
	return cloned
}

func hasHeader(headers map[string]string, name string) bool {
	for key, value := range headers {
		if strings.EqualFold(key, name) && strings.TrimSpace(value) != "" {
			return true
		}
	}
	return false
}

func streamingHeaders(headers map[string]string, referer string) map[string]string {
	cloned := cloneHeaders(headers)
	if referer != "" && !hasHeader(cloned, "Referer") {
		cloned["Referer"] = referer
	}
	if !hasHeader(cloned, "User-Agent") {
		cloned["User-Agent"] = defaultStreamUserAgent
	}
	return cloned
}
