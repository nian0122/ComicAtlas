package request

// OnlineChapterStateToggle 是在线章节状态开关；value 为 true 表示标记，false 表示取消。
type OnlineChapterStateToggle struct {
	Value bool `json:"value"`
}

// OnlineChapterReadBatch 是作品内批量标记已读的请求；chapterKeys 由前端按章节顺序提交。
type OnlineChapterReadBatch struct {
	ChapterKeys []string `json:"chapterKeys"`
}
