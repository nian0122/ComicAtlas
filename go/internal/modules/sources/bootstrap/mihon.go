package bootstrap

import (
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
		DataDirectory: request.DataDirectory, Token: request.Token,
	})
}

// StartMihonHost 创建宿主客户端；Java 路径为空时在 PATH 中解析为绝对路径。
func StartMihonHost(jarPath, javaPath, dataDirectory, token string) (MihonHost, error) {
	resolved, err := process.ResolveJava(javaPath)
	if err != nil {
		return nil, err
	}
	return host.New(processLauncher{}, host.LaunchRequest{
		JarPath: jarPath, JavaPath: resolved, DataDirectory: dataDirectory, Token: token,
	}), nil
}
