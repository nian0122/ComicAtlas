package mihon

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"comicatlas.local/backend/internal/modules/sources/application"
	"comicatlas.local/backend/internal/modules/sources/application/ports"
	"comicatlas.local/backend/internal/modules/sources/domain"
	"comicatlas.local/backend/internal/modules/sources/internal/host"
	"comicatlas.local/backend/internal/platform/stableid"
)

// loginRequiredMessage 识别扩展自述的登录类失败。扩展没有专门的异常类型，
// 只能按它面向用户的消息归类；命中后返回可操作的错误，而不是笼统的上游失败。
var loginRequiredMessage = regexp.MustCompile(`(?i)(session expired|please log ?in|log ?in via webview|sign ?in|not logged ?in|登录|登陆|会话已?(过期|失效))`)

// Adapter 把一个已安装的 Mihon 来源映射为 ComicAtlas 来源。
// 它只持有宿主端口与稳定引用存储，不直接访问上游站点。
type Adapter struct {
	host      ports.MihonHost
	refs      ports.MihonRefStore
	extension domain.MihonExtension
	source    domain.MihonInstalledSource
	hostID    string
}

// New 创建来源适配器；sourceID 为注册表 ID（mihon- 加十进制）。
func New(host ports.MihonHost, refs ports.MihonRefStore, extension domain.MihonExtension, source domain.MihonInstalledSource) *Adapter {
	hostID := extension.APKSHA256 + "/" + strings.TrimPrefix(source.SourceID, "mihon-")
	return &Adapter{host: host, refs: refs, extension: extension, source: source, hostID: hostID}
}

func (adapter *Adapter) Info() domain.SourceInfo {
	return domain.SourceInfo{
		ID: adapter.source.SourceID, Name: adapter.source.Name,
		Version: adapter.extension.VersionName, Language: adapter.source.Language,
	}
}

func (adapter *Adapter) Search(ctx context.Context, query domain.SearchQuery) (domain.MangaPage, error) {
	page, err := adapter.host.Search(ctx, adapter.hostID, query.Keyword, query.Page, query.Filters)
	if err != nil {
		return domain.MangaPage{}, adapter.searchError(err)
	}
	return adapter.page(ctx, page)
}

// Filters 读取扩展声明的筛选控件；不缓存，扩展可随设置变化返回不同默认值。
func (adapter *Adapter) Filters(ctx context.Context) ([]domain.SourceFilter, error) {
	items, err := adapter.host.Filters(ctx, adapter.hostID)
	if err != nil {
		return nil, adapter.searchError(err)
	}
	return items, nil
}

// preferenceHost 是宿主客户端可选实现的偏好端口；旧宿主或测试桩不支持时按未声明处理。
type preferenceHost interface {
	Preferences(ctx context.Context, sourceID string, values map[string]any) ([]domain.SourcePreference, error)
}

// loginCookieHost 是宿主客户端可选实现的登录 Cookie 端口。
type loginCookieHost interface {
	ImportLoginCookies(ctx context.Context, sourceID, cookie string) (domain.MihonLoginCookies, error)
	ClearLoginCookies(ctx context.Context, sourceID string) error
}

// ImportLoginCookies 把浏览器登录后的 Cookie 头转交宿主，写入扩展共享的 Cookie 存储。
func (adapter *Adapter) ImportLoginCookies(ctx context.Context, header string) (domain.MihonLoginCookies, error) {
	host, ok := adapter.host.(loginCookieHost)
	if !ok {
		return domain.MihonLoginCookies{}, application.ErrLoginUnsupported
	}
	result, err := host.ImportLoginCookies(ctx, adapter.hostID, header)
	if err != nil {
		return domain.MihonLoginCookies{}, adapter.loginCookieError(err)
	}
	return result, nil
}

// ClearLoginCookies 清除该来源主机已保存的登录 Cookie。
func (adapter *Adapter) ClearLoginCookies(ctx context.Context) error {
	host, ok := adapter.host.(loginCookieHost)
	if !ok {
		return application.ErrLoginUnsupported
	}
	if err := host.ClearLoginCookies(ctx, adapter.hostID); err != nil {
		return adapter.loginCookieError(err)
	}
	return nil
}

func (adapter *Adapter) loginCookieError(err error) error {
	var protocolErr *host.Error
	if errors.As(err, &protocolErr) {
		switch protocolErr.Status {
		case http.StatusBadRequest:
			return application.ErrLoginCookieInvalid
		case http.StatusNotFound:
			return application.ErrUnknownSource
		}
	}
	return adapter.hostError(err)
}

// Preferences 读取扩展声明的偏好控件与当前值。
func (adapter *Adapter) Preferences(ctx context.Context) ([]domain.SourcePreference, error) {
	host, ok := adapter.host.(preferenceHost)
	if !ok {
		return nil, application.ErrPreferencesUnsupported
	}
	items, err := host.Preferences(ctx, adapter.hostID, nil)
	if err != nil {
		return nil, adapter.preferencesError(err)
	}
	return items, nil
}

