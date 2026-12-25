package application

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"comicatlas.local/backend/internal/modules/sources/application/ports"
	"comicatlas.local/backend/internal/modules/sources/domain"
	"comicatlas.local/backend/internal/platform/ttlmap"
)

var (
	// ErrRepositoryKeyChanged 表示仓库签名指纹变化，需要显式确认。
	ErrRepositoryKeyChanged = errors.New("扩展仓库签名指纹已变化")
	// ErrUnknownExtension 表示扩展包未安装或不在目录中。
	ErrUnknownExtension = errors.New("扩展包不存在")
	// ErrRepositoryExists 表示同一地址的扩展仓库已存在。
	ErrRepositoryExists = errors.New("扩展仓库已存在")
	// ErrRepositoryInvalid 表示仓库地址或仓库内容无效。
	ErrRepositoryInvalid = errors.New("扩展仓库无效")
)

// MihonSourceFactory 为一个已安装来源创建适配器；由 bootstrap 注入。
type MihonSourceFactory func(extension domain.MihonExtension, source domain.MihonInstalledSource) (Source, error)

// Extensions 管理扩展目录、安装、卸载与来源注册。
type Extensions struct {
	changes            sync.Mutex
	registry           *Registry
	store              ports.ExtensionStore
	host               ports.MihonHost
	catalog            ports.MihonCatalog
	fetcher            ports.MihonPackageFetcher
	tasks              ports.MihonInstallTasks
	factory            MihonSourceFactory
	now                func() time.Time
	catalogStatusCache *ttlmap.Cache[string, domain.MihonCatalog]
}

const (
	mihonCatalogStatusTTL = 2 * time.Minute
	mihonCatalogStatusKey = "status"
)

// NewExtensions 组装扩展管理服务。
func NewExtensions(registry *Registry, store ports.ExtensionStore, host ports.MihonHost, catalog ports.MihonCatalog, fetcher ports.MihonPackageFetcher, tasks ports.MihonInstallTasks, factory MihonSourceFactory) *Extensions {
	extensions := &Extensions{registry: registry, store: store, host: host, catalog: catalog, fetcher: fetcher, tasks: tasks, factory: factory, now: time.Now}
	extensions.catalogStatusCache = ttlmap.New[string, domain.MihonCatalog](mihonCatalogStatusTTL, 1, func() time.Time { return extensions.now() })
	return extensions
}

// HostStatus 探测宿主可用性；启动失败返回状态与原因，由管理页展示而不阻止服务运行。
func (extensions *Extensions) HostStatus(ctx context.Context) domain.MihonHostStatus {
	status := domain.MihonHostStatus{State: "unavailable", Protocol: extensions.host.Protocol()}
	if err := extensions.host.Start(ctx); err != nil {
		status.Error = err.Error()
		return status
	}
	if !extensions.host.Healthy(ctx) {
		status.Error = "宿主健康检查失败"
		return status
	}
	status.State = "ready"
	status.Protocol = extensions.host.Protocol()
	return status
}

// Repositories 返回本地仓库记录；状态接口不访问网络。
func (extensions *Extensions) Repositories(ctx context.Context) ([]domain.MihonRepositoryStatus, error) {
	repositories, err := extensions.store.ListRepositories(ctx)
	if err != nil {
		return nil, err
	}
	statuses := make([]domain.MihonRepositoryStatus, 0, len(repositories))
	for _, repository := range repositories {
		statuses = append(statuses, domain.MihonRepositoryStatus{
			ID: domain.RepositoryID(repository.URL), URL: repository.URL, Name: repository.Name,
			Fingerprint: repository.Fingerprint, Confirmed: true,
		})
	}
	return statuses, nil
}

// AddRepository 校验地址与目录后保存仓库。
func (extensions *Extensions) AddRepository(ctx context.Context, rawURL string) (domain.MihonRepositoryStatus, error) {
	repositoryURL, err := normalizeRepositoryURL(rawURL)
	if err != nil {
		return domain.MihonRepositoryStatus{}, fmt.Errorf("%w: %v", ErrRepositoryInvalid, err)
	}
	repositories, err := extensions.store.ListRepositories(ctx)
	if err != nil {
		return domain.MihonRepositoryStatus{}, err
	}
	for _, repository := range repositories {
		if repository.URL == repositoryURL {
			return domain.MihonRepositoryStatus{}, ErrRepositoryExists
		}
	}
	fetched, err := extensions.catalog.Fetch(ctx, repositoryURL)
	if err != nil {
		if errors.Is(err, domain.ErrCatalogInvalid) {
			return domain.MihonRepositoryStatus{}, fmt.Errorf("%w: %v", ErrRepositoryInvalid, err)
		}
		return domain.MihonRepositoryStatus{}, fmt.Errorf("%w: %w", ErrUpstream, err)
	}
	record := domain.MihonRepository{
		URL: repositoryURL, Name: fetched.Name, Fingerprint: fetched.Fingerprint,
		AddedAt: time.Now().UTC().Format(time.RFC3339Nano),
	}
	if err = extensions.store.AddRepository(ctx, record); err != nil {
		return domain.MihonRepositoryStatus{}, err
	}
	extensions.invalidateCatalogStatus()
	return domain.MihonRepositoryStatus{
		ID: domain.RepositoryID(record.URL), URL: record.URL, Name: record.Name,
		Fingerprint: record.Fingerprint, Confirmed: true,
	}, nil
}

