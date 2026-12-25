package host

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"comicatlas.local/backend/internal/modules/sources/domain"
)

var (
	// ErrNotStarted 表示宿主未启动或已退出。
	ErrNotStarted = errors.New("宿主尚未启动")
	// ErrProtocol 表示宿主握手或响应格式不符合协议。
	ErrProtocol = errors.New("宿主协议异常")
)

const handshakeTimeout = 10 * time.Second

// hostClientBaseTimeout 是不做挑战求解时控制请求的基线超时。
const hostClientBaseTimeout = 30 * time.Second

// hostImageTimeout 是图片流的整体上限。来源图片可能是慢速 CDN 上的大文件，
// 控制请求的 30s 总超时只适合元数据；图片流另用原站读超时与请求取消兜底。
const hostImageTimeout = 10 * time.Minute

// hostClientTimeout 让控制请求超时覆盖求解耗时：求解默认 60s、最长 180s，
// 固定 30s 会让求解期间的宿主请求先被客户端取消。
func hostClientTimeout(challengeTimeout time.Duration) time.Duration {
	return max(hostClientBaseTimeout, hostClientBaseTimeout+challengeTimeout)
}

type Client struct {
	mutex       sync.Mutex
	launcher    Launcher
	request     LaunchRequest
	process     Process
	baseURL     string
	protocol    int
	http        *http.Client
	imageClient *http.Client
}

// New 创建客户端；同一实例复用一个宿主进程。
func New(launcher Launcher, request LaunchRequest) *Client {
	return &Client{launcher: launcher, request: request}
}

// Start 启动宿主并完成握手；重复调用幂等。
func (client *Client) Start(ctx context.Context) error {
	client.mutex.Lock()
	defer client.mutex.Unlock()
	if client.baseURL != "" {
		return nil
	}
	process, err := client.launcher.Start(client.request)
	if err != nil {
		return err
	}
	reader := bufio.NewReader(process.Stdout())
	type result struct {
		line string
		err  error
	}
	lines := make(chan result, 1)
	go func() {
		line, readErr := reader.ReadString('\n')
		lines <- result{line: line, err: readErr}
	}()
	select {
	case <-ctx.Done():
		process.Stop()
		return ctx.Err()
	case <-time.After(handshakeTimeout):
		process.Stop()
		return fmt.Errorf("%w: 握手超时", ErrProtocol)
	case received := <-lines:
		if received.err != nil {
			process.Stop()
			return fmt.Errorf("%w: %v", ErrProtocol, received.err)
		}
		var value handshake
		if err := json.Unmarshal([]byte(strings.TrimSpace(received.line)), &value); err != nil || value.Protocol != 5 || value.Port < 1 {
			process.Stop()
			return ErrProtocol
		}
		client.process = process
		client.baseURL = "http://127.0.0.1:" + strconv.Itoa(value.Port)
		client.protocol = value.Protocol
		client.http = &http.Client{Timeout: hostClientTimeout(client.request.ChallengeTimeout)}
		client.imageClient = &http.Client{Timeout: hostImageTimeout}
		go drain(process.Stderr())
		go client.watch(process)
		return nil
	}
}

// watch 在宿主退出后让后续调用重新拉起进程；只清理自己这一代进程。
func (client *Client) watch(process Process) {
	_ = process.Wait()
	client.mutex.Lock()
	defer client.mutex.Unlock()
	if client.process == process {
		client.process = nil
		client.baseURL = ""
		client.protocol = 0
	}
}

// Protocol 返回握手协商的协议版本；宿主未启动时为 0。
func (client *Client) Protocol() int {
	client.mutex.Lock()
	defer client.mutex.Unlock()
	return client.protocol
}

// Close 停止宿主进程。
func (client *Client) Close() error {
	client.mutex.Lock()
	defer client.mutex.Unlock()
	if client.process == nil {
		return nil
	}
	err := client.process.Stop()
	client.process = nil
	client.baseURL = ""
	return err
}

func drain(reader io.Reader) { _, _ = io.Copy(io.Discard, reader) }

