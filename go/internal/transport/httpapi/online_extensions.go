package httpapi

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"time"

	sourcesapp "comicatlas.local/backend/internal/modules/sources/application"
	sourcesdomain "comicatlas.local/backend/internal/modules/sources/domain"
	httprequest "comicatlas.local/backend/internal/transport/httpapi/request"
)

// mihonExtensionMeta 是管理列表条目附带的包信息与展示名称。
type mihonExtensionMeta struct {
	PackageName string
	Name        string
	VersionCode int64
	HasUpdate   bool
}

// 扩展包名只接受 Android 包名常用字符，来源 ID 与在线书源同一格式。
var mihonPackageName = regexp.MustCompile(`^[A-Za-z0-9._-]{1,128}$`)

// MihonSourceView 是扩展包内的一个来源；已安装包的 id 为注册表来源 ID。
type MihonSourceView struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Language string `json:"language"`
	Enabled  bool   `json:"enabled"`
}

// MihonExtensionView 是目录或已安装列表中的扩展包条目。
// IconURL 来自仓库索引，已安装条目在目录可读时同样带出。
type MihonExtensionView struct {
	PackageName  string            `json:"packageName"`
	Name         string            `json:"name,omitempty"`
	IconURL      string            `json:"iconUrl,omitempty"`
	VersionName  string            `json:"versionName"`
	VersionCode  int64             `json:"versionCode"`
	ExtensionAPI string            `json:"extensionApi,omitempty"`
	Installed    bool              `json:"installed"`
	HasUpdate    bool              `json:"hasUpdate"`
	Sources      []MihonSourceView `json:"sources"`
}

// MihonInstallResult 是扩展安装受理结果。
type MihonInstallResult struct {
	TaskID string `json:"taskId"`
}

// MihonExtensionStatus 是书源管理页的宿主、仓库与已安装扩展快照。
type MihonExtensionStatus struct {
	Host       sourcesdomain.MihonHostStatus       `json:"host"`
	Repository sourcesdomain.MihonRepositoryStatus `json:"repository"`
	Installed  []MihonExtensionView                `json:"installed"`
}

// MihonCatalogView 是仓库目录快照与安装/更新标记。
type MihonCatalogView struct {
	Repository sourcesdomain.MihonRepositoryStatus `json:"repository"`
	Extensions []MihonExtensionView                `json:"extensions"`
}

// serveOnlineExtensions 提供扩展管理：目录、安装、卸载、来源启停与仓库指纹确认。
func (application *Application) serveOnlineExtensions(response http.ResponseWriter, request *http.Request, resource []string) int {
	if application.Extensions == nil {
		return fail(response, http.StatusServiceUnavailable, "UNAVAILABLE", "扩展宿主暂不可用")
	}
	switch {
	case len(resource) == 1:
		if !onlineMethod(response, request, http.MethodGet) {
			return http.StatusMethodNotAllowed
		}
		status, err := application.mihonExtensionStatus(request)
		if err != nil {
			return applicationError(response, err)
		}
		writeData(response, status)
		return http.StatusOK
	case len(resource) == 2 && resource[1] == "catalog":
		if !onlineMethod(response, request, http.MethodGet) {
			return http.StatusMethodNotAllowed
		}
		return application.serveMihonCatalog(response, request)
	case len(resource) == 3 && resource[1] == "repository" && resource[2] == "confirm":
		if !onlineMethod(response, request, http.MethodPost) {
			return http.StatusMethodNotAllowed
		}
		var body httprequest.MihonRepositoryConfirm
		if !decodeBody(response, request, &body) {
			return http.StatusBadRequest
		}
		if err := application.Extensions.ConfirmRepository(request.Context(), body.Fingerprint); err != nil {
			return applicationError(response, err)
		}
		response.WriteHeader(http.StatusNoContent)
		return http.StatusNoContent
	case len(resource) == 3 && resource[1] == "sources":
		sourceID := resource[2]
		if !onlineSourceID.MatchString(sourceID) {
			return fail(response, http.StatusNotFound, "NOT_FOUND", "书源不存在")
		}
		if !onlineMethod(response, request, http.MethodPatch) {
			return http.StatusMethodNotAllowed
		}
		var body httprequest.OnlineRuleToggle
		if !decodeBody(response, request, &body) {
			return http.StatusBadRequest
		}
		if err := application.Extensions.SetSourceEnabled(request.Context(), sourceID, body.Enabled); err != nil {
			return applicationError(response, err)
		}
		response.WriteHeader(http.StatusNoContent)
		return http.StatusNoContent
	case len(resource) == 2:
		packageName := resource[1]
		if !mihonPackageName.MatchString(packageName) {
			return fail(response, http.StatusNotFound, "NOT_FOUND", "扩展包不存在")
		}
		if !onlineMethod(response, request, http.MethodDelete) {
			return http.StatusMethodNotAllowed
		}
		if err := application.Extensions.Remove(request.Context(), packageName); err != nil {
			return applicationError(response, err)
		}
		response.WriteHeader(http.StatusNoContent)
		return http.StatusNoContent
	case len(resource) == 3 && resource[2] == "install":
		packageName := resource[1]
		if !mihonPackageName.MatchString(packageName) {
			return fail(response, http.StatusNotFound, "NOT_FOUND", "扩展包不存在")
		}
		if !onlineMethod(response, request, http.MethodPost) {
			return http.StatusMethodNotAllowed
		}
		taskID, err := application.Extensions.SubmitInstall(request.Context(), packageName)
		if err != nil {
			return applicationError(response, err)
		}
		response.Header().Set("Location", "/api/v1/tasks/"+taskID)
		writeJSON(response, http.StatusAccepted, DataResponse[any]{Data: MihonInstallResult{TaskID: taskID}})
		return http.StatusAccepted
	}
	return fail(response, http.StatusNotFound, "NOT_FOUND", "资源不存在")
}

