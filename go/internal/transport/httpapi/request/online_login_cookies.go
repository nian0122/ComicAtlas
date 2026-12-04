package request

// OnlineSourceLoginCookies 是登录 Cookie 导入请求；Cookie 为浏览器 `Cookie` 头内容。
type OnlineSourceLoginCookies struct {
	Cookie string `json:"cookie"`
}
