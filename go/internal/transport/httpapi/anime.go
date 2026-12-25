package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	animeapp "comicatlas.local/backend/internal/modules/anime/application"
	animedomain "comicatlas.local/backend/internal/modules/anime/domain"
	jobsdomain "comicatlas.local/backend/internal/modules/jobs/domain"
)

// AnimeService 是动漫管理、来源与媒体发现接口依赖的应用服务契约。
type AnimeService interface {
	Status(ctx context.Context) (animedomain.ManageStatus, error)
	FetchCatalog(ctx context.Context) (animedomain.Catalog, error)
	AddRepository(ctx context.Context, rawURL string) (animedomain.Repository, error)
	RemoveRepository(ctx context.Context, id string) error
	SubmitInstall(ctx context.Context, pluginID string) (string, error)
	RemovePlugin(ctx context.Context, pluginID string) error
	Sources(ctx context.Context) ([]animedomain.SourceItem, error)
	ManageSources(ctx context.Context) ([]animedomain.SourceItem, error)
	PatchSourceSettings(ctx context.Context, sourceID string, patch animedomain.SourceSettingsPatch) (animedomain.SourceItem, error)
	SetSourceGroups(ctx context.Context, sourceIDs []string, group string) error
	FavoriteList(ctx context.Context) ([]animedomain.FavoriteView, error)
	FavoritePut(ctx context.Context, sourceID, rawURL string) (animedomain.FavoriteView, error)
	FavoriteRemove(ctx context.Context, sourceID, workKey string) error
	FavoriteSeen(ctx context.Context, sourceID, workKey string) error
	Updates(ctx context.Context, page, pageSize int) (animedomain.UpdatesPage, error)
	QueryProgress(ctx context.Context, sourceID, rawURL string) ([]animedomain.ProgressItem, error)
	SaveProgress(ctx context.Context, input animedomain.ProgressInput) (animedomain.ProgressItem, error)
	Home(ctx context.Context, sourceID string, section, page int) (animedomain.HomeResult, error)
	Search(ctx context.Context, sourceID, keyword string, page int) (animedomain.SearchResult, error)
	MediaDetail(ctx context.Context, sourceID, url string) (animedomain.MediaDetail, error)
	Streams(ctx context.Context, sourceID, episodeData string, isMovie bool) ([]animedomain.StreamCandidate, error)
	Playback(ctx context.Context, candidateID string) (animedomain.Playback, error)
	ServePlayback(response http.ResponseWriter, request *http.Request, token string, subtitleIndex int) int
	ImageURL(raw string) string
	ServeImage(response http.ResponseWriter, request *http.Request, token string) int
}

// animeRepositoryRequest 是添加动漫仓库的请求体。
type animeRepositoryRequest struct {
	URL string `json:"url"`
}

// AnimeMediaDetailRequest 是读取动漫作品详情的请求体。
type AnimeMediaDetailRequest struct {
	SourceID string `json:"sourceId"`
	URL      string `json:"url"`
}

// animeInstallResult 是动漫插件安装受理结果。
type animeInstallResult struct {
	TaskID string `json:"taskId"`
}

// AnimeSourcePatchRequest 是来源单项 PATCH；缺省字段不修改，显式 null 与类型错误由自定义解码拒绝。
type AnimeSourcePatchRequest struct {
	Enabled   animeOptionalBool `json:"enabled"`
	Hidden    animeOptionalBool `json:"hidden"`
	SortOrder animeOptionalInt  `json:"sortOrder"`
}

type animeOptionalBool struct {
	Set   bool
	Value bool
}

func (value *animeOptionalBool) UnmarshalJSON(data []byte) error {
	if strings.TrimSpace(string(data)) == "null" {
		return errors.New("字段不能为 null")
	}
	var parsed bool
	if err := json.Unmarshal(data, &parsed); err != nil {
		return err
	}
	value.Set, value.Value = true, parsed
	return nil
}

