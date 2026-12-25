package cloudstreamhost

import (
	"io"
	"net/url"

	"comicatlas.local/backend/internal/platform/process"
)

// LaunchRequest 是启动一个动漫插件宿主进程所需的完整参数。
type LaunchRequest struct {
	Name          string
	JavaPath      string
	JarPath       string
	DataDirectory string
	PackagePath   string
	PluginID      string
	Token         string
	ReadyFile     string
	Proxy         *url.URL
}

// Process 是宿主子进程的最小接口；由 platform/process 实现。
type Process interface {
	Stdout() io.ReadCloser
	Stderr() io.Reader
	Wait() error
	Stop() error
}

// Launcher 启动宿主子进程；测试可注入假实现。
type Launcher interface {
	Start(request LaunchRequest) (Process, error)
}

// ProcessLauncher 通过统一进程执行器启动真实 JVM 宿主。
type ProcessLauncher struct{}

func (ProcessLauncher) Start(request LaunchRequest) (Process, error) {
	host, err := process.StartCloudStreamHost(process.CloudStreamHostRequest{
		Name: request.Name, JavaPath: request.JavaPath, JarPath: request.JarPath, DataDirectory: request.DataDirectory,
		PackagePath: request.PackagePath, PluginID: request.PluginID, Token: request.Token, ReadyFile: request.ReadyFile,
		Proxy: request.Proxy,
	})
	if err != nil {
		return nil, err
	}
	return host, nil
}
