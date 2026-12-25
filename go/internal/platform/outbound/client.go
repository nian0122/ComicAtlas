// Package outbound 统一处理受限网络请求：逐次校验拨号与重定向目标，并限制响应大小、并发和超时。
// 书源模式只访问声明主机；公网模式（AnyHost）仍拒绝内网、环回与保留地址。
package outbound

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

var (
	// ErrRestricted 表示目标协议、主机或解析地址不在允许范围。
	ErrRestricted = errors.New("目标地址受限")
	// ErrOversize 表示响应超过大小上限。
	ErrOversize = errors.New("响应内容过大")
	// ErrStatus 表示上游返回非 2xx 状态。
	ErrStatus = errors.New("上游返回异常状态")
)

const (
	maxGetAttempts    = 3
	maxStreamAttempts = 3
	retryDelay        = 300 * time.Millisecond
	streamRetryDelay  = 50 * time.Millisecond
)

// Options 是出站请求的固定限制；启动时创建，运行期复用。
type Options struct {
	Hosts []string
	// HostSuffixes 允许指定域及其子域；仍逐次校验拨号地址与重定向。
	HostSuffixes []string
	// AnyHost 允许任意公网主机；仍需 HTTPSOnly 或调用方自行约束协议。
	AnyHost bool
	// HTTPSOnly 拒绝所有非 HTTPS 目标与重定向。
	HTTPSOnly bool
	// DisableHTTP2 只对单请求 HTTP/1.1 连接敏感的场景禁用 HTTP/2 多路复用，避免单条停滞连接阻塞全部流。
	DisableHTTP2 bool
	// DisableKeepAlives 让每次请求使用独立连接，避免池中已停滞但未关闭的连接拖慢后续请求。
	DisableKeepAlives bool
	Timeout           time.Duration
	MaxBytes          int64
	// MaxImageBytes 是流式读取的默认单次上限；与 JSON 的 MaxBytes 分离。
	MaxImageBytes int64
	// StreamTimeout 覆盖流式响应从发起到 body 关闭的时长。
	StreamTimeout time.Duration
	MaxConcurrent int
	// HeaderTimeout 是等待上游响应头的最长时间；零值不额外限制。
	HeaderTimeout time.Duration
	// IdleTimeout 是流式响应两次读取之间的最长空闲时间；零值不启用。
	IdleTimeout time.Duration
	// AllowLoopback 只用于隔离测试；生产禁止访问环回与内网地址。
	AllowLoopback bool
	// Proxy 是可选代理；配置后拨号目标是代理，读取目标仍受主机允许清单约束。
	Proxy *url.URL
	// Jar 让需要站点偏好 cookie 的书源在重定向和后续请求中保留会话。
	Jar http.CookieJar
	// TLSConfig 只用于测试注入受信任测试证书；生产保持 nil 使用系统根证书。
	TLSConfig *tls.Config
}

// Client 是并发安全的出站 HTTP 客户端。
type Client struct {
	hosts         map[string]bool
	hostSuffixes  []string
	anyHost       bool
	httpsOnly     bool
	http          *http.Client
	stream        *http.Client
	limit         chan struct{}
	maxBytes      int64
	maxImageBytes int64
	streamTimeout time.Duration
	idleTimeout   time.Duration
	allowLoopback bool
	proxy         *url.URL
}

// Stream 是未缓冲的流式响应；调用方必须关闭 Body 以释放并发槽。
type Stream struct {
	URL         *url.URL
	Status      int
	ContentType string
	Header      http.Header
	Body        io.ReadCloser
}

// StreamRequest 是一次流式 GET/HEAD 请求；响应头与请求头均原样交给调用方判定。
type StreamRequest struct {
	Method  string
	URL     string
	Headers map[string]string
	// Limit 是本次响应体字节上限；0 使用客户端 MaxImageBytes，负数表示不限制。
	Limit int64
}

func (stream *Stream) Close() error {
	if stream == nil || stream.Body == nil {
		return nil
	}
	return stream.Body.Close()
}

// Response 是完整读取后的上游响应。
type Response struct {
	URL         *url.URL
	Status      int
	ContentType string
	Body        []byte
}