func (client *Client) ensure(ctx context.Context) (string, error) {
	if baseURL := client.state(); baseURL != "" {
		return baseURL, nil
	}
	if err := client.Start(ctx); err != nil {
		return "", err
	}
	baseURL := client.state()
	if baseURL == "" {
		return "", ErrNotStarted
	}
	return baseURL, nil
}

// state 返回当前宿主地址；空字符串表示宿主未运行。
func (client *Client) state() string {
	client.mutex.Lock()
	defer client.mutex.Unlock()
	return client.baseURL
}

func (client *Client) post(ctx context.Context, path string, payload any, target any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return client.call(ctx, http.MethodPost, path, body, target)
}

// call 执行一次控制请求；宿主在请求期间退出时重启并重试一次（控制操作幂等）。
func (client *Client) call(ctx context.Context, method, path string, body []byte, target any) error {
	baseURL, err := client.ensure(ctx)
	if err != nil {
		return err
	}
	err = client.attempt(ctx, method, baseURL+path, body, target)
	if err == nil || client.state() != "" {
		return err
	}
	if baseURL, err = client.ensure(ctx); err != nil {
		return err
	}
	return client.attempt(ctx, method, baseURL+path, body, target)
}

func (client *Client) attempt(ctx context.Context, method, target string, body []byte, result any) error {
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	request, err := http.NewRequestWithContext(ctx, method, target, reader)
	if err != nil {
		return err
	}
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	request.Header.Set("X-ComicAtlas-Token", client.request.Token)
	return client.do(request, result)
}

func (client *Client) do(request *http.Request, target any) error {
	response, err := client.http.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusNoContent {
		return nil
	}
	if response.StatusCode != http.StatusOK {
		return responseError(response)
	}
	if target == nil {
		return nil
	}
	return json.NewDecoder(io.LimitReader(response.Body, 8<<20)).Decode(target)
}

// responseError 统一解析宿主失败响应，取图与 JSON 操作保留相同的诊断信息。
func responseError(response *http.Response) error {
	raw, _ := io.ReadAll(io.LimitReader(response.Body, 64<<10))
	var failure protocolError
	_ = json.Unmarshal(raw, &failure)
	code := failure.Error.Code
	if code == "" {
		code = http.StatusText(response.StatusCode)
	}
	return &Error{Status: response.StatusCode, Code: code, Message: failure.Error.Message}
}

