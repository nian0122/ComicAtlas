package adapters

import (
	"bytes"
	"context"
	"errors"
	"net/http/cookiejar"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/html"

	"comicatlas.local/backend/internal/modules/sources/application"
	"comicatlas.local/backend/internal/modules/sources/domain"
	"comicatlas.local/backend/internal/modules/sources/internal/fetch"
)

const ehentaiBase = "https://e-hentai.org"

// 同一任务内图库页基本不变；短时复用可避免逐页重复抓取整页。
const (
	ehentaiDocumentTTL       = 5 * time.Minute
	ehentaiDocumentCacheSize = 64
)

var ehWorkKey = regexp.MustCompile(`^([1-9][0-9]*)-([a-f0-9]{10})$`)
var ehGalleryPath = regexp.MustCompile(`^/g/([1-9][0-9]*)/([a-f0-9]{10})/$`)
var ehPagePath = regexp.MustCompile(`^/s/[a-f0-9]+/([1-9][0-9]*)-([1-9][0-9]*)$`)
var ehReloadToken = regexp.MustCompile(`nl\(['"]([^'"]+)['"]\)`)

type ehentaiDocument struct {
	node    *html.Node
	expires time.Time
}

type ehentaiSource struct {
	client *fetch.Client
	base   string
	mu     sync.Mutex
	// 网站使用游标翻页；缓存到下一页的地址，避免把页码误当作网站参数。
	cursors map[string]map[int]string
	// 复用已校验的图库文档；键为作品键或作品键加缩略图分页号。
	documents map[string]ehentaiDocument
}

// NewEHentaiSource 接入公开图库；不携带账号 Cookie，不访问 ExHentai。
func NewEHentaiSource(proxy *url.URL, imageMaxBytes int64, imageTimeout time.Duration) (application.Source, error) {
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, err
	}
	client, err := fetch.New(fetch.Options{
		Hosts:        []string{"e-hentai.org"},
		HostSuffixes: []string{"ehgt.org", "hath.network", "e-hentai.org"},
		MaxBytes:     32 << 20, MaxConcurrent: 4,
		MaxImageBytes: imageMaxBytes, StreamTimeout: imageTimeout,
		Proxy: proxy,
		Jar:   jar,
	})
	if err != nil {
		return nil, err
	}
	return &ehentaiSource{client: client, base: ehentaiBase, cursors: make(map[string]map[int]string), documents: make(map[string]ehentaiDocument)}, nil
}

func (source *ehentaiSource) Info() domain.SourceInfo {
	return domain.SourceInfo{ID: domain.EHentaiID, Name: "E-Hentai", Version: "1", Language: "all"}
}

func (source *ehentaiSource) document(ctx context.Context, address string) (*html.Node, error) {
	response, err := source.client.Get(ctx, address, map[string]string{
		"Referer": source.base + "/", "User-Agent": "ComicAtlas/1.0", "Accept": "text/html",
	})
	if err != nil {
		return nil, wrapFetchError(err)
	}
	if response.Status != 200 {
		return nil, upstreamError("E-Hentai 返回 %d", response.Status)
	}
	if !strings.HasPrefix(response.ContentType, "text/html") {
		return nil, upstreamError("E-Hentai 未返回网页")
	}
	document, err := html.Parse(bytes.NewReader(response.Body))
	if err != nil {
		return nil, upstreamError("E-Hentai 网页无效")
	}
	return document, nil
}

// cachedDocument 只返回未过期的已校验文档；错误不会被缓存。
func (source *ehentaiSource) cachedDocument(key string) (*html.Node, bool) {
	source.mu.Lock()
	defer source.mu.Unlock()
	entry, ok := source.documents[key]
	if !ok || time.Now().After(entry.expires) {
		return nil, false
	}
	return entry.node, true
}

