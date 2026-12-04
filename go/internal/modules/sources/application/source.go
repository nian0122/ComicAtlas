package application

import (
	"context"
	"errors"
	"net"
	"net/url"
	"strings"

	"comicatlas.local/backend/internal/modules/sources/domain"
)

var (
	// ErrConflict 表示同一来源 ID 被重复注册。
	ErrConflict = errors.New("书源 ID 已注册")
	// ErrUnknownSource 表示按来源 ID 找不到提供方实现。
	ErrUnknownSource = errors.New("书源不存在")
	// ErrInvalidReference 表示来源、作品或章节引用不完整。
	ErrInvalidReference = errors.New("书源引用无效")
	// ErrRuleInvalid 表示上传的规则未通过解析校验。
	ErrRuleInvalid = errors.New("书源规则无效")
	// ErrGroupInvalid 表示来源分组名或批量来源列表无效。
	ErrGroupInvalid = errors.New("书源分组无效")
	// ErrSourceFixed 表示来源不是可编辑或可删除的 JSON 规则。
	ErrSourceFixed = errors.New("来源不是可编辑的规则")
	// ErrDisabled 表示书源已停用，拒绝新的会话。
	ErrDisabled = errors.New("书源已停用")
	// ErrUpstream 表示上游书源请求失败；调用方据此与空结果区分。
	ErrUpstream = errors.New("书源请求失败")
	// ErrUnsupported 表示来源未提供浏览能力，不伪造空栏目。
	ErrUnsupported = errors.New("书源不支持浏览")
	// ErrFilterUnsupported 表示来源未声明筛选能力；前端据此隐藏筛选入口。
	ErrFilterUnsupported = errors.New("书源不支持筛选")
	// ErrPreferencesUnsupported 表示来源没有可配置偏好。
	ErrPreferencesUnsupported = errors.New("书源不支持偏好设置")
	// ErrPreferenceInvalid 表示偏好键或值不符合扩展声明。
	ErrPreferenceInvalid = errors.New("书源偏好值无效")
	// ErrSourceChallenge 表示来源启用了人机校验，宿主未能通过。
	ErrSourceChallenge = errors.New("来源需要人机校验")
	// ErrSourceLoginRequired 表示扩展要求登录状态，当前 Cookie 不足。
	ErrSourceLoginRequired = errors.New("来源需要登录")
	// ErrLoginUnsupported 表示来源不支持导入登录 Cookie。
	ErrLoginUnsupported = errors.New("书源不支持登录 Cookie")
	// ErrLoginCookieInvalid 表示粘贴的登录 Cookie 头格式无效。
	ErrLoginCookieInvalid = errors.New("登录 Cookie 格式无效")
)

// Browser 是可选的浏览能力：栏目、分类与按栏目/分类分页。
// 规则源与适配器按自身能力实现；未实现的来源在调用时返回 ErrUnsupported。
var (
	// ErrTransient 表示上游暂时不可用，调用方可以退避重试。
	ErrTransient = errors.New("书源暂时不可用")
	// ErrRateLimited 表示上游限流，调用方应退避后重试。
	ErrRateLimited = errors.New("源站限流")
)

type Browser interface {
	Sections(context.Context) ([]domain.BrowseSection, error)
	Categories(context.Context) ([]domain.BrowseCategory, error)
	Browse(context.Context, domain.BrowseQuery) (domain.MangaPage, error)
}

// Filterer 是可选的来源筛选能力；扩展来源按自身声明实现，规则来源通常没有。
type Filterer interface {
	Filters(context.Context) ([]domain.SourceFilter, error)
}

// Preferencer 是可选的来源偏好能力；只有声明偏好的扩展来源实现。
type Preferencer interface {
	Preferences(context.Context) ([]domain.SourcePreference, error)
	SetPreferences(context.Context, map[string]any) ([]domain.SourcePreference, error)
}

