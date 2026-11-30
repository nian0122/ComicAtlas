//go:build desktop

package webserve

import (
	"io/fs"
	"net/http"
	"os"
)

// assets 由桌面构建生成的嵌入文件赋值；为 nil 时退化为 API 处理器。
var assets fs.FS

// Wrap 为桌面版挂载前端静态资源。
func Wrap(role Role, api http.Handler) http.Handler {
	if assets == nil {
		return api
	}
	managementURL := os.Getenv("COMICATLAS_MANAGEMENT_URL")
	if managementURL == "" {
		managementURL = "/manage"
	}
	return newHandler(assets, role, managementURL, api)
}
