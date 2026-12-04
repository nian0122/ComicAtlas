// Package fetch 统一处理书源网络请求：只访问声明主机，逐次校验拨号与重定向目标，
// 并限制响应大小、并发和超时。
package fetch

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net"
	"net/http"
	"net/url"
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
	maxGetAttempts = 3
	retryDelay     = 300 * time.Millisecond
)

// Options 是书源网络请求的固定限制；启动时创建，运行期复用。
type Options struct {
	Hosts []string
	// HostSuffixes 允许指定域及其子域；仍逐次校验拨号地址与重定向。
	HostSuffixes []string
	Timeout      time.Duration
	MaxBytes     int64
	// MaxImageBytes 是流式取图的单页上限；与 JSON 的 MaxBytes 分离。
	MaxImageBytes int64
	// StreamTimeout 覆盖流式响应从发起到 body 关闭的时长。
	StreamTimeout time.Duration
	MaxConcurrent int
	// AllowLoopback 只用于隔离测试；生产禁止访问环回与内网地址。
	AllowLoopback bool
	// Proxy 是可选代理；配置后拨号目标是代理，读取目标仍受主机允许清单约束。
	Proxy *url.URL
	// Jar 让需要站点偏好 cookie 的书源在重定向和后续请求中保留会话。
	Jar http.CookieJar
}

// Client 是并发安全的书源 HTTP 客户端。
type Client struct {
	hosts         map[string]bool
	hostSuffixes  []string
	http          *http.Client
	stream        *http.Client
	limit         chan struct{}
	maxBytes      int64
	maxImageBytes int64
	streamTimeout time.Duration
	allowLoopback bool
	proxy         *url.URL
}

// Stream 是未缓冲的取图响应；调用方必须关闭 Body 以释放并发槽。
type Stream struct {
	URL         *url.URL
	Status      int
	ContentType string
	Body        io.ReadCloser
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

// New 创建客户端；Hosts 决定唯一可访问主机集合。
func New(options Options) (*Client, error) {
	if len(options.Hosts) == 0 && len(options.HostSuffixes) == 0 {
		return nil, errors.New("书源请求缺少允许主机")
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
	if options.Proxy != nil && (options.Proxy.Scheme != "http" && options.Proxy.Scheme != "https" || options.Proxy.Hostname() == "") {
		return nil, errors.New("书源代理地址无效")
	}
	client := &Client{
		hosts:         make(map[string]bool, len(options.Hosts)),
		limit:         make(chan struct{}, options.MaxConcurrent),
		maxBytes:      options.MaxBytes,
		maxImageBytes: options.MaxImageBytes,
		streamTimeout: options.StreamTimeout,
		allowLoopback: options.AllowLoopback,
		proxy:         options.Proxy,
	}
	for _, host := range options.Hosts {
		client.hosts[strings.ToLower(strings.TrimSpace(host))] = true
	}
	for _, suffix := range options.HostSuffixes {
		suffix = strings.ToLower(strings.TrimSpace(suffix))
		if suffix == "" || strings.ContainsAny(suffix, "/:* ") || !strings.Contains(suffix, ".") || strings.HasPrefix(suffix, ".") || strings.HasSuffix(suffix, ".") {
			return nil, errors.New("书源请求的允许域无效")
		}
		client.hostSuffixes = append(client.hostSuffixes, suffix)
	}
	dialer := &net.Dialer{Timeout: options.Timeout, Control: client.control}
	transport := &http.Transport{
		DialContext:         dialer.DialContext,
		ForceAttemptHTTP2:   true,
		MaxIdleConnsPerHost: 4,
		IdleConnTimeout:     90 * time.Second,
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
	// 流式取图不使用 Client.Timeout（它包含 body 读取），由 StreamTimeout 控制。
	client.stream = &http.Client{Transport: transport, CheckRedirect: redirect}
	if options.Jar != nil {
		client.http.Jar = options.Jar
		client.stream.Jar = options.Jar
	}
	return client, nil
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
	ip := net.ParseIP(host)
	if ip == nil {
		return fmt.Errorf("%w: 拨号地址不是 IP", ErrRestricted)
	}
	if client.blocked(ip) {
		return fmt.Errorf("%w: 内网或环回地址", ErrRestricted)
	}
	return nil
}

func (client *Client) blocked(ip net.IP) bool {
	if client.allowLoopback && ip.IsLoopback() {
		return false
	}
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsUnspecified() ||
		ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsMulticast()
}

func (client *Client) check(target *url.URL) error {
	if target == nil {
		return fmt.Errorf("%w: 缺少目标地址", ErrRestricted)
	}
	if target.Scheme != "http" && target.Scheme != "https" {
		return fmt.Errorf("%w: 仅允许 HTTP(S)", ErrRestricted)
	}
	host := strings.ToLower(target.Hostname())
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

// Open 发起一次流式 GET；调用方必须关闭 Body 以释放并发槽。非 2xx 也返回 Stream，由调用方判定状态。
func (client *Client) Open(ctx context.Context, target string, headers map[string]string) (*Stream, error) {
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
	requestCtx, cancel := context.WithTimeout(ctx, client.streamTimeout)
	fail := func(err error) (*Stream, error) {
		cancel()
		client.release()
		return nil, err
	}
	request, err := http.NewRequestWithContext(requestCtx, http.MethodGet, parsed.String(), nil)
	if err != nil {
		return fail(err)
	}
	request.Header.Set("Accept", "image/*, */*")
	for name, value := range headers {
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
	body := &streamBody{source: response.Body, limit: client.maxImageBytes, release: func() {
		cancel()
		client.release()
	}}
	return &Stream{URL: final, Status: response.StatusCode, ContentType: response.Header.Get("Content-Type"), Body: body}, nil
}

type streamBody struct {
	source  io.ReadCloser
	limit   int64
	read    int64
	once    sync.Once
	release func()
}

func (body *streamBody) Read(p []byte) (int, error) {
	count, err := body.source.Read(p)
	body.read += int64(count)
	if body.read > body.limit {
		body.once.Do(func() {
			_ = body.source.Close()
			body.release()
		})
		return count, fmt.Errorf("%w: 响应超过 %d 字节", ErrOversize, body.limit)
	}
	return count, err
}

func (body *streamBody) Close() error {
	var err error
	body.once.Do(func() {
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
	var err error
	for attempt := 1; attempt <= maxGetAttempts; attempt++ {
		var response *Response
		if response, err = request(); err == nil {
			return response, nil
		}
		if attempt == maxGetAttempts || ctx.Err() != nil || !retryable(err) {
			return nil, err
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(time.Duration(attempt)*retryDelay + time.Duration(rand.Int63n(int64(retryDelay)))):
		}
	}
	return nil, err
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
