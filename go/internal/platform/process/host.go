package process

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
)

// HostRequest 描述一个长期运行的 JVM 子进程；JAR、Java 与数据目录都必须是绝对路径。
type HostRequest struct {
	JarPath       string
	JavaPath      string
	DataDirectory string
	Token         string
}

// Host 是受监管的长期子进程；调用方读取 Stdout 完成协议握手。
type Host struct {
	command *exec.Cmd
	stdout  io.ReadCloser
	stderr  io.ReadCloser
	tree    *processTree
	wait    chan error
	once    sync.Once
}

// ResolveJava 把配置的 Java 路径解析为绝对路径；未配置时在 PATH 中查找。
func ResolveJava(configured string) (string, error) {
	path := strings.TrimSpace(configured)
	if path == "" {
		resolved, err := exec.LookPath("java")
		if err != nil {
			return "", fmt.Errorf("%w: 未找到 Java 运行时", ErrInvalid)
		}
		return filepath.Abs(resolved)
	}
	if !filepath.IsAbs(path) {
		return "", fmt.Errorf("%w: Java 路径必须为绝对路径", ErrInvalid)
	}
	return path, nil
}

// StartHost 启动宿主；不设置超时，生命周期由 Stop 或上下文调用方管理。
func StartHost(request HostRequest) (*Host, error) {
	if !filepath.IsAbs(request.JarPath) || !filepath.IsAbs(request.JavaPath) ||
		!filepath.IsAbs(request.DataDirectory) || strings.TrimSpace(request.Token) == "" {
		return nil, ErrInvalid
	}
	// JVM 启动前工作目录必须已存在；新数据卷上宿主和下载器都可能先被调用。
	if err := os.MkdirAll(request.DataDirectory, 0o750); err != nil {
		return nil, fmt.Errorf("%w: 无法创建扩展宿主工作目录", ErrStart)
	}
	// /tmp 在容器里通常为 noexec，扩展的本地库（如 zstd）需要可执行目录。
	tmpDirectory := filepath.Join(request.DataDirectory, "tmp")
	if err := os.MkdirAll(tmpDirectory, 0o750); err != nil {
		return nil, fmt.Errorf("%w: 无法创建扩展宿主临时目录", ErrStart)
	}
	outRead, outWrite, err := os.Pipe()
	if err != nil {
		return nil, ErrStart
	}
	errRead, errWrite, err := os.Pipe()
	if err != nil {
		outRead.Close()
		outWrite.Close()
		return nil, ErrStart
	}
	command := exec.Command(request.JavaPath, "-Djava.io.tmpdir="+tmpDirectory, "-jar", request.JarPath)
	command.Dir = request.DataDirectory
	command.Env = []string{
		"COMICATLAS_MIHON_TOKEN=" + request.Token,
		"COMICATLAS_MIHON_DATA_DIR=" + request.DataDirectory,
	}
	command.Stdout, command.Stderr = outWrite, errWrite
	tree, err := startTree(command)
	if err != nil {
		outRead.Close()
		outWrite.Close()
		errRead.Close()
		errWrite.Close()
		return nil, err
	}
	outWrite.Close()
	errWrite.Close()
	host := &Host{command: command, stdout: outRead, stderr: errRead, tree: tree, wait: make(chan error, 1)}
	go func() { host.wait <- command.Wait() }()
	return host, nil
}

// Stdout 用于读取握手行；只能读取一次。
func (host *Host) Stdout() io.ReadCloser { return host.stdout }

// Stderr 用于诊断；不读取会阻塞子进程，调用方应持续排空。
func (host *Host) Stderr() io.Reader { return host.stderr }

// Wait 等待子进程结束。
func (host *Host) Wait() error { return <-host.wait }

// Stop 回收进程树与管道；可重复调用。
func (host *Host) Stop() error {
	var failure error
	host.once.Do(func() {
		if err := host.tree.stop(); err != nil {
			failure = err
		}
		host.tree.close()
		host.stdout.Close()
		host.stderr.Close()
	})
	return failure
}
