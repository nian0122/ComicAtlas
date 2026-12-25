package domain

// SourceSettings 是来源独立持久化的启停、隐藏、分组与排序元数据。
type SourceSettings struct {
	SourceID  string
	Enabled   bool
	Hidden    bool
	Group     string
	SortOrder int
	UpdatedAt string
}

// SourceSettingsPatch 是来源单项 PATCH 的可选字段；nil 表示不修改。
type SourceSettingsPatch struct {
	Enabled   *bool
	Hidden    *bool
	SortOrder *int
}

// Work 是服务端保存的作品快照；原始作品 URL 不进入公开响应。
type Work struct {
	SourceID  string
	WorkKey   string
	WorkURL   string
	Title     string
	PosterURL string
	Type      string
	UpdatedAt string
}

// FavoriteLatestEpisode 是收藏视图中的最新一集摘要。
type FavoriteLatestEpisode struct {
	Key   string `json:"key"`
	Title string `json:"title"`
}

// FavoriteView 是收藏列表与创建收藏的公开视图。
type FavoriteView struct {
	SourceID        string                 `json:"sourceId"`
	WorkKey         string                 `json:"workKey"`
	URL             string                 `json:"url"`
	Title           string                 `json:"title"`
	PosterURL       string                 `json:"posterUrl,omitempty"`
	Type            string                 `json:"type,omitempty"`
	SourceName      string                 `json:"sourceName"`
	SourceAvailable bool                   `json:"sourceAvailable"`
	NewEpisodes     int                    `json:"newEpisodes"`
	LastCheckedAt   string                 `json:"lastCheckedAt,omitempty"`
	LastError       string                 `json:"lastError,omitempty"`
	LatestEpisode   *FavoriteLatestEpisode `json:"latestEpisode,omitempty"`
	CreatedAt       string                 `json:"createdAt"`
}

// Favorite 是收藏记录。
type Favorite struct {
	SourceID   string
	WorkKey    string
	SourceName string
	CreatedAt  string
	UpdatedAt  string
}

// FavoriteTrack 是单个收藏的追更检查状态。
type FavoriteTrack struct {
	SourceID           string
	WorkKey            string
	BaselineDone       bool
	LastCheckedAt      string
	LastError          string
	LatestEpisodeKey   string
	LatestEpisodeTitle string
	UpdatedAt          string
}

// FavoriteEpisode 是收藏已知剧集集合中的一集。
type FavoriteEpisode struct {
	SourceID    string
	WorkKey     string
	EpisodeKey  string
	Title       string
	Season      *int
	Episode     *int
	Ordinal     int
	Baseline    bool
	IsNew       bool
	FirstSeenAt string
}

// FavoriteCheck 是追番检查所需的收藏、作品快照与追踪状态。
type FavoriteCheck struct {
	Favorite Favorite
	Work     Work
	Track    FavoriteTrack
}

// UpdateItem 是管理端新剧集动态条目。
type UpdateItem struct {
	SourceID        string `json:"sourceId"`
	WorkKey         string `json:"workKey"`
	URL             string `json:"url"`
	Title           string `json:"title"`
	PosterURL       string `json:"posterUrl,omitempty"`
	Type            string `json:"type,omitempty"`
	SourceName      string `json:"sourceName"`
	SourceAvailable bool   `json:"sourceAvailable"`
	EpisodeKey      string `json:"episodeKey"`
	EpisodeTitle    string `json:"episodeTitle"`
	Season          *int   `json:"season,omitempty"`
	Episode         *int   `json:"episode,omitempty"`
	Ordinal         int    `json:"ordinal"`
	FirstSeenAt     string `json:"firstSeenAt"`
}

// UpdatesPage 是管理端更新动态分页结果。
type UpdatesPage struct {
	Items    []UpdateItem `json:"items"`
	Total    int          `json:"total"`
	Page     int          `json:"page"`
	PageSize int          `json:"pageSize"`
}

// ProgressItem 是公开的观看进度项。
type ProgressItem struct {
	SourceID       string `json:"-"`
	WorkKey        string `json:"-"`
	EpisodeKey     string `json:"episodeKey"`
	EpisodeTitle   string `json:"episodeTitle"`
	EpisodeOrdinal int    `json:"episodeOrdinal"`
	PositionMs     int64  `json:"positionMs"`
	DurationMs     int64  `json:"durationMs"`
	Completed      bool   `json:"completed"`
	UpdatedAt      string `json:"updatedAt"`
}

// ProgressInput 是保存单集进度的领域输入。
type ProgressInput struct {
	SourceID       string
	URL            string
	EpisodeKey     string
	EpisodeTitle   string
	EpisodeOrdinal *int
	PositionMs     int64
	DurationMs     int64
	Ended          bool
}
