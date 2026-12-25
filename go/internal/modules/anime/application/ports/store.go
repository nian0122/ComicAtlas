package ports

import (
	"context"

	"comicatlas.local/backend/internal/modules/anime/domain"
)

// AnimeStore 提供动漫仓库、插件与来源的持久化读写。
type AnimeStore interface {
	UpsertRepository(ctx context.Context, repository domain.Repository) error
	RemoveRepository(ctx context.Context, id string) error
	ListRepositories(ctx context.Context) ([]domain.Repository, error)
	SavePlugin(ctx context.Context, plugin domain.Plugin) error
	RemovePlugin(ctx context.Context, id string) error
	ListPlugins(ctx context.Context) ([]domain.Plugin, error)
	GetPlugin(ctx context.Context, id string) (domain.Plugin, error)
}

// CloudStreamHost 抽象动漫宿主进程与协议调用。
type CloudStreamHost interface {
	Start(ctx context.Context) error
	Healthy(ctx context.Context) bool
	Providers(ctx context.Context) ([]domain.Provider, error)
	Home(ctx context.Context, providerID string, section, page int) (domain.HomeResult, error)
	Search(ctx context.Context, providerID, query string, page int) (domain.SearchResult, error)
	Media(ctx context.Context, providerID, url string) (domain.MediaDetail, error)
	Streams(ctx context.Context, providerID, episodeData string, isMovie bool) (domain.StreamResult, error)
}

// CloudStreamHostStatus 提供不启动插件进程的本地宿主状态，供管理状态接口使用。
type CloudStreamHostStatus interface {
	HostStatus() domain.HostStatus
}

// CloudStreamProviderLister 按已安装插件获取提供商元数据，供懒加载宿主列出来源。
type CloudStreamProviderLister interface {
	PluginProviders(ctx context.Context, plugin domain.Plugin) ([]domain.Provider, error)
}

// CloudStreamPluginScopedHost 按所属插件调用发现协议，只启动并访问该插件进程。
type CloudStreamPluginScopedHost interface {
	PluginHome(ctx context.Context, plugin domain.Plugin, providerID string, section, page int) (domain.HomeResult, error)
	PluginSearch(ctx context.Context, plugin domain.Plugin, providerID, query string, page int) (domain.SearchResult, error)
	PluginMedia(ctx context.Context, plugin domain.Plugin, providerID, url string) (domain.MediaDetail, error)
	PluginStreams(ctx context.Context, plugin domain.Plugin, providerID, episodeData string, isMovie bool) (domain.StreamResult, error)
}

// PackageFetcher 下载插件包到临时文件并返回安全路径与实际 SHA-256。
type PackageFetcher interface {
	Download(ctx context.Context, url string, maxBytes int64) (path string, sha256 string, err error)
}

// InstallTasks 受理动漫插件安装任务并返回持久任务 id。
type InstallTasks interface {
	SubmitInstall(ctx context.Context, pluginID, version string) (taskID string, err error)
}
