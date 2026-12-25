package httpapi

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	ingestiondomain "comicatlas.local/backend/internal/modules/ingestion/domain"
	librarydomain "comicatlas.local/backend/internal/modules/library/domain"
	readingdomain "comicatlas.local/backend/internal/modules/reading/domain"
	sourcesapp "comicatlas.local/backend/internal/modules/sources/application"
	sourcesports "comicatlas.local/backend/internal/modules/sources/application/ports"
	sourcesdomain "comicatlas.local/backend/internal/modules/sources/domain"
	httprequest "comicatlas.local/backend/internal/transport/httpapi/request"
)

var onlineSourceID = regexp.MustCompile(`^[a-z][a-z0-9-]{0,63}$`)

// OnlinePageItem 是章节页面清单的一页；URL 为 ComicAtlas 的同源取图地址。
type OnlinePageItem struct {
	Index  int    `json:"index"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	URL    string `json:"url"`
}

// OnlinePageList 是页面清单响应体；清单不携带上游临时地址。
type OnlinePageList struct {
	Items []OnlinePageItem `json:"items"`
}

// OnlineSourceView 是发现列表条目：来源信息附带搜索分组。
type OnlineSourceView struct {
	sourcesdomain.SourceInfo
	Group string `json:"group"`
}

// serveOnlineSources 提供在线发现接口：列源、搜索、详情、章节、页面与在线进度。
// 阅读端需要的路径由 readingAllowed 放行；来源管理与扩展安装仍只走管理端口。
func (application *Application) serveOnlineSources(response http.ResponseWriter, request *http.Request, resource []string) (int, bool) {
	if len(resource) == 0 || resource[0] != "online-sources" {
		return 0, false
	}
	// 收藏与更新动态是固定资源，必须先于 {sourceId} 分支匹配，避免当作来源 ID。
	if len(resource) >= 2 && resource[1] == "favorites" {
		return application.serveOnlineFavorites(response, request, resource), true
	}
	if len(resource) >= 2 && resource[1] == "updates" {
		return application.serveOnlineUpdates(response, request, resource), true
	}
	if len(resource) >= 2 && resource[1] == "manage" {
		return application.serveOnlineRuleManagement(response, request, resource), true
	}
	if application.Sources == nil {
		return fail(response, http.StatusServiceUnavailable, "UNAVAILABLE", "在线书源暂不可用"), true
	}
	if len(resource) == 1 {
		if !onlineMethod(response, request, http.MethodGet) {
			return http.StatusMethodNotAllowed, true
		}
		metas := map[string]sourcesports.OnlineSourceMeta{}
		if application.SourceRules != nil {
			values, err := application.SourceRules.Metas(request.Context())
			if err != nil {
				return applicationError(response, err), true
			}
			for _, meta := range values {
				metas[meta.SourceID] = meta
			}
		}
		items := application.Sources.Sources()
		views := make([]OnlineSourceView, 0, len(items))
		for _, info := range items {
			meta := metas[info.ID]
			if meta.Hidden {
				continue
			}
			views = append(views, OnlineSourceView{SourceInfo: info, Group: meta.Group})
		}
		writeData(response, views)
		return http.StatusOK, true
	}
	sourceID := resource[1]
	if !onlineSourceID.MatchString(sourceID) {
		return fail(response, http.StatusNotFound, "NOT_FOUND", "书源不存在"), true
	}
	if len(resource) == 3 && resource[2] == "search" {
		return application.searchOnlineSource(response, request, sourceID), true
	}
	if len(resource) == 3 {
		switch resource[2] {
		case "sections":
			if !onlineMethod(response, request, http.MethodGet) {
				return http.StatusMethodNotAllowed, true
			}
			value, err := application.Sources.Sections(request.Context(), sourceID)
			if err != nil {
				return applicationError(response, err), true
			}
			writeData(response, value)
			return http.StatusOK, true
		case "categories":
			if !onlineMethod(response, request, http.MethodGet) {
				return http.StatusMethodNotAllowed, true
			}
			value, err := application.Sources.Categories(request.Context(), sourceID)
			if err != nil {
				return applicationError(response, err), true
			}
			writeData(response, value)
			return http.StatusOK, true
		case "filters":
			if !onlineMethod(response, request, http.MethodGet) {
				return http.StatusMethodNotAllowed, true
			}
			value, err := application.Sources.Filters(request.Context(), sourceID)
			if err != nil {
				return applicationError(response, err), true
			}
			if value == nil {
				value = []sourcesdomain.SourceFilter{}
			}
			writeData(response, value)
			return http.StatusOK, true
		case "preferences":
			return application.serveOnlinePreferences(response, request, sourceID), true
		case "login-cookies":
			return application.serveOnlineLoginCookies(response, request, sourceID), true
		case "image":
			return application.serveOnlineImage(response, request, sourceID), true
		case "browse":
			if !onlineMethod(response, request, http.MethodGet) {
				return http.StatusMethodNotAllowed, true
			}
			page, pageSize, err := pagination(request)
			if err != nil {
				return fail(response, http.StatusBadRequest, "VALIDATION_ERROR", "分页参数无效"), true
			}
			query := sourcesdomain.BrowseQuery{
				SectionID: request.URL.Query().Get("section"), CategoryID: request.URL.Query().Get("category"),
				Page: page, PageSize: pageSize,
			}
			value, err := application.Sources.Browse(request.Context(), sourceID, query)
			if err != nil {
				return applicationError(response, err), true
			}
			writeData(response, value)
			return http.StatusOK, true
		}
	}
	if len(resource) < 4 || resource[2] != "works" {
		return 0, false
	}
	workKey, ok := onlineKey(resource[3])
	if !ok {
		return fail(response, http.StatusBadRequest, "VALIDATION_ERROR", "作品引用无效"), true
	}
	ref := sourcesdomain.ChapterRef{SourceID: sourceID, WorkKey: workKey}
	switch {
	case len(resource) == 4:
		if !onlineMethod(response, request, http.MethodGet) {
			return http.StatusMethodNotAllowed, true
		}
		detail, err := application.Sources.Detail(request.Context(), sourcesdomain.WorkRef{SourceID: sourceID, WorkKey: workKey})
		if err != nil {
			return applicationError(response, err), true
		}
		writeData(response, detail)
		return http.StatusOK, true
	case len(resource) == 5 && resource[4] == "chapters":
		if !onlineMethod(response, request, http.MethodGet) {
			return http.StatusMethodNotAllowed, true
		}
		chapters, err := application.Sources.Chapters(request.Context(), sourcesdomain.WorkRef{SourceID: sourceID, WorkKey: workKey})
		if err != nil {
			return applicationError(response, err), true
		}
		writeData(response, chapters)
		return http.StatusOK, true
	case len(resource) == 5 && (resource[4] == "states" || resource[4] == "read"):
		return application.serveOnlineChapterStates(response, request, sourceID, workKey, resource), true
	case len(resource) == 5 && resource[4] == "imports":
		if application.OnlineImports == nil {
			return fail(response, http.StatusServiceUnavailable, "UNAVAILABLE", "在线书源暂不可用"), true
		}
		if !onlineMethod(response, request, http.MethodGet) {
			return http.StatusMethodNotAllowed, true
		}
		items, err := application.OnlineImports.ImportedChapters(request.Context(), sourceID, workKey)
		if err != nil {
			return applicationError(response, err), true
		}
		views := make([]OnlineChapterImportView, 0, len(items))
		for chapterKey, chapterID := range items {
			views = append(views, OnlineChapterImportView{ChapterKey: chapterKey, ChapterID: chapterID})
		}
		sort.Slice(views, func(left, right int) bool { return views[left].ChapterKey < views[right].ChapterKey })
		writeData(response, OnlineChapterImports{Items: views})
		return http.StatusOK, true
	case len(resource) == 5 && resource[4] == "binding":
		if !onlineMethod(response, request, http.MethodGet) {
			return http.StatusMethodNotAllowed, true
		}
		return application.serveOnlineBinding(response, request, sourceID, workKey), true
	case len(resource) >= 6 && resource[4] == "chapters":
		return application.serveOnlineChapter(response, request, ref, resource[5:]), true
	}
	return 0, false
}

// serveOnlineImage 按来源请求头代理单张来源图片；在线封面走同源地址，避免上游 Referer 防盗链。
func (application *Application) serveOnlineImage(response http.ResponseWriter, request *http.Request, sourceID string) int {
	if !onlineMethod(response, request, http.MethodGet) {
		return http.StatusMethodNotAllowed
	}
	target, ok := onlineImageQuery(request.URL.RawQuery)
	if !ok {
		return fail(response, http.StatusBadRequest, "VALIDATION_ERROR", "图片地址无效")
	}
	if application.OnlineCovers != nil {
		image, err := application.OnlineCovers.Open(request.Context(), sourceID, target)
		if err != nil {
			return applicationError(response, err)
		}
		defer image.Close()
		cacheStatus := "miss"
		if image.CacheHit {
			cacheStatus = "hit"
		}
		response.Header().Set("Content-Type", image.ContentType)
		response.Header().Set("Cache-Control", "public, max-age=86400")
		response.Header().Set("ETag", image.ETag)
		response.Header().Set("X-Image-Cache", cacheStatus)
		response.Header().Set("X-Content-Type-Options", "nosniff")
		tracked := &statusWriter{ResponseWriter: response, status: http.StatusOK, writeIdleTimeout: 30 * time.Second}
		http.ServeContent(tracked, request, "cover", image.ModTime, image.File)
		return tracked.status
	}
	stream, err := application.Sources.OpenImage(request.Context(), sourceID, target)
	if err != nil {
		return applicationError(response, err)
	}
	defer stream.Content.Close()
	contentType := strings.TrimSpace(strings.Split(stream.ContentType, ";")[0])
	if !strings.HasPrefix(contentType, "image/") {
		contentType = "application/octet-stream"
	}
	response.Header().Set("Content-Type", contentType)
	response.Header().Set("Cache-Control", "public, max-age=86400")
	response.Header().Set("X-Content-Type-Options", "nosniff")
	response.WriteHeader(http.StatusOK)
	_, _ = io.Copy(response, stream.Content)
	return http.StatusOK
}

// serveOnlineBinding 返回来源作品绑定的本地作品；未绑定时 data 为 null。
func (application *Application) serveOnlineBinding(response http.ResponseWriter, request *http.Request, sourceID, workKey string) int {
	if application.OnlineImports == nil || application.Library == nil {
		return fail(response, http.StatusServiceUnavailable, "UNAVAILABLE", "在线书源暂不可用")
	}
	comicID, found, err := application.OnlineImports.WorkComic(request.Context(), sourceID, workKey)
	if err != nil {
		return applicationError(response, err)
	}
	if !found {
		writeData(response, nil)
		return http.StatusOK
	}
	snapshot, err := application.Library.Snapshot(request.Context(), comicID)
	if err != nil {
		return applicationError(response, err)
	}
	writeData(response, ingestiondomain.OnlineWorkBinding{ComicID: comicID, Title: snapshot.Detail.Title})
	return http.StatusOK
}

func (application *Application) serveOnlineChapter(response http.ResponseWriter, request *http.Request, ref sourcesdomain.ChapterRef, resource []string) int {
	chapterKey, ok := onlineKey(resource[0])
	if !ok {
		return fail(response, http.StatusBadRequest, "VALIDATION_ERROR", "章节引用无效")
	}
	ref.ChapterKey = chapterKey
	if len(resource) == 2 && (resource[1] == "read" || resource[1] == "bookmark") {
		return application.serveOnlineChapterState(response, request, ref, resource[1])
	}
	if len(resource) == 2 && resource[1] == "pages" {
		if !onlineMethod(response, request, http.MethodGet) {
			return http.StatusMethodNotAllowed
		}
		local, found, err := application.downloadedChapter(request.Context(), ref)
		if err != nil {
			return applicationError(response, err)
		}
		if found {
			items := make([]OnlinePageItem, 0, len(local.Items))
			for index, media := range local.Items {
				width, height := 0, 0
				if media.Width != nil {
					width = *media.Width
				}
				if media.Height != nil {
					height = *media.Height
				}
				items = append(items, OnlinePageItem{Index: index, Width: width, Height: height, URL: media.ContentURL})
			}
			writeData(response, OnlinePageList{Items: items})
			return http.StatusOK
		}
		pages, err := application.Sources.Pages(request.Context(), ref)
		if err != nil {
			return applicationError(response, err)
		}
		items := make([]OnlinePageItem, 0, len(pages))
		for _, page := range pages {
			items = append(items, OnlinePageItem{
				Index:  page.Index,
				Width:  page.Width,
				Height: page.Height,
				URL:    onlinePageURL(ref, page.Index),
			})
		}
		writeData(response, OnlinePageList{Items: items})
		return http.StatusOK
	}
	if len(resource) == 3 && resource[1] == "pages" {
		if !onlineMethod(response, request, http.MethodGet) {
			return http.StatusMethodNotAllowed
		}
		index, err := strconv.Atoi(resource[2])
		if err != nil || index < 0 {
			return fail(response, http.StatusBadRequest, "VALIDATION_ERROR", "页序号无效")
		}
		local, found, err := application.downloadedChapter(request.Context(), ref)
		if err != nil {
			return applicationError(response, err)
		}
		if found {
			if index >= len(local.Items) {
				return fail(response, http.StatusBadRequest, "VALIDATION_ERROR", "页序号无效")
			}
			return application.serveMediaContent(response, request, local.Items[index].ID, "")
		}
		if application.OnlinePages != nil {
			page, err := application.OnlinePages.Open(request.Context(), ref, index)
			if err != nil {
				return applicationError(response, err)
			}
			defer page.Close()
			cacheStatus := "miss"
			if page.CacheHit {
				cacheStatus = "hit"
			}
			response.Header().Set("Content-Type", page.ContentType)
			response.Header().Set("Cache-Control", "public, max-age=86400")
			response.Header().Set("ETag", page.ETag)
			response.Header().Set("X-Image-Cache", cacheStatus)
			response.Header().Set("X-Content-Type-Options", "nosniff")
			tracked := &statusWriter{ResponseWriter: response, status: http.StatusOK, writeIdleTimeout: 30 * time.Second}
			http.ServeContent(tracked, request, "page-"+strconv.Itoa(index), page.ModTime, page.File)
			return tracked.status
		}
		stream, err := application.Sources.OpenPage(request.Context(), ref, index)
		if err != nil {
			return applicationError(response, err)
		}
		defer stream.Content.Close()
		contentType := strings.TrimSpace(stream.ContentType)
		if !strings.HasPrefix(contentType, "image/") {
			contentType = "application/octet-stream"
		}
		response.Header().Set("Content-Type", contentType)
		response.Header().Set("Cache-Control", "public, max-age=86400")
		response.Header().Set("X-Content-Type-Options", "nosniff")
		response.WriteHeader(http.StatusOK)
		_, _ = io.Copy(response, stream.Content)
		return http.StatusOK
	}
	if len(resource) == 2 && resource[1] == "download" {
		return application.serveOnlineDownload(response, request, ref)
	}
	if len(resource) == 2 && resource[1] == "progress" {
		if !onlineMethod(response, request, http.MethodGet, http.MethodPut) {
			return http.StatusMethodNotAllowed
		}
		return application.serveOnlineProgress(response, request, ref)
	}
	return fail(response, http.StatusNotFound, "NOT_FOUND", "资源不存在")
}

// serveOnlineProgress 读写在线的来源章节进度；未读时 data 为 null。
func (application *Application) serveOnlineProgress(response http.ResponseWriter, request *http.Request, ref sourcesdomain.ChapterRef) int {
	if application.Reading == nil {
		return fail(response, http.StatusServiceUnavailable, "UNAVAILABLE", "阅读进度暂不可用")
	}
	if request.Method == http.MethodGet {
		progress, err := application.Reading.OnlineProgress(request.Context(), ref.SourceID, ref.WorkKey, ref.ChapterKey)
		if err != nil {
			return applicationError(response, err)
		}
		writeData(response, progress)
		return http.StatusOK
	}
	var body httprequest.OnlineProgress
	if !decodeBody(response, request, &body) {
		return http.StatusBadRequest
	}
	progress, err := application.Reading.SaveOnlineProgress(request.Context(), ref.SourceID, ref.WorkKey, ref.ChapterKey, body.PageNumber,
		readingdomain.OnlineProgressSnapshot{Title: body.Title, Cover: body.Cover, ChapterTitle: body.ChapterTitle})
	if err != nil {
		return applicationError(response, err)
	}
	writeData(response, progress)
	return http.StatusOK
}

func (application *Application) searchOnlineSource(response http.ResponseWriter, request *http.Request, sourceID string) int {
	if !onlineMethod(response, request, http.MethodPost) {
		return http.StatusMethodNotAllowed
	}
	var body httprequest.OnlineSearch
	if !decodeBody(response, request, &body) {
		return http.StatusBadRequest
	}
	keyword := strings.TrimSpace(body.Keyword)
	if utf8.RuneCountInString(keyword) > 200 {
		return fail(response, http.StatusBadRequest, "VALIDATION_ERROR", "搜索关键词不能超过 200 字")
	}
	if keyword == "" && len(body.Filters) == 0 {
		return fail(response, http.StatusBadRequest, "VALIDATION_ERROR", "搜索关键词不能为空；使用筛选时至少应用一项筛选")
	}
	page, pageSize := body.Page, body.PageSize
	if page == 0 {
		page = 1
	}
	if pageSize == 0 {
		pageSize = 20
	}
	if page < 1 || page > 1000000 || pageSize < 1 || pageSize > 100 {
		return fail(response, http.StatusBadRequest, "VALIDATION_ERROR", "分页参数无效")
	}
	result, err := application.Sources.Search(request.Context(), sourceID, sourcesdomain.SearchQuery{Keyword: keyword, Page: page, PageSize: pageSize, Filters: body.Filters})
	if err != nil {
		return applicationError(response, err)
	}
	writeData(response, result)
	return http.StatusOK
}

func onlineMethod(response http.ResponseWriter, request *http.Request, allowed ...string) bool {
	for _, method := range allowed {
		if request.Method == method {
			return true
		}
	}
	response.Header().Set("Allow", strings.Join(allowed, ", "))
	fail(response, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "请求方法不受支持")
	return false
}

// onlineKey 校验作品键与章节键：不透明标识，只限制长度与控制字符。
func onlineKey(value string) (string, bool) {
	value = strings.TrimSpace(value)
	if value == "" || value == "." || value == ".." || utf8.RuneCountInString(value) > 200 {
		return "", false
	}
	for _, current := range value {
		if current < 0x20 || current == 0x7f || current == '/' || current == '\\' {
			return "", false
		}
	}
	return value, true
}

func onlinePageURL(ref sourcesdomain.ChapterRef, index int) string {
	return "/api/v1/online-sources/" + ref.SourceID + "/works/" + url.PathEscape(ref.WorkKey) +
		"/chapters/" + url.PathEscape(ref.ChapterKey) + "/pages/" + strconv.Itoa(index)
}

// downloadedChapter 在章节已下载时返回本地章节；未下载或未装配本地阅读服务时 found 为 false。
func (application *Application) downloadedChapter(ctx context.Context, ref sourcesdomain.ChapterRef) (librarydomain.Reader, bool, error) {
	if application.OnlineReading == nil {
		return librarydomain.Reader{}, false, nil
	}
	return application.OnlineReading.LocalChapter(ctx, ingestiondomain.OnlineChapterRef{SourceID: ref.SourceID, WorkKey: ref.WorkKey, ChapterKey: ref.ChapterKey})
}

// OnlineImportStatus 是在线章节入库状态；未入库时 chapterId 为 null。
type OnlineImportStatus struct {
	ChapterID *string `json:"chapterId"`
}

// OnlineChapterImportView 是整部章节状态中的一项：来源章节键映射到本地章节。
type OnlineChapterImportView struct {
	ChapterKey string `json:"chapterKey"`
	ChapterID  string `json:"chapterId"`
}

// OnlineChapterImports 是整部章节状态数据体；无映射时 items 为空数组。
type OnlineChapterImports struct {
	Items []OnlineChapterImportView `json:"items"`
}

func (application *Application) serveOnlineDownload(response http.ResponseWriter, request *http.Request, ref sourcesdomain.ChapterRef) int {
	if application.OnlineImports == nil || application.OnlineDownloads == nil {
		return fail(response, http.StatusServiceUnavailable, "UNAVAILABLE", "在线下载暂不可用")
	}
	if !onlineMethod(response, request, http.MethodGet, http.MethodPost) {
		return http.StatusMethodNotAllowed
	}
	onlineRef := ingestiondomain.OnlineChapterRef{SourceID: ref.SourceID, WorkKey: ref.WorkKey, ChapterKey: ref.ChapterKey}
	if request.Method == http.MethodGet {
		chapterID, found, err := application.OnlineImports.ImportedChapter(request.Context(), onlineRef)
		if err != nil {
			return applicationError(response, err)
		}
		var value *string
		if found {
			value = &chapterID
		}
		writeData(response, OnlineImportStatus{ChapterID: value})
		return http.StatusOK
	}
	targetComicID := ""
	if request.ContentLength != 0 {
		var body httprequest.OnlineDownload
		if !decodeBody(response, request, &body) {
			return http.StatusBadRequest
		}
		if body.TargetComicID != "" {
			value, valid := onlineKey(body.TargetComicID)
			if !valid {
				return fail(response, http.StatusBadRequest, "VALIDATION_ERROR", "目标作品引用无效")
			}
			targetComicID = value
		}
	}
	result, err := application.OnlineDownloads.Submit(request.Context(), onlineRef, request.Header.Get("Idempotency-Key"), targetComicID)
	if err != nil {
		return applicationError(response, err)
	}
	if result.ChapterID != "" {
		writeData(response, result)
		return http.StatusOK
	}
	response.Header().Set("Location", "/api/v1/tasks/"+result.TaskID)
	writeJSON(response, http.StatusAccepted, struct {
		Data ingestiondomain.OnlineSaveResult `json:"data"`
	}{result})
	return http.StatusAccepted
}

// OnlineRuleView 是管理端规则条目：来源信息加规则版本与更新时间；扩展来源附带包信息与内容分级。
type OnlineRuleView struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Kind           string `json:"kind"`
	Version        string `json:"version"`
	Enabled        bool   `json:"enabled"`
	Group          string `json:"group"`
	SortOrder      int    `json:"sortOrder"`
	Hidden         bool   `json:"hidden"`
	UpdatedAt      string `json:"updatedAt"`
	Language       string `json:"language,omitempty"`
	PackageName    string `json:"packageName,omitempty"`
	ExtensionName  string `json:"extensionName,omitempty"`
	ContentWarning string `json:"contentWarning,omitempty"`
	VersionCode    int64  `json:"versionCode,omitempty"`
	HasUpdate      bool   `json:"hasUpdate"`
}

func (application *Application) serveOnlineRuleManagement(response http.ResponseWriter, request *http.Request, resource []string) int {
	if len(resource) >= 3 && resource[2] == "extensions" {
		return application.serveOnlineExtensions(response, request, resource[2:])
	}
	if application.SourceRules == nil {
		return fail(response, http.StatusServiceUnavailable, "UNAVAILABLE", "书源管理暂不可用")
	}
	if len(resource) == 2 {
		switch request.Method {
		case http.MethodGet:
			stored, metas, err := application.SourceRules.Export(request.Context())
			if err != nil {
				return applicationError(response, err)
			}
			metaByID := map[string]httprequest.SourceMeta{}
			for _, meta := range metas {
				metaByID[meta.SourceID] = httprequest.SourceMeta{ID: meta.SourceID, Group: meta.Group, SortOrder: meta.SortOrder, Hidden: meta.Hidden, UpdatedAt: meta.UpdatedAt}
			}
			infos := map[string]sourcesdomain.SourceInfo{}
			for _, info := range application.Sources.AllSources() {
				infos[info.ID] = info
			}
			storedIDs := make(map[string]bool, len(stored))
			for _, rule := range stored {
				storedIDs[rule.SourceID] = true
			}
			extensions := application.mihonExtensionIndex(request.Context())
			item := func(id, name, version, language string, enabled bool, updatedAt string) OnlineRuleView {
				meta := metaByID[id]
				view := OnlineRuleView{ID: id, Name: name, Version: version, Language: language, Enabled: enabled, Group: meta.Group, SortOrder: meta.SortOrder, Hidden: meta.Hidden, UpdatedAt: updatedAt}
				switch {
				case sourcesdomain.IsExtensionID(id):
					view.Kind = "extension"
				case storedIDs[id]:
					view.Kind = "rule"
				default:
					view.Kind = "builtin"
				}
				if extension, ok := extensions[id]; ok {
					view.PackageName, view.ExtensionName = extension.PackageName, extension.Name
					view.VersionCode, view.HasUpdate = extension.VersionCode, extension.HasUpdate
					view.ContentWarning = extension.ContentWarning
				}
				return view
			}
			items := make([]OnlineRuleView, 0, len(stored))
			for _, rule := range stored {
				info := infos[rule.SourceID]
				items = append(items, item(rule.SourceID, info.Name, rule.Version, info.Language, rule.Enabled, rule.UpdatedAt))
			}
			seen := map[string]bool{}
			for _, item := range items {
				seen[item.ID] = true
			}
			for _, info := range application.Sources.AllSources() {
				if !seen[info.ID] {
					items = append(items, item(info.ID, info.Name, info.Version, info.Language, info.Enabled, ""))
				}
			}
			sort.SliceStable(items, func(left, right int) bool {
				if items[left].Group != items[right].Group {
					return items[left].Group < items[right].Group
				}
				if items[left].SortOrder != items[right].SortOrder {
					return items[left].SortOrder < items[right].SortOrder
				}
				return items[left].ID < items[right].ID
			})
			writeData(response, items)
			return http.StatusOK
		case http.MethodPost:
			var body httprequest.OnlineRule
			if !decodeBodyLimit(response, request, &body, 256<<10) {
				return http.StatusBadRequest
			}
			info, err := application.SourceRules.Reload(request.Context(), []byte(body.Rule))
			if err != nil {
				return applicationError(response, err)
			}
			writeData(response, info)
			return http.StatusOK
		}
		response.Header().Set("Allow", http.MethodGet+", "+http.MethodPost)
		return fail(response, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "请求方法不受支持")
	}
	if len(resource) == 3 && resource[2] == "import" {
		if request.Method != http.MethodPost {
			response.Header().Set("Allow", http.MethodPost)
			return fail(response, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "请求方法不受支持")
		}
		var body httprequest.OnlineRuleBatch
		if !decodeBodyLimit(response, request, &body, 32<<20) {
			return http.StatusBadRequest
		}
		drafts := make([]sourcesapp.RuleDraft, 0, len(body.Rules))
		for _, rule := range body.Rules {
			drafts = append(drafts, sourcesapp.RuleDraft{ID: rule.ID, Version: rule.Version, Payload: []byte(rule.Payload), Enabled: rule.Enabled})
		}
		metas := make([]sourcesports.OnlineSourceMeta, 0, len(body.Meta))
		for _, m := range body.Meta {
			metas = append(metas, sourcesports.OnlineSourceMeta{SourceID: m.ID, Group: m.Group, SortOrder: m.SortOrder, Hidden: m.Hidden})
		}
		infos, err := application.SourceRules.Import(request.Context(), drafts, metas)
		if err != nil {
			return applicationError(response, err)
		}
		writeData(response, infos)
		return http.StatusOK
	}
	if len(resource) == 3 && resource[2] == "export" {
		if request.Method != http.MethodGet {
			response.Header().Set("Allow", http.MethodGet)
			return fail(response, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "请求方法不受支持")
		}
		stored, metas, err := application.SourceRules.Export(request.Context())
		if err != nil {
			return applicationError(response, err)
		}
		writeData(response, onlineRuleExport(stored, metas))
		return http.StatusOK
	}
	// 分组是批量动作，固定资源名必须先于 {sourceId} 分支匹配。
	if len(resource) == 3 && resource[2] == "group" {
		if request.Method != http.MethodPatch {
			response.Header().Set("Allow", http.MethodPatch)
			return fail(response, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "请求方法不受支持")
		}
		var body httprequest.OnlineRuleGroup
		if !decodeBodyLimit(response, request, &body, 64<<10) {
			return http.StatusBadRequest
		}
		if err := application.SourceRules.AssignGroup(request.Context(), body.SourceIDs, body.Group); err != nil {
			return applicationError(response, err)
		}
		response.WriteHeader(http.StatusNoContent)
		return http.StatusNoContent
	}
	if len(resource) == 4 && resource[3] == "meta" {
		sourceID := resource[2]
		if !onlineSourceID.MatchString(sourceID) {
			return fail(response, http.StatusNotFound, "NOT_FOUND", "书源不存在")
		}
		if request.Method != http.MethodPatch {
			response.Header().Set("Allow", http.MethodPatch)
			return fail(response, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "请求方法不受支持")
		}
		var body httprequest.OnlineRuleMeta
		if !decodeBody(response, request, &body) {
			return http.StatusBadRequest
		}
		meta, err := currentSourceMeta(request.Context(), application.SourceRules, sourceID)
		if err != nil {
			return applicationError(response, err)
		}
		if body.SortOrder != nil {
			meta.SortOrder = *body.SortOrder
		}
		if body.Hidden != nil {
			meta.Hidden = *body.Hidden
		}
		if err = application.SourceRules.SetMeta(request.Context(), meta); err != nil {
			return applicationError(response, err)
		}
		response.WriteHeader(http.StatusNoContent)
		return http.StatusNoContent
	}
	if len(resource) == 3 {
		sourceID := resource[2]
		if !onlineSourceID.MatchString(sourceID) {
			return fail(response, http.StatusNotFound, "NOT_FOUND", "书源不存在")
		}
		switch request.Method {
		case http.MethodGet:
			rule, err := application.SourceRules.Rule(request.Context(), sourceID)
			if err != nil {
				return applicationError(response, err)
			}
			writeData(response, OnlineRuleExportItem{
				ID: rule.SourceID, Version: rule.Version, Payload: string(rule.Payload), Enabled: rule.Enabled,
			})
			return http.StatusOK
		case http.MethodDelete:
			if err := application.SourceRules.Delete(request.Context(), sourceID); err != nil {
				return applicationError(response, err)
			}
			response.WriteHeader(http.StatusNoContent)
			return http.StatusNoContent
		case http.MethodPatch:
			var body httprequest.OnlineRuleToggle
			if !decodeBody(response, request, &body) {
				return http.StatusBadRequest
			}
			// 扩展来源的状态由扩展记录管理，规则来源仍走规则存储。
			if sourcesdomain.IsExtensionID(sourceID) && application.Extensions != nil {
				if err := application.Extensions.SetSourceEnabled(request.Context(), sourceID, body.Enabled); err != nil {
					return applicationError(response, err)
				}
				response.WriteHeader(http.StatusNoContent)
				return http.StatusNoContent
			}
			if err := application.SourceRules.SetEnabled(request.Context(), sourceID, body.Enabled); err != nil {
				return applicationError(response, err)
			}
			response.WriteHeader(http.StatusNoContent)
			return http.StatusNoContent
		}
		response.Header().Set("Allow", "GET, PATCH, DELETE")
		return fail(response, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "请求方法不受支持")
	}
	return fail(response, http.StatusNotFound, "NOT_FOUND", "资源不存在")
}

// OnlineRuleExportItem 是导出规则的原文与版本。
type OnlineRuleExportItem struct {
	ID      string `json:"id"`
	Version string `json:"version"`
	Payload string `json:"payload"`
	Enabled bool   `json:"enabled"`
}

// OnlineRuleExport 是规则与元数据的导出结果。
type OnlineRuleExport struct {
	Rules []OnlineRuleExportItem   `json:"rules"`
	Meta  []httprequest.SourceMeta `json:"meta"`
}

func onlineRuleExport(stored []sourcesports.StoredRule, metas []sourcesports.OnlineSourceMeta) OnlineRuleExport {
	result := OnlineRuleExport{Rules: make([]OnlineRuleExportItem, 0, len(stored)), Meta: make([]httprequest.SourceMeta, 0, len(metas))}
	for _, rule := range stored {
		result.Rules = append(result.Rules, OnlineRuleExportItem{ID: rule.SourceID, Version: rule.Version, Payload: string(rule.Payload), Enabled: rule.Enabled})
	}
	for _, meta := range metas {
		result.Meta = append(result.Meta, httprequest.SourceMeta{ID: meta.SourceID, Group: meta.Group, SortOrder: meta.SortOrder, Hidden: meta.Hidden, UpdatedAt: meta.UpdatedAt})
	}
	return result
}

func currentSourceMeta(ctx context.Context, rules *sourcesapp.Rules, sourceID string) (sourcesports.OnlineSourceMeta, error) {
	_, metas, err := rules.Export(ctx)
	if err != nil {
		return sourcesports.OnlineSourceMeta{}, err
	}
	for _, meta := range metas {
		if meta.SourceID == sourceID {
			return meta, nil
		}
	}
	return sourcesports.OnlineSourceMeta{SourceID: sourceID}, nil
}
