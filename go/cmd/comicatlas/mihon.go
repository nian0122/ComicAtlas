package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"

	jobsapp "comicatlas.local/backend/internal/modules/jobs/application"
	jobsports "comicatlas.local/backend/internal/modules/jobs/application/ports"
	jobsdomain "comicatlas.local/backend/internal/modules/jobs/domain"
	sourcesapp "comicatlas.local/backend/internal/modules/sources/application"
	sourcesbootstrap "comicatlas.local/backend/internal/modules/sources/bootstrap"
	sourcesqlite "comicatlas.local/backend/internal/modules/sources/infrastructure/sqlite"
	"comicatlas.local/backend/internal/platform/config"
	"comicatlas.local/backend/internal/platform/persistence"
)

// mihonInstallTasks 用现有任务队列受理扩展安装，避免 sources 模块依赖 jobs。
type mihonInstallTasks struct{ store *jobsapp.Store }

func (tasks mihonInstallTasks) CreateInstall(ctx context.Context, packageName string, versionCode int64) (string, error) {
	payload, err := json.Marshal(map[string]any{"packageName": packageName, "versionCode": versionCode})
	if err != nil {
		return "", err
	}
	task, err := tasks.store.CreateResource(ctx, jobsdomain.ResourceTask{
		Type: "mihon_install", TargetType: "mihon_package", TargetID: packageName,
		Title: "安装扩展 " + packageName, Payload: string(payload),
	}, "", installAdmission)
	if err != nil {
		return "", err
	}
	return task.ID, nil
}

// installAdmission 对安装任务没有额外的前置事务条件；同包活跃任务由唯一索引仲裁。
func installAdmission(string) persistence.WriteAction {
	return persistence.Sequence()
}

// mihonInstallHandler 执行安装任务：解析包名与目录版本后调用扩展服务。
func mihonInstallHandler(extensions *sourcesapp.Extensions) jobsapp.Handler {
	return func(ctx context.Context, task jobsdomain.Task) (jobsports.Completion, error) {
		if extensions == nil || task.RequestJSON == nil {
			return jobsports.Completion{}, jobsdomain.NewFailure(jobsdomain.FailureMihonInstall, errors.New("扩展安装未配置"))
		}
		var payload struct {
			PackageName string `json:"packageName"`
			VersionCode int64  `json:"versionCode"`
		}
		if err := json.Unmarshal([]byte(*task.RequestJSON), &payload); err != nil || payload.PackageName == "" || payload.VersionCode < 1 {
			return jobsports.Completion{}, jobsdomain.NewFailure(jobsdomain.FailureMihonInstall, errors.New("安装任务请求无效"))
		}
		if err := extensions.Install(ctx, payload.PackageName, payload.VersionCode); err != nil {
			return jobsports.Completion{}, jobsdomain.NewFailure(jobsdomain.FailureMihonInstall, err)
		}
		return jobsapp.NoopCompletion(), nil
	}
}

// mihonOptions 按配置组装宿主客户端与扩展依赖；未配置宿主包时返回空依赖，不影响启动。
func mihonOptions(configuration config.Config, database *persistence.Database, queue *jobsapp.Store) (sourcesbootstrap.MihonOptions, sourcesbootstrap.MihonHost, error) {
	options := sourcesbootstrap.MihonOptions{
		RepositoryURL: configuration.MihonRepository,
		DataDirectory: configuration.MihonDataDirectory,
		Proxy:         configuration.SourceProxy,
		Store:         sourcesqlite.NewExtensions(database),
		Refs:          sourcesqlite.NewRefs(database),
		Tasks:         mihonInstallTasks{store: queue},
	}
	if configuration.MihonHostJar == "" {
		return options, nil, nil
	}
	token, err := hostToken()
	if err != nil {
		return options, nil, err
	}
	client, err := sourcesbootstrap.StartMihonHost(sourcesbootstrap.MihonHostOptions{
		JarPath:           configuration.MihonHostJar,
		JavaPath:          configuration.MihonJava,
		DataDirectory:     configuration.MihonDataDirectory,
		Token:             token,
		Proxy:             configuration.SourceProxy,
		ChallengeSolver:   configuration.MihonChallengeSolver,
		ChallengeTimeout:  configuration.MihonChallengeTimeout,
		ChallengeFallback: configuration.MihonChallengeFallback,
	})
	if err != nil {
		return options, nil, err
	}
	options.Host = client
	return options, client, nil
}

// hostToken 生成本次进程与宿主之间的一次性鉴权令牌。
func hostToken() (string, error) {
	buffer := make([]byte, 24)
	if _, err := rand.Read(buffer); err != nil {
		return "", fmt.Errorf("生成宿主令牌失败: %w", err)
	}
	return hex.EncodeToString(buffer), nil
}
