package httpapi

import (
	"net/http"

	"comicatlas.local/backend/internal/modules/sources/domain"
	httprequest "comicatlas.local/backend/internal/transport/httpapi/request"
)

// OnlineChapterStateView 是在线章节状态投影；read/bookmarked 由时间戳是否存在推导。
type OnlineChapterStateView struct {
	ChapterKey string `json:"chapterKey"`
	Read       bool   `json:"read"`
	Bookmarked bool   `json:"bookmarked"`
}

// OnlineChapterStateList 是作品内章节状态数据体。
type OnlineChapterStateList struct {
	Items []OnlineChapterStateView `json:"items"`
}

func onlineChapterStateViews(items []domain.OnlineChapterState) []OnlineChapterStateView {
	views := make([]OnlineChapterStateView, 0, len(items))
	for _, item := range items {
		views = append(views, OnlineChapterStateView{
			ChapterKey: item.ChapterKey,
			Read:       item.ReadAt != "",
			Bookmarked: item.BookmarkedAt != "",
		})
	}
	return views
}

// serveOnlineChapterStates 处理作品级状态读取与批量已读；路径固定，不进入章节键分支。
func (application *Application) serveOnlineChapterStates(response http.ResponseWriter, request *http.Request, sourceID string, workKey string, resource []string) int {
	if application.OnlineChapterStates == nil {
		return fail(response, http.StatusServiceUnavailable, "UNAVAILABLE", "在线章节状态暂不可用")
	}
	switch {
	case len(resource) == 5 && resource[4] == "states":
		if !onlineMethod(response, request, http.MethodGet) {
			return http.StatusMethodNotAllowed
		}
		items, err := application.OnlineChapterStates.List(request.Context(), sourceID, workKey)
		if err != nil {
			return applicationError(response, err)
		}
		writeData(response, OnlineChapterStateList{Items: onlineChapterStateViews(items)})
		return http.StatusOK
	case len(resource) == 5 && resource[4] == "read":
		if !onlineMethod(response, request, http.MethodPut) {
			return http.StatusMethodNotAllowed
		}
		var body httprequest.OnlineChapterReadBatch
		if !decodeBody(response, request, &body) {
			return http.StatusBadRequest
		}
		items, err := application.OnlineChapterStates.MarkRead(request.Context(), sourceID, workKey, body.ChapterKeys)
		if err != nil {
			return applicationError(response, err)
		}
		writeData(response, OnlineChapterStateList{Items: onlineChapterStateViews(items)})
		return http.StatusOK
	}
	return fail(response, http.StatusNotFound, "NOT_FOUND", "资源不存在")
}

// serveOnlineChapterState 处理单个章节的已读/书签开关。
func (application *Application) serveOnlineChapterState(response http.ResponseWriter, request *http.Request, ref domain.ChapterRef, kind string) int {
	if application.OnlineChapterStates == nil {
		return fail(response, http.StatusServiceUnavailable, "UNAVAILABLE", "在线章节状态暂不可用")
	}
	if !onlineMethod(response, request, http.MethodPut) {
		return http.StatusMethodNotAllowed
	}
	var body httprequest.OnlineChapterStateToggle
	if !decodeBody(response, request, &body) {
		return http.StatusBadRequest
	}
	var (
		state domain.OnlineChapterState
		err   error
	)
	if kind == "bookmark" {
		state, err = application.OnlineChapterStates.SetBookmarked(request.Context(), ref, body.Value)
	} else {
		state, err = application.OnlineChapterStates.SetRead(request.Context(), ref, body.Value)
	}
	if err != nil {
		return applicationError(response, err)
	}
	writeData(response, onlineChapterStateViews([]domain.OnlineChapterState{state})[0])
	return http.StatusOK
}
