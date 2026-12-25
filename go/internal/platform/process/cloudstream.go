package process

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// CloudStreamHostRequest 描述单个动漫插件宿主进程；所有路径与令牌由调用方校验后传入。
type CloudStreamHostRequest struct {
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

func cloudStreamHostArguments(request CloudStreamHostRequest) []string {
	arguments := []string{
		"-XX:+UnlockDiagnosticVMOptions",
		"-XX:-BytecodeVerificationRemote",
		"-Dcloudstream.home=" + request.DataDirectory,
		"-Dfile.encoding=UTF-8",
		"-Djava.io.tmpdir=" + filepath.Join(request.DataDirectory, "tmp"),
	}
	arguments = append(arguments, proxyArguments(request.Proxy)...)
	return append(arguments, "-jar", request.JarPath,
		"--data-dir", request.DataDirectory,
		"--package", request.PackagePath,
		"--ready-file", request.ReadyFile,
		"--plugin-id", request.PluginID,
	)
}

func cloudStreamHostEnvironment(request CloudStreamHostRequest) []string {
	return []string{"COMICATLAS_CLOUDSTREAM_TOKEN=" + request.Token}
}

// StartCloudStreamHost 启动动漫插件宿主；不设置总超时，由 supervisor 负责握手超时与进程树回收。
func StartCloudStreamHost(request CloudStreamHostRequest) (*Host, error) {
	if strings.TrimSpace(request.Name) == "" || strings.ContainsAny(request.Name, "\r\n\x00") ||
		request.JavaPath == "" || !filepath.IsAbs(request.JavaPath) ||
		request.JarPath == "" || !filepath.IsAbs(request.JarPath) ||
		request.DataDirectory == "" || !filepath.IsAbs(request.DataDirectory) ||
		request.PackagePath == "" || !filepath.IsAbs(request.PackagePath) ||
		request.ReadyFile == "" || !filepath.IsAbs(request.ReadyFile) ||
		request.Token == "" || strings.TrimSpace(request.Token) != request.Token || strings.ContainsAny(request.Token, "\r\n\x00") ||
		strings.TrimSpace(request.PluginID) == "" || strings.ContainsAny(request.PluginID, "\r\n\x00") {
		return nil, ErrInvalid
	}
	if err := ValidateProxy(request.Proxy); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(request.ReadyFile), 0o750); err != nil {
		return nil, ErrStart
	}
	return startHostProcess(request.Name, request.JavaPath, cloudStreamHostArguments(request), cloudStreamHostEnvironment(request), request.DataDirectory)
}
