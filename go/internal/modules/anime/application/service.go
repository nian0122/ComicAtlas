// Package application 编排动漫仓库、插件安装与宿主调用。
package application

import (
	"errors"
	"log/slog"
	"path/filepath"
	"sync"
	"time"

	"comicatlas.local/backend/internal/modules/anime/application/ports"
	"comicatlas.local/backend/internal/modules/anime/domain"
	"comicatlas.local/backend/internal/modules/anime/internal/imageproxy"
	"comicatlas.local/backend/internal/modules/anime/internal/playbackproxy"
	"comicatlas.local/backend/internal/platform/ttlmap"
)

// DefaultMaxPackageBytes 是 MVP 插件包下载上限。
const DefaultMaxPackageBytes int64 = 128 << 20

// ErrRepositoryExists 表示重复添加同一仓库地址。
var ErrRepositoryExists = errors.New("动漫仓库已存在")

// Dependencies 是动漫应用服务的显式依赖。
type Dependencies struct {
	Store              ports.AnimeStore
	Catalog            ports.CatalogFetcher
	Packages           ports.PackageFetcher
	Host               ports.CloudStreamHost
	PluginHost         ports.CloudStreamPluginHost
	Tasks              ports.InstallTasks
	Playback           *playbackproxy.Service
	Images             *imageproxy.Service
	SourcesTimeout     time.Duration
	SourcesParallelism int
	DataDirectory      string
	Now                func() time.Time
	MaxPackageBytes    int64
	Logger             *slog.Logger
}

// Service 是动漫仓库、插件与安装任务的应用服务。
type Service struct {
	store              ports.AnimeStore
	settingsStore      ports.SourceSettingsStore
	parityStore        ports.ParityStore
	catalog            ports.CatalogFetcher
	packages           ports.PackageFetcher
	host               ports.CloudStreamHost
	pluginHost         ports.CloudStreamPluginHost
	tasks              ports.InstallTasks
	playback           *playbackproxy.Service
	images             *imageproxy.Service
	sourcesTimeout     time.Duration
	sourcesParallelism int
	dataDirectory      string
	now                func() time.Time
	maxPackageBytes    int64
	logger             *slog.Logger
	mu                 sync.Mutex
	repositoryMu       sync.Mutex
	pluginLocks        map[string]*sync.Mutex
	generations        map[string]uint64
	removing           map[string]bool
	homeCache          *ttlmap.Cache[string, domain.HomeResult]
	detailCache        *ttlmap.Cache[string, domain.MediaDetail]
}

// New 校验必需依赖并创建应用服务；未配置宿主时仍可构造以支持仓库目录查询。
func New(dependencies Dependencies) (*Service, error) {
	if dependencies.Store == nil {
		return nil, errors.New("动漫服务缺少持久化存储")
	}
	if dependencies.DataDirectory == "" || !filepath.IsAbs(dependencies.DataDirectory) {
		return nil, errors.New("动漫数据目录必须为绝对路径")
	}
	now := dependencies.Now
	if now == nil {
		now = time.Now
	}
	maxPackageBytes := dependencies.MaxPackageBytes
	if maxPackageBytes <= 0 {
		maxPackageBytes = DefaultMaxPackageBytes
	}
	pluginHost := dependencies.PluginHost
	if pluginHost == nil {
		if candidate, ok := dependencies.Host.(ports.CloudStreamPluginHost); ok {
			pluginHost = candidate
		}
	}
	logger := dependencies.Logger
	if logger == nil {
		logger = slog.Default()
	}
	sourcesTimeout := dependencies.SourcesTimeout
	if sourcesTimeout <= 0 {
		sourcesTimeout = DefaultSourcesTimeout
	}
	sourcesParallelism := dependencies.SourcesParallelism
	if sourcesParallelism <= 0 {
		sourcesParallelism = DefaultSourcesParallelism
	}
	settingsStore, _ := dependencies.Store.(ports.SourceSettingsStore)
	parityStore, _ := dependencies.Store.(ports.ParityStore)
	service := &Service{
		store: dependencies.Store, settingsStore: settingsStore, parityStore: parityStore, catalog: dependencies.Catalog, packages: dependencies.Packages,
		host: dependencies.Host, pluginHost: pluginHost, tasks: dependencies.Tasks,
		playback: dependencies.Playback, images: dependencies.Images,
		sourcesTimeout: sourcesTimeout, sourcesParallelism: sourcesParallelism,
		dataDirectory: filepath.Clean(dependencies.DataDirectory), now: now, maxPackageBytes: maxPackageBytes,
		logger: logger, pluginLocks: map[string]*sync.Mutex{}, generations: map[string]uint64{}, removing: map[string]bool{},
	}
	service.homeCache = ttlmap.New[string, domain.HomeResult](discoveryCacheTTL, homeCacheMaxEntries, func() time.Time { return service.now() })
	service.detailCache = ttlmap.New[string, domain.MediaDetail](discoveryCacheTTL, mediaDetailCacheMaxEntries, func() time.Time { return service.now() })
	return service, nil
}

// Host 返回已组装的宿主客户端，供上层发现与状态接口复用。
func (service *Service) Host() ports.CloudStreamHost {
	return service.host
}

func (service *Service) timestamp() string {
	return service.now().UTC().Format(time.RFC3339)
}

func (service *Service) lockPlugin(pluginID string) func() {
	service.mu.Lock()
	lock := service.pluginLocks[pluginID]
	if lock == nil {
		lock = &sync.Mutex{}
		service.pluginLocks[pluginID] = lock
	}
	service.mu.Unlock()
	lock.Lock()
	return lock.Unlock
}

// beginInstall 在等待插件互斥锁前记录卸载代次；卸载意图出现后安装必须中止。
func (service *Service) beginInstall(pluginID string) (uint64, error) {
	service.mu.Lock()
	defer service.mu.Unlock()
	if service.removing[pluginID] {
		return 0, domain.NewError(domain.ErrPluginNotFound, "插件正在卸载", errors.New("插件正在卸载"))
	}
	return service.generations[pluginID], nil
}

func (service *Service) installStillValid(pluginID string, generation uint64) bool {
	service.mu.Lock()
	defer service.mu.Unlock()
	return !service.removing[pluginID] && service.generations[pluginID] == generation
}

func (service *Service) markRemoving(pluginID string) func() {
	service.mu.Lock()
	service.removing[pluginID] = true
	service.generations[pluginID]++
	service.mu.Unlock()
	return func() {
		service.mu.Lock()
		service.removing[pluginID] = false
		service.mu.Unlock()
	}
}

func (service *Service) uninstalledError() error {
	return domain.NewError(domain.ErrPluginNotFound, "插件已卸载或正在卸载", errors.New("插件已卸载或正在卸载"))
}
