package application

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"comicatlas.local/backend/internal/modules/anime/application/ports"
	"comicatlas.local/backend/internal/modules/anime/domain"
)

const (
	maxSearchKeywordRunes = 500
	maxMediaURLBytes      = 8192
	// DefaultSourcesTimeout 限制单次来源发现（含所有插件懒启动）的整体时长；小于 HTTP 动漫请求写预算。
	DefaultSourcesTimeout = 90 * time.Second
	// DefaultSourcesParallelism 是来源发现同时启动/调用的插件上限。
	DefaultSourcesParallelism = 4
)

// Status 返回动漫管理页的本地快照：宿主状态、仓库与已安装插件，不访问外网也不启动插件进程。
func (service *Service) Status(ctx context.Context) (domain.ManageStatus, error) {
	repositories, err := service.store.ListRepositories(ctx)
	if err != nil {
		return domain.ManageStatus{}, err
	}
	plugins, err := service.store.ListPlugins(ctx)
	if err != nil {
		return domain.ManageStatus{}, err
	}
	if repositories == nil {
		repositories = []domain.Repository{}
	}
	sourceSettings, err := service.settingsMap(ctx)
	if err != nil {
		return domain.ManageStatus{}, err
	}
	repositoryNames := make(map[string]string, len(repositories))
	for _, repository := range repositories {
		repositoryNames[repository.ID] = repository.Name
	}
	status := domain.ManageStatus{
		Host: service.localHostStatus(), Repositories: repositories,
		Plugins: make([]domain.ManagePlugin, 0, len(plugins)),
	}
	for _, plugin := range plugins {
		sources := make([]domain.SourceItem, 0, len(plugin.Sources))
		for _, source := range plugin.Sources {
			if source.ID == "" || source.ProviderKey == "" {
				continue
			}
			item := sourceItemFor(plugin, source)
			applySourceItemSettings(&item, settingsOrDefault(sourceSettings, source.ID))
			sources = append(sources, item)
		}
		status.Plugins = append(status.Plugins, domain.ManagePlugin{
			ID: plugin.ID, Name: plugin.Name, Version: plugin.Version, Language: plugin.Language,
			IconURL: plugin.IconURL, RepositoryID: plugin.RepositoryID,
			RepositoryName: repositoryNames[plugin.RepositoryID], Sources: sources,
		})
	}
	return status, nil
}

func (service *Service) localHostStatus() domain.HostStatus {
	if statusSource, ok := service.host.(ports.CloudStreamHostStatus); ok {
		return statusSource.HostStatus()
	}
	if statusSource, ok := service.pluginHost.(ports.CloudStreamHostStatus); ok {
		return statusSource.HostStatus()
	}
	configured := false
	if service.host != nil {
		if hostConfiguration, ok := service.host.(interface{ Configured() bool }); ok {
			configured = hostConfiguration.Configured()
		} else {
			configured = true
		}
	}
	if service.pluginHost != nil && service.pluginHost.Configured() {
		configured = true
	}
	if !configured {
		return domain.HostStatus{State: domain.HostStateNotConfigured, Error: "动漫宿主未配置"}
	}
	return domain.HostStatus{State: domain.HostStateReady}
}

type sourcePluginResult struct {
	providers []domain.Provider
	err       error
}

