package domain

const (
	ReactionLike    = "like"
	ReactionDislike = "dislike"
	ReactionNone    = "none"
)

type Reaction struct {
	TargetType string  `json:"targetType"`
	TargetID   string  `json:"targetId"`
	Value      string  `json:"value"`
	UpdatedAt  *string `json:"updatedAt"`
}

type ReactionChange struct {
	TargetType string `json:"targetType"`
	TargetID   string `json:"targetId"`
	Value      string `json:"value"`
}

type Favorite struct {
	PreviewURL string `json:"previewUrl"`
	Reaction
	ComicID            string  `json:"comicId"`
	ComicTitle         string  `json:"comicTitle"`
	ChapterID          *string `json:"chapterId"`
	PageNumber         *int    `json:"pageNumber"`
	Title              string  `json:"title"`
	MediaType          *string `json:"mediaType"`
	ContentURL         *string `json:"contentUrl"`
	LastReadChapterID  *string `json:"lastReadChapterId"`
	LastReadPageNumber *int    `json:"lastReadPageNumber"`
}

type ReactionPage struct {
	Items    []Favorite `json:"items"`
	Page     int        `json:"page"`
	PageSize int        `json:"pageSize"`
	Total    int        `json:"total"`
}

type HistoryEntry struct {
	Kind         string `json:"kind"`
	Completed    bool   `json:"completed"`
	CoverURL     string `json:"coverUrl"`
	ComicID      string `json:"comicId,omitempty"`
	Title        string `json:"title"`
	ChapterID    string `json:"chapterId,omitempty"`
	ChapterTitle string `json:"chapterTitle"`
	PageNumber   int    `json:"pageNumber"`
	MediaID      string `json:"mediaId,omitempty"`
	ContentURL   string `json:"contentUrl,omitempty"`
	UpdatedAt    string `json:"updatedAt"`
	SourceID     string `json:"sourceId,omitempty"`
	WorkKey      string `json:"workKey,omitempty"`
	ChapterKey   string `json:"chapterKey,omitempty"`
	WorkURL      string `json:"workUrl,omitempty"`
	EpisodeKey   string `json:"episodeKey,omitempty"`
	PositionMs   *int64 `json:"positionMs,omitempty"`
	DurationMs   *int64 `json:"durationMs,omitempty"`
}

type HistoryPage struct {
	Items    []HistoryEntry `json:"items"`
	Page     int            `json:"page"`
	PageSize int            `json:"pageSize"`
	Total    int            `json:"total"`
}

// OnlineProgress 是在线试读进度；(sourceID, workKey, chapterKey) 唯一确定一份记录。
type OnlineProgress struct {
	SourceID   string `json:"sourceId"`
	WorkKey    string `json:"workKey"`
	ChapterKey string `json:"chapterKey"`
	PageNumber int    `json:"pageNumber"`
	UpdatedAt  string `json:"updatedAt"`
}

// OnlineProgressSnapshot 是在线阅读器随页码提交的展示快照；只用于历史投影，不代表来源身份。
type OnlineProgressSnapshot struct {
	Title        string
	Cover        string
	ChapterTitle string
}
