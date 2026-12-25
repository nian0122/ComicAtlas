package playbackproxy

// apiError 与统一 API 错误信封字段保持一致，播放代理直接写出时复用同一结构。
type apiError struct {
	Code    string   `json:"code"`
	Message string   `json:"message"`
	Details []string `json:"details"`
}

type apiErrorEnvelope struct {
	Error apiError `json:"error"`
}