// New 创建客户端；未启用 AnyHost 时 Hosts/HostSuffixes 决定唯一可访问主机集合。
func New(options Options) (*Client, error) {
	if !options.AnyHost && len(options.Hosts) == 0 && len(options.HostSuffixes) == 0 {
		return nil, errors.New("出站请求缺少允许主机")
	}
	if options.Timeout <= 0 {
		options.Timeout = 20 * time.Second
	}
	if options.MaxBytes <= 0 {
		options.MaxBytes = 4 << 20
	}
	if options.MaxImageBytes <= 0 {
		options.MaxImageBytes = 64 << 20
	}
	if options.StreamTimeout <= 0 {
		options.StreamTimeout = 2 * time.Minute
	}
	if options.MaxConcurrent <= 0 {
		options.MaxConcurrent = 4
	}
	if options.Proxy != nil {
		if err := validateProxyURL(options.Proxy); err != nil {
			return nil, err
		}
	}
	client := &Client{
		hosts:         make(map[string]bool, len(options.Hosts)),
		limit:         make(chan struct{}, options.MaxConcurrent),
		anyHost:       options.AnyHost,
		httpsOnly:     options.HTTPSOnly,
		maxBytes:      options.MaxBytes,
		maxImageBytes: options.MaxImageBytes,
		streamTimeout: options.StreamTimeout,
		idleTimeout:   options.IdleTimeout,
		allowLoopback: options.AllowLoopback,
		proxy:         options.Proxy,
	}
	for _, host := range options.Hosts {
		client.hosts[strings.ToLower(strings.TrimSpace(host))] = true
	}
	for _, suffix := range options.HostSuffixes {
		suffix = strings.ToLower(strings.TrimSpace(suffix))
		if suffix == "" || strings.ContainsAny(suffix, "/:* ") || !strings.Contains(suffix, ".") || strings.HasPrefix(suffix, ".") || strings.HasSuffix(suffix, ".") {
			return nil, errors.New("出站请求的允许域无效")
		}
		client.hostSuffixes = append(client.hostSuffixes, suffix)
	}
	dialer := &net.Dialer{Timeout: options.Timeout, Control: client.control}
	transport := &http.Transport{
		DialContext:         dialer.DialContext,
		ForceAttemptHTTP2:   !options.DisableHTTP2,
		DisableKeepAlives:   options.DisableKeepAlives,
		MaxIdleConnsPerHost: 4,
		IdleConnTimeout:     90 * time.Second,
	}
	if options.HeaderTimeout > 0 {
		transport.ResponseHeaderTimeout = options.HeaderTimeout
	}
	if options.TLSConfig != nil {
		transport.TLSClientConfig = options.TLSConfig.Clone()
	}
	if options.Proxy != nil {
		transport.Proxy = http.ProxyURL(options.Proxy)
	}
	redirect := func(request *http.Request, via []*http.Request) error {
		if len(via) >= 5 {
			return fmt.Errorf("%w: 重定向次数过多", ErrRestricted)
		}
		return client.check(request.URL)
	}
	client.http = &http.Client{Timeout: options.Timeout, Transport: transport, CheckRedirect: redirect}
	// 流式读取不使用 Client.Timeout（它包含 body 读取），由 StreamTimeout 控制。
	client.stream = &http.Client{Transport: transport, CheckRedirect: redirect}
	if options.Jar != nil {
		client.http.Jar = options.Jar
		client.stream.Jar = options.Jar
	}
	return client, nil
}

// validateProxyURL 严格校验 HTTP(S) 代理地址：拒绝凭据、查询、片段、非根路径与非法端口，不回显原始地址。
func validateProxyURL(proxy *url.URL) error {
	if proxy == nil {
		return nil
	}
	if (proxy.Scheme != "http" && proxy.Scheme != "https") || proxy.Hostname() == "" ||
		proxy.User != nil || proxy.Opaque != "" || proxy.RawPath != "" ||
		(proxy.Path != "" && proxy.Path != "/") || proxy.RawQuery != "" || proxy.ForceQuery || proxy.Fragment != "" {
		return errors.New("出站代理地址无效")
	}
	if port := proxy.Port(); port != "" {
		number, err := strconv.Atoi(port)
		if err != nil || number < 1 || number > 65535 {
			return errors.New("出站代理地址无效")
		}
	}
	return nil
}

func (client *Client) control(network, address string, _ syscall.RawConn) error {
	if client.proxy != nil {
		// 配置代理时拨号目标是受信任代理；目标主机仍由 check 按允许清单校验。
		return nil
	}
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return fmt.Errorf("%w: 拨号地址无效", ErrRestricted)
	}
	addr, err := netip.ParseAddr(host)
	if err != nil {
		return fmt.Errorf("%w: 拨号地址不是 IP", ErrRestricted)
	}
	if client.blocked(addr) {
		return fmt.Errorf("%w: 内网或环回地址", ErrRestricted)
	}
	return nil
}