// SetPreferences 保存偏好并返回重新生成的控件。
func (adapter *Adapter) SetPreferences(ctx context.Context, values map[string]any) ([]domain.SourcePreference, error) {
	host, ok := adapter.host.(preferenceHost)
	if !ok {
		return nil, application.ErrPreferencesUnsupported
	}
	items, err := host.Preferences(ctx, adapter.hostID, values)
	if err != nil {
		return nil, adapter.preferencesError(err)
	}
	return items, nil
}

func (adapter *Adapter) preferencesError(err error) error {
	var protocolErr *host.Error
	if errors.As(err, &protocolErr) {
		switch protocolErr.Status {
		case http.StatusNotImplemented:
			return application.ErrPreferencesUnsupported
		case http.StatusBadRequest:
			return application.ErrPreferenceInvalid
		case http.StatusNotFound:
			return application.ErrInvalidReference
		}
	}
	return adapter.hostError(err)
}

func (adapter *Adapter) Detail(ctx context.Context, workKey string) (domain.MangaDetail, error) {
	raw, err := adapter.refs.WorkRaw(ctx, adapter.source.SourceID, workKey)
	if err != nil {
		return domain.MangaDetail{}, adapter.refError(err)
	}
	work, err := adapter.host.Detail(ctx, adapter.hostID, raw)
	if err != nil {
		return domain.MangaDetail{}, adapter.hostError(err)
	}
	return domain.MangaDetail{
		WorkKey: workKey, Title: work.Title, Author: work.Author,
		Description: work.Description, Status: statusText(work.Status), Genres: work.Genres,
	}, nil
}

func (adapter *Adapter) Chapters(ctx context.Context, workKey string) ([]domain.Chapter, error) {
	raw, err := adapter.refs.WorkRaw(ctx, adapter.source.SourceID, workKey)
	if err != nil {
		return nil, adapter.refError(err)
	}
	items, err := adapter.host.Chapters(ctx, adapter.hostID, raw)
	if err != nil {
		return nil, adapter.hostError(err)
	}
	// 扩展约定最新在前；整表反转得到 ComicAtlas 阅读顺序，保留扩展相对次序。
	chapters := make([]domain.Chapter, 0, len(items))
	for index := len(items) - 1; index >= 0; index-- {
		item := items[index]
		chapterKey := stableid.Hex("mihon-chapter\x00" + adapter.source.SourceID + "\x00" + workKey + "\x00" + item.URL)
		if err = adapter.refs.EnsureChapter(ctx, adapter.source.SourceID, workKey, chapterKey, item.URL); err != nil {
			return nil, adapter.refError(err)
		}
		chapters = append(chapters, domain.Chapter{Key: chapterKey, Title: item.Name, UploadedAt: uploadTime(item.UploadDate)})
	}
	return chapters, nil
}

func (adapter *Adapter) Pages(ctx context.Context, ref domain.ChapterRef) ([]domain.Page, error) {
	workRaw, chapterRaw, err := adapter.resolve(ctx, ref)
	if err != nil {
		return nil, err
	}
	items, err := adapter.host.Pages(ctx, adapter.hostID, workRaw, chapterRaw)
	if err != nil {
		return nil, adapter.hostError(err)
	}
	pages := make([]domain.Page, 0, len(items))
	for index, item := range items {
		pages = append(pages, domain.Page{Index: index, Width: item.Width, Height: item.Height})
	}
	return pages, nil
}

func (adapter *Adapter) OpenPage(ctx context.Context, ref domain.ChapterRef, index int) (domain.PageStream, error) {
	workRaw, chapterRaw, err := adapter.resolve(ctx, ref)
	if err != nil {
		return domain.PageStream{}, err
	}
	stream, err := adapter.host.OpenPage(ctx, adapter.hostID, workRaw, chapterRaw, index)
	if err != nil {
		return domain.PageStream{}, adapter.hostError(err)
	}
	return domain.PageStream{Content: stream.Content, ContentType: stream.ContentType}, nil
}

// OpenImage 让宿主按扩展的取图请求头取回单张图片；在线封面因此带上来源 Referer 等请求头。
func (adapter *Adapter) OpenImage(ctx context.Context, rawURL string) (domain.PageStream, error) {
	stream, err := adapter.host.OpenImage(ctx, adapter.hostID, rawURL)
	if err != nil {
		return domain.PageStream{}, adapter.hostError(err)
	}
	return domain.PageStream{Content: stream.Content, ContentType: stream.ContentType}, nil
}

// Sections 返回扩展来源固定的浏览栏目：热门与最新。
func (adapter *Adapter) Sections(context.Context) ([]domain.BrowseSection, error) {
	return []domain.BrowseSection{{ID: "popular", Title: "热门", Order: 1}, {ID: "latest", Title: "最新", Order: 2}}, nil
}

// Categories 返回空：首版不把扩展筛选器映射为 ComicAtlas 分类。
func (adapter *Adapter) Categories(context.Context) ([]domain.BrowseCategory, error) {
	return []domain.BrowseCategory{}, nil
}

