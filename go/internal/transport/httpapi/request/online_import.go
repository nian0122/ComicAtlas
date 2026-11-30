package request

// OnlineDownload 是在线章节保存请求；targetComicId 为空表示新建或沿用绑定。
type OnlineDownload struct {
	TargetComicID string `json:"targetComicId,omitempty"`
}
