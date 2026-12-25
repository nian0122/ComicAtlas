// Package adapters 把解析后的规则实例化为可调用的书源实现。
package adapters

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"comicatlas.local/backend/internal/modules/sources/application"
	"comicatlas.local/backend/internal/modules/sources/domain"
	"comicatlas.local/backend/internal/modules/sources/internal/rules"
	"comicatlas.local/backend/internal/platform/outbound"
)

const defaultPageSize = 20

var errStaleAsset = errors.New("页面地址已失效")

type ruleSource struct {
	rule       *rules.Rule
	client     *outbound.Client
	pagesMu    sync.Mutex
	pagesCache map[string]ruleCachedPages
}

type ruleCachedPages struct {
	addresses []string
	pages     []domain.Page
	expires   time.Time
}

const (
	rulePagesCacheTTL  = 2 * time.Minute
	rulePagesCacheSize = 8
)

// NewRuleSource 用不可变规则和共享网络客户端创建规则书源。
func NewRuleSource(rule *rules.Rule, client *outbound.Client) (application.Source, error) {
	if rule == nil {
		return nil, application.ErrInvalidReference
	}
	if client == nil {
		return nil, application.ErrInvalidReference
	}
	return &ruleSource{rule: rule, client: client, pagesCache: make(map[string]ruleCachedPages)}, nil
}

func pageCacheKey(ref domain.ChapterRef) string {
	return ref.WorkKey + "\x00" + ref.ChapterKey
}

func (source *ruleSource) cachedPages(key string) ([]string, []domain.Page, bool) {
	source.pagesMu.Lock()
	defer source.pagesMu.Unlock()
	entry, ok := source.pagesCache[key]
	if !ok {
		return nil, nil, false
	}
	if time.Now().After(entry.expires) {
		delete(source.pagesCache, key)
		return nil, nil, false
	}
	return append([]string(nil), entry.addresses...), append([]domain.Page(nil), entry.pages...), true
}

func (source *ruleSource) rememberPages(key string, addresses []string, pages []domain.Page) {
	source.pagesMu.Lock()
	defer source.pagesMu.Unlock()
	if len(source.pagesCache) >= rulePagesCacheSize {
		clear(source.pagesCache)
	}
	source.pagesCache[key] = ruleCachedPages{
		addresses: append([]string(nil), addresses...),
		pages:     append([]domain.Page(nil), pages...),
		expires:   time.Now().Add(rulePagesCacheTTL),
	}
}

func (source *ruleSource) forgetPages(key string) {
	source.pagesMu.Lock()
	delete(source.pagesCache, key)
	source.pagesMu.Unlock()
}

func (source *ruleSource) Info() domain.SourceInfo {
	return domain.SourceInfo{ID: source.rule.ID, Name: source.rule.Name, Version: source.rule.Version}
}

func (source *ruleSource) Search(ctx context.Context, query domain.SearchQuery) (domain.MangaPage, error) {
	pageSize := query.PageSize
	if pageSize <= 0 {
		pageSize = defaultPageSize
	}
	address, err := source.rule.Search.Request.Render(map[string]string{
		"keyword":  query.Keyword,
		"page":     strconv.Itoa(query.Page),
		"pageSize": strconv.Itoa(pageSize),
	})
	if err != nil {
		return domain.MangaPage{}, upstreamError("搜索地址无效: %v", err)
	}
	document, responseURL, err := source.load(ctx, address, source.rule.Search.Request.Headers)
	if err != nil {
		return domain.MangaPage{}, err
	}
	if message, ok := rules.CheckExpect(document, source.rule.Search.Expect); !ok {
		return domain.MangaPage{}, upstreamMessage("搜索", message)
	}
	items, _ := rules.List(document, source.rule.Search.Items)
	if len(items) == 0 {
		return domain.MangaPage{Items: []domain.MangaSummary{}}, nil
	}
	summaries := make([]domain.MangaSummary, 0, len(items))
	for _, item := range items {
		workKey := strings.TrimSpace(rules.Text(item, source.rule.Search.WorkKey))
		if workKey == "" {
			return domain.MangaPage{}, upstreamError("搜索结果缺少作品键")
		}
		cover := strings.TrimSpace(rules.Text(item, source.rule.Search.Cover))
		if cover != "" {
			resolved, ok := rules.Resolve(responseURL, cover, source.rule.AssetScheme)
			if !ok {
				return domain.MangaPage{}, upstreamError("搜索结果的封面地址无效")
			}
			cover = resolved
		}
		summaries = append(summaries, domain.MangaSummary{
			WorkKey: workKey,
			Title:   strings.TrimSpace(rules.Text(item, source.rule.Search.Title)),
			Author:  strings.TrimSpace(rules.Text(item, source.rule.Search.Author)),
			Cover:   cover,
		})
	}
	return domain.MangaPage{Items: summaries, HasNext: hasNext(document, source.rule.Search.Count, query.Page, pageSize, len(items))}, nil
}

