package domain

// Repository 是用户添加的 CloudStream 插件仓库。
type Repository struct {
	ID      string `json:"id"`
	URL     string `json:"url"`
	Name    string `json:"name"`
	IconURL string `json:"iconUrl,omitempty"`
	AddedAt string `json:"addedAt"`
}

// 宿主本地状态：MVP 只读本地配置与进程管理状态，不主动启动插件进程。
const (
	HostStateReady         = "ready"
	HostStateUnavailable   = "unavailable"
	HostStateNotConfigured = "not_configured"
)

// HostStatus 是动漫宿主可用性快照；非 ready 时 Error 为安全公开文案。
type HostStatus struct {
	State string `json:"state"`
	Error string `json:"error,omitempty"`
}

// SourceItem 是公开给管理与发现接口的来源条目；失败插件的来源可带安全错误。
type SourceItem struct {
	ID         string `json:"id"`
	PluginID   string `json:"pluginId"`
	PluginName string `json:"pluginName"`
	Name       string `json:"name"`
	Language   string `json:"language"`
	IconURL    string `json:"iconUrl"`
	Error      string `json:"error,omitempty"`
	Enabled    bool   `json:"enabled"`
	Hidden     bool   `json:"hidden"`
	Group      string `json:"group"`
	SortOrder  int    `json:"sortOrder"`
}

// ManagePlugin 是动漫管理状态中的已安装插件及其来源。
type ManagePlugin struct {
	ID             string       `json:"id"`
	Name           string       `json:"name"`
	Version        string       `json:"version"`
	Language       string       `json:"language"`
	IconURL        string       `json:"iconUrl"`
	RepositoryID   string       `json:"repositoryId"`
	RepositoryName string       `json:"repositoryName"`
	Sources        []SourceItem `json:"sources"`
}

// ManageStatus 是动漫管理页的本地快照，不访问外网也不启动插件进程。
type ManageStatus struct {
	Host         HostStatus     `json:"host"`
	Repositories []Repository   `json:"repositories"`
	Plugins      []ManagePlugin `json:"plugins"`
}

// Source 是插件暴露的稳定动漫来源，ProviderKey 只在所属插件内唯一。
type Source struct {
	ID          string `json:"id"`
	PluginID    string `json:"pluginId"`
	ProviderKey string `json:"providerKey"`
	Name        string `json:"name"`
	Language    string `json:"language,omitempty"`
	IconURL     string `json:"iconUrl,omitempty"`
}

// Plugin 是已安装的 CloudStream 插件；包路径与摘要属于内部存储字段，不进入公开响应。
type Plugin struct {
	ID            string   `json:"id"`
	RepositoryID  string   `json:"repositoryId,omitempty"`
	Name          string   `json:"name"`
	Version       string   `json:"version,omitempty"`
	Language      string   `json:"language,omitempty"`
	PackageSHA256 string   `json:"-"`
	PackagePath   string   `json:"-"`
	IconURL       string   `json:"iconUrl,omitempty"`
	InstalledAt   string   `json:"installedAt"`
	UpdatedAt     string   `json:"updatedAt"`
	Sources       []Source `json:"sources"`
}

// CatalogEntry 是仓库目录中的一个可安装插件条目。
type CatalogEntry struct {
	ID           string   `json:"id"`
	RepositoryID string   `json:"repositoryId,omitempty"`
	Name         string   `json:"name"`
	URL          string   `json:"url"`
	Version      string   `json:"version"`
	Description  string   `json:"description,omitempty"`
	Language     string   `json:"language,omitempty"`
	Types        []string `json:"types"`
	IconURL      string   `json:"iconUrl,omitempty"`
	FileHash     string   `json:"fileHash,omitempty"`
	Status       string   `json:"status,omitempty"`
}

// RepositoryCatalog 是单个仓库实时拉取并解析出的目录，坏条目不阻塞其余条目。
type RepositoryCatalog struct {
	URL      string         `json:"url"`
	Name     string         `json:"name,omitempty"`
	IconURL  string         `json:"iconUrl,omitempty"`
	Entries  []CatalogEntry `json:"entries"`
	Warnings []string       `json:"warnings,omitempty"`
}

// CatalogRepository 是合并目录中的仓库及独立拉取错误。
type CatalogRepository struct {
	ID      string `json:"id"`
	URL     string `json:"url"`
	Name    string `json:"name"`
	IconURL string `json:"iconUrl,omitempty"`
	Error   string `json:"error,omitempty"`
}

// CatalogPlugin 是合并目录中的插件条目及已安装状态。
type CatalogPlugin struct {
	CatalogEntry
	Installed bool `json:"installed"`
	HasUpdate bool `json:"hasUpdate"`
}

// Catalog 是全部仓库与插件合并后的管理目录。
type Catalog struct {
	Repositories []CatalogRepository `json:"repositories"`
	Plugins      []CatalogPlugin     `json:"plugins"`
}