type animeOptionalInt struct {
	Set   bool
	Value int
}

func (value *animeOptionalInt) UnmarshalJSON(data []byte) error {
	if strings.TrimSpace(string(data)) == "null" {
		return errors.New("字段不能为 null")
	}
	var parsed int
	if err := json.Unmarshal(data, &parsed); err != nil {
		return err
	}
	value.Set, value.Value = true, parsed
	return nil
}

// AnimeSourceGroupRequest 是来源批量分组请求。
type AnimeSourceGroupRequest struct {
	SourceIDs []string `json:"sourceIds"`
	Group     *string  `json:"group"`
}

// AnimeSourceList 是来源列表响应。
type AnimeSourceList struct {
	Items []animedomain.SourceItem `json:"items"`
}

// AnimeHomeView 是来源首页响应。
type AnimeHomeView struct {
	Tabs    []animedomain.HomeTab      `json:"tabs"`
	Items   []animedomain.MediaSummary `json:"items"`
	Page    int                        `json:"page"`
	HasNext bool                       `json:"hasNext"`
}

// animeSearchView 是来源搜索单页结果。
type animeSearchView struct {
	Items    []animedomain.MediaSummary `json:"items"`
	Page     int                        `json:"page"`
	PageSize int                        `json:"pageSize"`
	HasNext  bool                       `json:"hasNext"`
}

// animeCatalogView 是合并目录响应；不输出插件包下载地址与内部描述字段。
type animeCatalogView struct {
	Repositories []animedomain.CatalogRepository `json:"repositories"`
	Plugins      []animeCatalogPluginView        `json:"plugins"`
}

type animeCatalogPluginView struct {
	ID           string   `json:"id"`
	RepositoryID string   `json:"repositoryId"`
	Name         string   `json:"name"`
	Version      string   `json:"version"`
	Language     string   `json:"language"`
	Types        []string `json:"types"`
	IconURL      string   `json:"iconUrl"`
	FileHash     string   `json:"fileHash,omitempty"`
	Installed    bool     `json:"installed"`
	HasUpdate    bool     `json:"hasUpdate"`
}

// AnimeRequestWriteBudget 是管理端动漫请求的写预算，覆盖宿主启动/调用、线路解析与候选探活；仅动漫路由延长，不修改全局服务器超时。
const AnimeRequestWriteBudget = 3 * time.Minute

