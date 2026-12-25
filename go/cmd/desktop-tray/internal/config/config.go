// Package config 定义桌面托盘的配置模型、持久化与环境变量映射。
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const (
	// SchemaVersion 是当前配置结构版本。
	SchemaVersion = 1
	// DefaultReadingPort 是默认阅读端口。
	DefaultReadingPort = 18078
	// DefaultManagementPort 是默认管理端口。
	DefaultManagementPort = 18079
)

// Config 是保存在 <配置根>/config.json 的托盘配置，不包含任何凭据。
type Config struct {
	Schema             int    `json:"schema"`
	ReadingPort        int    `json:"readingPort"`
	ManagementPort     int    `json:"managementPort"`
	ReadingBind        string `json:"readingBind"`
	ManagementBind     string `json:"managementBind"`
	StrictPorts        bool   `json:"strictPorts"`
	DataRoot           string `json:"dataRoot"`
	LogLevel           string `json:"logLevel"`
	Autostart          bool   `json:"autostart"`
	OpenBrowserOnStart bool   `json:"openBrowserOnStart"`
	// ChallengeSolver 是 Cloudflare 求解器地址（FlareSolverr /v1 协议）；空表示禁用。
	ChallengeSolver string `json:"challengeSolver"`
	// ChallengeTimeout 是单次求解超时，取值 5s..180s。
	ChallengeTimeout string `json:"challengeTimeout"`
	// ChallengeFallback 决定求解器已取到正文时是否直接作为响应返回。
	ChallengeFallback bool `json:"challengeFallback"`
	// Proxy 是本次运行解析出的书源代理，只传给后端子进程，不写入 config.json。
	Proxy *url.URL `json:"-"`
}

// Default 返回默认配置。数据根解析失败时留空，由 Validate 和托盘报告错误。
func Default() Config {
	dataRoot, err := DefaultDataRoot()
	if err != nil {
		dataRoot = ""
	}
	return Config{
		Schema:             SchemaVersion,
		ReadingPort:        DefaultReadingPort,
		ManagementPort:     DefaultManagementPort,
		ReadingBind:        "127.0.0.1",
		ManagementBind:     "127.0.0.1",
		StrictPorts:        false,
		DataRoot:           dataRoot,
		LogLevel:           "INFO",
		Autostart:          true,
		OpenBrowserOnStart: true,
		ChallengeSolver:    "",
		ChallengeTimeout:   "60s",
		ChallengeFallback:  true,
	}
}

// Load 读取配置；缺失文件返回默认值，损坏文件返回错误而不静默覆盖。
func Load(path string) (Config, error) {
	contents, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Default(), nil
		}
		return Config{}, fmt.Errorf("读取配置 %s 失败: %w", path, err)
	}
	configuration := Default()
	if err := json.Unmarshal(contents, &configuration); err != nil {
		return Config{}, fmt.Errorf("解析配置 %s 失败: %w", path, err)
	}
	return configuration, nil
}

// Save 先写同目录临时文件再重命名，避免写入中断留下半份配置。
func (c Config) Save(path string) error {
	contents, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("编码配置失败: %w", err)
	}
	contents = append(contents, '\n')
	directory := filepath.Dir(path)
	if err := os.MkdirAll(directory, 0o750); err != nil {
		return fmt.Errorf("创建配置目录 %s 失败: %w", directory, err)
	}
	temporary, err := os.CreateTemp(directory, ".config-*.json")
	if err != nil {
		return fmt.Errorf("创建临时配置失败: %w", err)
	}
	temporaryPath := temporary.Name()
	defer os.Remove(temporaryPath)
	if _, err := temporary.Write(contents); err != nil {
		temporary.Close()
		return fmt.Errorf("写入临时配置失败: %w", err)
	}
	if err := temporary.Sync(); err != nil {
		temporary.Close()
		return fmt.Errorf("同步临时配置失败: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return fmt.Errorf("关闭临时配置失败: %w", err)
	}
	if err := os.Rename(temporaryPath, path); err != nil {
		return fmt.Errorf("替换配置 %s 失败: %w", path, err)
	}
	return nil
}