var blockedIPv4 = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),       // 未指定与当前网络
	netip.MustParsePrefix("10.0.0.0/8"),      // 私网
	netip.MustParsePrefix("100.64.0.0/10"),   // 运营商级 NAT
	netip.MustParsePrefix("127.0.0.0/8"),     // 环回
	netip.MustParsePrefix("169.254.0.0/16"),  // 链路本地
	netip.MustParsePrefix("172.16.0.0/12"),   // 私网
	netip.MustParsePrefix("192.0.0.0/24"),    // IETF 协议保留
	netip.MustParsePrefix("192.0.2.0/24"),    // 文档
	netip.MustParsePrefix("192.88.99.0/24"),  // 已弃用 6to4 中继
	netip.MustParsePrefix("192.168.0.0/16"),  // 私网
	netip.MustParsePrefix("198.18.0.0/15"),   // 基准测试
	netip.MustParsePrefix("198.51.100.0/24"), // 文档
	netip.MustParsePrefix("203.0.113.0/24"),  // 文档
	netip.MustParsePrefix("224.0.0.0/4"),     // 组播
	netip.MustParsePrefix("240.0.0.0/4"),     // 保留与广播
}

// 全局公网 IPv6 单播只分配在 2000::/3；该范围内仍需剔除特殊用途与转换地址前缀。
var globalUnicastIPv6 = netip.MustParsePrefix("2000::/3")

var excludedGlobalIPv6 = []netip.Prefix{
	netip.MustParsePrefix("2001::/23"),     // IETF 协议保留（含 Teredo 2001::/32、基准 2001:2::/48、ORCHID 2001:10::/28 等）
	netip.MustParsePrefix("2001:db8::/32"), // 文档
	netip.MustParsePrefix("2002::/16"),     // 6to4
	netip.MustParsePrefix("3fff::/20"),     // 文档
}

// blocked 只允许全局公网单播地址；IPv6 先要求位于 2000::/3，从而拒绝 IPv4 映射/可转换、
// NAT64、6to4、Teredo、环回、链路本地、ULA、组播与未分配空间（例如 4000::/3）。
func (client *Client) blocked(addr netip.Addr) bool {
	if !addr.IsValid() || addr.Is4In6() || addr.Zone() != "" {
		return true
	}
	if client.allowLoopback && addr.IsLoopback() {
		return false
	}
	if addr.Is4() {
		if !addr.IsGlobalUnicast() {
			return true
		}
		for _, prefix := range blockedIPv4 {
			if prefix.Contains(addr) {
				return true
			}
		}
		return false
	}
	if addr.Is6() {
		if !globalUnicastIPv6.Contains(addr) {
			return true
		}
		for _, prefix := range excludedGlobalIPv6 {
			if prefix.Contains(addr) {
				return true
			}
		}
		return false
	}
	return true
}

func (client *Client) check(target *url.URL) error {
	if target == nil {
		return fmt.Errorf("%w: 缺少目标地址", ErrRestricted)
	}
	if target.Scheme != "http" && target.Scheme != "https" {
		return fmt.Errorf("%w: 仅允许 HTTP(S)", ErrRestricted)
	}
	if client.httpsOnly && target.Scheme != "https" {
		return fmt.Errorf("%w: 仅允许 HTTPS", ErrRestricted)
	}
	host := strings.ToLower(target.Hostname())
	if host == "" {
		return fmt.Errorf("%w: 缺少目标主机", ErrRestricted)
	}
	// 字面 IP 在发出请求前始终执行既有私网/环回/保留地址阻断，即使配置了代理或 AnyHost 也不能绕过。
	if address, err := netip.ParseAddr(host); err == nil {
		if client.blocked(address) {
			return fmt.Errorf("%w: 内网或环回地址", ErrRestricted)
		}
	} else if normalized := strings.TrimSuffix(host, "."); !client.allowLoopback && (normalized == "localhost" || strings.HasSuffix(normalized, ".localhost")) {
		return fmt.Errorf("%w: 内网或环回地址", ErrRestricted)
	}
	if client.anyHost {
		return nil
	}
	allowed := client.hosts[host]
	for _, suffix := range client.hostSuffixes {
		allowed = allowed || host == suffix || strings.HasSuffix(host, "."+suffix)
	}
	if !allowed {
		return fmt.Errorf("%w: 未声明主机 %s", ErrRestricted, target.Hostname())
	}
	return nil
}

