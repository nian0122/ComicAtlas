package bootstrap

import (
	"net/url"
	"time"

	"comicatlas.local/backend/internal/modules/sources/application/ports"
	"comicatlas.local/backend/internal/modules/sources/internal/host"
	"comicatlas.local/backend/internal/platform/process"
)

// MihonHost 是随 Go 进程生命周期管理的宿主客户端。
type MihonHost interface {
	ports.MihonHost
	Close() error
}

// processLauncher 把宿主启动请求交给统一进程执行器。
type processLauncher struct{}

func (processLauncher) Start(request host.LaunchRequest) (host.Process, error) {
	return process.StartHost(process.HostRequest{
		JarPath: request.JarPath, JavaPath: request.JavaPath,
		DataDirectory: request.DataDirectory, Token: request.Token, Proxy: request.Proxy,
		ChallengeSolver: request.ChallengeSolver, ChallengeTimeout: request.ChallengeTimeout,
		ChallengeFallback: request.ChallengeFallback,
	})
}

// MihonHostOptions 是启动宿主客户端所需的配置。
type MihonHostOptions struct {
	JarPath           string
	JavaPath          string
	DataDirectory     string
	Token             string
	Proxy             *url.URL
	ChallengeSolver   *url.URL
	ChallengeTimeout  time.Duration
	ChallengeFallback bool
}

// StartMihonHost 创建宿主客户端；Java 路径为空时在 PATH 中解析为绝对路径。
func StartMihonHost(options MihonHostOptions) (MihonHost, error) {
	resolved, err := process.ResolveJava(options.JavaPath)
	if err != nil {
		return nil, err
	}
	return host.New(processLauncher{}, host.LaunchRequest{
		JarPath: options.JarPath, JavaPath: resolved, DataDirectory: options.DataDirectory,
		Token: options.Token, Proxy: options.Proxy,
		ChallengeSolver: options.ChallengeSolver, ChallengeTimeout: options.ChallengeTimeout,
		ChallengeFallback: options.ChallengeFallback,
	}), nil
}