// Sources 列出所有已安装插件的来源；懒加载宿主按插件有界并行获取实时提供商，保留顺序与单插件错误隔离，并整体受 SourcesTimeout 与请求 ctx 约束。
func (service *Service) Sources(ctx context.Context) ([]domain.SourceItem, error) {
	plugins, err := service.store.ListPlugins(ctx)
	if err != nil {
		return nil, err
	}
	lister := service.providerLister()
	items := make([]domain.SourceItem, 0)
	if lister == nil {
		for _, plugin := range plugins {
			if err = ctx.Err(); err != nil {
				return nil, normalizeHostError(err)
			}
			items = appendStoredSources(items, plugin, "")
		}
		return service.finalizeSourceItems(ctx, items)
	}
	if len(plugins) == 0 {
		return items, nil
	}
	sourcesCtx, cancel := context.WithTimeout(ctx, service.sourcesTimeout)
	defer cancel()
	results := make([]sourcePluginResult, len(plugins))
	workers := service.sourcesParallelism
	if workers > len(plugins) {
		workers = len(plugins)
	}
	if workers < 1 {
		workers = 1
	}
	jobs := make(chan int)
	var wait sync.WaitGroup
	for range workers {
		wait.Add(1)
		go func() {
			defer wait.Done()
			for index := range jobs {
				plugin := plugins[index]
				if ctxErr := sourcesCtx.Err(); ctxErr != nil {
					results[index] = sourcePluginResult{err: ctxErr}
					continue
				}
				providers, listErr := lister.PluginProviders(sourcesCtx, plugin)
				results[index] = sourcePluginResult{providers: providers, err: listErr}
			}
		}()
	}
sendLoop:
	for index := range plugins {
		select {
		case jobs <- index:
		case <-ctx.Done():
			break sendLoop
		}
	}
	close(jobs)
	wait.Wait()
	if err = ctx.Err(); err != nil {
		return nil, normalizeHostError(err)
	}
	// 持久化保持顺序在主协程执行，依赖现有每插件锁与存储实现，避免并行写来源记录。
	for index, plugin := range plugins {
		if err = ctx.Err(); err != nil {
			return nil, normalizeHostError(err)
		}
		result := results[index]
		if result.err != nil {
			publicError := domain.PublicMessage(normalizeHostError(result.err))
			before := len(items)
			items = appendStoredSources(items, plugin, publicError)
			if len(items) == before {
				items = append(items, domain.SourceItem{PluginID: plugin.ID, PluginName: plugin.Name, Error: publicError})
			}
			continue
		}
		liveSources := liveSourcesFor(plugin, result.providers)
		if len(liveSources) == 0 {
			items = appendStoredSources(items, plugin, "")
			continue
		}
		authoritative, persistErr := service.persistSources(ctx, plugin, liveSources)
		if persistErr != nil {
			service.logger.Warn("动漫来源刷新失败", "pluginId", plugin.ID, "error", persistErr)
			publicError := domain.PublicMessage(domain.NewError(domain.ErrHostUnavailable, "动漫来源刷新失败", persistErr))
			before := len(items)
			items = appendStoredSources(items, plugin, publicError)
			if len(items) == before {
				items = append(items, domain.SourceItem{PluginID: plugin.ID, PluginName: plugin.Name, Error: publicError})
			}
			continue
		}
		for _, source := range authoritative {
			if source.ID == "" || source.ProviderKey == "" {
				continue
			}
			items = append(items, sourceItemFor(plugin, source))
		}
	}
	return service.finalizeSourceItems(ctx, items)
}

func liveSourcesFor(plugin domain.Plugin, providers []domain.Provider) []domain.Source {
	sources := make([]domain.Source, 0, len(providers))
	for _, provider := range providers {
		if provider.ID == "" {
			continue
		}
		sources = append(sources, domain.Source{
			ID: sourceIDFor(plugin.ID, provider.ID), PluginID: plugin.ID, ProviderKey: provider.ID,
			Name: provider.Name, Language: provider.Lang, IconURL: plugin.IconURL,
		})
	}
	return sources
}

// persistSources 把实时提供商映射写回插件记录，使 /sources、/home/search/detail 与管理状态共享同一身份来源。
func (service *Service) persistSources(ctx context.Context, plugin domain.Plugin, sources []domain.Source) ([]domain.Source, error) {
	unlock := service.lockPlugin(plugin.ID)
	defer unlock()
	service.mu.Lock()
	removing := service.removing[plugin.ID]
	service.mu.Unlock()
	if removing {
		return nil, service.uninstalledError()
	}
	current, err := service.store.GetPlugin(ctx, plugin.ID)
	if err != nil {
		return nil, err
	}
	// 实时列表来自较早读取的插件版本时，不覆盖并发安装后的新记录。
	if current.PackagePath != plugin.PackagePath || current.Version != plugin.Version || current.PackageSHA256 != plugin.PackageSHA256 {
		return append([]domain.Source(nil), current.Sources...), nil
	}
	if sameSources(current.Sources, sources) {
		return sources, nil
	}
	current.Sources = append([]domain.Source(nil), sources...)
	if err = service.store.SavePlugin(ctx, current); err != nil {
		return nil, err
	}
	return sources, nil
}

func sameSources(left, right []domain.Source) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index].ID != right[index].ID || left[index].PluginID != right[index].PluginID ||
			left[index].ProviderKey != right[index].ProviderKey || left[index].Name != right[index].Name ||
			left[index].Language != right[index].Language || left[index].IconURL != right[index].IconURL {
			return false
		}
	}
	return true
}

func (service *Service) providerLister() ports.CloudStreamProviderLister {
	if lister, ok := service.pluginHost.(ports.CloudStreamProviderLister); ok {
		return lister
	}
	if lister, ok := service.host.(ports.CloudStreamProviderLister); ok {
		return lister
	}
	return nil
}

func appendStoredSources(items []domain.SourceItem, plugin domain.Plugin, publicError string) []domain.SourceItem {
	appended := false
	for _, source := range plugin.Sources {
		if source.ID == "" || source.ProviderKey == "" {
			continue
		}
		item := sourceItemFor(plugin, source)
		item.Error = publicError
		items = append(items, item)
		appended = true
	}
	if !appended && publicError != "" {
		items = append(items, domain.SourceItem{PluginID: plugin.ID, PluginName: plugin.Name, Error: publicError})
	}
	return items
}

