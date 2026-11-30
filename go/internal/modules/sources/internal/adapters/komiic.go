package adapters

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"comicatlas.local/backend/internal/modules/sources/application"
	"comicatlas.local/backend/internal/modules/sources/domain"
	"comicatlas.local/backend/internal/modules/sources/internal/fetch"
)

const komiicEndpoint = "https://komiic.com/api/query"

type komiicSource struct {
	client       *fetch.Client
	endpoint     string
	imagesMu     sync.Mutex
	imagesCache  map[string]komiicCachedImages
	ticketsMu    sync.Mutex
	ticketsCache map[string]komiicCachedTickets
}

type komiicCachedImages struct {
	images  []komiicImage
	expires time.Time
}

type komiicCachedTickets struct {
	tickets []komiicTicket
	expires time.Time
}

const (
	komiicImagesTTL        = 2 * time.Minute
	komiicTicketsTTL       = 30 * time.Second
	komiicImagesCacheSize  = 8
	komiicTicketsCacheSize = 4
)

// NewKomiicSource 注册 Komiic 编译期适配器：GraphQL 查询加短期图片票据。
func NewKomiicSource(client *fetch.Client, endpoint ...string) (application.Source, error) {
	if client == nil {
		return nil, application.ErrInvalidReference
	}
	address := komiicEndpoint
	if len(endpoint) > 0 && endpoint[0] != "" {
		address = endpoint[0]
	}
	return &komiicSource{
		client: client, endpoint: address,
		imagesCache: make(map[string]komiicCachedImages), ticketsCache: make(map[string]komiicCachedTickets),
	}, nil
}

func (source *komiicSource) Info() domain.SourceInfo {
	return domain.SourceInfo{ID: domain.KomiicID, Name: "Komiic", Version: "1", Language: "zh"}
}

