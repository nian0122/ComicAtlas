package domain

import "io"

// SourceInfo 是列源结果；只暴露已启用书源的稳定标识、名称、规则版本与语言。
// Language 为扩展来源声明的语言代码；规则来源没有语言声明时留空。
type SourceInfo struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Version  string `json:"version"`
	Language string `json:"language,omitempty"`
	Enabled  bool   `json:"enabled"`
}

// SearchQuery 是单源搜索的输入；页码从 1 开始，每页条数由 PageSize 指定。
// Filters 为来源筛选变化；来源不支持筛选时不能携带变化。
type SearchQuery struct {
	Keyword  string         `json:"keyword"`
	Page     int            `json:"page"`
	PageSize int            `json:"pageSize"`
	Filters  []FilterChange `json:"filters,omitempty"`
}

// MangaSummary 是列表中的作品摘要。
type MangaSummary struct {
	WorkKey string `json:"workKey"`
	Title   string `json:"title"`
	Author  string `json:"author"`
	Cover   string `json:"cover"`
}

// MangaPage 是单页搜索结果；HasNext 表示书源是否还有下一页。
type MangaPage struct {
	Items   []MangaSummary `json:"items"`
	HasNext bool           `json:"hasNext"`
}

// MangaDetail 是作品详情；缺失字段保留空值，不伪造数据。
type MangaDetail struct {
	WorkKey     string   `json:"workKey"`
	Title       string   `json:"title"`
	Author      string   `json:"author"`
	Description string   `json:"description"`
	Status      string   `json:"status"`
	Genres      []string `json:"genres"`
}

// Chapter 是来源章节；阅读顺序由切片顺序表达，不解析标题推断序号。
type Chapter struct {
	Key        string `json:"key"`
	Title      string `json:"title"`
	UploadedAt string `json:"uploadedAt"`
}

// Page 是章节内的一页；Index 从 0 开始。
type Page struct {
	Index  int `json:"index"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

// PageStream 是调用方必须关闭的页面字节流，ContentType 为实际媒体类型。
type PageStream struct {
	Content     io.ReadCloser `json:"-"`
	ContentType string        `json:"contentType"`
}

type BrowseSection struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Order int    `json:"order"`
}

type BrowseCategory struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Group string `json:"group"`
	Count int    `json:"count"`
}

type BrowseQuery struct {
	SectionID  string `json:"sectionId"`
	CategoryID string `json:"categoryId"`
	Page       int    `json:"page"`
	PageSize   int    `json:"pageSize"`
}

// OnlineFavorite 是在线来源作品快照；只用于收藏列表，不代表已经下载到本地书库。
type OnlineFavorite struct {
	SourceID  string `json:"sourceId"`
	WorkKey   string `json:"workKey"`
	Title     string `json:"title"`
	Author    string `json:"author"`
	Cover     string `json:"cover"`
	CreatedAt string `json:"createdAt"`
}

// OnlineChapterState 是在线章节的本地状态；时间戳为空表示未标记。
type OnlineChapterState struct {
	SourceID     string
	WorkKey      string
	ChapterKey   string
	ReadAt       string
	BookmarkedAt string
}
