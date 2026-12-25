// Package config 集中读取并校验应用配置。
package config

import (
	"fmt"
	"log/slog"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	HTTPAddress              string
	ReadingHTTPAddress       string
	DataDirectory            string
	ImportDirectory          string
	ImportHostRoot           string
	MediaDirectory           string
	ExportDirectory          string
	SQLiteBackupDirectory    string
	LogLevel                 slog.Level
	BusyTimeout              time.Duration
	ShutdownTimeout          time.Duration
	FFprobePath              string
	FFmpegPath               string
	TranscodeEncoder         string
	TranscodeNVENCQuality    int
	CwebpPath                string
	DjpegPath                string
	ImagePixels              int64
	ImageConcurrency         int
	ImageScratchDirectory    string
	DownloadConcurrency      int
	DownloadPageConcurrency  int
	DownloadImageMaxBytes    int64
	DownloadImageTimeout     time.Duration
	DownloadStagingTTL       time.Duration
	OnlineImageCacheBytes    int64
	OnlineImageCacheTTL      time.Duration
	TrashRetentionDays       int
	AIEndpoint               string
	AIRequestTimeout         time.Duration
	SourceProxy              *url.URL
	MihonHostJar             string
	MihonJava                string
	MihonDataDirectory       string
	MihonChallengeSolver     *url.URL
	MihonChallengeTimeout    time.Duration
	MihonChallengeFallback   bool
	CloudStreamHostJar       string
	CloudStreamJava          string
	CloudStreamDataDirectory string
}