// Get 读取一次上游响应；瞬时网络错误在有限次数内重试，其余错误交给调用方。
func (client *Client) Get(ctx context.Context, target string, headers map[string]string) (*Response, error) {
	return client.retry(ctx, func() (*Response, error) {
		return client.do(ctx, http.MethodGet, target, headers, nil)
	})
}

// Open 发起一次流式 GET，使用默认流式上限；调用方必须关闭 Body 以释放并发槽。
func (client *Client) Open(ctx context.Context, target string, headers map[string]string) (*Stream, error) {
	return client.OpenLimit(ctx, target, headers, client.maxImageBytes)
}

// OpenLimit 发起一次流式 GET 并指定本次响应上限；非 2xx 也返回 Stream，由调用方判定状态。
func (client *Client) OpenLimit(ctx context.Context, target string, headers map[string]string, limit int64) (*Stream, error) {
	if limit <= 0 {
		limit = client.maxImageBytes
	}
	return client.openStream(ctx, streamParams{
		Method: http.MethodGet, Target: target, Headers: headers, Limit: limit, DefaultAccept: "image/*, */*",
	})
}

// OpenStream 发起一次流式 GET/HEAD，供媒体代理透传 Range、状态与响应头；响应头前的瞬时网络错误会有限重试，调用方必须关闭 Body 释放并发槽与取消上游。
func (client *Client) OpenStream(ctx context.Context, streamRequest StreamRequest) (*Stream, error) {
	method := streamRequest.Method
	if method == "" {
		method = http.MethodGet
	}
	if method != http.MethodGet && method != http.MethodHead {
		return nil, fmt.Errorf("%w: 仅允许 GET 或 HEAD", ErrRestricted)
	}
	limit := streamRequest.Limit
	if limit == 0 {
		limit = client.maxImageBytes
	}
	params := streamParams{
		Method: method, Target: streamRequest.URL, Headers: streamRequest.Headers, Limit: limit,
	}
	return retryValue(ctx, maxStreamAttempts, streamRetryDelay, func() (*Stream, error) {
		return client.openStream(ctx, params)
	})
}

type streamParams struct {
	Method        string
	Target        string
	Headers       map[string]string
	Limit         int64
	DefaultAccept string
}

func (client *Client) openStream(ctx context.Context, params streamParams) (*Stream, error) {
	parsed, err := url.Parse(params.Target)
	if err != nil {
		return nil, fmt.Errorf("%w: 地址无效", ErrRestricted)
	}
	if err = client.check(parsed); err != nil {
		return nil, err
	}
	if err = client.acquire(ctx); err != nil {
		return nil, err
	}
	requestCtx, cancel := context.WithTimeout(ctx, client.streamTimeout)
	release := func() {
		cancel()
		client.release()
	}
	fail := func(err error) (*Stream, error) {
		release()
		return nil, err
	}
	request, err := http.NewRequestWithContext(requestCtx, params.Method, parsed.String(), nil)
	if err != nil {
		return fail(err)
	}
	if params.DefaultAccept != "" {
		request.Header.Set("Accept", params.DefaultAccept)
	}
	for name, value := range params.Headers {
		if strings.ContainsAny(name, "\r\n") || strings.ContainsAny(value, "\r\n") {
			return fail(fmt.Errorf("%w: 请求头包含换行", ErrRestricted))
		}
		request.Header.Set(name, value)
	}
	response, err := client.stream.Do(request)
	if err != nil {
		return fail(err)
	}
	final := response.Request.URL
	if err = client.check(final); err != nil {
		_ = response.Body.Close()
		return fail(err)
	}
	var idle *idleWatch
	if client.idleTimeout > 0 {
		idle = newIdleWatch(client.idleTimeout, cancel)
	}
	body := &streamBody{source: response.Body, limit: params.Limit, release: release, idle: idle}
	return &Stream{URL: final, Status: response.StatusCode, ContentType: response.Header.Get("Content-Type"), Header: response.Header.Clone(), Body: body}, nil
}

// idleWatch 在流式读取长时间没有新数据时取消上游请求上下文。
type idleWatch struct {
	stop     chan struct{}
	activity chan struct{}
	done     chan struct{}
	once     sync.Once
}

func newIdleWatch(idle time.Duration, cancel context.CancelFunc) *idleWatch {
	watch := &idleWatch{stop: make(chan struct{}), activity: make(chan struct{}, 1), done: make(chan struct{})}
	go func() {
		defer close(watch.done)
		timer := time.NewTimer(idle)
		defer timer.Stop()
		for {
			select {
			case <-watch.stop:
				return
			case <-timer.C:
				cancel()
				return
			case <-watch.activity:
				if !timer.Stop() {
					select {
					case <-timer.C:
					default:
					}
				}
				timer.Reset(idle)
			}
		}
	}()
	return watch
}