func (source *komiicSource) query(ctx context.Context, document string, variables map[string]any, target any) error {
	payload, err := json.Marshal(map[string]any{"query": document, "variables": variables})
	if err != nil {
		return upstreamError("Komiic 请求构造失败")
	}
	response, err := source.client.Post(ctx, source.endpoint, map[string]string{
		"Content-Type": "application/json", "Referer": "https://komiic.com/",
	}, payload)
	if err != nil {
		return wrapFetchError(err)
	}
	if response.Status < 200 || response.Status >= 300 {
		return upstreamError("Komiic 返回 %d", response.Status)
	}
	var envelope struct {
		Data   json.RawMessage `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	decoder := json.NewDecoder(bytes.NewReader(response.Body))
	decoder.UseNumber()
	if err = decoder.Decode(&envelope); err != nil {
		return upstreamError("Komiic 响应不是有效 JSON")
	}
	if len(envelope.Errors) > 0 {
		message := strings.TrimSpace(envelope.Errors[0].Message)
		if message == "" {
			message = "查询失败"
		}
		return upstreamError("Komiic：%s", message)
	}
	if target == nil {
		return nil
	}
	if err = json.Unmarshal(envelope.Data, target); err != nil {
		return upstreamError("Komiic 响应结构不符")
	}
	return nil
}

func (source *komiicSource) Search(ctx context.Context, query domain.SearchQuery) (domain.MangaPage, error) {
	pageSize := query.PageSize
	if pageSize <= 0 {
		pageSize = defaultPageSize
	}
	offset := (query.Page - 1) * pageSize
	var data struct {
		SearchComics []komiicComic `json:"searchComics"`
	}
	err := source.query(ctx, `query($keyword:String!,$limit:Int!,$offset:Int!){ searchComics(keyword:$keyword, pagination:{limit:$limit,offset:$offset,orderBy:DATE_UPDATED,asc:false}){ id title imageUrl } }`,
		map[string]any{"keyword": query.Keyword, "limit": pageSize, "offset": offset}, &data)
	if err != nil {
		return domain.MangaPage{}, err
	}
	items := make([]domain.MangaSummary, 0, len(data.SearchComics))
	for _, comic := range data.SearchComics {
		items = append(items, domain.MangaSummary{WorkKey: comic.ID, Title: comic.Title, Cover: comic.ImageURL})
	}
	return domain.MangaPage{Items: items, HasNext: len(items) == pageSize}, nil
}

func (source *komiicSource) Detail(ctx context.Context, workKey string) (domain.MangaDetail, error) {
	var data struct {
		Comic komiicComic `json:"comicById"`
	}
	if err := source.query(ctx, `query($id:ID!){ comicById(comicId:$id){ id title imageUrl description status } }`, map[string]any{"id": workKey}, &data); err != nil {
		return domain.MangaDetail{}, err
	}
	return domain.MangaDetail{WorkKey: data.Comic.ID, Title: data.Comic.Title, Description: data.Comic.Description, Status: data.Comic.Status}, nil
}

func (source *komiicSource) Chapters(ctx context.Context, workKey string) ([]domain.Chapter, error) {
	var data struct {
		Chapters []komiicChapter `json:"chaptersByComicId"`
	}
	if err := source.query(ctx, `query($id:ID!){ chaptersByComicId(comicId:$id){ id serial } }`, map[string]any{"id": workKey}, &data); err != nil {
		return nil, err
	}
	chapters := make([]domain.Chapter, 0, len(data.Chapters))
	for _, chapter := range data.Chapters {
		chapters = append(chapters, domain.Chapter{Key: chapter.ID, Title: chapter.Serial})
	}
	return chapters, nil
}

func (source *komiicSource) images(ctx context.Context, chapterKey string) ([]komiicImage, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if images, ok := source.cachedImages(chapterKey); ok {
		return images, nil
	}
	var data struct {
		Images []komiicImage `json:"imagesByChapterId"`
	}
	if err := source.query(ctx, `query($id:ID!){ imagesByChapterId(chapterId:$id){ id width height kid orderNumber } }`, map[string]any{"id": chapterKey}, &data); err != nil {
		return nil, err
	}
	sort.SliceStable(data.Images, func(left, right int) bool { return data.Images[left].OrderNumber < data.Images[right].OrderNumber })
	source.rememberImages(chapterKey, data.Images)
	return data.Images, nil
}

func (source *komiicSource) tickets(ctx context.Context, chapterKey string) ([]komiicTicket, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if tickets, ok := source.cachedTickets(chapterKey); ok {
		return tickets, nil
	}
	var data struct {
		Tickets []komiicTicket `json:"imageTicketsByChapterId"`
	}
	if err := source.query(ctx, `query($id:ID!){ imageTicketsByChapterId(chapterId:$id){ url ticket kid } }`, map[string]any{"id": chapterKey}, &data); err != nil {
		return nil, err
	}
	source.rememberTickets(chapterKey, data.Tickets)
	return data.Tickets, nil
}

func (source *komiicSource) cachedImages(chapterKey string) ([]komiicImage, bool) {
	source.imagesMu.Lock()
	defer source.imagesMu.Unlock()
	entry, ok := source.imagesCache[chapterKey]
	if !ok {
		return nil, false
	}
	if time.Now().After(entry.expires) {
		delete(source.imagesCache, chapterKey)
		return nil, false
	}
	return append([]komiicImage(nil), entry.images...), true
}

func (source *komiicSource) rememberImages(chapterKey string, images []komiicImage) {
	source.imagesMu.Lock()
	defer source.imagesMu.Unlock()
	if len(source.imagesCache) >= komiicImagesCacheSize {
		clear(source.imagesCache)
	}
	source.imagesCache[chapterKey] = komiicCachedImages{images: append([]komiicImage(nil), images...), expires: time.Now().Add(komiicImagesTTL)}
}

func (source *komiicSource) cachedTickets(chapterKey string) ([]komiicTicket, bool) {
	source.ticketsMu.Lock()
	defer source.ticketsMu.Unlock()
	entry, ok := source.ticketsCache[chapterKey]
	if !ok {
		return nil, false
	}
	if time.Now().After(entry.expires) {
		delete(source.ticketsCache, chapterKey)
		return nil, false
	}
	return append([]komiicTicket(nil), entry.tickets...), true
}

func (source *komiicSource) rememberTickets(chapterKey string, tickets []komiicTicket) {
	source.ticketsMu.Lock()
	defer source.ticketsMu.Unlock()
	if len(source.ticketsCache) >= komiicTicketsCacheSize {
		clear(source.ticketsCache)
	}
	source.ticketsCache[chapterKey] = komiicCachedTickets{tickets: append([]komiicTicket(nil), tickets...), expires: time.Now().Add(komiicTicketsTTL)}
}

func (source *komiicSource) forgetTickets(chapterKey string) {
	source.ticketsMu.Lock()
	delete(source.ticketsCache, chapterKey)
	source.ticketsMu.Unlock()
}

func (source *komiicSource) Pages(ctx context.Context, ref domain.ChapterRef) ([]domain.Page, error) {
	images, err := source.images(ctx, ref.ChapterKey)
	if err != nil {
		return nil, err
	}
	pages := make([]domain.Page, 0, len(images))
	for index, image := range images {
		pages = append(pages, domain.Page{Index: index, Width: image.Width, Height: image.Height})
	}
	return pages, nil
}

func (source *komiicSource) OpenPage(ctx context.Context, ref domain.ChapterRef, index int) (domain.PageStream, error) {
	images, err := source.images(ctx, ref.ChapterKey)
	if err != nil {
		return domain.PageStream{}, err
	}
	if index < 0 || index >= len(images) {
		return domain.PageStream{}, application.ErrInvalidReference
	}
	tickets, err := source.tickets(ctx, ref.ChapterKey)
	if err != nil {
		return domain.PageStream{}, err
	}
	ticket := komiicTicketByKid(tickets, images[index].Kid)
	if ticket == nil {
		return domain.PageStream{}, upstreamError("Komiic 缺少页面票据")
	}
	stream, err := source.client.Open(ctx, ticket.URL, map[string]string{"X-Image-Ticket": ticket.Ticket, "Referer": "https://komiic.com/"})
	if err != nil {
		return domain.PageStream{}, wrapFetchError(err)
	}
	if stream.Status == http.StatusUnauthorized || stream.Status == http.StatusForbidden {
		_ = stream.Close()
		source.forgetTickets(ref.ChapterKey)
		if tickets, err = source.tickets(ctx, ref.ChapterKey); err != nil {
			return domain.PageStream{}, err
		}
		if ticket = komiicTicketByKid(tickets, images[index].Kid); ticket == nil {
			return domain.PageStream{}, upstreamError("Komiic 缺少页面票据")
		}
		stream, err = source.client.Open(ctx, ticket.URL, map[string]string{"X-Image-Ticket": ticket.Ticket, "Referer": "https://komiic.com/"})
		if err != nil {
			return domain.PageStream{}, wrapFetchError(err)
		}
	}
	if fetch.RetryableStatus(stream.Status) {
		_ = stream.Close()
		return domain.PageStream{}, transientStatus(stream.Status)
	}
	if stream.Status < 200 || stream.Status >= 300 {
		_ = stream.Close()
		return domain.PageStream{}, upstreamError("Komiic 图片返回 %d", stream.Status)
	}
	contentType := strings.TrimSpace(strings.Split(stream.ContentType, ";")[0])
	if !isImageContentType(contentType) {
		_ = stream.Close()
		return domain.PageStream{}, upstreamError("Komiic 图片类型无效")
	}
	return domain.PageStream{Content: wrapPageBody(stream.Body), ContentType: contentType}, nil
}

func komiicTicketByKid(tickets []komiicTicket, kid string) *komiicTicket {
	for position := range tickets {
		if tickets[position].Kid == kid {
			return &tickets[position]
		}
	}
	return nil
}

// OpenImage 取在线封面等单张图片；Komiic 图床要求站点 Referer。
func (source *komiicSource) OpenImage(ctx context.Context, address string) (domain.PageStream, error) {
	stream, err := source.client.Open(ctx, address, map[string]string{"Referer": "https://komiic.com/"})
	if err != nil {
		return domain.PageStream{}, wrapFetchError(err)
	}
	if fetch.RetryableStatus(stream.Status) {
		_ = stream.Close()
		return domain.PageStream{}, transientStatus(stream.Status)
	}
	if stream.Status < 200 || stream.Status >= 300 {
		_ = stream.Close()
		return domain.PageStream{}, upstreamError("Komiic 图片返回 %d", stream.Status)
	}
	contentType := strings.TrimSpace(strings.Split(stream.ContentType, ";")[0])
	if !isImageContentType(contentType) {
		_ = stream.Close()
		return domain.PageStream{}, upstreamError("Komiic 图片类型无效")
	}
	return domain.PageStream{Content: wrapPageBody(stream.Body), ContentType: contentType}, nil
}