// RemoveRepository 删除仓库记录；已安装扩展保持不变。
func (extensions *Extensions) RemoveRepository(ctx context.Context, id string) error {
	repositories, err := extensions.store.ListRepositories(ctx)
	if err != nil {
		return err
	}
	for _, repository := range repositories {
		if domain.RepositoryID(repository.URL) == id {
			if err := extensions.store.RemoveRepository(ctx, repository.URL); err != nil {
				return err
			}
			extensions.invalidateCatalogStatus()
			return nil
		}
	}
	return ports.ErrRepositoryNotFound
}

// ConfirmRepository 接受仓库的新签名指纹。
func (extensions *Extensions) ConfirmRepository(ctx context.Context, id, fingerprint string) error {
	if fingerprint == "" {
		return ErrRepositoryKeyChanged
	}
	repositories, err := extensions.store.ListRepositories(ctx)
	if err != nil {
		return err
	}
	for _, repository := range repositories {
		if domain.RepositoryID(repository.URL) == id {
			if err := extensions.store.SaveRepositoryFingerprint(ctx, repository.URL, fingerprint); err != nil {
				return err
			}
			extensions.invalidateCatalogStatus()
			return nil
		}
	}
	return ports.ErrRepositoryNotFound
}

// CatalogStatus 并行读取全部仓库并合并目录；单个仓库失败通过状态返回。
func (extensions *Extensions) CatalogStatus(ctx context.Context) (domain.MihonCatalog, error) {
	if cached, ok := extensions.catalogStatusCache.Get(mihonCatalogStatusKey); ok {
		return cloneMihonCatalog(cached), nil
	}
	catalog, err := extensions.catalogSnapshot(ctx)
	if err != nil {
		return domain.MihonCatalog{}, err
	}
	cacheable := len(catalog.Repositories) > 0
	for _, repository := range catalog.Repositories {
		if repository.Error != "" {
			cacheable = false
			break
		}
	}
	if cacheable {
		extensions.catalogStatusCache.Set(mihonCatalogStatusKey, cloneMihonCatalog(catalog))
	}
	return catalog, nil
}

func (extensions *Extensions) invalidateCatalogStatus() {
	extensions.catalogStatusCache.Delete(mihonCatalogStatusKey)
}

func cloneMihonCatalog(catalog domain.MihonCatalog) domain.MihonCatalog {
	if catalog.Repositories != nil {
		catalog.Repositories = append([]domain.MihonRepositoryStatus{}, catalog.Repositories...)
	}
	if catalog.Extensions != nil {
		extensions := make([]domain.MihonCatalogExtension, len(catalog.Extensions))
		for index, extension := range catalog.Extensions {
			if extension.Sources != nil {
				extension.Sources = append([]domain.MihonCatalogSource{}, extension.Sources...)
			}
			extensions[index] = extension
		}
		catalog.Extensions = extensions
	}
	return catalog
}

// Catalog 供安装使用，与 CatalogStatus 使用同一份实时快照。
func (extensions *Extensions) Catalog(ctx context.Context) (domain.MihonCatalog, error) {
	return extensions.catalogSnapshot(ctx)
}

func (extensions *Extensions) catalogSnapshot(ctx context.Context) (domain.MihonCatalog, error) {
	stored, err := extensions.store.ListRepositories(ctx)
	if err != nil {
		return domain.MihonCatalog{}, err
	}
	results := make([]domain.MihonRepositoryCatalog, len(stored))
	failures := make([]error, len(stored))
	var wait sync.WaitGroup
	for index, repository := range stored {
		wait.Add(1)
		go func(index int, repository domain.MihonRepository) {
			defer wait.Done()
			results[index], failures[index] = extensions.catalog.Fetch(ctx, repository.URL)
		}(index, repository)
	}
	wait.Wait()
	catalog := domain.MihonCatalog{Repositories: make([]domain.MihonRepositoryStatus, 0, len(stored))}
	indexByPackage := map[string]int{}
	for index, repository := range stored {
		status := domain.MihonRepositoryStatus{
			ID: domain.RepositoryID(repository.URL), URL: repository.URL, Name: repository.Name,
			Fingerprint: repository.Fingerprint, Confirmed: true,
		}
		if failures[index] != nil {
			status.Error = failures[index].Error()
		} else {
			fetched := results[index]
			if fetched.Name != "" {
				status.Name = fetched.Name
			}
			status.Fingerprint = fetched.Fingerprint
			status.Confirmed = fetched.Fingerprint == repository.Fingerprint
			for _, entry := range fetched.Extensions {
				entry.RepositoryURL = repository.URL
				if position, ok := indexByPackage[entry.PackageName]; ok {
					if entry.VersionCode > catalog.Extensions[position].VersionCode {
						catalog.Extensions[position] = entry
					}
					continue
				}
				indexByPackage[entry.PackageName] = len(catalog.Extensions)
				catalog.Extensions = append(catalog.Extensions, entry)
			}
		}
		catalog.Repositories = append(catalog.Repositories, status)
	}
	return catalog, nil
}