// Validate 校验配置的版本、端口和数据根。
func (c Config) Validate() error {
	if c.Schema < 1 || c.Schema > SchemaVersion {
		return fmt.Errorf("配置 schema %d 不受支持，当前为 %d", c.Schema, SchemaVersion)
	}
	if c.ReadingPort < 1 || c.ReadingPort > 65535 {
		return fmt.Errorf("阅读端口 %d 必须在 1..65535", c.ReadingPort)
	}
	if c.ManagementPort < 1 || c.ManagementPort > 65535 {
		return fmt.Errorf("管理端口 %d 必须在 1..65535", c.ManagementPort)
	}
	if c.ReadingPort == c.ManagementPort {
		return fmt.Errorf("阅读端口与管理端口不能相同")
	}
	if err := ValidateBind("阅读端", c.ReadingBind); err != nil {
		return err
	}
	if err := ValidateBind("管理端", c.ManagementBind); err != nil {
		return err
	}
	if !filepath.IsAbs(c.DataRoot) {
		return fmt.Errorf("数据根 %q 必须为绝对路径", c.DataRoot)
	}
	if strings.TrimSpace(c.LogLevel) == "" {
		return fmt.Errorf("日志级别不能为空")
	}
	if c.ChallengeSolver != "" && parseProxyURL(c.ChallengeSolver) == nil {
		return fmt.Errorf("求解器地址 %q 必须是不含凭据、路径或查询的 HTTP(S) 地址", c.ChallengeSolver)
	}
	challengeTimeout, err := time.ParseDuration(c.ChallengeTimeout)
	if err != nil || challengeTimeout < 5*time.Second || challengeTimeout > 180*time.Second {
		return fmt.Errorf("求解超时 %q 必须为 5s..180s 的时长", c.ChallengeTimeout)
	}
	return nil
}

// ValidateBind 要求监听地址为 IPv4 字面量；通配地址与具体本机地址均可。
func ValidateBind(name, value string) error {
	if ip := net.ParseIP(value); ip == nil || ip.To4() == nil {
		return fmt.Errorf("%s绑定地址 %q 必须是 IPv4 地址", name, value)
	}
	return nil
}

// ConnectHost 返回从本机连接该监听地址时使用的主机：通配地址回退到回环。
func ConnectHost(bind string) string {
	if bind == "0.0.0.0" {
		return "127.0.0.1"
	}
	return bind
}

// retainedEnvironment 是允许传递给后端的系统必需变量。
var retainedEnvironment = map[string]struct{}{
	"PATH": {}, "TEMP": {}, "TMP": {}, "SYSTEMROOT": {},
	"HOME": {}, "USERPROFILE": {}, "LANG": {}, "LC_ALL": {}, "TZ": {},
}

