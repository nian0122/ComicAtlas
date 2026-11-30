package domain

// OnlineChapterRef 定位在线来源中的一章；标识由书源实现稳定给出。
type OnlineChapterRef struct {
	SourceID   string `json:"sourceId"`
	WorkKey    string `json:"workKey"`
	ChapterKey string `json:"chapterKey"`
}

// OnlineSaveResult 是保存动作的受理结果：已入库返回本地章节，否则返回任务。
type OnlineSaveResult struct {
	TaskID    string `json:"taskId,omitempty"`
	ChapterID string `json:"chapterId,omitempty"`
}

// OnlineWorkMap 记录来源作品与本地作品的对应关系。
type OnlineWorkMap struct {
	SourceID  string
	WorkKey   string
	ComicID   string
	CreatedAt string
}

// OnlineDownloadRequest 是下载任务的请求体；目标为空表示新建或沿用已绑定作品。
type OnlineDownloadRequest struct {
	OnlineChapterRef
	TargetComicID string `json:"targetComicId,omitempty"`
}

// OnlineWorkBinding 是来源作品当前绑定的本地作品。
type OnlineWorkBinding struct {
	ComicID string `json:"comicId"`
	Title   string `json:"title"`
}

// OnlineChapterMap 记录来源章节与本地章节的对应关系。
type OnlineChapterMap struct {
	SourceID   string
	WorkKey    string
	ChapterKey string
	ComicID    string
	ChapterID  string
	CreatedAt  string
}