func (watch *idleWatch) touch() {
	if watch == nil {
		return
	}
	select {
	case watch.activity <- struct{}{}:
	default:
	}
}

func (watch *idleWatch) close() {
	if watch == nil {
		return
	}
	watch.once.Do(func() {
		close(watch.stop)
		<-watch.done
	})
}

type streamBody struct {
	source  io.ReadCloser
	limit   int64
	read    int64
	once    sync.Once
	release func()
	idle    *idleWatch
}

func (body *streamBody) Read(p []byte) (int, error) {
	count, err := body.source.Read(p)
	if count > 0 {
		body.read += int64(count)
		if body.limit > 0 && body.read > body.limit {
			_ = body.Close()
			return count, fmt.Errorf("%w: 响应超过 %d 字节", ErrOversize, body.limit)
		}
		body.idle.touch()
	}
	return count, err
}

func (body *streamBody) Close() error {
	var err error
	body.once.Do(func() {
		body.idle.close()
		err = body.source.Close()
		body.release()
	})
	return err
}

func (client *Client) acquire(ctx context.Context) error {
	select {
	case client.limit <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (client *Client) release() { <-client.limit }

func (client *Client) retry(ctx context.Context, request func() (*Response, error)) (*Response, error) {
	return retryValue(ctx, maxGetAttempts, retryDelay, request)
}

func retryValue[T any](ctx context.Context, attempts int, delay time.Duration, request func() (T, error)) (T, error) {
	var zero T
	var err error
	for attempt := 1; attempt <= attempts; attempt++ {
		var value T
		if value, err = request(); err == nil {
			return value, nil
		}
		if attempt == attempts || ctx.Err() != nil || !retryable(err) {
			return zero, err
		}
		select {
		case <-ctx.Done():
			return zero, ctx.Err()
		case <-time.After(time.Duration(attempt)*delay + time.Duration(rand.Int63n(int64(delay)))):
		}
	}
	return zero, err
}

// RetryableStatus 判断上游状态码是否适合退避重试。
func RetryableStatus(code int) bool {
	return code == http.StatusRequestTimeout || code == http.StatusTooEarly || code == http.StatusTooManyRequests ||
		code == http.StatusInternalServerError || code == http.StatusBadGateway ||
		code == http.StatusServiceUnavailable || code == http.StatusGatewayTimeout
}

func retryable(err error) bool {
	if errors.Is(err, ErrRestricted) || errors.Is(err, ErrOversize) {
		return false
	}
	var networkError net.Error
	if errors.As(err, &networkError) && networkError.Timeout() {
		return true
	}
	return errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, syscall.ECONNRESET) || errors.Is(err, syscall.EPIPE) || errors.Is(err, syscall.ECONNABORTED)
}

// Post 发送 JSON 请求；仍受主机、重定向、大小、并发与超时限制。
func (client *Client) Post(ctx context.Context, target string, headers map[string]string, body []byte) (*Response, error) {
	return client.do(ctx, http.MethodPost, target, headers, body)
}

func (client *Client) do(ctx context.Context, method, target string, headers map[string]string, payload []byte) (*Response, error) {
	parsed, err := url.Parse(target)
	if err != nil {
		return nil, fmt.Errorf("%w: 地址无效", ErrRestricted)
	}
	if err = client.check(parsed); err != nil {
		return nil, err
	}
	if err = client.acquire(ctx); err != nil {
		return nil, err
	}
	defer client.release()
	request, err := http.NewRequestWithContext(ctx, method, parsed.String(), bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Accept", "application/json, */*")
	for name, value := range headers {
		if strings.ContainsAny(name, "\r\n") || strings.ContainsAny(value, "\r\n") {
			return nil, fmt.Errorf("%w: 请求头含换行", ErrRestricted)
		}
		request.Header.Set(name, value)
	}
	response, err := client.http.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, client.maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(body)) > client.maxBytes {
		return nil, fmt.Errorf("%w: 超过 %d 字节", ErrOversize, client.maxBytes)
	}
	final := response.Request.URL
	if err = client.check(final); err != nil {
		return nil, err
	}
	return &Response{URL: final, Status: response.StatusCode, ContentType: response.Header.Get("Content-Type"), Body: body}, nil
}