func sourceItemFor(plugin domain.Plugin, source domain.Source) domain.SourceItem {
	iconURL := source.IconURL
	if iconURL == "" {
		iconURL = plugin.IconURL
	}
	return domain.SourceItem{
		ID: source.ID, PluginID: plugin.ID, PluginName: plugin.Name, Name: source.Name,
		Language: source.Language, IconURL: iconURL, Enabled: true,
	}
}

func sourceIDFor(pluginID, providerKey string) string {
	digest := sha256.Sum256([]byte(pluginID + "\x00" + providerKey))
	return hex.EncodeToString(digest[:])
}

// resolveSource 只按已存插件来源的稳定 ID 查找，不接受请求方直接提供提供商键。
func (service *Service) resolveSource(ctx context.Context, sourceID string) (domain.Source, domain.Plugin, error) {
	if sourceID == "" || len(sourceID) > 200 {
		return domain.Source{}, domain.Plugin{}, domain.NewError(domain.ErrPluginNotFound, "动漫来源不存在", errors.New("来源 id 无效"))
	}
	plugins, err := service.store.ListPlugins(ctx)
	if err != nil {
		return domain.Source{}, domain.Plugin{}, err
	}
	for _, plugin := range plugins {
		for _, source := range plugin.Sources {
			if source.ID != sourceID || source.ProviderKey == "" {
				continue
			}
			if source.PluginID != "" && source.PluginID != plugin.ID {
				continue
			}
			source.PluginID = plugin.ID
			return source, plugin, nil
		}
	}
	return domain.Source{}, domain.Plugin{}, domain.NewError(domain.ErrPluginNotFound, "动漫来源不存在", errors.New("未找到来源"))
}

// Home 调用来源所属插件的首页协议指定分区与页，并把缺省列表规范化为空数组且空页 HasNext=false。
func (service *Service) Home(ctx context.Context, sourceID string, section, page int) (domain.HomeResult, error) {
	section, ok := domain.NormalizeAnimeSection(section)
	if !ok {
		return domain.HomeResult{}, domain.NewError(domain.ErrValidation, "分页参数无效", nil)
	}
	page, ok = domain.NormalizeAnimePage(page)
	if !ok {
		return domain.HomeResult{}, domain.NewError(domain.ErrValidation, "分页参数无效", nil)
	}
	source, plugin, err := service.resolveEnabledSource(ctx, sourceID)
	if err != nil {
		return domain.HomeResult{}, err
	}
	if service.host == nil {
		return domain.HomeResult{}, domain.NewError(domain.ErrHostUnavailable, "动漫宿主未配置", errors.New("CloudStream 宿主未配置"))
	}
	cacheKey := homeCacheKey(sourceID, source.ProviderKey, plugin, section, page)
	if cached, ok := service.homeCache.Get(cacheKey); ok {
		return cloneHomeResult(cached), nil
	}
	result, err := service.homeForPlugin(ctx, plugin, source.ProviderKey, section, page)
	if err != nil {
		return domain.HomeResult{}, normalizeHostError(err)
	}
	normalized := domain.NormalizeHomeResult(result)
	if len(normalized.Items) > 0 {
		service.homeCache.Set(cacheKey, cloneHomeResult(normalized))
	}
	return normalized, nil
}

func (service *Service) homeForPlugin(ctx context.Context, plugin domain.Plugin, providerID string, section, page int) (domain.HomeResult, error) {
	if scoped, ok := service.host.(ports.CloudStreamPluginScopedHost); ok {
		return scoped.PluginHome(ctx, plugin, providerID, section, page)
	}
	if scoped, ok := service.pluginHost.(ports.CloudStreamPluginScopedHost); ok {
		return scoped.PluginHome(ctx, plugin, providerID, section, page)
	}
	return service.host.Home(ctx, providerID, section, page)
}

