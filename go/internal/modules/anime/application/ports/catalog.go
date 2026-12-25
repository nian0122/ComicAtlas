package ports

import (
	"context"

	"comicatlas.local/backend/internal/modules/anime/domain"
)

// CatalogFetcher 实时拉取单个仓库的 CloudStream 目录。
type CatalogFetcher interface {
	Fetch(ctx context.Context, url string) (domain.RepositoryCatalog, error)
}

// PluginCandidate 是已启动并通过健康/提供商校验、但尚未发布的候选插件进程。
// 调用方必须在提交前完成持久化；提交成功才替换同 id 旧进程，避免写库失败时破坏旧版本。
type PluginCandidate interface {
	Providers() []domain.Provider
	Commit(ctx context.Context) error
	Abort() error
}

// CloudStreamPluginHost 抽象插件包两阶段加载、进程替换与卸载；由宿主 supervisor 实现。
type CloudStreamPluginHost interface {
	Configured() bool
	PreparePlugin(ctx context.Context, plugin domain.Plugin) (PluginCandidate, error)
	StopPlugin(ctx context.Context, pluginID string) error
}
