//go:build !desktop

package webserve

import "net/http"

// Wrap 在默认构建中不做任何处理，直接返回 API 处理器，保持 Docker/Nginx 行为不变。
func Wrap(role Role, api http.Handler) http.Handler {
	return api
}
