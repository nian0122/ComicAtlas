package httpapi

import (
	"net/http"

	httprequest "comicatlas.local/backend/internal/transport/httpapi/request"
)

// OnlineSourceLoginCookies 是登录 Cookie 导入结果；只回传域名与数量，不回传值。
type OnlineSourceLoginCookies struct {
	Domain string `json:"domain"`
	Count  int    `json:"count"`
}

// serveOnlineLoginCookies 导入或清除扩展来源的登录 Cookie；只走管理入口。
func (application *Application) serveOnlineLoginCookies(response http.ResponseWriter, request *http.Request, sourceID string) int {
	if request.URL.RawQuery != "" {
		return fail(response, http.StatusBadRequest, "VALIDATION_ERROR", "查询参数无效")
	}
	switch request.Method {
	case http.MethodPut:
		var body httprequest.OnlineSourceLoginCookies
		if !decodeBodyLimit(response, request, &body, 16<<10) {
			return http.StatusBadRequest
		}
		result, err := application.Sources.ImportLoginCookies(request.Context(), sourceID, body.Cookie)
		if err != nil {
			return applicationError(response, err)
		}
		writeData(response, OnlineSourceLoginCookies{Domain: result.Domain, Count: result.Count})
		return http.StatusOK
	case http.MethodDelete:
		if err := application.Sources.ClearLoginCookies(request.Context(), sourceID); err != nil {
			return applicationError(response, err)
		}
		response.WriteHeader(http.StatusNoContent)
		return http.StatusNoContent
	default:
		response.Header().Set("Allow", http.MethodPut+", "+http.MethodDelete)
		return fail(response, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "请求方法不受支持")
	}
}
