package request

// OnlineProgress 是在线试读页码的写入请求；页码从 1 开始。
type OnlineProgress struct {
	PageNumber   int    `json:"pageNumber"`
	Title        string `json:"title,omitempty"`
	Cover        string `json:"cover,omitempty"`
	ChapterTitle string `json:"chapterTitle,omitempty"`
}