// Search 校验关键词并调用来源所属插件搜索指定页；空结果时 HasNext=false。
func (service *Service) Search(ctx context.Context, sourceID, keyword string, page int) (domain.SearchResult, error) {
	keyword = strings.TrimSpace(keyword)
	if keyword == "" {
		return domain.SearchResult{}, domain.NewError(domain.ErrValidation, "搜索关键词不能为空", nil)
	}
	if utf8.RuneCountInString(keyword) > maxSearchKeywordRunes {
		return domain.SearchResult{}, domain.NewError(domain.ErrValidation, "搜索关键词过长", nil)
	}
	page, ok := domain.NormalizeAnimePage(page)
	if !ok {
		return domain.SearchResult{}, domain.NewError(domain.ErrValidation, "分页参数无效", nil)
	}
	source, plugin, err := service.resolveEnabledSource(ctx, sourceID)
	if err != nil {
		return domain.SearchResult{}, err
	}
	if service.host == nil {
		return domain.SearchResult{}, domain.NewError(domain.ErrHostUnavailable, "动漫宿主未配置", errors.New("CloudStream 宿主未配置"))
	}
	result, err := service.searchForPlugin(ctx, plugin, source.ProviderKey, keyword, page)
	if err != nil {
		return domain.SearchResult{}, normalizeHostError(err)
	}
	return domain.NormalizeSearchResult(result), nil
}

func (service *Service) searchForPlugin(ctx context.Context, plugin domain.Plugin, providerID, keyword string, page int) (domain.SearchResult, error) {
	if scoped, ok := service.host.(ports.CloudStreamPluginScopedHost); ok {
		return scoped.PluginSearch(ctx, plugin, providerID, keyword, page)
	}
	if scoped, ok := service.pluginHost.(ports.CloudStreamPluginScopedHost); ok {
		return scoped.PluginSearch(ctx, plugin, providerID, keyword, page)
	}
	return service.host.Search(ctx, providerID, keyword, page)
}

// MediaDetail 校验作品地址并调用来源所属插件读取详情。
func (service *Service) MediaDetail(ctx context.Context, sourceID, url string) (domain.MediaDetail, error) {
	if strings.TrimSpace(url) == "" || strings.TrimSpace(url) != url || len(url) > maxMediaURLBytes {
		return domain.MediaDetail{}, domain.NewError(domain.ErrValidation, "作品地址无效", nil)
	}
	source, plugin, err := service.resolveEnabledSource(ctx, sourceID)
	if err != nil {
		return domain.MediaDetail{}, err
	}
	if service.host == nil {
		return domain.MediaDetail{}, domain.NewError(domain.ErrHostUnavailable, "动漫宿主未配置", errors.New("CloudStream 宿主未配置"))
	}
	cacheKey := mediaDetailCacheKey(sourceID, source.ProviderKey, url, plugin)
	if cached, ok := service.detailCache.Get(cacheKey); ok {
		return cloneMediaDetail(cached), nil
	}
	detail, err := service.mediaForPlugin(ctx, plugin, source.ProviderKey, url)
	if err != nil {
		return domain.MediaDetail{}, normalizeHostError(err)
	}
	if detail.Tags == nil {
		detail.Tags = []string{}
	}
	if detail.Episodes == nil {
		detail.Episodes = []domain.Episode{}
	}
	detail.WorkKey = domain.WorkKey(sourceID, url)
	detail.Episodes = domain.AssignEpisodeKeys(detail.Episodes)
	if service.parityStore != nil {
		work := domain.Work{
			SourceID: sourceID, WorkKey: detail.WorkKey, WorkURL: url, Title: detail.Name,
			PosterURL: detail.PosterURL, Type: detail.Type, UpdatedAt: service.timestamp(),
		}
		if err = service.parityStore.UpsertWork(ctx, work); err != nil {
			return domain.MediaDetail{}, err
		}
	}
	if cacheableMediaDetail(detail) {
		service.detailCache.Set(cacheKey, cloneMediaDetail(detail))
	}
	return cloneMediaDetail(detail), nil
}

func (service *Service) mediaForPlugin(ctx context.Context, plugin domain.Plugin, providerID, url string) (domain.MediaDetail, error) {
	if scoped, ok := service.host.(ports.CloudStreamPluginScopedHost); ok {
		return scoped.PluginMedia(ctx, plugin, providerID, url)
	}
	if scoped, ok := service.pluginHost.(ports.CloudStreamPluginScopedHost); ok {
		return scoped.PluginMedia(ctx, plugin, providerID, url)
	}
	return service.host.Media(ctx, providerID, url)
}

func normalizeHostError(err error) error {
	if err == nil {
		return nil
	}
	var failure *domain.Error
	if errors.As(err, &failure) {
		return err
	}
	for _, kind := range []error{
		domain.ErrHostUnavailable, domain.ErrPluginNotFound, domain.ErrPluginLoad, domain.ErrCatalogInvalid,
		domain.ErrCatalogUnavailable, domain.ErrDownloadRestricted, domain.ErrPackageHash,
		domain.ErrNoPlayableStream, domain.ErrValidation,
	} {
		if errors.Is(err, kind) {
			return err
		}
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return domain.NewError(domain.ErrHostUnavailable, "动漫宿主响应超时", err)
	}
	return domain.NewError(domain.ErrHostUnavailable, "", err)
}