func (source *ehentaiSource) rememberDocument(key string, node *html.Node) {
	source.mu.Lock()
	defer source.mu.Unlock()
	if source.documents == nil {
		source.documents = make(map[string]ehentaiDocument)
	}
	if len(source.documents) >= ehentaiDocumentCacheSize {
		clear(source.documents)
	}
	source.documents[key] = ehentaiDocument{node: node, expires: time.Now().Add(ehentaiDocumentTTL)}
}

func (source *ehentaiSource) Search(ctx context.Context, query domain.SearchQuery) (domain.MangaPage, error) {
	if query.Page < 1 || query.Page > 1000000 {
		return domain.MangaPage{}, application.ErrInvalidReference
	}
	parameters, err := ehSearchParameters(query)
	if err != nil {
		return domain.MangaPage{}, err
	}
	return source.list(ctx, source.base+"/?"+parameters.Encode(), query.Page)
}

func (source *ehentaiSource) Sections(context.Context) ([]domain.BrowseSection, error) {
	return []domain.BrowseSection{{ID: "latest", Title: "最新图库", Order: 0}, {ID: "popular", Title: "热门图库", Order: 1}}, nil
}

func (source *ehentaiSource) Categories(context.Context) ([]domain.BrowseCategory, error) {
	return []domain.BrowseCategory{}, nil
}

func (source *ehentaiSource) Browse(ctx context.Context, query domain.BrowseQuery) (domain.MangaPage, error) {
	if query.CategoryID != "" {
		return domain.MangaPage{}, application.ErrInvalidReference
	}
	switch query.SectionID {
	case "latest":
		return source.list(ctx, source.base+"/?inline_set=dm_l", query.Page)
	case "popular":
		return source.list(ctx, source.base+"/popular?inline_set=dm_l", query.Page)
	default:
		return domain.MangaPage{}, application.ErrInvalidReference
	}
}

func (source *ehentaiSource) list(ctx context.Context, first string, page int) (domain.MangaPage, error) {
	if page < 1 || page > 1000000 {
		return domain.MangaPage{}, application.ErrInvalidReference
	}
	address, start := first, 1
	source.mu.Lock()
	for number, cursor := range source.cursors[first] {
		if number <= page && number > start {
			address, start = cursor, number
		}
	}
	source.mu.Unlock()
	for number := start; number <= page; number++ {
		document, err := source.document(ctx, address)
		if err != nil {
			return domain.MangaPage{}, err
		}
		items := make([]domain.MangaSummary, 0)
		seen := make(map[string]bool)
		for _, node := range ehFind(document, func(n *html.Node) bool { return ehClass(n, "glname") }) {
			for _, anchor := range ehFind(node, func(n *html.Node) bool { return n.Data == "a" }) {
				target, err := url.Parse(ehAttr(anchor, "href"))
				if err != nil {
					continue
				}
				match := ehGalleryPath.FindStringSubmatch(target.Path)
				if match == nil {
					continue
				}
				key := match[1] + "-" + match[2]
				if seen[key] {
					continue
				}
				seen[key] = true
				title := ehText(anchor)
				if titles := ehFind(anchor, func(n *html.Node) bool { return ehClass(n, "glink") }); len(titles) > 0 {
					title = ehText(titles[0])
				}
				row := node
				for row.Parent != nil && row.Data != "tr" {
					row = row.Parent
				}
				cover := ""
				images := ehFind(row, func(n *html.Node) bool { return n.Data == "img" })
				if len(images) > 0 {
					cover = ehAttr(images[0], "data-src")
					if cover == "" {
						cover = ehAttr(images[0], "src")
					}
					cover = ehResolve(source.base, cover)
				}
				items = append(items, domain.MangaSummary{WorkKey: key, Title: title, Cover: cover})
				break
			}
		}
		if len(items) == 0 && !strings.Contains(ehText(document), "No hits found") {
			return domain.MangaPage{}, upstreamError("E-Hentai 列表不可用，可能需要验证或已触发访问限制")
		}
		next := ""
		if node := ehID(document, "unext"); node != nil {
			next = ehAttr(node, "href")
		}
		if next != "" {
			next = ehResolve(address, next)
			parsed, err := url.Parse(next)
			base, _ := url.Parse(source.base)
			if err != nil || parsed.Scheme != base.Scheme || parsed.Host != base.Host || (parsed.Path != "/" && parsed.Path != "/popular") || next == address {
				return domain.MangaPage{}, upstreamError("E-Hentai 翻页地址无效")
			}
			parameters := parsed.Query()
			parameters.Set("inline_set", "dm_l")
			parsed.RawQuery = parameters.Encode()
			next = parsed.String()
			source.mu.Lock()
			if number == 1 {
				delete(source.cursors, first)
			}
			if len(source.cursors) >= 64 {
				clear(source.cursors)
			}
			if source.cursors[first] == nil {
				source.cursors[first] = make(map[int]string)
			}
			if len(source.cursors[first]) >= 256 {
				clear(source.cursors[first])
			}
			source.cursors[first][number+1] = next
			source.mu.Unlock()
		}
		if number == page {
			return domain.MangaPage{Items: items, HasNext: next != ""}, nil
		}
		if next == "" {
			return domain.MangaPage{Items: []domain.MangaSummary{}}, nil
		}
		address = next
	}
	return domain.MangaPage{}, application.ErrInvalidReference
}

