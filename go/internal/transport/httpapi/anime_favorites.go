package httpapi

import (
	"net/http"
	"strings"

	animedomain "comicatlas.local/backend/internal/modules/anime/domain"
)

type AnimeFavoriteRequest struct {
	SourceID string `json:"sourceId"`
	URL      string `json:"url"`
}

type AnimeFavoriteList struct {
	Items []animedomain.FavoriteView `json:"items"`
}

func validAnimeFavoritePath(sourceID, workKey string) bool {
	return validAnimePathID(sourceID) && animedomain.ValidOpaqueKey(workKey)
}

// serveAnimeFavorites 处理收藏列表、幂等收藏、取消收藏与全部已看确认。
func (application *Application) serveAnimeFavorites(response http.ResponseWriter, request *http.Request, resource []string) (int, bool) {
	if len(resource) < 2 || resource[1] != "favorites" {
		return 0, false
	}
	if request.URL.RawQuery != "" {
		return fail(response, http.StatusBadRequest, "VALIDATION_ERROR", "动漫收藏不接受查询参数"), true
	}
	switch {
	case len(resource) == 2:
		if !onlineMethod(response, request, http.MethodGet, http.MethodPut) {
			return http.StatusMethodNotAllowed, true
		}
		switch request.Method {
		case http.MethodGet:
			items, err := application.Anime.FavoriteList(request.Context())
			if err != nil {
				return animeError(response, err), true
			}
			if items == nil {
				items = []animedomain.FavoriteView{}
			}
			for index := range items {
				items[index].PosterURL = application.animeImageURL(items[index].PosterURL)
			}
			writeData(response, AnimeFavoriteList{Items: items})
			return http.StatusOK, true
		case http.MethodPut:
			var body AnimeFavoriteRequest
			if !decodeBody(response, request, &body) {
				return http.StatusBadRequest, true
			}
			sourceID := strings.TrimSpace(body.SourceID)
			if sourceID == "" || len(sourceID) > 200 || !validAnimePathID(sourceID) ||
				strings.TrimSpace(body.URL) == "" || strings.TrimSpace(body.URL) != body.URL || len(body.URL) > 8192 {
				return fail(response, http.StatusBadRequest, "VALIDATION_ERROR", "动漫收藏参数无效"), true
			}
			view, err := application.Anime.FavoritePut(request.Context(), sourceID, body.URL)
			if err != nil {
				return animeError(response, err), true
			}
			view.PosterURL = application.animeImageURL(view.PosterURL)
			writeData(response, view)
			return http.StatusOK, true
		}
		return fail(response, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "请求方法不受支持"), true
	case len(resource) == 4:
		if !onlineMethod(response, request, http.MethodDelete) {
			return http.StatusMethodNotAllowed, true
		}
		if !validAnimeFavoritePath(resource[2], resource[3]) {
			return fail(response, http.StatusNotFound, "ANIME_FAVORITE_NOT_FOUND", "动漫收藏不存在"), true
		}
		if err := application.Anime.FavoriteRemove(request.Context(), resource[2], resource[3]); err != nil {
			return animeError(response, err), true
		}
		response.WriteHeader(http.StatusNoContent)
		return http.StatusNoContent, true
	case len(resource) == 5 && resource[4] == "seen":
		if !onlineMethod(response, request, http.MethodPost) {
			return http.StatusMethodNotAllowed, true
		}
		if !validAnimeFavoritePath(resource[2], resource[3]) {
			return fail(response, http.StatusNotFound, "ANIME_FAVORITE_NOT_FOUND", "动漫收藏不存在"), true
		}
		if err := application.Anime.FavoriteSeen(request.Context(), resource[2], resource[3]); err != nil {
			return animeError(response, err), true
		}
		response.WriteHeader(http.StatusNoContent)
		return http.StatusNoContent, true
	default:
		return fail(response, http.StatusNotFound, "NOT_FOUND", "资源不存在"), true
	}
}

// serveAnimeUpdates 处理管理端新剧集动态分页；只读且仅管理入口可访问。
func (application *Application) serveAnimeUpdates(response http.ResponseWriter, request *http.Request, resource []string) (int, bool) {
	if len(resource) < 2 || resource[1] != "updates" {
		return 0, false
	}
	if len(resource) != 2 {
		return fail(response, http.StatusNotFound, "NOT_FOUND", "资源不存在"), true
	}
	if !onlineMethod(response, request, http.MethodGet) {
		return http.StatusMethodNotAllowed, true
	}
	page, pageSize, ok := parseAnimeUpdatesQuery(request.URL.RawQuery)
	if !ok {
		return fail(response, http.StatusBadRequest, "VALIDATION_ERROR", "分页参数无效"), true
	}
	result, err := application.Anime.Updates(request.Context(), page, pageSize)
	if err != nil {
		return animeError(response, err), true
	}
	if result.Items == nil {
		result.Items = []animedomain.UpdateItem{}
	}
	for index := range result.Items {
		result.Items[index].PosterURL = application.animeImageURL(result.Items[index].PosterURL)
	}
	writeData(response, result)
	return http.StatusOK, true
}
