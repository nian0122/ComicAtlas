package httpapi

import (
	"net/http"

	"comicatlas.local/backend/internal/modules/sources/domain"
	httprequest "comicatlas.local/backend/internal/transport/httpapi/request"
)

// OnlineSourcePreferences 是扩展来源偏好控件列表。
type OnlineSourcePreferences struct {
	Items []domain.SourcePreference `json:"items"`
}

// serveOnlinePreferences 读写扩展声明的来源偏好；只走管理入口。
func (application *Application) serveOnlinePreferences(response http.ResponseWriter, request *http.Request, sourceID string) int {
	if request.URL.RawQuery != "" {
		return fail(response, http.StatusBadRequest, "VALIDATION_ERROR", "查询参数无效")
	}
	switch request.Method {
	case http.MethodGet:
		items, err := application.Sources.Preferences(request.Context(), sourceID)
		if err != nil {
			return applicationError(response, err)
		}
		writeData(response, OnlineSourcePreferences{Items: nonNilPreferences(items)})
		return http.StatusOK
	case http.MethodPut:
		var body httprequest.OnlineSourcePreferences
		if !decodeBodyLimit(response, request, &body, 128<<10) {
			return http.StatusBadRequest
		}
		if !validPreferenceValues(body.Values) {
			return fail(response, http.StatusBadRequest, "VALIDATION_ERROR", "偏好值无效")
		}
		items, err := application.Sources.SetPreferences(request.Context(), sourceID, body.Values)
		if err != nil {
			return applicationError(response, err)
		}
		writeData(response, OnlineSourcePreferences{Items: nonNilPreferences(items)})
		return http.StatusOK
	default:
		response.Header().Set("Allow", http.MethodGet+", "+http.MethodPut)
		return fail(response, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "请求方法不受支持")
	}
}

// validPreferenceValues 只接受扩展偏好的三种值类型，限制键、值与数组规模。
func validPreferenceValues(values map[string]any) bool {
	if len(values) == 0 || len(values) > 200 {
		return false
	}
	for key, value := range values {
		if key == "" || len(key) > 200 {
			return false
		}
		switch typed := value.(type) {
		case bool:
		case string:
			if len(typed) > 2000 {
				return false
			}
		case []any:
			if len(typed) > 200 {
				return false
			}
			for _, item := range typed {
				text, ok := item.(string)
				if !ok || len(text) > 2000 {
					return false
				}
			}
		default:
			return false
		}
	}
	return true
}

func nonNilPreferences(items []domain.SourcePreference) []domain.SourcePreference {
	if items == nil {
		return []domain.SourcePreference{}
	}
	return items
}
