package process

import (
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// HostRequest 描述一个长期运行的 JVM 子进程；JAR、Java 与数据目录都必须是绝对路径。
type HostRequest struct {
	JarPath           string
	JavaPath          string
	DataDirectory     string
	Token             string
	Proxy             *url.URL
	ChallengeSolver   *url.URL
	ChallengeTimeout  time.Duration
	ChallengeFallback bool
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

// ValidateProxy 校验宿主 JVM 使用的 HTTP(S) 代理：只接受无凭据、无路径/查询/片段的地址与 1..65535 端口。
func ValidateProxy(proxy *url.URL) error {
	if proxy == nil {
		return nil
	}
	if proxy.User != nil || proxy.Hostname() == "" || proxy.Opaque != "" ||
		(proxy.Scheme != "http" && proxy.Scheme != "https") ||
		proxy.RawQuery != "" || proxy.ForceQuery || proxy.Fragment != "" ||
		(proxy.Path != "" && proxy.Path != "/") {
		return ErrInvalid
	}
	if port := proxy.Port(); port != "" {
		number, err := strconv.Atoi(port)
		if err != nil || number < 1 || number > 65535 {
			return ErrInvalid
		}
	}
	return nil
}

// proxyArguments 构造 JVM 系统代理属性；非法代理不输出任何属性，避免把凭据带入命令行。
func proxyArguments(proxy *url.URL) []string {
	if proxy == nil || ValidateProxy(proxy) != nil {
		return nil
	}
	port := proxy.Port()
	if port == "" {
		port = "80"
		if proxy.Scheme == "https" {
			port = "443"
		}
	}
	return []string{
		"-Dhttp.proxyHost=" + proxy.Hostname(),
		"-Dhttp.proxyPort=" + port,
		"-Dhttps.proxyHost=" + proxy.Hostname(),
		"-Dhttps.proxyPort=" + port,
	}
}

func javaArguments(tmpDirectory, jarPath string, proxy *url.URL) []string {
	arguments := []string{"-Djava.io.tmpdir=" + tmpDirectory}
	arguments = append(arguments, proxyArguments(proxy)...)
	return append(arguments, "-jar", jarPath)
}

// hostEnvironment 构造宿主子进程环境；求解器未配置时不注入相关变量。
func hostEnvironment(request HostRequest) []string {
	environment := []string{
		"COMICATLAS_MIHON_TOKEN=" + request.Token,
		"COMICATLAS_MIHON_DATA_DIR=" + request.DataDirectory,
	}
	if request.ChallengeSolver == nil {
		return environment
	}
	return append(environment,
		"COMICATLAS_MIHON_SOLVER_URL="+strings.TrimSuffix(request.ChallengeSolver.String(), "/"),
		"COMICATLAS_MIHON_SOLVER_TIMEOUT_MS="+strconv.FormatInt(request.ChallengeTimeout.Milliseconds(), 10),
		"COMICATLAS_MIHON_SOLVER_FALLBACK="+strconv.FormatBool(request.ChallengeFallback),
	)
}

// StartHost 启动宿主；不设置超时，生命周期由 Stop 或上下文调用方管理。
func StartHost(request HostRequest) (*Host, error) {
	if !filepath.IsAbs(request.JarPath) || !filepath.IsAbs(request.JavaPath) ||
		!filepath.IsAbs(request.DataDirectory) || strings.TrimSpace(request.Token) == "" {
		return nil, ErrInvalid
	}
	if err := ValidateProxy(request.Proxy); err != nil {
		return nil, err
	}
	if host, err := startHostProcess("", request.JavaPath, javaArguments(filepath.Join(request.DataDirectory, "tmp"), request.JarPath, request.Proxy), hostEnvironment(request), request.DataDirectory); err != nil {
		return nil, err
	} else {
		return host, nil
	}
}

// hostCommand 构造 JVM 命令；processName 非空时作为 argv[0] 传给操作系统进程。
func hostCommand(processName, javaPath string, arguments []string) *exec.Cmd {
	command := exec.Command(javaPath, arguments...)
	if processName != "" {
		command.Args[0] = processName
	}
	return command
}

// startHostProcess 启动受监管的 JVM 子进程并接管输出管道；调用方负责参数与环境校验。
func startHostProcess(processName, javaPath string, arguments, environment []string, dataDirectory string) (*Host, error) {
	// JVM 启动前工作目录必须已存在；新数据卷上宿主和下载器都可能先被调用。
	if err := os.MkdirAll(dataDirectory, 0o750); err != nil {
		return nil, fmt.Errorf("%w: 无法创建扩展宿主工作目录", ErrStart)
	}
	// /tmp 在容器里通常为 noexec，扩展的本地库（如 zstd）需要可执行目录。
	tmpDirectory := filepath.Join(dataDirectory, "tmp")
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
	command := hostCommand(processName, javaPath, arguments)
	command.Dir = dataDirectory
	command.Env = environment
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