func (source *ehentaiSource) gallery(ctx context.Context, key string) (*html.Node, error) {
	match := ehWorkKey.FindStringSubmatch(key)
	if match == nil {
		return nil, application.ErrInvalidReference
	}
	if document, ok := source.cachedDocument(key); ok {
		return document, nil
	}
	// 附带站点提供的内容警告偏好，避免被警告页当作图库不可用。
	document, err := source.document(ctx, source.base+"/g/"+match[1]+"/"+match[2]+"/?nw=always")
	if err != nil {
		return nil, err
	}
	if ehID(document, "gn") == nil || ehLength(document) <= 0 {
		return nil, upstreamError("E-Hentai 图库不可用，可能已移除或需要登录")
	}
	source.rememberDocument(key, document)
	return document, nil
}

// galleryPage 读取后续缩略图分页；同一屏内连续取页复用同一文档。
func (source *ehentaiSource) galleryPage(ctx context.Context, key string, page int) (*html.Node, error) {
	match := ehWorkKey.FindStringSubmatch(key)
	if match == nil {
		return nil, application.ErrInvalidReference
	}
	cacheKey := key + "\x00p=" + strconv.Itoa(page)
	if document, ok := source.cachedDocument(cacheKey); ok {
		return document, nil
	}
	document, err := source.document(ctx, source.base+"/g/"+match[1]+"/"+match[2]+"/?p="+strconv.Itoa(page))
	if err != nil {
		return nil, err
	}
	source.rememberDocument(cacheKey, document)
	return document, nil
}

func (source *ehentaiSource) Detail(ctx context.Context, key string) (domain.MangaDetail, error) {
	document, err := source.gallery(ctx, key)
	if err != nil {
		return domain.MangaDetail{}, err
	}
	genres, artists := []string{}, []string{}
	for _, node := range ehFind(ehID(document, "taglist"), func(n *html.Node) bool { return n.Data == "a" && strings.HasPrefix(ehAttr(n, "id"), "ta_") }) {
		tag := strings.TrimPrefix(ehAttr(node, "id"), "ta_")
		genres = append(genres, tag)
		if strings.HasPrefix(tag, "artist:") {
			artists = append(artists, ehText(node))
		}
	}
	return domain.MangaDetail{WorkKey: key, Title: ehText(ehID(document, "gn")), Author: strings.Join(artists, ", "), Genres: genres}, nil
}