func normalizeRepositoryURL(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	parsed, err := url.Parse(trimmed)
	if err != nil || parsed.Scheme != "https" || parsed.Hostname() == "" {
		return "", errors.New("请提供 HTTPS 仓库地址")
	}
	// 拒绝 userinfo 与空查询分隔符，避免凭据被写入仓库记录或伪装出未知查询。
	if parsed.User != nil || parsed.ForceQuery || parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", errors.New("仓库地址不能包含凭据、查询参数或片段")
	}
	switch {
	case strings.HasSuffix(parsed.Path, "/index.min.json"):
		parsed.Path = strings.TrimSuffix(parsed.Path, "/index.min.json") + "/repo.json"
	case strings.HasSuffix(parsed.Path, "/repo.json"),
		strings.HasSuffix(parsed.Path, "/index.pb"),
		strings.HasSuffix(parsed.Path, "/index.json"):
	default:
		return "", errors.New("请提供 repo.json、index.min.json、index.pb 或 index.json 地址")
	}
	return parsed.String(), nil
}

// Installed 返回已安装扩展。
func (extensions *Extensions) Installed(ctx context.Context) ([]domain.MihonExtension, error) {
	return extensions.store.ListExtensions(ctx)
}

// SubmitInstall 在目录中定位扩展并受理安装任务。
func (extensions *Extensions) SubmitInstall(ctx context.Context, packageName string) (string, error) {
	catalog, err := extensions.Catalog(ctx)
	if err != nil {
		return "", err
	}
	entry, ok := findCatalogExtension(catalog, packageName)
	if !ok {
		return "", ErrUnknownExtension
	}
	status, ok := findCatalogRepository(catalog, entry.RepositoryURL)
	if !ok || !status.Confirmed {
		return "", ErrRepositoryKeyChanged
	}
	return extensions.tasks.CreateInstall(ctx, packageName, entry.VersionCode)
}

// Install 下载、校验并加载扩展，随后注册来源。
func (extensions *Extensions) Install(ctx context.Context, packageName string, versionCode int64) (err error) {
	extensions.changes.Lock()
	defer extensions.changes.Unlock()
	catalog, err := extensions.Catalog(ctx)
	if err != nil {
		return err
	}
	entry, ok := findCatalogExtension(catalog, packageName)
	if !ok {
		return ErrUnknownExtension
	}
	if entry.VersionCode != versionCode {
		return domain.ErrCatalogMismatch
	}
	status, ok := findCatalogRepository(catalog, entry.RepositoryURL)
	if !ok || !status.Confirmed {
		return ErrRepositoryKeyChanged
	}
	previous, err := extensions.Installed(ctx)
	if err != nil {
		return err
	}
	path, hash, err := extensions.fetcher.Download(ctx, entry.APKURL, entry.RepositoryURL)
	if err != nil {
		return err
	}
	var old domain.MihonExtension
	for _, item := range previous {
		if item.APKSHA256 == hash && item.PackageName != packageName {
			return domain.ErrCatalogMismatch
		}
		if item.PackageName == packageName {
			old = item
		}
	}
	record := domain.MihonExtension{
		PackageName: packageName, VersionCode: versionCode, Fingerprint: status.Fingerprint,
		APKPath: path, APKSHA256: hash, InstalledAt: time.Now().UTC().Format(time.RFC3339Nano),
		Name: entry.Name, IconURL: entry.IconURL, RepositoryURL: entry.RepositoryURL,
	}
	defer func() {
		if err != nil && old.APKSHA256 != hash {
			extensions.discard(ctx, record)
		}
	}()
	installed, err := extensions.host.InstallPackage(ctx, record)
	if err != nil {
		return err
	}
	if installed.PackageName != packageName || installed.VersionCode != versionCode {
		return domain.ErrCatalogMismatch
	}
	if installed.SignerSHA256 != status.Fingerprint {
		return domain.ErrSignatureMismatch
	}
	record.VersionName, record.ExtensionAPI = installed.VersionName, installed.ExtensionAPI
	enabled := map[string]bool{}
	var retired []string
	for _, source := range old.Sources {
		enabled[source.SourceID] = source.Enabled
		retired = append(retired, source.SourceID)
	}
	for _, source := range installed.Sources {
		sourceID := domain.ExtensionSourceID(source.ID)
		state, known := enabled[sourceID]
		if !known {
			state = true
		}
		record.Sources = append(record.Sources, domain.MihonInstalledSource{
			SourceID: sourceID, Name: source.Name, Language: source.Language, Enabled: state,
		})
	}
	entries, err := extensions.entries(record)
	if err != nil {
		return err
	}
	if err = extensions.store.SaveExtension(ctx, record); err != nil {
		return err
	}
	extensions.registry.publish(entries, retired)
	if old.APKSHA256 != "" && old.APKSHA256 != hash {
		extensions.discard(ctx, old)
	}
	return nil
}