// Env 构造后端子进程环境：只保留系统必需变量，清除全部 COMICATLAS_*，
// 再显式追加设计 §5.3 的映射，避免继承父进程的桌面/容器变量。
func (c Config) Env(installDir string) []string {
	environment := make([]string, 0, 32)
	seen := make(map[string]struct{})
	for _, entry := range os.Environ() {
		name, _, ok := strings.Cut(entry, "=")
		if !ok {
			continue
		}
		key := environmentKey(name)
		if strings.HasPrefix(key, "COMICATLAS_") {
			continue
		}
		if _, keep := retainedEnvironment[key]; !keep {
			continue
		}
		if _, duplicate := seen[key]; duplicate {
			continue
		}
		seen[key] = struct{}{}
		environment = append(environment, entry)
	}
	dataRoot := c.DataRoot
	tools := filepath.Join(installDir, "tools")
	managementAddress := net.JoinHostPort(c.ManagementBind, strconv.Itoa(c.ManagementPort))
	managementConnectAddress := net.JoinHostPort(ConnectHost(c.ManagementBind), strconv.Itoa(c.ManagementPort))
	readingAddress := net.JoinHostPort(c.ReadingBind, strconv.Itoa(c.ReadingPort))
	environment = append(environment,
		"COMICATLAS_HTTP_ADDR="+managementAddress,
		"COMICATLAS_READING_HTTP_ADDR="+readingAddress,
		"COMICATLAS_DATA_DIR="+filepath.Join(dataRoot, "data"),
		"COMICATLAS_MEDIA_DIR="+filepath.Join(dataRoot, "media"),
		"COMICATLAS_IMPORT_DIR="+filepath.Join(dataRoot, "import"),
		"COMICATLAS_EXPORT_DIR="+filepath.Join(dataRoot, "media"),
		"COMICATLAS_SQLITE_BACKUP_DIR="+filepath.Join(dataRoot, "backups"),
		"COMICATLAS_IMAGE_SCRATCH_DIR="+filepath.Join(dataRoot, "scratch"),
		"COMICATLAS_MIHON_HOST_JAR="+filepath.Join(installDir, "mihon-host.jar"),
		"COMICATLAS_MIHON_JAVA="+filepath.Join(installDir, "jre", "bin", executable("java")),
		"COMICATLAS_MIHON_DATA_DIR="+filepath.Join(dataRoot, "data", "mihon"),
		"COMICATLAS_FFMPEG_PATH="+filepath.Join(tools, executable("ffmpeg")),
		"COMICATLAS_FFPROBE_PATH="+filepath.Join(tools, executable("ffprobe")),
		"COMICATLAS_CWEBP_PATH="+filepath.Join(tools, executable("cwebp")),
		"COMICATLAS_DJPEG_PATH="+filepath.Join(tools, executable("djpeg")),
		"COMICATLAS_LOG_LEVEL="+c.LogLevel,
		"COMICATLAS_TRANSCODE_ENCODER=auto",
		"COMICATLAS_SHUTDOWN_TIMEOUT=15s",
		"COMICATLAS_MANAGEMENT_URL=http://"+managementConnectAddress+"/manage",
		"COMICATLAS_MIHON_CHALLENGE_TIMEOUT="+c.ChallengeTimeout,
		"COMICATLAS_MIHON_CHALLENGE_FALLBACK="+strconv.FormatBool(c.ChallengeFallback),
	)
	// 动漫宿主只有在安装目录实际带有 JAR 时才声明已配置；旧安装包没有该文件时动漫面板保持未配置，
	// 不影响 Go/Web 与其他功能启动。宿主字节码为 Java 21，发行包需同时提供 Java 21 运行时。
	if info, err := os.Stat(filepath.Join(installDir, "cloudstream-host.jar")); err == nil && info.Mode().IsRegular() {
		environment = append(environment,
			"COMICATLAS_CLOUDSTREAM_HOST_JAR="+filepath.Join(installDir, "cloudstream-host.jar"),
			"COMICATLAS_CLOUDSTREAM_JAVA="+filepath.Join(installDir, "jre", "bin", executable("java")),
			"COMICATLAS_CLOUDSTREAM_DATA_DIR="+filepath.Join(dataRoot, "data", "cloudstream"),
		)
	}
	if solver := parseProxyURL(c.ChallengeSolver); solver != nil {
		environment = append(environment, "COMICATLAS_MIHON_CHALLENGE_SOLVER="+solver.String())
	}
	if c.Proxy != nil {
		environment = append(environment, "COMICATLAS_SOURCE_PROXY="+c.Proxy.String())
	}
	return environment
}

// environmentKey 在 Windows 上按大小写不敏感匹配环境变量名。
func environmentKey(name string) string {
	if runtime.GOOS == "windows" {
		return strings.ToUpper(name)
	}
	return name
}

// executable 按平台补齐可执行文件后缀。
func executable(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}