func (source *ehentaiSource) Chapters(ctx context.Context, key string) ([]domain.Chapter, error) {
	document, err := source.gallery(ctx, key)
	if err != nil {
		return nil, err
	}
	return []domain.Chapter{{Key: "gallery", Title: "全本", UploadedAt: ehField(document, "Posted:")}}, nil
}

func (source *ehentaiSource) chapter(ctx context.Context, ref domain.ChapterRef) (*html.Node, error) {
	if ref.ChapterKey != "gallery" {
		return nil, application.ErrInvalidReference
	}
	return source.gallery(ctx, ref.WorkKey)
}

func (source *ehentaiSource) Pages(ctx context.Context, ref domain.ChapterRef) ([]domain.Page, error) {
	document, err := source.chapter(ctx, ref)
	if err != nil {
		return nil, err
	}
	pages := make([]domain.Page, ehLength(document))
	for index := range pages {
		pages[index].Index = index
	}
	return pages, nil
}

func (source *ehentaiSource) OpenPage(ctx context.Context, ref domain.ChapterRef, index int) (domain.PageStream, error) {
	document, err := source.chapter(ctx, ref)
	if err != nil {
		return domain.PageStream{}, err
	}
	if index < 0 || index >= ehLength(document) {
		return domain.PageStream{}, application.ErrInvalidReference
	}
	links := source.pageLinks(document, ref.WorkKey)
	if links[index] == "" && len(links) > 0 {
		// 首屏缩略图数量由网站决定，不写死账号可调整的行数。
		document, err = source.galleryPage(ctx, ref.WorkKey, index/len(links))
		if err != nil {
			return domain.PageStream{}, err
		}
		links = source.pageLinks(document, ref.WorkKey)
	}
	if links[index] == "" {
		return domain.PageStream{}, upstreamError("E-Hentai 缺少第 %d 页链接", index+1)
	}
	document, err = source.document(ctx, links[index])
	if err != nil {
		return domain.PageStream{}, err
	}
	return source.openPageImage(ctx, links[index], document)
}

// openPageImage 读取页内图片；图床不可用时沿“Reload broken image”的 nl 令牌
// 请求备用图床，避免单个 H@H 节点故障拖垮整章下载。
func (source *ehentaiSource) openPageImage(ctx context.Context, address string, document *html.Node) (domain.PageStream, error) {
	stream, err := source.openPageImageOnce(ctx, address, document)
	for attempt := 1; err != nil && attempt <= 2 && errors.Is(err, application.ErrTransient); attempt++ {
		reload := ehentaiReloadAddress(address, source.reloadToken(document))
		if reload == "" {
			break
		}
		document, err = source.document(ctx, reload)
		if err != nil {
			return domain.PageStream{}, err
		}
		stream, err = source.openPageImageOnce(ctx, address, document)
	}
	return stream, err
}

func (source *ehentaiSource) openPageImageOnce(ctx context.Context, address string, document *html.Node) (domain.PageStream, error) {
	image := ehID(document, "img")
	if image == nil || ehAttr(image, "src") == "" {
		return domain.PageStream{}, upstreamError("E-Hentai 图片不可用，可能已达到图片配额")
	}
	return source.OpenImage(ctx, ehResolve(address, ehAttr(image, "src")))
}

func (source *ehentaiSource) reloadToken(document *html.Node) string {
	node := ehID(document, "loadfail")
	if node == nil {
		return ""
	}
	match := ehReloadToken.FindStringSubmatch(ehAttr(node, "onclick"))
	if match == nil {
		return ""
	}
	return match[1]
}

func ehentaiReloadAddress(address, token string) string {
	if token == "" {
		return ""
	}
	parsed, err := url.Parse(address)
	if err != nil {
		return ""
	}
	query := parsed.Query()
	query.Set("nl", token)
	parsed.RawQuery = query.Encode()
	return parsed.String()
}