// Source 是规则书源和编译期适配器共用的提供方契约。
// 实现负责解析上游数据，但不持有 ComicAtlas 书库或数据库状态。
type Source interface {
	Info() domain.SourceInfo
	Search(context.Context, domain.SearchQuery) (domain.MangaPage, error)
	Detail(context.Context, string) (domain.MangaDetail, error)
	Chapters(context.Context, string) ([]domain.Chapter, error)
	Pages(context.Context, domain.ChapterRef) ([]domain.Page, error)
	OpenPage(context.Context, domain.ChapterRef, int) (domain.PageStream, error)
	// OpenImage 按来源自己的请求头取回单张图片（在线封面等）；地址由调用方给出。
	OpenImage(context.Context, string) (domain.PageStream, error)
}

// Service 按来源 ID 解析实现，并在进入提供方前校验引用完整性。
type Service struct {
	registry *Registry
}

func NewService(registry *Registry) *Service {
	return &Service{registry: registry}
}

// Sources 返回已启用书源，供在线发现列出可选项。
func (service *Service) Sources() []domain.SourceInfo {
	return service.registry.List()
}

// AllSources 返回含停用来源的管理列表。
func (service *Service) AllSources() []domain.SourceInfo {
	return service.registry.All()
}

// Source 解析一次来源实例，供下载任务在开始后固定规则版本；
// 停用只阻止新的解析，已持有实例的会话可以继续完成。
func (service *Service) Source(sourceID string) (Source, error) {
	if sourceID == "" {
		return nil, ErrInvalidReference
	}
	return service.registry.Resolve(sourceID)
}

func (service *Service) Search(ctx context.Context, sourceID string, query domain.SearchQuery) (domain.MangaPage, error) {
	if err := domain.ValidateFilterChanges(query.Filters); err != nil {
		return domain.MangaPage{}, err
	}
	source, err := service.resolve(sourceID)
	if err != nil {
		return domain.MangaPage{}, err
	}
	if len(query.Filters) > 0 {
		if _, ok := source.(Filterer); !ok {
			return domain.MangaPage{}, ErrFilterUnsupported
		}
	}
	return source.Search(ctx, query)
}

// Preferences 读取来源声明的偏好控件与当前值；没有扩展偏好时返回不支持。
func (service *Service) Preferences(ctx context.Context, sourceID string) ([]domain.SourcePreference, error) {
	source, err := service.resolve(sourceID)
	if err != nil {
		return nil, err
	}
	preferencer, ok := source.(Preferencer)
	if !ok {
		return nil, ErrPreferencesUnsupported
	}
	return preferencer.Preferences(ctx)
}

// SetPreferences 保存一组来源偏好并返回重新读取的控件；值由扩展宿主校验类型。
func (service *Service) SetPreferences(ctx context.Context, sourceID string, values map[string]any) ([]domain.SourcePreference, error) {
	if len(values) == 0 || len(values) > 200 {
		return nil, ErrPreferenceInvalid
	}
	source, err := service.resolve(sourceID)
	if err != nil {
		return nil, err
	}
	preferencer, ok := source.(Preferencer)
	if !ok {
		return nil, ErrPreferencesUnsupported
	}
	return preferencer.SetPreferences(ctx, values)
}

func (service *Service) Detail(ctx context.Context, ref domain.WorkRef) (domain.MangaDetail, error) {
	source, err := service.resolve(ref.SourceID)
	if err != nil {
		return domain.MangaDetail{}, err
	}
	if ref.WorkKey == "" {
		return domain.MangaDetail{}, ErrInvalidReference
	}
	return source.Detail(ctx, ref.WorkKey)
}

func (service *Service) Chapters(ctx context.Context, ref domain.WorkRef) ([]domain.Chapter, error) {
	source, err := service.resolve(ref.SourceID)
	if err != nil {
		return nil, err
	}
	if ref.WorkKey == "" {
		return nil, ErrInvalidReference
	}
	return source.Chapters(ctx, ref.WorkKey)
}

func (service *Service) Pages(ctx context.Context, ref domain.ChapterRef) ([]domain.Page, error) {
	source, err := service.resolve(ref.SourceID)
	if err != nil {
		return nil, err
	}
	if ref.WorkKey == "" || ref.ChapterKey == "" {
		return nil, ErrInvalidReference
	}
	pages, err := source.Pages(ctx, ref)
	if err != nil {
		return nil, err
	}
	if len(pages) == 0 {
		return nil, ErrUpstream
	}
	return pages, nil
}

