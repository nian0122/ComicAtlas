package httpapi

import (
	"context"
	"net/http"
	"regexp"
	"time"

	sourcesdomain "comicatlas.local/backend/internal/modules/sources/domain"
	httprequest "comicatlas.local/backend/internal/transport/httpapi/request"
)

// mihonExtensionMeta 是管理列表条目附带的包信息与展示名称。
type mihonExtensionMeta struct {
	PackageName    string
	Name           string
	ContentWarning string
	VersionCode    int64
	HasUpdate      bool
}

// 扩展包名只接受 Android 包名常用字符，来源 ID 与在线书源同一格式。
var mihonPackageName = regexp.MustCompile(`^[A-Za-z0-9._-]{1,128}$`)

// 扩展仓库 id 是仓库地址的 8 字节摘要，固定为 16 位小写十六进制。
var mihonRepositoryID = regexp.MustCompile(`^[a-f0-9]{16}$`)

// MihonSourceView 是扩展包内的一个来源；已安装包的 id 为注册表来源 ID。
type MihonSourceView struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Language string `json:"language"`
	Enabled  bool   `json:"enabled"`
}

// MihonExtensionView 是目录或已安装列表中的扩展包条目。
// IconURL 来自仓库索引，已安装条目在目录可读时同样带出；
// ContentWarning 为扩展包级内容分级，目录不可读时保持空白。
// RepositoryID/RepositoryName 标识扩展包所属仓库，目录不可读时按安装记录回退。
type MihonExtensionView struct {
	PackageName    string            `json:"packageName"`
	Name           string            `json:"name,omitempty"`
	IconURL        string            `json:"iconUrl,omitempty"`
	VersionName    string            `json:"versionName"`
	VersionCode    int64             `json:"versionCode"`
	ExtensionAPI   string            `json:"extensionApi,omitempty"`
	ContentWarning string            `json:"contentWarning,omitempty"`
	RepositoryID   string            `json:"repositoryId,omitempty"`
	RepositoryName string            `json:"repositoryName,omitempty"`
	Installed      bool              `json:"installed"`
	HasUpdate      bool              `json:"hasUpdate"`
	Sources        []MihonSourceView `json:"sources"`
}

// MihonInstallResult 是扩展安装受理结果。
type MihonInstallResult struct {
	TaskID string `json:"taskId"`
}

// MihonExtensionStatus 是书源管理页的宿主、仓库与已安装扩展快照。
type MihonExtensionStatus struct {
	Host         sourcesdomain.MihonHostStatus         `json:"host"`
	Repositories []sourcesdomain.MihonRepositoryStatus `json:"repositories"`
	Installed    []MihonExtensionView                  `json:"installed"`
}

// MihonCatalogView 是仓库目录快照与安装/更新标记。
type MihonCatalogView struct {
	Repositories []sourcesdomain.MihonRepositoryStatus `json:"repositories"`
	Extensions   []MihonExtensionView                  `json:"extensions"`
}