// 每个 APK 版本在宿主中有独立地址，清理旧版本不会影响新注册的来源。
func (extensions *Extensions) discard(ctx context.Context, record domain.MihonExtension) {
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	if err := extensions.host.RemovePackage(cleanup, record.APKSHA256); err != nil {
		slog.Warn("清理扩展宿主版本失败", "error", err)
	}
	if err := os.Remove(record.APKPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		slog.Warn("清理扩展包文件失败", "package", record.PackageName)
	}
}

// Remove 卸载扩展并停止注册其来源；已导入媒体与映射保留。
func (extensions *Extensions) Remove(ctx context.Context, packageName string) error {
	extensions.changes.Lock()
	defer extensions.changes.Unlock()
	installed, err := extensions.Installed(ctx)
	if err != nil {
		return err
	}
	for _, extension := range installed {
		if extension.PackageName != packageName {
			continue
		}
		if err = extensions.store.RemoveExtension(ctx, packageName); err != nil {
			slog.Warn("卸载扩展失败", "package", packageName, "stage", "store", "error", err)
			return err
		}
		for _, source := range extension.Sources {
			extensions.registry.Remove(source.SourceID)
		}
		extensions.discard(ctx, extension)
		return nil
	}
	return ErrUnknownExtension
}

// SetSourceEnabled 切换扩展来源的启停。
func (extensions *Extensions) SetSourceEnabled(ctx context.Context, sourceID string, enabled bool) error {
	extensions.changes.Lock()
	defer extensions.changes.Unlock()
	if err := extensions.store.SetSourceEnabled(ctx, sourceID, enabled); err != nil {
		if errors.Is(err, ports.ErrExtensionNotFound) {
			return ErrUnknownSource
		}
		return err
	}
	return extensions.registry.SetEnabled(sourceID, enabled)
}

// Restore 在启动时重新加载已安装扩展并注册来源。
func (extensions *Extensions) Restore(ctx context.Context) error {
	extensions.changes.Lock()
	defer extensions.changes.Unlock()
	installed, err := extensions.Installed(ctx)
	if err != nil {
		return err
	}
	var failures []error
	for _, extension := range installed {
		loaded, loadErr := extensions.host.InstallPackage(ctx, extension)
		if loadErr != nil {
			failures = append(failures, loadErr)
			continue
		}
		if loaded.SignerSHA256 != extension.Fingerprint {
			failures = append(failures, fmt.Errorf("%w: %s", domain.ErrSignatureMismatch, extension.PackageName))
			continue
		}
		entries, loadErr := extensions.entries(extension)
		if loadErr != nil {
			failures = append(failures, loadErr)
			continue
		}
		extensions.registry.publish(entries, nil)
	}
	return errors.Join(failures...)
}

func (extensions *Extensions) entries(extension domain.MihonExtension) ([]registryEntry, error) {
	entries := make([]registryEntry, 0, len(extension.Sources))
	for _, item := range extension.Sources {
		adapter, err := extensions.factory(extension, item)
		if err != nil {
			return nil, err
		}
		entry, err := newRegistryEntry(adapter, item.Enabled)
		if err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	return entries, nil
}

func findCatalogExtension(catalog domain.MihonCatalog, packageName string) (domain.MihonCatalogExtension, bool) {
	for _, entry := range catalog.Extensions {
		if entry.PackageName == packageName {
			return entry, true
		}
	}
	return domain.MihonCatalogExtension{}, false
}

func findCatalogRepository(catalog domain.MihonCatalog, repositoryURL string) (domain.MihonRepositoryStatus, bool) {
	for _, repository := range catalog.Repositories {
		if repository.URL == repositoryURL {
			return repository, true
		}
	}
	return domain.MihonRepositoryStatus{}, false
}