func (service *Service) OpenPage(ctx context.Context, ref domain.ChapterRef, index int) (domain.PageStream, error) {
	source, err := service.resolve(ref.SourceID)
	if err != nil {
		return domain.PageStream{}, err
	}
	if ref.WorkKey == "" || ref.ChapterKey == "" || index < 0 {
		return domain.PageStream{}, ErrInvalidReference
	}
	return source.OpenPage(ctx, ref, index)
}

// OpenImage 代理来源图片：只接受公网 HTTP(S) 地址，主机与请求头由来源实现决定。
func (service *Service) OpenImage(ctx context.Context, sourceID, target string) (domain.PageStream, error) {
	target = strings.TrimSpace(target)
	if target == "" || len(target) > maxImageURLBytes {
		return domain.PageStream{}, ErrInvalidReference
	}
	parsed, err := url.Parse(target)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Hostname() == "" {
		return domain.PageStream{}, ErrInvalidReference
	}
	if !publicImageHost(parsed.Hostname()) {
		return domain.PageStream{}, ErrInvalidReference
	}
	source, err := service.resolve(sourceID)
	if err != nil {
		return domain.PageStream{}, err
	}
	return source.OpenImage(ctx, target)
}

// publicImageHost 拒绝本机与内网字面主机；域名解析结果由各自来源的网络层限制。
func publicImageHost(host string) bool {
	host = strings.ToLower(host)
	if host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return false
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return true
	}
	return !(ip.IsLoopback() || ip.IsPrivate() || ip.IsUnspecified() ||
		ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsMulticast())
}

// maxImageURLBytes 限制来源图片地址长度；只用于单张封面等短地址。
const maxImageURLBytes = 2048

func (service *Service) resolve(sourceID string) (Source, error) {
	if sourceID == "" {
		return nil, ErrInvalidReference
	}
	return service.registry.Resolve(sourceID)
}

// Sections 返回来源声明的浏览栏目；未实现浏览的来源返回 ErrUnsupported。
func (service *Service) Sections(ctx context.Context, sourceID string) ([]domain.BrowseSection, error) {
	browser, err := service.browser(sourceID)
	if err != nil {
		return nil, err
	}
	return browser.Sections(ctx)
}

// Categories 返回来源分类（含分组）；未实现浏览的来源返回 ErrUnsupported。
func (service *Service) Categories(ctx context.Context, sourceID string) ([]domain.BrowseCategory, error) {
	browser, err := service.browser(sourceID)
	if err != nil {
		return nil, err
	}
	return browser.Categories(ctx)
}

// Filters 返回来源声明的筛选控件；未声明筛选的来源返回 ErrFilterUnsupported。
func (service *Service) Filters(ctx context.Context, sourceID string) ([]domain.SourceFilter, error) {
	source, err := service.resolve(sourceID)
	if err != nil {
		return nil, err
	}
	filterer, ok := source.(Filterer)
	if !ok {
		return nil, ErrFilterUnsupported
	}
	return filterer.Filters(ctx)
}

// Browse 按栏目或分类分页浏览；查询必须恰好指定其中一个。
func (service *Service) Browse(ctx context.Context, sourceID string, query domain.BrowseQuery) (domain.MangaPage, error) {
	if (query.SectionID == "") == (query.CategoryID == "") || query.Page < 1 || query.Page > 1000000 || query.PageSize < 1 || query.PageSize > 100 {
		return domain.MangaPage{}, ErrInvalidReference
	}
	browser, err := service.browser(sourceID)
	if err != nil {
		return domain.MangaPage{}, err
	}
	return browser.Browse(ctx, query)
}

func (service *Service) browser(sourceID string) (Browser, error) {
	source, err := service.resolve(sourceID)
	if err != nil {
		return nil, err
	}
	browser, ok := source.(Browser)
	if !ok {
		return nil, ErrUnsupported
	}
	return browser, nil
}