func (source *ruleSource) Detail(ctx context.Context, workKey string) (domain.MangaDetail, error) {
	address, err := source.rule.Detail.Request.Render(map[string]string{"workKey": workKey})
	if err != nil {
		return domain.MangaDetail{}, upstreamError("详情地址无效: %v", err)
	}
	document, _, err := source.load(ctx, address, source.rule.Detail.Request.Headers)
	if err != nil {
		return domain.MangaDetail{}, err
	}
	if message, ok := rules.CheckExpect(document, source.rule.Detail.Expect); !ok {
		return domain.MangaDetail{}, upstreamMessage("详情", message)
	}
	return domain.MangaDetail{
		WorkKey:     workKey,
		Title:       strings.TrimSpace(rules.Text(document, source.rule.Detail.Title)),
		Author:      strings.TrimSpace(rules.Text(document, source.rule.Detail.Author)),
		Description: strings.TrimSpace(rules.Text(document, source.rule.Detail.Description)),
		Status:      strings.TrimSpace(rules.Text(document, source.rule.Detail.State)),
		Genres:      rules.Texts(document, source.rule.Detail.Genres),
	}, nil
}

func (source *ruleSource) Chapters(ctx context.Context, workKey string) ([]domain.Chapter, error) {
	address, err := source.rule.Chapters.Request.Render(map[string]string{"workKey": workKey})
	if err != nil {
		return nil, upstreamError("章节地址无效: %v", err)
	}
	document, _, err := source.load(ctx, address, source.rule.Chapters.Request.Headers)
	if err != nil {
		return nil, err
	}
	if message, ok := rules.CheckExpect(document, source.rule.Chapters.Expect); !ok {
		return nil, upstreamMessage("章节", message)
	}
	items, _ := rules.List(document, source.rule.Chapters.Items)
	chapters := make([]domain.Chapter, 0, len(items))
	for _, item := range items {
		key := strings.TrimSpace(rules.Text(item, source.rule.Chapters.Key))
		if key == "" {
			return nil, upstreamError("章节清单缺少章节键")
		}
		chapters = append(chapters, domain.Chapter{
			Key:        key,
			Title:      strings.TrimSpace(rules.Text(item, source.rule.Chapters.Title)),
			UploadedAt: strings.TrimSpace(rules.Text(item, source.rule.Chapters.UploadedAt)),
		})
	}
	return chapters, nil
}

func (source *ruleSource) Pages(ctx context.Context, ref domain.ChapterRef) ([]domain.Page, error) {
	_, pages, err := source.loadPages(ctx, ref)
	return pages, err
}

func (source *ruleSource) OpenPage(ctx context.Context, ref domain.ChapterRef, index int) (domain.PageStream, error) {
	addresses, _, err := source.loadPages(ctx, ref)
	if err != nil {
		return domain.PageStream{}, err
	}
	if index < 0 || index >= len(addresses) {
		return domain.PageStream{}, application.ErrInvalidReference
	}
	stream, err := source.pageStream(ctx, addresses[index])
	if err == nil || !errors.Is(err, errStaleAsset) {
		return stream, err
	}
	// 临时签名地址可能过期：重新解析同章同页一次，仍失败则返回可重试错误。
	source.forgetPages(pageCacheKey(ref))
	addresses, _, err = source.loadPages(ctx, ref)
	if err != nil {
		return domain.PageStream{}, err
	}
	if index >= len(addresses) {
		return domain.PageStream{}, upstreamError("页面清单在重试前发生变化")
	}
	stream, retryErr := source.pageStream(ctx, addresses[index])
	if retryErr == nil {
		return stream, nil
	}
	if errors.Is(retryErr, errStaleAsset) {
		return domain.PageStream{}, upstreamError("页面地址已失效，可重试")
	}
	return domain.PageStream{}, retryErr
}

// OpenImage 用书源声明的取图请求头取回单张图片；可访问主机仍由来源客户端限制。
func (source *ruleSource) OpenImage(ctx context.Context, address string) (domain.PageStream, error) {
	stream, err := source.pageStream(ctx, address)
	if errors.Is(err, errStaleAsset) {
		return domain.PageStream{}, upstreamError("图片地址已失效")
	}
	return stream, err
}

func (source *ruleSource) pageStream(ctx context.Context, address string) (domain.PageStream, error) {
	stream, err := source.client.Open(ctx, address, source.rule.ImageHeaders)
	if err != nil {
		return domain.PageStream{}, wrapFetchError(err)
	}
	switch stream.Status {
	case http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound:
		_ = stream.Close()
		return domain.PageStream{}, fmt.Errorf("%w: 返回 %d", errStaleAsset, stream.Status)
	}
	if outbound.RetryableStatus(stream.Status) {
		_ = stream.Close()
		return domain.PageStream{}, transientStatus(stream.Status)
	}
	if stream.Status < 200 || stream.Status >= 300 {
		_ = stream.Close()
		return domain.PageStream{}, upstreamError("页面图片返回 %d", stream.Status)
	}
	contentType := strings.TrimSpace(strings.Split(stream.ContentType, ";")[0])
	if !isImageContentType(contentType) {
		_ = stream.Close()
		return domain.PageStream{}, upstreamError("页面图片类型无效")
	}
	return domain.PageStream{Content: wrapPageBody(stream.Body), ContentType: contentType}, nil
}

