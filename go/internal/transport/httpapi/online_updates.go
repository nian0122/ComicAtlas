package httpapi

import (
	"net/http"
)

// OnlineUpdateView 是一条收藏新章节动态；作品与来源信息用于直接打开作品。
type OnlineUpdateView struct {
	SourceID        string `json:"sourceId"`
	SourceName      string `json:"sourceName"`
	SourceAvailable bool   `json:"sourceAvailable"`
	WorkKey         string `json:"workKey"`
	WorkTitle       string `json:"workTitle"`
	Author          string `json:"author"`
	Cover           string `json:"cover"`
	ChapterKey      string `json:"chapterKey"`
	ChapterTitle    string `json:"chapterTitle"`
	FirstSeenAt     string `json:"firstSeenAt"`
	Read            bool   `json:"read"`
}

// OnlineUpdateList 是更新动态的持久分页结果。
type OnlineUpdateList struct {
	Items    []OnlineUpdateView `json:"items"`
	Page     int                `json:"page"`
	PageSize int                `json:"pageSize"`
	Total    int                `json:"total"`
}

// serveOnlineUpdates 返回全部收藏的新章节动态；只读，固定资源先于 {sourceId} 匹配。
func (application *Application) serveOnlineUpdates(response http.ResponseWriter, request *http.Request, resource []string) int {
	if application.OnlineFavorites == nil {
		return fail(response, http.StatusServiceUnavailable, "UNAVAILABLE", "在线收藏暂不可用")
	}
	if len(resource) != 2 {
		return fail(response, http.StatusNotFound, "NOT_FOUND", "资源不存在")
	}
	if request.Method != http.MethodGet {
		response.Header().Set("Allow", http.MethodGet)
		return fail(response, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "请求方法不受支持")
	}
	if !onlyPaginationQuery(request) {
		return fail(response, http.StatusBadRequest, "VALIDATION_ERROR", "查询参数无效")
	}
	page, pageSize, err := pagination(request)
	if err != nil {
		return fail(response, http.StatusBadRequest, "VALIDATION_ERROR", "分页参数无效")
	}
	result, err := application.OnlineFavorites.Updates(request.Context(), page, pageSize)
	if err != nil {
		return applicationError(response, err)
	}
	infos, enabled := application.onlineSourceState()
	views := make([]OnlineUpdateView, 0, len(result.Items))
	for _, item := range result.Items {
		views = append(views, OnlineUpdateView{
			SourceID: item.SourceID, SourceName: infos[item.SourceID].Name, SourceAvailable: enabled[item.SourceID],
			WorkKey: item.WorkKey, WorkTitle: item.WorkTitle, Author: item.Author, Cover: item.Cover,
			ChapterKey: item.ChapterKey, ChapterTitle: item.ChapterTitle, FirstSeenAt: item.FirstSeenAt, Read: item.Read,
		})
	}
	writeData(response, OnlineUpdateList{Items: views, Page: result.Page, PageSize: result.PageSize, Total: result.Total})
	return http.StatusOK
}

// onlyPaginationQuery 只接受 page 与 pageSize 且各出现一次、非空。
func onlyPaginationQuery(request *http.Request) bool {
	for key, values := range request.URL.Query() {
		if (key != "page" && key != "pageSize") || len(values) != 1 || values[0] == "" {
			return false
		}
	}
	return true
}