// serveAnime 分发动漫管理、来源与媒体发现接口；播放候选/会话由 Task 6 在此注册。
func (application *Application) serveAnime(response http.ResponseWriter, request *http.Request, resource []string) (int, bool) {
	if len(resource) == 0 || resource[0] != "anime" {
		return 0, false
	}
	extendAnimeWriteDeadline(response)
	if application.Anime == nil {
		return fail(response, http.StatusServiceUnavailable, "UNAVAILABLE", "动漫服务暂不可用"), true
	}
	if status, handled := application.serveAnimePlayback(response, request, resource); handled {
		return status, true
	}
	if status, handled := application.serveAnimeImage(response, request, resource); handled {
		return status, true
	}
	if status, handled := application.serveAnimeFavorites(response, request, resource); handled {
		return status, true
	}
	if status, handled := application.serveAnimeUpdates(response, request, resource); handled {
		return status, true
	}
	if status, handled := application.serveAnimeProgress(response, request, resource); handled {
		return status, true
	}
	if len(resource) == 2 && resource[1] == "sources" {
		if !onlineMethod(response, request, http.MethodGet) {
			return http.StatusMethodNotAllowed, true
		}
		items, err := application.Anime.Sources(request.Context())
		if err != nil {
			return animeError(response, err), true
		}
		if items == nil {
			items = []animedomain.SourceItem{}
		}
		for index := range items {
			items[index].IconURL = application.animeImageURL(items[index].IconURL)
		}
		writeData(response, AnimeSourceList{Items: items})
		return http.StatusOK, true
	}
	if len(resource) >= 3 && resource[1] == "manage" {
		switch {
		case len(resource) == 3 && resource[2] == "status":
			if !onlineMethod(response, request, http.MethodGet) {
				return http.StatusMethodNotAllowed, true
			}
			status, err := application.Anime.Status(request.Context())
			if err != nil {
				return animeError(response, err), true
			}
			if status.Repositories == nil {
				status.Repositories = []animedomain.Repository{}
			}
			if status.Plugins == nil {
				status.Plugins = []animedomain.ManagePlugin{}
			}
			for index := range status.Plugins {
				if status.Plugins[index].Sources == nil {
					status.Plugins[index].Sources = []animedomain.SourceItem{}
				}
			}
			for index := range status.Repositories {
				status.Repositories[index].IconURL = application.animeImageURL(status.Repositories[index].IconURL)
			}
			for index := range status.Plugins {
				status.Plugins[index].IconURL = application.animeImageURL(status.Plugins[index].IconURL)
				for sourceIndex := range status.Plugins[index].Sources {
					status.Plugins[index].Sources[sourceIndex].IconURL = application.animeImageURL(status.Plugins[index].Sources[sourceIndex].IconURL)
				}
			}
			writeData(response, status)
			return http.StatusOK, true
		case len(resource) == 3 && resource[2] == "catalog":
			if !onlineMethod(response, request, http.MethodGet) {
				return http.StatusMethodNotAllowed, true
			}
			catalog, err := application.Anime.FetchCatalog(request.Context())
			if err != nil {
				return animeError(response, err), true
			}
			view := animeCatalogView{
				Repositories: catalog.Repositories, Plugins: make([]animeCatalogPluginView, 0, len(catalog.Plugins)),
			}
			if view.Repositories == nil {
				view.Repositories = []animedomain.CatalogRepository{}
			}
			for index := range view.Repositories {
				view.Repositories[index].IconURL = application.animeImageURL(view.Repositories[index].IconURL)
			}
			for _, plugin := range catalog.Plugins {
				types := plugin.Types
				if types == nil {
					types = []string{}
				}
				view.Plugins = append(view.Plugins, animeCatalogPluginView{
					ID: plugin.ID, RepositoryID: plugin.RepositoryID, Name: plugin.Name, Version: plugin.Version,
					Language: plugin.Language, Types: types, IconURL: application.animeImageURL(plugin.IconURL), FileHash: plugin.FileHash,
					Installed: plugin.Installed, HasUpdate: plugin.HasUpdate,
				})
			}
			writeData(response, view)
			return http.StatusOK, true
		case len(resource) == 3 && resource[2] == "sources":
			if !onlineMethod(response, request, http.MethodGet) {
				return http.StatusMethodNotAllowed, true
			}
			items, err := application.Anime.ManageSources(request.Context())
			if err != nil {
				return animeError(response, err), true
			}
			if items == nil {
				items = []animedomain.SourceItem{}
			}
			for index := range items {
				items[index].IconURL = application.animeImageURL(items[index].IconURL)
			}
			writeData(response, AnimeSourceList{Items: items})
			return http.StatusOK, true
		case len(resource) == 4 && resource[2] == "sources":
			if !onlineMethod(response, request, http.MethodPatch) {
				return http.StatusMethodNotAllowed, true
			}
			sourceID := resource[3]
			if !validAnimePathID(sourceID) {
				return fail(response, http.StatusNotFound, "ANIME_PLUGIN_NOT_FOUND", "动漫来源不存在"), true
			}
			var body AnimeSourcePatchRequest
			if !decodeBody(response, request, &body) {
				return http.StatusBadRequest, true
			}
			patch := animedomain.SourceSettingsPatch{}
			if body.Enabled.Set {
				value := body.Enabled.Value
				patch.Enabled = &value
			}
			if body.Hidden.Set {
				value := body.Hidden.Value
				patch.Hidden = &value
			}
			if body.SortOrder.Set {
				value := body.SortOrder.Value
				patch.SortOrder = &value
			}
			if patch.Empty() {
				return fail(response, http.StatusBadRequest, "VALIDATION_ERROR", "至少提供一个来源设置字段"), true
			}
			item, err := application.Anime.PatchSourceSettings(request.Context(), sourceID, patch)
			if err != nil {
				return animeError(response, err), true
			}
			item.IconURL = application.animeImageURL(item.IconURL)
			writeData(response, item)
			return http.StatusOK, true
		case len(resource) == 3 && resource[2] == "source-groups":
			if !onlineMethod(response, request, http.MethodPatch) {
				return http.StatusMethodNotAllowed, true
			}
			var body AnimeSourceGroupRequest
			if !decodeBody(response, request, &body) {
				return http.StatusBadRequest, true
			}
			if body.Group == nil || body.SourceIDs == nil {
				return fail(response, http.StatusBadRequest, "VALIDATION_ERROR", "来源分组请求无效"), true
			}
			if err := application.Anime.SetSourceGroups(request.Context(), body.SourceIDs, *body.Group); err != nil {
				return animeError(response, err), true
			}
			response.WriteHeader(http.StatusNoContent)
			return http.StatusNoContent, true
		case len(resource) == 3 && resource[2] == "repositories":
			if !onlineMethod(response, request, http.MethodPost) {
				return http.StatusMethodNotAllowed, true
			}
			var body animeRepositoryRequest
			if !decodeBody(response, request, &body) {
				return http.StatusBadRequest, true
			}
			if body.URL == "" || strings.TrimSpace(body.URL) != body.URL || len(body.URL) > 2048 {
				return fail(response, http.StatusBadRequest, "VALIDATION_ERROR", "仓库地址无效"), true
			}
			repository, err := application.Anime.AddRepository(request.Context(), body.URL)
			if err != nil {
				return animeError(response, err), true
			}
			repository.IconURL = application.animeImageURL(repository.IconURL)
			writeJSON(response, http.StatusCreated, DataResponse[animedomain.Repository]{Data: repository})
			return http.StatusCreated, true
		case len(resource) == 4 && resource[2] == "repositories":
			if !onlineMethod(response, request, http.MethodDelete) {
				return http.StatusMethodNotAllowed, true
			}
			repositoryID := resource[3]
			if !validAnimePathID(repositoryID) {
				return fail(response, http.StatusNotFound, "NOT_FOUND", "动漫仓库不存在"), true
			}
			if err := application.Anime.RemoveRepository(request.Context(), repositoryID); err != nil {
				return animeError(response, err), true
			}
			response.WriteHeader(http.StatusNoContent)
			return http.StatusNoContent, true
		case len(resource) == 5 && resource[2] == "plugins" && resource[4] == "install":
			if !onlineMethod(response, request, http.MethodPost) {
				return http.StatusMethodNotAllowed, true
			}
			pluginID := resource[3]
			if !validAnimePathID(pluginID) {
				return fail(response, http.StatusNotFound, "ANIME_PLUGIN_NOT_FOUND", "动漫插件不存在"), true
			}
			taskID, err := application.Anime.SubmitInstall(request.Context(), pluginID)
			if err != nil {
				return animeError(response, err), true
			}
			if application.DownloadJobs != nil {
				application.DownloadJobs.Wake()
			}
			response.Header().Set("Location", "/api/v1/tasks/"+taskID)
			writeJSON(response, http.StatusAccepted, DataResponse[animeInstallResult]{Data: animeInstallResult{TaskID: taskID}})
			return http.StatusAccepted, true
		case len(resource) == 4 && resource[2] == "plugins":
			if !onlineMethod(response, request, http.MethodDelete) {
				return http.StatusMethodNotAllowed, true
			}
			pluginID := resource[3]
			if !validAnimePathID(pluginID) {
				return fail(response, http.StatusNotFound, "ANIME_PLUGIN_NOT_FOUND", "动漫插件不存在"), true
			}
			if err := application.Anime.RemovePlugin(request.Context(), pluginID); err != nil {
				return animeError(response, err), true
			}
			response.WriteHeader(http.StatusNoContent)
			return http.StatusNoContent, true
		}
	}
	if len(resource) == 4 && resource[1] == "sources" {
		sourceID := resource[2]
		if !validAnimePathID(sourceID) {
			return fail(response, http.StatusNotFound, "ANIME_PLUGIN_NOT_FOUND", "动漫来源不存在"), true
		}
		switch resource[3] {
		case "home":
			if !onlineMethod(response, request, http.MethodGet) {
				return http.StatusMethodNotAllowed, true
			}
			section, page, ok := parseAnimeHomeQuery(request.URL.RawQuery)
			if !ok {
				return fail(response, http.StatusBadRequest, "VALIDATION_ERROR", "分页参数无效"), true
			}
			result, err := application.Anime.Home(request.Context(), sourceID, section, page)
			if err != nil {
				return animeError(response, err), true
			}
			result = animedomain.NormalizeHomeResult(result)
			for index := range result.Items {
				result.Items[index].PosterURL = application.animeImageURL(result.Items[index].PosterURL)
			}
			writeData(response, AnimeHomeView{Tabs: result.Tabs, Items: result.Items, Page: page, HasNext: result.HasNext})
			return http.StatusOK, true
		case "search":
			if !onlineMethod(response, request, http.MethodGet) {
				return http.StatusMethodNotAllowed, true
			}
			keyword, page, ok := parseAnimeSearchQuery(request.URL.RawQuery)
			if !ok {
				return fail(response, http.StatusBadRequest, "VALIDATION_ERROR", "查询参数无效"), true
			}
			result, err := application.Anime.Search(request.Context(), sourceID, keyword, page)
			if err != nil {
				return animeError(response, err), true
			}
			result = animedomain.NormalizeSearchResult(result)
			for index := range result.Items {
				result.Items[index].PosterURL = application.animeImageURL(result.Items[index].PosterURL)
			}
			writeData(response, animeSearchView{Items: result.Items, Page: page, PageSize: len(result.Items), HasNext: result.HasNext})
			return http.StatusOK, true
		}
	}
	if len(resource) == 3 && resource[1] == "media" && resource[2] == "detail" {
		if !onlineMethod(response, request, http.MethodPost) {
			return http.StatusMethodNotAllowed, true
		}
		var body AnimeMediaDetailRequest
		if !decodeBody(response, request, &body) {
			return http.StatusBadRequest, true
		}
		body.SourceID = strings.TrimSpace(body.SourceID)
		if body.SourceID == "" || len(body.SourceID) > 200 || !validAnimePathID(body.SourceID) ||
			strings.TrimSpace(body.URL) == "" || strings.TrimSpace(body.URL) != body.URL || len(body.URL) > 8192 {
			return fail(response, http.StatusBadRequest, "VALIDATION_ERROR", "动漫详情参数无效"), true
		}
		detail, err := application.Anime.MediaDetail(request.Context(), body.SourceID, body.URL)
		if err != nil {
			return animeError(response, err), true
		}
		detail.PosterURL = application.animeImageURL(detail.PosterURL)
		writeData(response, detail)
		return http.StatusOK, true
	}
	return fail(response, http.StatusNotFound, "NOT_FOUND", "资源不存在"), true
}

