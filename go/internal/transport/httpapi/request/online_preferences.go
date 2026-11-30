package request

// OnlineSourcePreferences 是来源偏好写入请求；值为布尔、字符串或字符串数组。
type OnlineSourcePreferences struct {
	Values map[string]any `json:"values"`
}