func Load(getenv func(string) string) (Config, error) {
	value := func(name, fallback string) string {
		if v := strings.TrimSpace(getenv("COMICATLAS_" + name)); v != "" {
			return v
		}
		return fallback
	}
	configuration := Config{HTTPAddress: value("HTTP_ADDR", "127.0.0.1:8080")}
	configuration.ImportHostRoot = value("IMPORT_HOST_ROOT", "")
	configuration.AIEndpoint = value("AI_ENDPOINT", "")
	if configuration.AIEndpoint != "" {
		// AI 服务允许带路径前缀。
		if _, err := parseHTTPAddress("AI_ENDPOINT", configuration.AIEndpoint, true); err != nil {
			return Config{}, err
		}
	}
	if raw := value("SOURCE_PROXY", ""); raw != "" {
		proxy, err := parseHTTPAddress("SOURCE_PROXY", raw, false)
		if err != nil {
			return Config{}, err
		}
		configuration.SourceProxy = proxy
	}
	retention, retentionErr := strconv.Atoi(value("TRASH_RETENTION_DAYS", "0"))
	if retentionErr != nil || retention < 0 || retention > 3650 {
		return Config{}, fmt.Errorf("TRASH_RETENTION_DAYS 必须为 0..3650 的整数")
	}
	configuration.TrashRetentionDays = retention
	configuration.ReadingHTTPAddress = value("READING_HTTP_ADDR", "")
	if configuration.ReadingHTTPAddress != "" {
		_, readingPort, err := net.SplitHostPort(configuration.ReadingHTTPAddress)
		if err != nil {
			return Config{}, fmt.Errorf("READING_HTTP_ADDR 必须是 host:port")
		}
		port, err := strconv.Atoi(readingPort)
		if err != nil || port < 1 || port > 65535 {
			return Config{}, fmt.Errorf("READING_HTTP_ADDR 端口必须为 1..65535")
		}
		if configuration.ReadingHTTPAddress == configuration.HTTPAddress {
			return Config{}, fmt.Errorf("管理与阅读监听地址必须不同")
		}
	}
	configuration.FFprobePath = value("FFPROBE_PATH", "")
	configuration.FFmpegPath = value("FFMPEG_PATH", "")
	if configuration.FFmpegPath != "" && !filepath.IsAbs(configuration.FFmpegPath) {
		return Config{}, fmt.Errorf("FFMPEG_PATH 必须为绝对路径")
	}
	configuration.TranscodeEncoder = value("TRANSCODE_ENCODER", "auto")
	if configuration.TranscodeEncoder != "auto" && configuration.TranscodeEncoder != "libx264" && configuration.TranscodeEncoder != "h264_nvenc" {
		return Config{}, fmt.Errorf("TRANSCODE_ENCODER 必须为 auto、libx264 或 h264_nvenc")
	}
	nvencQuality, nvencQualityErr := strconv.Atoi(value("TRANSCODE_NVENC_CQ", "31"))
	if nvencQualityErr != nil || nvencQuality < 1 || nvencQuality > 51 {
		return Config{}, fmt.Errorf("TRANSCODE_NVENC_CQ 必须为 1..51 的整数")
	}
	configuration.TranscodeNVENCQuality = nvencQuality
	configuration.CwebpPath = value("CWEBP_PATH", "")
	configuration.DjpegPath = value("DJPEG_PATH", "")
	for _, path := range []string{configuration.CwebpPath, configuration.DjpegPath} {
		if path != "" && !filepath.IsAbs(path) {
			return Config{}, fmt.Errorf("图片工具必须为绝对路径")
		}
	}
	pixels, errPixels := strconv.ParseInt(value("IMAGE_MAX_DECODE_PIXELS", "16000000"), 10, 64)
	configuration.ImagePixels = pixels
	if errPixels != nil || configuration.ImagePixels < 1 || configuration.ImagePixels > 64000000 {
		return Config{}, fmt.Errorf("IMAGE_MAX_DECODE_PIXELS 必须为 1..64000000")
	}
	configuration.ImageScratchDirectory = value("IMAGE_SCRATCH_DIR", filepath.Join(os.TempDir(), "comicatlas-image-scratch"))
	if !filepath.IsAbs(configuration.ImageScratchDirectory) {
		return Config{}, fmt.Errorf("IMAGE_SCRATCH_DIR 必须为绝对路径")
	}
	concurrency, errConcurrency := strconv.Atoi(value("IMAGE_CONCURRENCY", "4"))
	configuration.ImageConcurrency = concurrency
	if errConcurrency != nil || configuration.ImageConcurrency < 1 || configuration.ImageConcurrency > 8 {
		return Config{}, fmt.Errorf("IMAGE_CONCURRENCY 必须为 1..8 的整数")
	}
	downloadConcurrency, errDownloadConcurrency := strconv.Atoi(value("DOWNLOAD_CONCURRENCY", "2"))
	configuration.DownloadConcurrency = downloadConcurrency
	if errDownloadConcurrency != nil || configuration.DownloadConcurrency < 1 || configuration.DownloadConcurrency > 8 {
		return Config{}, fmt.Errorf("DOWNLOAD_CONCURRENCY 必须为 1..8 的整数")
	}
	downloadPageConcurrency, errDownloadPageConcurrency := strconv.Atoi(value("DOWNLOAD_PAGE_CONCURRENCY", "2"))
	configuration.DownloadPageConcurrency = downloadPageConcurrency
	if errDownloadPageConcurrency != nil || configuration.DownloadPageConcurrency < 1 || configuration.DownloadPageConcurrency > 4 {
		return Config{}, fmt.Errorf("DOWNLOAD_PAGE_CONCURRENCY 必须为 1..4 的整数")
	}
	downloadImageMax, errDownloadImageMax := strconv.ParseInt(value("DOWNLOAD_IMAGE_MAX_BYTES", "67108864"), 10, 64)
	configuration.DownloadImageMaxBytes = downloadImageMax
	if errDownloadImageMax != nil || configuration.DownloadImageMaxBytes < 8<<20 || configuration.DownloadImageMaxBytes > 256<<20 {
		return Config{}, fmt.Errorf("DOWNLOAD_IMAGE_MAX_BYTES 必须为 8MiB..256MiB")
	}
	onlineImageCacheBytes, errOnlineImageCacheBytes := strconv.ParseInt(value("ONLINE_IMAGE_CACHE_BYTES", "2147483648"), 10, 64)
	configuration.OnlineImageCacheBytes = onlineImageCacheBytes
	if errOnlineImageCacheBytes != nil || configuration.OnlineImageCacheBytes < 0 || configuration.OnlineImageCacheBytes > 64<<30 {
		return Config{}, fmt.Errorf("ONLINE_IMAGE_CACHE_BYTES 必须为 0..64GiB 的字节数")
	}
	if configuration.FFprobePath != "" && !filepath.IsAbs(configuration.FFprobePath) {
		return Config{}, fmt.Errorf("FFPROBE_PATH 必须为绝对路径")
	}
	_, port, err := net.SplitHostPort(configuration.HTTPAddress)
	if err != nil {
		return Config{}, fmt.Errorf("HTTP_ADDR 必须是 host:port: %w", err)
	}
	portNumber, err := strconv.Atoi(port)
	if err != nil || portNumber < 1 || portNumber > 65535 {
		return Config{}, fmt.Errorf("HTTP_ADDR 端口必须为 1..65535")
	}
	directories, err := LoadDirectories(getenv)
	if err != nil {
		return Config{}, err
	}
	configuration.DataDirectory, configuration.ImportDirectory, configuration.MediaDirectory = directories.Data, directories.Import, directories.Media
	configuration.ExportDirectory = directories.Export
	if configuration.ExportDirectory != configuration.MediaDirectory {
		relative, relErr := filepath.Rel(configuration.MediaDirectory, configuration.ExportDirectory)
		if relErr == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
			return Config{}, fmt.Errorf("EXPORT_DIR 不能位于媒体根内")
		}
	}
	configuration.SQLiteBackupDirectory = value("SQLITE_BACKUP_DIR", "")
	if configuration.SQLiteBackupDirectory != "" && !filepath.IsAbs(configuration.SQLiteBackupDirectory) {
		return Config{}, fmt.Errorf("SQLITE_BACKUP_DIR 必须为绝对路径")
	}
	configuration.MihonHostJar = value("MIHON_HOST_JAR", "")
	if configuration.MihonHostJar != "" && !filepath.IsAbs(configuration.MihonHostJar) {
		return Config{}, fmt.Errorf("MIHON_HOST_JAR 必须为绝对路径")
	}
	configuration.MihonJava = value("MIHON_JAVA", "")
	configuration.MihonDataDirectory = value("MIHON_DATA_DIR", filepath.Join(configuration.DataDirectory, "mihon"))
	if !filepath.IsAbs(configuration.MihonDataDirectory) {
		return Config{}, fmt.Errorf("MIHON_DATA_DIR 必须为绝对路径")
	}
	if raw := value("MIHON_CHALLENGE_SOLVER", ""); raw != "" {
		solver, parseErr := parseHTTPAddress("MIHON_CHALLENGE_SOLVER", raw, false)
		if parseErr != nil {
			return Config{}, parseErr
		}
		solver.Path = ""
		configuration.MihonChallengeSolver = solver
	}
	challengeTimeout, timeoutErr := time.ParseDuration(value("MIHON_CHALLENGE_TIMEOUT", "60s"))
	if timeoutErr != nil || challengeTimeout < 5*time.Second || challengeTimeout > 180*time.Second {
		return Config{}, fmt.Errorf("MIHON_CHALLENGE_TIMEOUT 必须为 5s..180s 的时长")
	}
	configuration.MihonChallengeTimeout = challengeTimeout
	switch value("MIHON_CHALLENGE_FALLBACK", "true") {
	case "true":
		configuration.MihonChallengeFallback = true
	case "false":
		configuration.MihonChallengeFallback = false
	default:
		return Config{}, fmt.Errorf("MIHON_CHALLENGE_FALLBACK 只能为 true 或 false")
	}
	configuration.CloudStreamHostJar = value("CLOUDSTREAM_HOST_JAR", "")
	if configuration.CloudStreamHostJar != "" && !filepath.IsAbs(configuration.CloudStreamHostJar) {
		return Config{}, fmt.Errorf("CLOUDSTREAM_HOST_JAR 必须为绝对路径")
	}
	configuration.CloudStreamJava = value("CLOUDSTREAM_JAVA", configuration.MihonJava)
	configuration.CloudStreamDataDirectory = value("CLOUDSTREAM_DATA_DIR", filepath.Join(configuration.DataDirectory, "cloudstream"))
	if !filepath.IsAbs(configuration.CloudStreamDataDirectory) {
		return Config{}, fmt.Errorf("CLOUDSTREAM_DATA_DIR 必须为绝对路径")
	}
	if err = configuration.LogLevel.UnmarshalText([]byte(value("LOG_LEVEL", "INFO"))); err != nil {
		return Config{}, fmt.Errorf("LOG_LEVEL 无效: %w", err)
	}
	for _, item := range []struct {
		name     string
		fallback string
		maximum  time.Duration
		target   *time.Duration
	}{
		{"DB_BUSY_TIMEOUT", "3s", 30 * time.Second, &configuration.BusyTimeout},
		{"SHUTDOWN_TIMEOUT", "15s", 2 * time.Minute, &configuration.ShutdownTimeout},
		{"AI_REQUEST_TIMEOUT", "5m", 30 * time.Minute, &configuration.AIRequestTimeout},
		{"DOWNLOAD_IMAGE_TIMEOUT", "2m", 10 * time.Minute, &configuration.DownloadImageTimeout},
		{"DOWNLOAD_STAGING_TTL", "168h", 720 * time.Hour, &configuration.DownloadStagingTTL},
		{"ONLINE_IMAGE_CACHE_TTL", "168h", 720 * time.Hour, &configuration.OnlineImageCacheTTL},
	} {
		duration, parseErr := time.ParseDuration(value(item.name, item.fallback))
		if parseErr != nil || duration < time.Millisecond || duration > item.maximum {
			return Config{}, fmt.Errorf("%s 必须为 1ms..%s 的时长", item.name, item.maximum)
		}
		*item.target = duration
	}
	if configuration.DownloadImageTimeout < 30*time.Second {
		return Config{}, fmt.Errorf("DOWNLOAD_IMAGE_TIMEOUT 不能小于 30s")
	}
	if configuration.DownloadStagingTTL < 24*time.Hour {
		return Config{}, fmt.Errorf("DOWNLOAD_STAGING_TTL 不能小于 24h")
	}
	if configuration.OnlineImageCacheTTL < time.Hour {
		return Config{}, fmt.Errorf("ONLINE_IMAGE_CACHE_TTL 不能小于 1h")
	}
	return configuration, nil
}