// serveOnlineExtensions 提供扩展管理：目录、安装、卸载、来源启停与仓库增删确认。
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
	case len(resource) == 2 && resource[1] == "repositories":
		if !onlineMethod(response, request, http.MethodPost) {
			return http.StatusMethodNotAllowed
		}
		var body httprequest.MihonRepositoryAdd
		if !decodeBody(response, request, &body) {
			return http.StatusBadRequest
		}
		if len(body.URL) > 2048 {
			return fail(response, http.StatusBadRequest, "VALIDATION_ERROR", "仓库地址过长")
		}
		repository, err := application.Extensions.AddRepository(request.Context(), body.URL)
		if err != nil {
			return applicationError(response, err)
		}
		writeData(response, repository)
		return http.StatusOK
	case len(resource) == 3 && resource[1] == "repositories":
		if !onlineMethod(response, request, http.MethodDelete) {
			return http.StatusMethodNotAllowed
		}
		if !mihonRepositoryID.MatchString(resource[2]) {
			return fail(response, http.StatusNotFound, "NOT_FOUND", "扩展仓库不存在")
		}
		if err := application.Extensions.RemoveRepository(request.Context(), resource[2]); err != nil {
			return applicationError(response, err)
		}
		response.WriteHeader(http.StatusNoContent)
		return http.StatusNoContent
	case len(resource) == 4 && resource[1] == "repositories" && resource[3] == "confirm":
		if !onlineMethod(response, request, http.MethodPost) {
			return http.StatusMethodNotAllowed
		}
		if !mihonRepositoryID.MatchString(resource[2]) {
			return fail(response, http.StatusNotFound, "NOT_FOUND", "扩展仓库不存在")
		}
		var body httprequest.MihonRepositoryConfirm
		if !decodeBody(response, request, &body) {
			return http.StatusBadRequest
		}
		if err := application.Extensions.ConfirmRepository(request.Context(), resource[2], body.Fingerprint); err != nil {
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
	repositories, err := application.Extensions.Repositories(ctx)
	if err != nil {
		return MihonExtensionStatus{}, err
	}
	installed, err := application.Extensions.Installed(ctx)
	if err != nil {
		return MihonExtensionStatus{}, err
	}
	view := MihonExtensionStatus{
		Host: application.Extensions.HostStatus(ctx), Repositories: repositories,
		Installed: make([]MihonExtensionView, 0, len(installed)),
	}
	catalog := application.mihonCatalogSnapshot(ctx)
	entries := catalogEntryMap(catalog)
	repositoryNames := repositoryNameMap(catalog.Repositories)
	for _, extension := range installed {
		view.Installed = append(view.Installed, mihonInstalledView(extension, entries, repositoryNames))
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
	catalog := application.mihonCatalogSnapshot(ctx)
	entries := catalogEntryMap(catalog)
	repositoryNames := repositoryNameMap(catalog.Repositories)
	index := make(map[string]mihonExtensionMeta, len(installed))
	for _, extension := range installed {
		view := mihonInstalledView(extension, entries, repositoryNames)
		for _, source := range view.Sources {
			index[source.ID] = mihonExtensionMeta{
				PackageName: extension.PackageName, Name: view.Name, ContentWarning: view.ContentWarning,
				VersionCode: extension.VersionCode, HasUpdate: view.HasUpdate,
			}
		}
	}
	return index
}

// mihonCatalogSnapshot 读取目录并限制短超时；列表装饰只做尽力标记，避免拖慢管理页。
func (application *Application) mihonCatalogSnapshot(ctx context.Context) sourcesdomain.MihonCatalog {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	catalog, err := application.Extensions.CatalogStatus(ctx)
	if err != nil {
		return sourcesdomain.MihonCatalog{}
	}
	return catalog
}

func catalogEntryMap(catalog sourcesdomain.MihonCatalog) map[string]sourcesdomain.MihonCatalogExtension {
	entries := make(map[string]sourcesdomain.MihonCatalogExtension, len(catalog.Extensions))
	for _, entry := range catalog.Extensions {
		entries[entry.PackageName] = entry
	}
	return entries
}

func repositoryNameMap(repositories []sourcesdomain.MihonRepositoryStatus) map[string]string {
	names := make(map[string]string, len(repositories))
	for _, repository := range repositories {
		names[repository.URL] = repository.Name
	}
	return names
}

func mihonInstalledView(
	extension sourcesdomain.MihonExtension,
	entries map[string]sourcesdomain.MihonCatalogExtension,
	repositoryNames map[string]string,
) MihonExtensionView {
	view := MihonExtensionView{
		PackageName: extension.PackageName, Name: extension.Name, IconURL: extension.IconURL,
		VersionName: extension.VersionName, VersionCode: extension.VersionCode,
		ExtensionAPI: extension.ExtensionAPI, Installed: true,
		Sources: make([]MihonSourceView, 0, len(extension.Sources)),
	}
	if extension.RepositoryURL != "" {
		view.RepositoryID = sourcesdomain.RepositoryID(extension.RepositoryURL)
		view.RepositoryName = repositoryNames[extension.RepositoryURL]
	}
	if entry, ok := entries[extension.PackageName]; ok {
		view.Name = entry.Name
		view.IconURL = entry.IconURL
		view.ContentWarning = entry.ContentWarning
		if entry.RepositoryURL != "" {
			view.RepositoryID = sourcesdomain.RepositoryID(entry.RepositoryURL)
			view.RepositoryName = repositoryNames[entry.RepositoryURL]
		}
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
	catalog, err := application.Extensions.CatalogStatus(request.Context())
	if err != nil {
		return applicationError(response, err)
	}
	installed, err := application.Extensions.Installed(request.Context())
	if err != nil {
		return applicationError(response, err)
	}
	writeData(response, mihonCatalogView(catalog, installed))
	return http.StatusOK
}

// mihonCatalogView 把目录转换成管理列表；来源 ID 与已安装快照统一用注册表格式，供前端按 ID 合并。
func mihonCatalogView(catalog sourcesdomain.MihonCatalog, installed []sourcesdomain.MihonExtension) MihonCatalogView {
	installedVersions := make(map[string]int64, len(installed))
	for _, extension := range installed {
		installedVersions[extension.PackageName] = extension.VersionCode
	}
	repositoryNames := repositoryNameMap(catalog.Repositories)
	view := MihonCatalogView{Repositories: catalog.Repositories, Extensions: make([]MihonExtensionView, 0, len(catalog.Extensions))}
	for _, entry := range catalog.Extensions {
		item := MihonExtensionView{
			PackageName: entry.PackageName, Name: entry.Name, IconURL: entry.IconURL, VersionName: entry.VersionName,
			VersionCode: entry.VersionCode, ExtensionAPI: entry.ExtensionAPI, ContentWarning: entry.ContentWarning,
			Sources: make([]MihonSourceView, 0, len(entry.Sources)),
		}
		if entry.RepositoryURL != "" {
			item.RepositoryID = sourcesdomain.RepositoryID(entry.RepositoryURL)
			item.RepositoryName = repositoryNames[entry.RepositoryURL]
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