// Healthy 检查宿主健康状态。
func (client *Client) Healthy(ctx context.Context) bool {
	baseURL, err := client.ensure(ctx)
	if err != nil {
		return false
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/v1/health", nil)
	if err != nil {
		return false
	}
	request.Header.Set("X-ComicAtlas-Token", client.request.Token)
	var ignoring map[string]any
	return client.do(request, &ignoring) == nil
}

// InstallPackage 让宿主校验、转换并加载 APK。
func (client *Client) InstallPackage(ctx context.Context, record domain.MihonExtension) (domain.MihonPackage, error) {
	var payload packagePayload
	if err := client.post(ctx, "/v1/packages", map[string]string{"apkPath": record.APKPath, "packageName": record.PackageName, "fingerprint": record.Fingerprint, "sha256": record.APKSHA256, "versionCode": strconv.FormatInt(record.VersionCode, 10)}, &payload); err != nil {
		var failure *Error
		if errors.As(err, &failure) {
			switch failure.Code {
			case "SIGNATURE_MISMATCH":
				return domain.MihonPackage{}, domain.ErrSignatureMismatch
			case "CATALOG_MISMATCH":
				return domain.MihonPackage{}, domain.ErrCatalogMismatch
			}
		}
		return domain.MihonPackage{}, err
	}
	result := domain.MihonPackage{
		PackageName: payload.PackageName, VersionName: payload.VersionName, VersionCode: payload.VersionCode,
		ExtensionAPI: payload.ExtensionAPI, SignerSHA256: payload.SignerSHA256,
	}
	for _, source := range payload.Sources {
		id, err := strconv.ParseInt(source.ID, 10, 64)
		if err != nil {
			return domain.MihonPackage{}, ErrProtocol
		}
		result.Sources = append(result.Sources, domain.MihonPackageSource{ID: id, Name: source.Name, Language: source.Language})
	}
	return result, nil
}

// RemovePackage 卸载宿主内的扩展包；包已不在宿主中时视为已卸载。
func (client *Client) RemovePackage(ctx context.Context, digest string) error {
	err := client.call(ctx, http.MethodDelete, "/v1/packages/"+url.PathEscape(digest), nil, nil)
	var protocolErr *Error
	if errors.As(err, &protocolErr) && protocolErr.Status == http.StatusNotFound {
		return nil
	}
	return err
}

// Search 在指定来源搜索；filters 为来源筛选变化。
func (client *Client) Search(ctx context.Context, sourceID, keyword string, page int, filters []domain.FilterChange) (domain.MihonSearchPage, error) {
	payload := map[string]any{"sourceId": sourceID, "keyword": keyword, "page": page}
	if len(filters) > 0 {
		payload["filters"] = filters
	}
	return client.search(ctx, "/v1/search", payload)
}

// Filters 读取来源声明的筛选控件。
func (client *Client) Filters(ctx context.Context, sourceID string) ([]domain.SourceFilter, error) {
	var response filtersPayload
	if err := client.post(ctx, "/v1/filters", map[string]string{"sourceId": sourceID}, &response); err != nil {
		return nil, err
	}
	return response.Filters, nil
}

// Preferences 读取或保存来源偏好；values 为 nil 时只读取当前值。
func (client *Client) Preferences(ctx context.Context, sourceID string, values map[string]any) ([]domain.SourcePreference, error) {
	payload := map[string]any{"sourceId": sourceID}
	if values != nil {
		payload["values"] = values
	}
	var response preferencesPayload
	if err := client.post(ctx, "/v1/preferences", payload, &response); err != nil {
		return nil, err
	}
	return response.Items, nil
}

// ImportLoginCookies 把浏览器 Cookie 头交给宿主，按来源主机写入共享 Cookie 存储。
func (client *Client) ImportLoginCookies(ctx context.Context, sourceID, cookie string) (domain.MihonLoginCookies, error) {
	var response loginCookiesPayload
	if err := client.post(ctx, "/v1/cookies", map[string]string{"sourceId": sourceID, "cookie": cookie}, &response); err != nil {
		return domain.MihonLoginCookies{}, err
	}
	return domain.MihonLoginCookies{Domain: response.Domain, Count: response.Count}, nil
}

// ClearLoginCookies 清除来源主机已保存的登录 Cookie。
func (client *Client) ClearLoginCookies(ctx context.Context, sourceID string) error {
	return client.call(ctx, http.MethodDelete, "/v1/cookies?sourceId="+url.QueryEscape(sourceID), nil, nil)
}

// Browse 按栏目浏览。
func (client *Client) Browse(ctx context.Context, sourceID, section string, page int) (domain.MihonSearchPage, error) {
	return client.search(ctx, "/v1/browse", map[string]any{"sourceId": sourceID, "section": section, "page": page})
}

func (client *Client) search(ctx context.Context, path string, payload map[string]any) (domain.MihonSearchPage, error) {
	var response searchPayload
	if err := client.post(ctx, path, payload, &response); err != nil {
		return domain.MihonSearchPage{}, err
	}
	result := domain.MihonSearchPage{HasNext: response.HasNext}
	for _, item := range response.Items {
		result.Items = append(result.Items, domain.MihonWork{
			URL: item.URL, Title: item.Title, Author: item.Author, Description: item.Description,
			Status: item.Status, Cover: item.Cover, Genres: item.Genres,
		})
	}
	return result, nil
}

// Detail 读取作品详情。
func (client *Client) Detail(ctx context.Context, sourceID, workURL string) (domain.MihonWork, error) {
	var response workPayload
	if err := client.post(ctx, "/v1/detail", map[string]string{"sourceId": sourceID, "url": workURL}, &response); err != nil {
		return domain.MihonWork{}, err
	}
	return domain.MihonWork{URL: response.URL, Title: response.Title, Author: response.Author, Description: response.Description, Status: response.Status, Cover: response.Cover, Genres: response.Genres}, nil
}

// Chapters 读取章节列表。
func (client *Client) Chapters(ctx context.Context, sourceID, workURL string) ([]domain.MihonChapter, error) {
	var response chaptersPayload
	if err := client.post(ctx, "/v1/chapters", map[string]string{"sourceId": sourceID, "url": workURL}, &response); err != nil {
		return nil, err
	}
	result := make([]domain.MihonChapter, 0, len(response.Items))
	for _, item := range response.Items {
		result = append(result, domain.MihonChapter{URL: item.URL, Name: item.Name, UploadDate: item.UploadDate, Number: item.Number})
	}
	return result, nil
}

// Pages 读取章节页清单。
func (client *Client) Pages(ctx context.Context, sourceID, workURL, chapterURL string) ([]domain.MihonPage, error) {
	var response pagesPayload
	if err := client.post(ctx, "/v1/pages", map[string]string{"sourceId": sourceID, "workUrl": workURL, "chapterUrl": chapterURL}, &response); err != nil {
		return nil, err
	}
	result := make([]domain.MihonPage, 0, len(response.Items))
	for _, item := range response.Items {
		result = append(result, domain.MihonPage{Index: item.Index, URL: item.URL, Width: item.Width, Height: item.Height})
	}
	return result, nil
}

// OpenPage 取图片字节流；调用方负责关闭。
func (client *Client) OpenPage(ctx context.Context, sourceID, workURL, chapterURL string, index int) (domain.MihonPageStream, error) {
	query := url.Values{}
	query.Set("sourceId", sourceID)
	query.Set("workUrl", workURL)
	query.Set("chapterUrl", chapterURL)
	query.Set("index", strconv.Itoa(index))
	stream, status, err := client.stream(ctx, "/v1/page", query)
	if status == http.StatusNotFound {
		return domain.MihonPageStream{}, &Error{Status: status, Code: "PAGE_EXPIRED", Message: "页面已过期"}
	}
	return stream, err
}

// OpenImage 取在线封面等单张图片字节流；调用方负责关闭。
func (client *Client) OpenImage(ctx context.Context, sourceID, rawURL string) (domain.MihonPageStream, error) {
	query := url.Values{}
	query.Set("sourceId", sourceID)
	query.Set("url", rawURL)
	stream, _, err := client.stream(ctx, "/v1/image", query)
	return stream, err
}

// stream 发起一次取图请求；宿主在请求期间退出时重启并重试一次。
func (client *Client) stream(ctx context.Context, path string, query url.Values) (domain.MihonPageStream, int, error) {
	baseURL, err := client.ensure(ctx)
	if err != nil {
		return domain.MihonPageStream{}, 0, err
	}
	target := baseURL + path + "?" + query.Encode()
	stream, status, err := client.openPage(ctx, target)
	if status == http.StatusOK {
		return stream, status, nil
	}
	if client.state() == "" {
		if baseURL, err = client.ensure(ctx); err != nil {
			return domain.MihonPageStream{}, 0, err
		}
		stream, status, err = client.openPage(ctx, baseURL+path+"?"+query.Encode())
		if status == http.StatusOK {
			return stream, status, nil
		}
	}
	return domain.MihonPageStream{}, status, err
}

// openPage 发起一次取图请求；失败时解析错误正文并关闭响应体。
func (client *Client) openPage(ctx context.Context, target string) (domain.MihonPageStream, int, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return domain.MihonPageStream{}, http.StatusBadRequest, err
	}
	request.Header.Set("X-ComicAtlas-Token", client.request.Token)
	response, err := client.imageClient.Do(request)
	if err != nil {
		return domain.MihonPageStream{}, http.StatusBadGateway, err
	}
	if response.StatusCode != http.StatusOK {
		defer response.Body.Close()
		return domain.MihonPageStream{}, response.StatusCode, responseError(response)
	}
	return domain.MihonPageStream{Content: response.Body, ContentType: response.Header.Get("Content-Type")}, http.StatusOK, nil
}

func (err *Error) Error() string { return err.Code + ": " + err.Message }