// mihonExtensionStatus 汇总宿主、仓库与已安装扩展；目录读取失败不阻止展示已安装包。
func (application *Application) mihonExtensionStatus(request *http.Request) (MihonExtensionStatus, error) {
	ctx := request.Context()
	repository, err := application.Extensions.RepositoryStatus(ctx)
	if err != nil {
		return MihonExtensionStatus{}, err
	}
	installed, err := application.Extensions.Installed(ctx)
	if err != nil {
		return MihonExtensionStatus{}, err
	}
	view := MihonExtensionStatus{
		Host:       application.Extensions.HostStatus(ctx),
		Repository: repository,
		Installed:  make([]MihonExtensionView, 0, len(installed)),
	}
	entries := application.mihonCatalogEntries(ctx)
	for _, extension := range installed {
		view.Installed = append(view.Installed, mihonInstalledView(extension, entries))
	}
	return view, nil
}

// mihonExtensionIndex 把注册表来源 ID 映射到所属扩展包与版本信息。
func (application *Application) mihonExtensionIndex(ctx context.Context) map[string]mihonExtensionMeta {
	if application.Extensions == nil {
		return nil
	}
	installed, err := application.Extensions.Installed(ctx)
	if err != nil || len(installed) == 0 {
		return nil
	}
	entries := application.mihonCatalogEntries(ctx)
	index := make(map[string]mihonExtensionMeta, len(installed))
	for _, extension := range installed {
		view := mihonInstalledView(extension, entries)
		for _, source := range view.Sources {
			index[source.ID] = mihonExtensionMeta{
				PackageName: extension.PackageName, Name: view.Name,
				VersionCode: extension.VersionCode, HasUpdate: view.HasUpdate,
			}
		}
	}
	return index
}

// mihonCatalogEntries 取目录条目用于名称、图标与可更新标记；目录不可用时返回空表。
// 列表只做尽力标记，目录请求用短超时，避免拖慢管理列表。
func (application *Application) mihonCatalogEntries(ctx context.Context) map[string]sourcesdomain.MihonCatalogExtension {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	catalog, _, err := application.Extensions.CatalogStatus(ctx)
	if err != nil && !errors.Is(err, sourcesapp.ErrRepositoryKeyChanged) {
		return nil
	}
	entries := make(map[string]sourcesdomain.MihonCatalogExtension, len(catalog.Extensions))
	for _, entry := range catalog.Extensions {
		entries[entry.PackageName] = entry
	}
	return entries
}

func mihonInstalledView(extension sourcesdomain.MihonExtension, entries map[string]sourcesdomain.MihonCatalogExtension) MihonExtensionView {
	view := MihonExtensionView{
		PackageName: extension.PackageName, VersionName: extension.VersionName, VersionCode: extension.VersionCode,
		ExtensionAPI: extension.ExtensionAPI, Installed: true,
		Sources: make([]MihonSourceView, 0, len(extension.Sources)),
	}
	if entry, ok := entries[extension.PackageName]; ok {
		view.Name = entry.Name
		view.IconURL = entry.IconURL
		if entry.VersionCode > extension.VersionCode {
			view.HasUpdate = true
		}
	}
	for _, source := range extension.Sources {
		view.Sources = append(view.Sources, MihonSourceView{ID: source.SourceID, Name: source.Name, Language: source.Language, Enabled: source.Enabled})
	}
	return view
}

func (application *Application) serveMihonCatalog(response http.ResponseWriter, request *http.Request) int {
	catalog, repository, err := application.Extensions.CatalogStatus(request.Context())
	if err != nil && !errors.Is(err, sourcesapp.ErrRepositoryKeyChanged) {
		return applicationError(response, err)
	}
	installed, err := application.Extensions.Installed(request.Context())
	if err != nil {
		return applicationError(response, err)
	}
	writeData(response, mihonCatalogView(catalog, repository, installed))
	return http.StatusOK
}

// mihonCatalogView 把目录转换成管理列表；来源 ID 与已安装快照统一用注册表格式，供前端按 ID 合并。
func mihonCatalogView(
	catalog sourcesdomain.MihonCatalog,
	repository sourcesdomain.MihonRepositoryStatus,
	installed []sourcesdomain.MihonExtension,
) MihonCatalogView {
	installedVersions := make(map[string]int64, len(installed))
	for _, extension := range installed {
		installedVersions[extension.PackageName] = extension.VersionCode
	}
	view := MihonCatalogView{Repository: repository, Extensions: make([]MihonExtensionView, 0, len(catalog.Extensions))}
	for _, entry := range catalog.Extensions {
		item := MihonExtensionView{
			PackageName: entry.PackageName, Name: entry.Name, IconURL: entry.IconURL, VersionName: entry.VersionName,
			VersionCode: entry.VersionCode, ExtensionAPI: entry.ExtensionAPI,
			Sources: make([]MihonSourceView, 0, len(entry.Sources)),
		}
		current, installedBefore := installedVersions[entry.PackageName]
		if installedBefore {
			item.Installed = true
			item.HasUpdate = entry.VersionCode > current
		}
		for _, source := range entry.Sources {
			item.Sources = append(item.Sources, MihonSourceView{
				ID: sourcesdomain.ExtensionSourceID(source.ID), Name: source.Name, Language: source.Language,
			})
		}
		view.Extensions = append(view.Extensions, item)
	}
	return view
}