func (source *ehentaiSource) pageLinks(document *html.Node, key string) map[int]string {
	links := make(map[int]string)
	gid := strings.SplitN(key, "-", 2)[0]
	for _, node := range ehFind(ehID(document, "gdt"), func(n *html.Node) bool { return n.Data == "a" }) {
		target, err := url.Parse(ehAttr(node, "href"))
		if err != nil {
			continue
		}
		match := ehPagePath.FindStringSubmatch(target.Path)
		if match == nil || match[1] != gid {
			continue
		}
		index, _ := strconv.Atoi(match[2])
		links[index-1] = ehResolve(source.base, target.String())
	}
	return links
}

func (source *ehentaiSource) OpenImage(ctx context.Context, address string) (domain.PageStream, error) {
	stream, err := source.client.Open(ctx, address, map[string]string{"Referer": source.base + "/"})
	if err != nil {
		return domain.PageStream{}, wrapFetchError(err)
	}
	if fetch.RetryableStatus(stream.Status) {
		_ = stream.Close()
		return domain.PageStream{}, transientStatus(stream.Status)
	}
	contentType := strings.TrimSpace(strings.Split(stream.ContentType, ";")[0])
	if stream.Status != 200 || !isImageContentType(contentType) {
		_ = stream.Close()
		return domain.PageStream{}, upstreamError("E-Hentai 图片响应无效（%d）", stream.Status)
	}
	if stream.URL != nil && (strings.HasSuffix(stream.URL.Path, "/509.gif") || strings.HasSuffix(stream.URL.Path, "/509s.gif")) {
		_ = stream.Close()
		return domain.PageStream{}, upstreamError("E-Hentai 图片配额已耗尽")
	}
	return domain.PageStream{Content: wrapPageBody(stream.Body), ContentType: contentType}, nil
}

func ehLength(document *html.Node) int {
	fields := strings.Fields(ehField(document, "Length:"))
	if len(fields) == 0 {
		return 0
	}
	length, _ := strconv.Atoi(fields[0])
	if length < 1 || length > 100000 {
		return 0
	}
	return length
}

func ehField(document *html.Node, label string) string {
	for _, row := range ehFind(ehID(document, "gdd"), func(n *html.Node) bool { return n.Data == "tr" }) {
		cells := ehFind(row, func(n *html.Node) bool { return n.Data == "td" })
		if len(cells) == 2 && ehText(cells[0]) == label {
			return ehText(cells[1])
		}
	}
	return ""
}

func ehResolve(base, address string) string {
	if address == "" {
		return ""
	}
	origin, err := url.Parse(base)
	if err != nil {
		return ""
	}
	target, err := url.Parse(address)
	if err != nil {
		return ""
	}
	return origin.ResolveReference(target).String()
}

func ehAttr(node *html.Node, name string) string {
	if node != nil {
		for _, attribute := range node.Attr {
			if attribute.Key == name {
				return attribute.Val
			}
		}
	}
	return ""
}

func ehClass(node *html.Node, name string) bool {
	for _, class := range strings.Fields(ehAttr(node, "class")) {
		if class == name {
			return true
		}
	}
	return false
}

func ehFind(node *html.Node, match func(*html.Node) bool) []*html.Node {
	result := []*html.Node{}
	var visit func(*html.Node)
	visit = func(current *html.Node) {
		if current == nil {
			return
		}
		if match(current) {
			result = append(result, current)
		}
		for child := current.FirstChild; child != nil; child = child.NextSibling {
			visit(child)
		}
	}
	visit(node)
	return result
}

func ehID(node *html.Node, id string) *html.Node {
	nodes := ehFind(node, func(n *html.Node) bool { return ehAttr(n, "id") == id })
	if len(nodes) == 0 {
		return nil
	}
	return nodes[0]
}

func ehText(node *html.Node) string {
	var result strings.Builder
	for _, text := range ehFind(node, func(n *html.Node) bool { return n.Type == html.TextNode }) {
		result.WriteString(text.Data)
	}
	return strings.TrimSpace(result.String())
}
