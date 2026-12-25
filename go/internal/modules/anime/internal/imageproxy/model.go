package imageproxy

// apiError 与统一 API 错误信封一致；图片代理错误只输出固定安全文案。
type apiError struct {
	Code    string   `json:"code"`
	Message string   `json:"message"`
	Details []string `json:"details"`
}

type apiErrorEnvelope struct {
	Error apiError `json:"error"`
}