// MainPageEntry 是插件声明的首页分区入口。
type MainPageEntry struct {
	Name             string `json:"name"`
	Data             string `json:"data"`
	HorizontalImages bool   `json:"horizontalImages"`
}

// ProviderTimeouts 是宿主按插件属性归一化后的毫秒超时。
type ProviderTimeouts struct {
	GetMainPage int64 `json:"getMainPage"`
	Search      int64 `json:"search"`
	Load        int64 `json:"load"`
	LoadLinks   int64 `json:"loadLinks"`
}

// Provider 是宿主加载插件后暴露的提供商元数据。
type Provider struct {
	ID             string           `json:"id"`
	Name           string           `json:"name"`
	Lang           string           `json:"lang"`
	SupportedTypes []string         `json:"supportedTypes"`
	MainPage       []MainPageEntry  `json:"mainPage"`
	Timeouts       ProviderTimeouts `json:"timeouts"`
	UsesWebView    bool             `json:"usesWebView"`
}

// MediaSummary 是首页与搜索结果中的作品卡片。
type MediaSummary struct {
	Name      string `json:"name"`
	URL       string `json:"url"`
	PosterURL string `json:"posterUrl,omitempty"`
	Type      string `json:"type,omitempty"`
}

// HomeTab 是插件声明的首页分区标签，Index 与宿主分区下标一致。
type HomeTab struct {
	Index int    `json:"index"`
	Name  string `json:"name"`
}

// HomeResult 是首页选中分区的一页结果；Items 为该分区当前页作品，HasNext 由宿主声明且空内容时归一化为 false。
type HomeResult struct {
	Tabs    []HomeTab      `json:"tabs"`
	Items   []MediaSummary `json:"items"`
	HasNext bool           `json:"hasNext"`
}

// SearchResult 是搜索单页结果；HasNext 由宿主声明，空结果时归一化为 false。
type SearchResult struct {
	Items   []MediaSummary `json:"items"`
	HasNext bool           `json:"hasNext"`
}

// Episode 是可交给插件解析线路的剧集标识。
type Episode struct {
	Name       string `json:"name"`
	Data       string `json:"data"`
	Season     *int   `json:"season,omitempty"`
	Episode    *int   `json:"episode,omitempty"`
	EpisodeKey string `json:"episodeKey,omitempty"`
}

// MediaDetail 是作品详情与有序剧集列表。
type MediaDetail struct {
	Name        string    `json:"name"`
	URL         string    `json:"url"`
	WorkKey     string    `json:"workKey,omitempty"`
	PosterURL   string    `json:"posterUrl,omitempty"`
	Description string    `json:"description,omitempty"`
	Year        *int      `json:"year,omitempty"`
	Tags        []string  `json:"tags"`
	Type        string    `json:"type,omitempty"`
	Episodes    []Episode `json:"episodes"`
}

// Subtitle 是插件返回的字幕地址与可选语言、格式和请求头。
type Subtitle struct {
	URL     string            `json:"url"`
	Lang    string            `json:"lang,omitempty"`
	Format  string            `json:"format,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
}

// StreamLink 是宿主归一化后的原始线路，仅保存在服务端候选存储中。
type StreamLink struct {
	Source    string            `json:"source"`
	URL       string            `json:"url"`
	Quality   *int              `json:"quality,omitempty"`
	Type      string            `json:"type"`
	Headers   map[string]string `json:"headers,omitempty"`
	Referer   string            `json:"referer,omitempty"`
	Subtitles []Subtitle        `json:"subtitles"`
}

// StreamResult 是一次线路解析结果，超时可能保留部分已收集线路。
type StreamResult struct {
	Links    []StreamLink `json:"links"`
	TimedOut bool         `json:"timedOut"`
}

// StreamCandidate 是公开给前端的可播候选元数据，不包含上游地址与请求头。
type StreamCandidate struct {
	ID       string `json:"id"`
	Source   string `json:"source"`
	Quality  *int   `json:"quality,omitempty"`
	Type     string `json:"type"`
	Playable bool   `json:"playable"`
	Reason   string `json:"reason,omitempty"`
}

// PlaybackSubtitle 是播放会话返回的字幕代理地址与元数据；Format 固定为 vtt（SRT 已转换为 WebVTT）。
type PlaybackSubtitle struct {
	URL    string `json:"url"`
	Lang   string `json:"lang,omitempty"`
	Format string `json:"format"`
}

// Playback 是创建播放会话后的同源代理入口，不包含任何上游 URL 或请求头。
type Playback struct {
	PlaybackURL string             `json:"playbackUrl"`
	Protocol    string             `json:"protocol"`
	Subtitles   []PlaybackSubtitle `json:"subtitles"`
}