func (adapter *Adapter) Browse(ctx context.Context, query domain.BrowseQuery) (domain.MangaPage, error) {
	if strings.TrimSpace(query.CategoryID) != "" {
		return domain.MangaPage{}, application.ErrUnsupported
	}
	page, err := adapter.host.Browse(ctx, adapter.hostID, query.SectionID, query.Page)
	if err != nil {
		return domain.MangaPage{}, adapter.hostError(err)
	}
	return adapter.page(ctx, page)
}

func (adapter *Adapter) page(ctx context.Context, page domain.MihonSearchPage) (domain.MangaPage, error) {
	items := make([]domain.MangaSummary, 0, len(page.Items))
	for _, work := range page.Items {
		if strings.TrimSpace(work.URL) == "" {
			continue
		}
		workKey := stableid.Hex("mihon-work\x00" + adapter.source.SourceID + "\x00" + work.URL)
		if err := adapter.refs.EnsureWork(ctx, adapter.source.SourceID, workKey, work.URL); err != nil {
			return domain.MangaPage{}, adapter.refError(err)
		}
		items = append(items, domain.MangaSummary{WorkKey: workKey, Title: work.Title, Author: work.Author, Cover: work.Cover})
	}
	return domain.MangaPage{Items: items, HasNext: page.HasNext}, nil
}

func (adapter *Adapter) resolve(ctx context.Context, ref domain.ChapterRef) (string, string, error) {
	if ref.WorkKey == "" || ref.ChapterKey == "" {
		return "", "", application.ErrInvalidReference
	}
	workRaw, err := adapter.refs.WorkRaw(ctx, adapter.source.SourceID, ref.WorkKey)
	if err != nil {
		return "", "", adapter.refError(err)
	}
	chapterRaw, err := adapter.refs.ChapterRaw(ctx, adapter.source.SourceID, ref.WorkKey, ref.ChapterKey)
	if err != nil {
		return "", "", adapter.refError(err)
	}
	return workRaw, chapterRaw, nil
}

// refError 把稳定键缺失或冲突映射为引用失效。
func (adapter *Adapter) refError(err error) error {
	if errors.Is(err, domain.ErrMihonRefNotFound) || errors.Is(err, domain.ErrMihonRefConflict) {
		return application.ErrInvalidReference
	}
	return err
}

// searchError 把宿主的参数错误归因为筛选无效；其余仍按通用来源错误处理。
func (adapter *Adapter) searchError(err error) error {
	var protocolErr *host.Error
	if errors.As(err, &protocolErr) && protocolErr.Status == http.StatusBadRequest {
		slog.Warn("Mihon 筛选参数被宿主拒绝", "source", adapter.source.SourceID, "hostSource", adapter.hostID, "error", err)
		return domain.ErrFilterInvalid
	}
	return adapter.hostError(err)
}

// hostError 把宿主错误映射为来源错误：上游 404 视为引用失效，其余视为上游失败。
func (adapter *Adapter) hostError(err error) error {
	var protocolErr *host.Error
	if errors.As(err, &protocolErr) {
		if strings.HasPrefix(protocolErr.Code, "CHALLENGE_") {
			slog.Warn("Mihon 来源人机校验未通过", "source", adapter.source.SourceID, "hostSource", adapter.hostID, "code", protocolErr.Code)
			return application.ErrSourceChallenge
		}
		if protocolErr.Code == "SOURCE_RATE_LIMITED" || protocolErr.Status == http.StatusTooManyRequests {
			slog.Warn("Mihon 来源被上游限流", "source", adapter.source.SourceID, "hostSource", adapter.hostID, "status", protocolErr.Status)
			return fmt.Errorf("%w: %w", application.ErrUpstream, application.ErrRateLimited)
		}
		if protocolErr.Code == "UPSTREAM_ERROR" && loginRequiredMessage.MatchString(protocolErr.Message) {
			slog.Warn("Mihon 来源需要登录", "source", adapter.source.SourceID, "hostSource", adapter.hostID, "code", protocolErr.Code)
			return application.ErrSourceLoginRequired
		}
		if protocolErr.Status == http.StatusNotFound {
			return application.ErrInvalidReference
		}
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	// 扩展异常只记在服务端，公开响应仍使用统一的来源失败文案。
	slog.Warn("Mihon 扩展调用失败", "source", adapter.source.SourceID, "hostSource", adapter.hostID, "error", err)
	return application.ErrUpstream
}

// statusText 把 Mihon 的作品状态码转换为可展示文案。
func statusText(status int) string {
	switch status {
	case 1:
		return "连载中"
	case 2:
		return "已完结"
	case 3:
		return "已下架"
	case 4:
		return "已完结"
	case 5:
		return "已取消"
	case 6:
		return "休刊"
	default:
		return "未知"
	}
}

// uploadTime 把扩展的毫秒时间戳转换成 RFC3339；无效值保留空串。
func uploadTime(milliseconds int64) string {
	if milliseconds <= 0 {
		return ""
	}
	return time.UnixMilli(milliseconds).UTC().Format(time.RFC3339)
}

var _ = strconv.Itoa
