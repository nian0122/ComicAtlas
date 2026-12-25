// Package bootstrap 组装动漫模块的仓库目录、插件下载、宿主 supervisor 与应用服务。
package bootstrap

import (
	"errors"
	"log/slog"
	"net/url"
	"path/filepath"
	"time"

	"comicatlas.local/backend/internal/modules/anime/application"
	"comicatlas.local/backend/internal/modules/anime/application/ports"
	"comicatlas.local/backend/internal/modules/anime/internal/cloudstreamhost"
	"comicatlas.local/backend/internal/modules/anime/internal/cloudstreamrepo"
	"comicatlas.local/backend/internal/modules/anime/internal/imageproxy"
	"comicatlas.local/backend/internal/modules/anime/internal/packagefetch"
	"comicatlas.local/backend/internal/modules/anime/internal/playbackproxy"
	"comicatlas.local/backend/internal/platform/imagecache"
	"comicatlas.local/backend/internal/platform/outbound"
)

// Options 是动漫运行时组件所需的存储、任务与宿主配置。
type Options struct {
	Store           ports.AnimeStore
	Tasks           ports.InstallTasks
	DataDirectory   string
	JarPath         string
	JavaPath        string
	MaxPackageBytes int64
	StartTimeout    time.Duration
	CallTimeout     time.Duration
	StreamsTimeout  time.Duration
	Proxy           *url.URL
	ImageCache      imagecache.Store
	Logger          *slog.Logger
}

// Runtime 持有动漫应用服务与可关闭的宿主 supervisor。
type Runtime struct {
	Service    *application.Service
	supervisor *cloudstreamhost.Supervisor
	client     *outbound.Client
	playback   *playbackproxy.Service
	images     *imageproxy.Service
}

// Close 停止全部动漫插件宿主进程。
func (runtime *Runtime) Close() error {
	if runtime == nil || runtime.supervisor == nil {
		return nil
	}
	return runtime.supervisor.Close()
}

// New 组装动漫运行时；JAR 为空时仍返回可用的仓库目录服务与明确的未配置状态。
func New(options Options) (*Runtime, error) {
	if options.Store == nil {
		return nil, errors.New("动漫运行时缺少持久化存储")
	}
	client, err := outbound.New(outbound.Options{
		AnyHost: true, HTTPSOnly: true, Timeout: 30 * time.Second, MaxBytes: 8 << 20,
		MaxImageBytes: options.MaxPackageBytes, StreamTimeout: 5 * time.Minute, MaxConcurrent: 2,
		Proxy: options.Proxy,
	})
	if err != nil {
		return nil, err
	}
	tempDirectory := filepath.Join(options.DataDirectory, "tmp")
	supervisor, err := cloudstreamhost.NewSupervisor(supervisorOptions(options))
	if err != nil {
		return nil, err
	}
	playback, err := playbackproxy.New(playbackproxy.Options{Proxy: options.Proxy})
	if err != nil {
		_ = supervisor.Close()
		return nil, err
	}
	images, err := imageproxy.New(imageproxy.Options{Proxy: options.Proxy, Store: options.ImageCache})
	if err != nil {
		_ = supervisor.Close()
		return nil, err
	}
	service, err := application.New(application.Dependencies{
		Store: options.Store, Catalog: cloudstreamrepo.New(client), Packages: packagefetch.New(client, tempDirectory),
		Host: supervisor, PluginHost: supervisor, Tasks: options.Tasks, Playback: playback, Images: images,
		DataDirectory: options.DataDirectory, MaxPackageBytes: options.MaxPackageBytes,
		Logger: options.Logger,
	})
	if err != nil {
		_ = supervisor.Close()
		return nil, err
	}
	return &Runtime{Service: service, supervisor: supervisor, client: client, playback: playback, images: images}, nil
}

func supervisorOptions(options Options) cloudstreamhost.Options {
	return cloudstreamhost.Options{
		Launcher: cloudstreamhost.ProcessLauncher{}, JavaPath: options.JavaPath, JarPath: options.JarPath,
		DataDirectory: options.DataDirectory, Store: options.Store, Proxy: options.Proxy,
		StartTimeout: options.StartTimeout, CallTimeout: options.CallTimeout, StreamsTimeout: options.StreamsTimeout,
		Logger: options.Logger,
	}
}