// loadPages 返回页面图片地址（与 pages 同序）和页面清单。
func (source *ruleSource) loadPages(ctx context.Context, ref domain.ChapterRef) ([]string, []domain.Page, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	key := pageCacheKey(ref)
	if addresses, pages, ok := source.cachedPages(key); ok {
		return addresses, pages, nil
	}
	address, err := source.rule.Pages.Request.Render(map[string]string{"chapterKey": ref.ChapterKey, "workKey": ref.WorkKey})
	if err != nil {
		return nil, nil, upstreamError("页面清单地址无效: %v", err)
	}
	document, responseURL, err := source.load(ctx, address, source.rule.Pages.Request.Headers)
	if err != nil {
		return nil, nil, err
	}
	if message, ok := rules.CheckExpect(document, source.rule.Pages.Expect); !ok {
		return nil, nil, upstreamMessage("页面清单", message)
	}
	items, _ := rules.List(document, source.rule.Pages.Items)
	entries := make([]pageEntry, 0, len(items))
	for _, item := range items {
		image := strings.TrimSpace(rules.Text(item, source.rule.Pages.Image))
		if image == "" {
			return nil, nil, upstreamError("页面清单缺少图片地址")
		}
		resolved, ok := rules.Resolve(responseURL, image, source.rule.AssetScheme)
		if !ok {
			return nil, nil, upstreamError("页面的图片地址无效")
		}
		width, _ := rules.Number(item, source.rule.Pages.Width)
		height, _ := rules.Number(item, source.rule.Pages.Height)
		order := 0
		if source.rule.Pages.Order != "" {
			value, ok := rules.Number(item, source.rule.Pages.Order)
			if !ok {
				return nil, nil, upstreamError("页面清单缺少页序")
			}
			order = value
		}
		entries = append(entries, pageEntry{address: resolved, width: width, height: height, order: order})
	}
	if source.rule.Pages.Order != "" {
		sort.SliceStable(entries, func(left, right int) bool { return entries[left].order < entries[right].order })
	}
	addresses := make([]string, 0, len(entries))
	pages := make([]domain.Page, 0, len(entries))
	for index, entry := range entries {
		addresses = append(addresses, entry.address)
		pages = append(pages, domain.Page{Index: index, Width: entry.width, Height: entry.height})
	}
	source.rememberPages(key, addresses, pages)
	return addresses, pages, nil
}

type pageEntry struct {
	address string
	width   int
	height  int
	order   int
}

func (source *ruleSource) load(ctx context.Context, address string, headers map[string]string) (any, *url.URL, error) {
	response, err := source.client.Get(ctx, address, headers)
	if err != nil {
		return nil, nil, wrapFetchError(err)
	}
	if response.Status < 200 || response.Status >= 300 {
		return nil, nil, upstreamError("上游返回 %d", response.Status)
	}
	decoder := json.NewDecoder(bytes.NewReader(response.Body))
	decoder.UseNumber()
	var document any
	if err = decoder.Decode(&document); err != nil {
		return nil, nil, upstreamError("上游内容不是有效 JSON")
	}
	return document, response.URL, nil
}

func hasNext(document any, countPath string, page, pageSize, itemCount int) bool {
	if countPath != "" {
		if total, ok := rules.Number(document, countPath); ok {
			return total > 0 && page*pageSize < total
		}
	}
	return itemCount > 0 && itemCount == pageSize
}

func wrapFetchError(err error) error {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	if errors.Is(err, outbound.ErrOversize) {
		return fmt.Errorf("%w: %v: %w", application.ErrUpstream, err, domain.ErrPageTooLarge)
	}
	if errors.Is(err, outbound.ErrRestricted) {
		return upstreamError("%v", err)
	}
	return transientUpstream("%v", err)
}

func transientUpstream(format string, args ...any) error {
	return fmt.Errorf("%w: %s: %w", application.ErrUpstream, fmt.Sprintf(format, args...), application.ErrTransient)
}

func isImageContentType(value string) bool {
	value = strings.ToLower(strings.TrimSpace(value))
	return strings.HasPrefix(value, "image/") || value == "application/octet-stream"
}

func transientStatus(status int) error {
	if status == http.StatusTooManyRequests {
		return fmt.Errorf("%w: %d: %w: %w", application.ErrUpstream, status, application.ErrTransient, application.ErrRateLimited)
	}
	return fmt.Errorf("%w: %d: %w", application.ErrUpstream, status, application.ErrTransient)
}

func upstreamError(format string, args ...any) error {
	return fmt.Errorf("%w: %s", application.ErrUpstream, fmt.Sprintf(format, args...))
}

func upstreamMessage(stage, message string) error {
	if message == "" {
		message = "上游返回不可用状态"
	}
	return upstreamError("%s失败：%s", stage, message)
}
