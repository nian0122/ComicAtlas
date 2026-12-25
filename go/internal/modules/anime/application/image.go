package application

import (
	"net/http"

	"comicatlas.local/backend/internal/modules/anime/internal/imageproxy"
)

// ImageURL 为合法的 http(s) 图片地址签发同源代理路径；非 HTTP(S)、非法地址或未配置代理时返回空。
func (service *Service) ImageURL(raw string) string {
	if service.images == nil {
		return ""
	}
	return service.images.URL(raw)
}

// ServeImage 把图片代理请求委托给内层图片代理，传输层不直接处理上游地址或令牌。
func (service *Service) ServeImage(response http.ResponseWriter, request *http.Request, token string) int {
	if service.images == nil {
		imageproxy.WriteError(response, http.StatusServiceUnavailable, "ANIME_IMAGE_UNAVAILABLE", "图片服务暂不可用")
		return http.StatusServiceUnavailable
	}
	return service.images.Serve(response, request, token)
}
