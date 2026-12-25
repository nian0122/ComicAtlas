package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"time"

	animeapp "comicatlas.local/backend/internal/modules/anime/application"
	animebootstrap "comicatlas.local/backend/internal/modules/anime/bootstrap"
	animedomain "comicatlas.local/backend/internal/modules/anime/domain"
	animesqlite "comicatlas.local/backend/internal/modules/anime/infrastructure/sqlite"
	jobsapp "comicatlas.local/backend/internal/modules/jobs/application"
	jobsports "comicatlas.local/backend/internal/modules/jobs/application/ports"
	jobsdomain "comicatlas.local/backend/internal/modules/jobs/domain"
	"comicatlas.local/backend/internal/platform/config"
	"comicatlas.local/backend/internal/platform/imagecache"
	"comicatlas.local/backend/internal/platform/persistence"
	"comicatlas.local/backend/internal/platform/process"
)

type cloudstreamInstaller interface {
	Install(ctx context.Context, pluginID, version string) error
}

// cloudstreamInstallHandler 执行动漫插件安装任务；严格校验任务载荷后再调用应用服务。
func cloudstreamInstallHandler(installer cloudstreamInstaller) jobsapp.Handler {
	return func(ctx context.Context, task jobsdomain.Task) (jobsports.Completion, error) {
		if task.RequestJSON == nil {
			return jobsports.Completion{}, jobsdomain.NewFailure(jobsdomain.FailureCloudStreamRequest, errors.New("动漫插件安装请求无效"))
		}
		var payload struct {
			PluginID string `json:"pluginId"`
			Version  string `json:"version"`
		}
		decoder := json.NewDecoder(strings.NewReader(*task.RequestJSON))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&payload); err != nil {
			return jobsports.Completion{}, jobsdomain.NewFailure(jobsdomain.FailureCloudStreamRequest, errors.New("动漫插件安装请求无效"))
		}
		var trailing any
		if err := decoder.Decode(&trailing); err != io.EOF {
			return jobsports.Completion{}, jobsdomain.NewFailure(jobsdomain.FailureCloudStreamRequest, errors.New("动漫插件安装请求无效"))
		}
		if task.TargetType != "cloudstream_plugin" || strings.TrimSpace(payload.PluginID) == "" ||
			payload.PluginID != task.TargetID || strings.TrimSpace(payload.Version) == "" ||
			len(payload.PluginID) > 200 || len(payload.Version) > 200 {
			return jobsports.Completion{}, jobsdomain.NewFailure(jobsdomain.FailureCloudStreamRequest, errors.New("动漫插件安装请求无效"))
		}
		if installer == nil {
			return jobsports.Completion{}, jobsdomain.NewFailure(jobsdomain.FailureCloudStreamConfig, errors.New("动漫插件安装未配置"))
		}
		if err := installer.Install(ctx, payload.PluginID, payload.Version); err != nil {
			return jobsports.Completion{}, jobsdomain.NewFailure(cloudstreamFailureCode(err), err)
		}
		return jobsapp.NoopCompletion(), nil
	}
}

// cloudstreamFailureCode 把应用/宿主的安全业务错误分类为任务失败码；原始 cause 仅留作内部原因链。
func cloudstreamFailureCode(err error) string {
	switch {
	case errors.Is(err, animedomain.ErrPackageHash):
		return jobsdomain.FailureCloudStreamHash
	case errors.Is(err, animedomain.ErrDownloadRestricted):
		return jobsdomain.FailureCloudStreamDownload
	case errors.Is(err, animedomain.ErrCatalogInvalid):
		return jobsdomain.FailureCloudStreamCatalog
	case errors.Is(err, animedomain.ErrCatalogUnavailable):
		return jobsdomain.FailureCloudStreamCatalogUnavailable
	case errors.Is(err, animedomain.ErrPluginNotFound):
		return jobsdomain.FailureCloudStreamNotFound
	case errors.Is(err, animedomain.ErrPluginLoad):
		return jobsdomain.FailureCloudStreamPluginLoad
	case errors.Is(err, animedomain.ErrHostUnavailable):
		if animedomain.PublicMessage(err) == "动漫宿主未配置" {
			return jobsdomain.FailureCloudStreamConfig
		}
		return jobsdomain.FailureCloudStreamHost
	default:
		return jobsdomain.FailureCloudStreamInstall
	}
}

// resourceCreator 抽象任务队列的资源任务创建方法，便于安装任务适配器独立验证。
type resourceCreator interface {
	CreateResource(ctx context.Context, request jobsdomain.ResourceTask, key string, admission jobsports.Admission) (jobsdomain.Task, error)
}

// cloudstreamInstallTasks 用现有任务队列受理动漫插件安装，避免 anime 模块依赖 jobs。
type cloudstreamInstallTasks struct {
	store resourceCreator
}

func (tasks cloudstreamInstallTasks) SubmitInstall(ctx context.Context, pluginID, version string) (string, error) {
	if tasks.store == nil {
		return "", errors.New("安装任务队列未配置")
	}
	payload, err := json.Marshal(map[string]string{"pluginId": pluginID, "version": version})
	if err != nil {
		return "", err
	}
	task, err := tasks.store.CreateResource(ctx, jobsdomain.ResourceTask{
		Type: "cloudstream_install", TargetType: "cloudstream_plugin", TargetID: pluginID,
		Title: "安装动漫插件 " + pluginID, Payload: string(payload),
	}, "", installAdmission)
	if err != nil {
		return "", err
	}
	return task.ID, nil
}

// animeOptions 组装动漫运行时；未配置宿主 JAR 时仍可启动并提供仓库目录能力。
func animeOptions(configuration config.Config, database *persistence.Database, queue *jobsapp.Store, imageStore imagecache.Store) (*animebootstrap.Runtime, error) {
	javaPath := ""
	if configuration.CloudStreamHostJar != "" {
		resolved, resolveErr := process.ResolveJava(configuration.CloudStreamJava)
		if resolveErr != nil {
			return nil, resolveErr
		}
		javaPath = resolved
	}
	return animebootstrap.New(animebootstrap.Options{
		Store: animesqlite.New(database), Tasks: cloudstreamInstallTasks{store: queue},
		DataDirectory: configuration.CloudStreamDataDirectory, JarPath: configuration.CloudStreamHostJar, JavaPath: javaPath,
		Proxy: configuration.SourceProxy, ImageCache: imageStore,
		MaxPackageBytes: animeapp.DefaultMaxPackageBytes, StartTimeout: 30 * time.Second, CallTimeout: 60 * time.Second, StreamsTimeout: 75 * time.Second,
	})
}
