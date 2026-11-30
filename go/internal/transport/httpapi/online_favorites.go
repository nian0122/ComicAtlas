package httpapi

import (
	"net/http"
	"net/url"

	"comicatlas.local/backend/internal/modules/sources/domain"
	httprequest "comicatlas.local/backend/internal/transport/httpapi/request"
)

// OnlineLatestChapter 是收藏最近一次检查看到的最后一章。
type OnlineLatestChapter struct {
	Key   string `json:"key"`
	Title string `json:"title"`
}

// OnlineFavoriteView 是收藏列表投影：附带当前来源、下载与追更状态。
type OnlineFavoriteView struct {
	SourceID           string               `json:"sourceId"`
	SourceName         string               `json:"sourceName"`
	SourceAvailable    bool                 `json:"sourceAvailable"`
	WorkKey            string               `json:"workKey"`
	Title              string               `json:"title"`
	Author             string               `json:"author"`
	Cover              string               `json:"cover"`
	CreatedAt          string               `json:"createdAt"`
	ComicID            string               `json:"comicId"`
	Binding            string               `json:"binding"`
	DownloadedChapters int                  `json:"downloadedChapters"`
	NewChapters        int                  `json:"newChapters"`
	AutoDownload       bool                 `json:"autoDownload"`
	LastCheckedAt      string               `json:"lastCheckedAt"`
	LastError          string               `json:"lastError"`
	LatestChapter      *OnlineLatestChapter `json:"latestChapter"`
}

// OnlineFavoriteList 是收藏列表数据体；单管理员规模，不分页。
type OnlineFavoriteList struct {
	Items []OnlineFavoriteView `json:"items"`
}

// serveOnlineFavorites 提供在线收藏的读写入口；必须在来源分支之前匹配，避免把 favorites 当来源 ID。
func (application *Application) serveOnlineFavorites(response http.ResponseWriter, request *http.Request, resource []string) int {
	if application.OnlineFavorites == nil {
		return fail(response, http.StatusServiceUnavailable, "UNAVAILABLE", "在线收藏暂不可用")
	}
	switch {
	case len(resource) == 2:
		switch request.Method {
		case http.MethodGet:
			items, err := application.OnlineFavorites.List(request.Context())
			if err != nil {
				return applicationError(response, err)
			}
			writeData(response, OnlineFavoriteList{Items: application.onlineFavoriteViews(items)})
			return http.StatusOK
		case http.MethodPut:
			var body httprequest.OnlineFavorite
			if !decodeBody(response, request, &body) {
				return http.StatusBadRequest
			}
			favorite, err := application.OnlineFavorites.Add(request.Context(), domain.OnlineFavorite{
				SourceID: body.SourceID, WorkKey: body.WorkKey, Title: body.Title, Author: body.Author, Cover: body.Cover,
			})
			if err != nil {
				return applicationError(response, err)
			}
			views := application.onlineFavoriteViews([]domain.FavoriteState{favorite})
			writeData(response, views[0])
			return http.StatusOK
		default:
			response.Header().Set("Allow", http.MethodGet+", "+http.MethodPut)
			return fail(response, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "请求方法不受支持")
		}
	case len(resource) == 5 && resource[4] == "tracking" && request.Method == http.MethodPut:
		sourceID, workKey, ok := favoriteRef(resource)
		if !ok {
			return fail(response, http.StatusBadRequest, "VALIDATION_ERROR", "收藏引用无效")
		}
		var body httprequest.OnlineFavoriteTracking
		if !decodeBody(response, request, &body) || body.AutoDownload == nil {
			return fail(response, http.StatusBadRequest, "VALIDATION_ERROR", "需要 autoDownload")
		}
		state, err := application.OnlineFavorites.SetTracking(request.Context(), sourceID, workKey, *body.AutoDownload)
		if err != nil {
			return applicationError(response, err)
		}
		writeData(response, application.onlineFavoriteViews([]domain.FavoriteState{state})[0])
		return http.StatusOK
	case len(resource) == 5 && resource[4] == "seen" && request.Method == http.MethodPost:
		sourceID, workKey, ok := favoriteRef(resource)
		if !ok {
			return fail(response, http.StatusBadRequest, "VALIDATION_ERROR", "收藏引用无效")
		}
		if err := application.OnlineFavorites.Seen(request.Context(), sourceID, workKey); err != nil {
			return applicationError(response, err)
		}
		response.WriteHeader(http.StatusNoContent)
		return http.StatusNoContent
	case len(resource) == 4 && request.Method == http.MethodDelete:
		sourceID, err := url.PathUnescape(resource[2])
		if err != nil {
			return fail(response, http.StatusBadRequest, "VALIDATION_ERROR", "来源引用无效")
		}
		workKey, err := url.PathUnescape(resource[3])
		if err != nil {
			return fail(response, http.StatusBadRequest, "VALIDATION_ERROR", "作品引用无效")
		}
		if err = application.OnlineFavorites.Remove(request.Context(), sourceID, workKey); err != nil {
			return applicationError(response, err)
		}
		response.WriteHeader(http.StatusNoContent)
		return http.StatusNoContent
	case len(resource) == 4:
		response.Header().Set("Allow", http.MethodDelete)
		return fail(response, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "请求方法不受支持")
	}
	return fail(response, http.StatusNotFound, "NOT_FOUND", "资源不存在")
}

func favoriteRef(resource []string) (string, string, bool) {
	sourceID, err := url.PathUnescape(resource[2])
	if err != nil {
		return "", "", false
	}
	workKey, err := url.PathUnescape(resource[3])
	if err != nil {
		return "", "", false
	}
	sourceID, ok := onlineKey(sourceID)
	if !ok {
		return "", "", false
	}
	workKey, ok = onlineKey(workKey)
	return sourceID, workKey, ok
}

func (application *Application) onlineFavoriteViews(items []domain.FavoriteState) []OnlineFavoriteView {
	infos, enabled := application.onlineSourceState()
	views := make([]OnlineFavoriteView, 0, len(items))
	for _, item := range items {
		info := infos[item.SourceID]
		var latest *OnlineLatestChapter
		if item.Track.LatestChapterKey != "" {
			latest = &OnlineLatestChapter{Key: item.Track.LatestChapterKey, Title: item.Track.LatestChapterTitle}
		}
		views = append(views, OnlineFavoriteView{
			SourceID: item.SourceID, SourceName: info.Name, SourceAvailable: enabled[item.SourceID],
			WorkKey: item.WorkKey, Title: item.Title, Author: item.Author, Cover: item.Cover, CreatedAt: item.CreatedAt,
			ComicID: item.ComicID, Binding: string(item.Binding), DownloadedChapters: item.DownloadedChapters,
			NewChapters: item.NewChapters, AutoDownload: item.Track.AutoDownload, LastCheckedAt: item.Track.LastCheckedAt,
			LastError: item.Track.LastError, LatestChapter: latest,
		})
	}
	return views
}

// onlineSourceState 返回全部来源信息与当前启用集合，供收藏与更新动态投影使用。
func (application *Application) onlineSourceState() (map[string]domain.SourceInfo, map[string]bool) {
	infos := map[string]domain.SourceInfo{}
	enabled := map[string]bool{}
	if application.Sources != nil {
		for _, info := range application.Sources.AllSources() {
			infos[info.ID] = info
		}
		for _, info := range application.Sources.Sources() {
			enabled[info.ID] = true
		}
	}
	return infos, enabled
}
