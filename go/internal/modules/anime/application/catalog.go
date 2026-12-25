package application

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/url"
	"strings"

	"comicatlas.local/backend/internal/modules/anime/domain"
)

func validateRepositoryURL(raw string) error {
	if raw == "" || strings.TrimSpace(raw) != raw || len(raw) > 2048 {
		return errors.New("仓库地址无效")
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "https" || parsed.Hostname() == "" || parsed.User != nil || parsed.Opaque != "" ||
		parsed.RawQuery != "" || parsed.ForceQuery || parsed.Fragment != "" {
		return errors.New("仓库地址必须为不含凭据、查询与片段的 HTTPS 地址")
	}
	return nil
}

// AddRepository 校验并实时拉取仓库清单，成功后保存仓库元数据。
func (service *Service) AddRepository(ctx context.Context, rawURL string) (domain.Repository, error) {
	if err := validateRepositoryURL(rawURL); err != nil {
		return domain.Repository{}, domain.NewError(domain.ErrCatalogInvalid, "", err)
	}
	// 管理端仓库添加串行执行，避免并发重复请求都通过判重后各自拉取并成功写入。
	service.repositoryMu.Lock()
	defer service.repositoryMu.Unlock()
	repositories, err := service.store.ListRepositories(ctx)
	if err != nil {
		return domain.Repository{}, err
	}
	for _, existing := range repositories {
		if existing.URL == rawURL {
			return domain.Repository{}, ErrRepositoryExists
		}
	}
	if service.catalog == nil {
		return domain.Repository{}, domain.NewError(domain.ErrCatalogInvalid, "动漫仓库目录未配置", errors.New("目录拉取器未配置"))
	}
	catalog, err := service.catalog.Fetch(ctx, rawURL)
	if err != nil {
		return domain.Repository{}, err
	}
	name := strings.TrimSpace(catalog.Name)
	if name == "" {
		parsed, _ := url.Parse(rawURL)
		name = parsed.Hostname()
	}
	digest := sha256.Sum256([]byte(rawURL))
	repository := domain.Repository{
		ID: hex.EncodeToString(digest[:]), URL: rawURL, Name: name, IconURL: catalog.IconURL, AddedAt: service.timestamp(),
	}
	if err = service.store.UpsertRepository(ctx, repository); err != nil {
		return domain.Repository{}, err
	}
	return repository, nil
}

// RemoveRepository 删除仓库元数据；已安装插件保留并失去更新来源。
func (service *Service) RemoveRepository(ctx context.Context, id string) error {
	return service.store.RemoveRepository(ctx, id)
}

// ListRepositories 返回已保存仓库，不访问网络。
func (service *Service) ListRepositories(ctx context.Context) ([]domain.Repository, error) {
	return service.store.ListRepositories(ctx)
}

// FetchCatalog 实时合并所有仓库目录；单个仓库失败只记录安全错误文本。
func (service *Service) FetchCatalog(ctx context.Context) (domain.Catalog, error) {
	result := domain.Catalog{Repositories: make([]domain.CatalogRepository, 0), Plugins: make([]domain.CatalogPlugin, 0)}
	repositories, err := service.store.ListRepositories(ctx)
	if err != nil {
		return result, err
	}
	installedPlugins, err := service.store.ListPlugins(ctx)
	if err != nil {
		return result, err
	}
	installed := make(map[string]domain.Plugin, len(installedPlugins))
	for _, plugin := range installedPlugins {
		installed[plugin.ID] = plugin
	}
	if len(repositories) > 0 && service.catalog == nil {
		return result, domain.NewError(domain.ErrCatalogInvalid, "动漫仓库目录未配置", errors.New("目录拉取器未配置"))
	}
	for _, repository := range repositories {
		entry := domain.CatalogRepository{ID: repository.ID, URL: repository.URL, Name: repository.Name, IconURL: repository.IconURL}
		if err = ctx.Err(); err != nil {
			entry.Error = domain.PublicMessage(domain.NewError(domain.ErrCatalogUnavailable, "", err))
			result.Repositories = append(result.Repositories, entry)
			continue
		}
		catalog, fetchErr := service.catalog.Fetch(ctx, repository.URL)
		if fetchErr != nil {
			entry.Error = domain.PublicMessage(fetchErr)
			result.Repositories = append(result.Repositories, entry)
			continue
		}
		if entry.Name == "" {
			entry.Name = catalog.Name
		}
		if entry.IconURL == "" {
			entry.IconURL = catalog.IconURL
		}
		result.Repositories = append(result.Repositories, entry)
		for _, catalogEntry := range catalog.Entries {
			catalogEntry.RepositoryID = repository.ID
			item := domain.CatalogPlugin{CatalogEntry: catalogEntry}
			if plugin, exists := installed[catalogEntry.ID]; exists {
				item.Installed = true
				item.HasUpdate = plugin.Version != catalogEntry.Version
			}
			result.Plugins = append(result.Plugins, item)
		}
	}
	return result, nil
}

// findCatalogEntry 重新读取所有仓库实时目录，确认仓库与目标插件条目仍然存在。
func (service *Service) findCatalogEntry(ctx context.Context, pluginID string) (domain.CatalogEntry, error) {
	if service.catalog == nil {
		return domain.CatalogEntry{}, domain.NewError(domain.ErrCatalogInvalid, "动漫仓库目录未配置", errors.New("目录拉取器未配置"))
	}
	repositories, err := service.store.ListRepositories(ctx)
	if err != nil {
		return domain.CatalogEntry{}, err
	}
	var lastErr error
	fetched := false
	for _, repository := range repositories {
		if err = ctx.Err(); err != nil {
			return domain.CatalogEntry{}, domain.NewError(domain.ErrCatalogUnavailable, "", err)
		}
		catalog, fetchErr := service.catalog.Fetch(ctx, repository.URL)
		if fetchErr != nil {
			lastErr = fetchErr
			continue
		}
		fetched = true
		for _, entry := range catalog.Entries {
			if entry.ID == pluginID {
				entry.RepositoryID = repository.ID
				return entry, nil
			}
		}
	}
	if !fetched && lastErr != nil {
		return domain.CatalogEntry{}, lastErr
	}
	return domain.CatalogEntry{}, domain.NewError(domain.ErrPluginNotFound, "", errors.New("目录中不存在该插件"))
}