const maxHTTPAddressLength = 2048

// parseHTTPAddress 校验服务地址类配置：只接受无凭据、无查询与片段的 HTTP(S) 地址，
// 端口限制为 1..65535。allowPath 为 false 时还要求路径为空或根路径。
// 错误信息只带变量名，不回显原始值，避免把凭据写进启动日志。
func parseHTTPAddress(name, raw string, allowPath bool) (*url.URL, error) {
	parsed, err := url.Parse(raw)
	if err != nil ||
		len(raw) > maxHTTPAddressLength ||
		parsed.Scheme != "http" && parsed.Scheme != "https" ||
		parsed.Hostname() == "" ||
		parsed.User != nil ||
		parsed.Opaque != "" ||
		parsed.RawPath != "" ||
		parsed.RawQuery != "" ||
		parsed.ForceQuery ||
		parsed.Fragment != "" ||
		!allowPath && parsed.Path != "" && parsed.Path != "/" {
		forbidden := "凭据、路径、查询或片段"
		if allowPath {
			forbidden = "凭据、查询或片段"
		}
		return nil, fmt.Errorf("%s 必须为不含%s的 HTTP(S) 地址", name, forbidden)
	}
	if port := parsed.Port(); port != "" {
		number, portErr := strconv.Atoi(port)
		if portErr != nil || number < 1 || number > 65535 {
			return nil, fmt.Errorf("%s 端口必须为 1..65535", name)
		}
	}
	return parsed, nil
}
