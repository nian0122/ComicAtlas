package request

// OnlineFavorite 是在线收藏写入请求；只携带来源作品快照，不要求已下载。
type OnlineFavorite struct {
	SourceID string `json:"sourceId"`
	WorkKey  string `json:"workKey"`
	Title    string `json:"title"`
	Author   string `json:"author"`
	Cover    string `json:"cover"`
}

// OnlineFavoriteTracking 是自动下载开关请求；指针区分缺省与 false。
type OnlineFavoriteTracking struct {
	AutoDownload *bool `json:"autoDownload"`
}