// extendAnimeWriteDeadline 在动漫请求入口通过 ResponseController 延长写 deadline；不支持的 ResponseWriter 安全忽略。
func extendAnimeWriteDeadline(response http.ResponseWriter) {
	if err := http.NewResponseController(response).SetWriteDeadline(time.Now().Add(AnimeRequestWriteBudget)); err != nil && !errors.Is(err, http.ErrNotSupported) {
		// 无法延长时沿用原服务器超时，不改变响应语义。
	}
}

func validAnimePathID(id string) bool {
	if id == "" || len(id) > 200 || id == "." || id == ".." {
		return false
	}
	for _, current := range id {
		if current < 0x20 || current == 0x7f || current == '/' || current == '\\' {
			return false
		}
	}
	return true
}

// animeError 把动漫业务错误映射为公开类别，不输出内部路径、请求头或插件异常文本。
func animeError(response http.ResponseWriter, err error) int {
	switch {
	case errors.Is(err, animeapp.ErrRepositoryExists):
		return fail(response, http.StatusConflict, "CONFLICT", "动漫仓库已存在")
	case errors.Is(err, jobsdomain.ErrValidation):
		return fail(response, http.StatusBadRequest, "VALIDATION_ERROR", "参数或阅读位置无效")
	case errors.Is(err, animedomain.ErrValidation), errors.Is(err, animedomain.ErrCatalogInvalid):
		return fail(response, http.StatusBadRequest, "VALIDATION_ERROR", animedomain.PublicMessage(err))
	case errors.Is(err, animedomain.ErrSourceUnavailable):
		return fail(response, http.StatusServiceUnavailable, "ANIME_SOURCE_UNAVAILABLE", animedomain.PublicMessage(err))
	case errors.Is(err, animedomain.ErrWorkNotFound):
		return fail(response, http.StatusNotFound, "ANIME_WORK_NOT_FOUND", animedomain.PublicMessage(err))
	case errors.Is(err, animedomain.ErrFavoriteNotFound):
		return fail(response, http.StatusNotFound, "ANIME_FAVORITE_NOT_FOUND", animedomain.PublicMessage(err))
	case errors.Is(err, jobsdomain.ErrConflict):
		return fail(response, http.StatusConflict, "CONFLICT", "状态、版本、引用或幂等键冲突")
	case errors.Is(err, jobsdomain.ErrFull), errors.Is(err, jobsdomain.ErrStopped):
		return fail(response, http.StatusServiceUnavailable, "UNAVAILABLE", "后台暂不可受理新任务")
	case errors.Is(err, animedomain.ErrCatalogUnavailable), errors.Is(err, animedomain.ErrDownloadRestricted):
		return fail(response, http.StatusBadGateway, "ANIME_CATALOG_UNAVAILABLE", animedomain.PublicMessage(err))
	case errors.Is(err, animedomain.ErrPluginNotFound):
		return fail(response, http.StatusNotFound, "ANIME_PLUGIN_NOT_FOUND", animedomain.PublicMessage(err))
	case errors.Is(err, animedomain.ErrPluginLoad):
		return fail(response, http.StatusBadGateway, "ANIME_PLUGIN_UNAVAILABLE", animedomain.PublicMessage(err))
	case errors.Is(err, animedomain.ErrHostUnavailable):
		return fail(response, http.StatusServiceUnavailable, "ANIME_HOST_UNAVAILABLE", animedomain.PublicMessage(err))
	case errors.Is(err, animedomain.ErrPackageHash):
		return fail(response, http.StatusBadGateway, "ANIME_PACKAGE_INVALID", animedomain.PublicMessage(err))
	case errors.Is(err, animedomain.ErrNoPlayableStream):
		return fail(response, http.StatusBadGateway, "ANIME_NO_PLAYABLE_STREAM", animedomain.PublicMessage(err))
	case errors.Is(err, animedomain.ErrPlaybackNotFound):
		return fail(response, http.StatusNotFound, "ANIME_PLAYBACK_NOT_FOUND", animedomain.PublicMessage(err))
	case errors.Is(err, animedomain.ErrPlaybackExpired):
		return fail(response, http.StatusGone, "ANIME_PLAYBACK_EXPIRED", animedomain.PublicMessage(err))
	default:
		return fail(response, http.StatusInternalServerError, "INTERNAL_ERROR", "服务内部错误")
	}
}
