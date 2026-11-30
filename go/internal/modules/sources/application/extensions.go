package application

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"sync"
	"time"

	"comicatlas.local/backend/internal/modules/sources/application/ports"
	"comicatlas.local/backend/internal/modules/sources/domain"
)

var (
	// ErrRepositoryKeyChanged 表示仓库签名指纹变化，需要显式确认。
	ErrRepositoryKeyChanged = errors.New("扩展仓库签名指纹已变化")
	// ErrUnknownExtension 表示扩展包未安装或不在目录中。
	ErrUnknownExtension = errors.New("扩展包不存在")
)

// MihonSourceFactory 为一个已安装来源创建适配器；由 bootstrap 注入。
type MihonSourceFactory func(extension domain.MihonExtension, source domain.MihonInstalledSource) (Source, error)

// Extensions 管理扩展目录、安装、卸载与来源注册。
type Extensions struct {
	changes       sync.Mutex
	registry      *Registry
	store         ports.ExtensionStore
	host          ports.MihonHost
	catalog       ports.MihonCatalog
	fetcher       ports.MihonPackageFetcher
	tasks         ports.MihonInstallTasks
	factory       MihonSourceFactory
	repositoryURL string
}

// NewExtensions 组装扩展管理服务。
func NewExtensions(registry *Registry, repositoryURL string, store ports.ExtensionStore, host ports.MihonHost, catalog ports.MihonCatalog, fetcher ports.MihonPackageFetcher, tasks ports.MihonInstallTasks, factory MihonSourceFactory) *Extensions {
	return &Extensions{registry: registry, repositoryURL: repositoryURL, store: store, host: host, catalog: catalog, fetcher: fetcher, tasks: tasks, factory: factory}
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

// RepositoryStatus 返回本地确认的仓库地址与签名指纹；不发网络请求。
func (extensions *Extensions) RepositoryStatus(ctx context.Context) (domain.MihonRepositoryStatus, error) {
	fingerprint, found, err := extensions.store.Repository(ctx)
	if err != nil {
		return domain.MihonRepositoryStatus{}, err
	}
	return domain.MihonRepositoryStatus{URL: extensions.repositoryURL, Fingerprint: fingerprint, Confirmed: found}, nil
}

// CatalogStatus 读取目录并报告确认状态；指纹变化时返回目录与 ErrRepositoryKeyChanged。
func (extensions *Extensions) CatalogStatus(ctx context.Context) (domain.MihonCatalog, domain.MihonRepositoryStatus, error) {
	catalog, err := extensions.Catalog(ctx)
	status := domain.MihonRepositoryStatus{URL: extensions.repositoryURL, Fingerprint: catalog.Fingerprint}
	switch {
	case errors.Is(err, ErrRepositoryKeyChanged):
		return catalog, status, err
	case err != nil:
		return domain.MihonCatalog{}, status, err
	}
	stored, found, storeErr := extensions.store.Repository(ctx)
	if storeErr != nil {
		return domain.MihonCatalog{}, status, storeErr
	}
	status.Confirmed = found && stored == catalog.Fingerprint
	return catalog, status, nil
}

// Catalog 读取目录并固化首次看到的仓库签名指纹；变化时要求确认。
func (extensions *Extensions) Catalog(ctx context.Context) (domain.MihonCatalog, error) {
	catalog, err := extensions.catalog.Fetch(ctx)
	if err != nil {
		if ctx.Err() != nil {
			return domain.MihonCatalog{}, ctx.Err()
		}
		return domain.MihonCatalog{}, fmt.Errorf("%w: %w", ErrUpstream, err)
	}
	stored, found, err := extensions.store.Repository(ctx)
	if err != nil {
		return domain.MihonCatalog{}, err
	}
	if !found {
		if err = extensions.store.SaveRepository(ctx, catalog.Fingerprint); err != nil {
			return domain.MihonCatalog{}, err
		}
		return catalog, nil
	}
	if stored != catalog.Fingerprint {
		return catalog, ErrRepositoryKeyChanged
	}
	return catalog, nil
}

// ConfirmRepository 显式接受新的仓库签名指纹。
func (extensions *Extensions) ConfirmRepository(ctx context.Context, fingerprint string) error {
	if fingerprint == "" {
		return ErrRepositoryKeyChanged
	}
	return extensions.store.SaveRepository(ctx, fingerprint)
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
	previous, err := extensions.Installed(ctx)
	if err != nil {
		return err
	}
	path, hash, err := extensions.fetcher.Download(ctx, entry.APKURL)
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
	record := domain.MihonExtension{PackageName: packageName, VersionCode: versionCode, Fingerprint: catalog.Fingerprint, APKPath: path, APKSHA256: hash, InstalledAt: time.Now().UTC().Format(time.RFC3339Nano)}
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
	if installed.SignerSHA256 != catalog.Fingerprint {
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
		sourceID := "mihon-" + strconv.FormatInt(source.ID, 10)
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
