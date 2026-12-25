package httpapi

import (
	"net/http"
)

// serveAnimeImage 分发同源图片代理路由；阅读端允许 GET/HEAD 读取，不读取查询参数或客户端请求头作为上游输入。
func (application *Application) serveAnimeImage(response http.ResponseWriter, request *http.Request, resource []string) (int, bool) {
	if len(resource) < 2 || resource[1] != "image" {
		return 0, false
	}
	if len(resource) != 3 {
		return fail(response, http.StatusNotFound, "NOT_FOUND", "资源不存在"), true
	}
	if !onlineMethod(response, request, http.MethodGet, http.MethodHead) {
		return http.StatusMethodNotAllowed, true
	}
	token := resource[2]
	if token == "" || len(token) > 512 || !validAnimePathID(token) {
		return fail(response, http.StatusNotFound, "ANIME_IMAGE_NOT_FOUND", "图片不存在或已失效"), true
	}
	return application.Anime.ServeImage(response, request, token), true
}

// animeImageURL 只在 HTTP DTO 输出边界把外部图片地址改写为同源图片代理路径；空值或非法地址返回空。
func (application *Application) animeImageURL(raw string) string {
	if application.Anime == nil {
		return ""
	}
	return application.Anime.ImageURL(raw)
}
