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
	HTTPAddress             string
	ReadingHTTPAddress      string
	DataDirectory           string
	ImportDirectory         string
	ImportHostRoot          string
	MediaDirectory          string
	ExportDirectory         string
	SQLiteBackupDirectory   string
	LogLevel                slog.Level
	BusyTimeout             time.Duration
	ShutdownTimeout         time.Duration
	FFprobePath             string
	FFmpegPath              string
	TranscodeEncoder        string
	TranscodeNVENCQuality   int
	CwebpPath               string
	DjpegPath               string
	ImagePixels             int64
	ImageConcurrency        int
	ImageScratchDirectory   string
	DownloadConcurrency     int
	DownloadPageConcurrency int
	DownloadImageMaxBytes   int64
	DownloadImageTimeout    time.Duration
	DownloadStagingTTL      time.Duration
	OnlineImageCacheBytes   int64
	OnlineImageCacheTTL     time.Duration
	UploadMinFreeBytes      int64
	UploadMinFreePercent    int
	TrashRetentionDays      int
	AIEndpoint              string
	AIRequestTimeout        time.Duration
	SourceProxy             *url.URL
	MihonHostJar            string
	MihonJava               string
	MihonDataDirectory      string
	MihonRepository         string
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
		endpoint, err := url.Parse(configuration.AIEndpoint)
		if err != nil || len(configuration.AIEndpoint) > 2048 || endpoint.Hostname() == "" || endpoint.User != nil || endpoint.Opaque != "" || endpoint.RawPath != "" || endpoint.RawQuery != "" || endpoint.ForceQuery || endpoint.Fragment != "" || endpoint.Scheme != "http" && endpoint.Scheme != "https" {
			return Config{}, fmt.Errorf("AI_ENDPOINT 必须为不含凭据、查询或片段的 HTTP 服务地址")
		}
		if endpoint.Port() != "" {
			port, err := strconv.Atoi(endpoint.Port())
			if err != nil || port < 1 || port > 65535 {
				return Config{}, fmt.Errorf("AI_ENDPOINT 端口必须为 1..65535")
			}
		}
	}
	if raw := value("SOURCE_PROXY", ""); raw != "" {
		proxy, err := url.Parse(raw)
		if err != nil || len(raw) > 2048 || proxy.Scheme != "http" && proxy.Scheme != "https" || proxy.Hostname() == "" || proxy.User != nil || proxy.Opaque != "" || proxy.RawPath != "" || proxy.RawQuery != "" || proxy.ForceQuery || proxy.Fragment != "" || proxy.Path != "" && proxy.Path != "/" {
			return Config{}, fmt.Errorf("SOURCE_PROXY 必须为不含凭据、路径或查询的 HTTP(S) 代理地址")
		}
		if proxy.Port() != "" {
			port, err := strconv.Atoi(proxy.Port())
			if err != nil || port < 1 || port > 65535 {
				return Config{}, fmt.Errorf("SOURCE_PROXY 端口必须为 1..65535")
			}
		}
		configuration.SourceProxy = proxy
	}
	retention, retentionErr := strconv.Atoi(value("TRASH_RETENTION_DAYS", "0"))
	if retentionErr != nil || retention < 0 || retention > 3650 {
		return Config{}, fmt.Errorf("TRASH_RETENTION_DAYS 必须为 0..3650 的整数")
	}
	configuration.TrashRetentionDays = retention
	uploadBytes, uploadBytesErr := strconv.ParseInt(value("UPLOAD_MIN_FREE_BYTES", "5368709120"), 10, 64)
	uploadPercent, uploadPercentErr := strconv.Atoi(value("UPLOAD_MIN_FREE_PERCENT", "10"))
	if uploadBytesErr != nil || uploadPercentErr != nil || uploadBytes < 0 || uploadBytes > 1<<40 || uploadPercent < 0 || uploadPercent > 50 {
		return Config{}, fmt.Errorf("上传空间保留参数无效")
	}
	configuration.UploadMinFreeBytes = uploadBytes
	configuration.UploadMinFreePercent = uploadPercent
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
	configuration.MihonRepository = value("MIHON_REPOSITORY", "https://raw.githubusercontent.com/keiyoushi/extensions/repo/repo.json")
	configuration.MihonDataDirectory = value("MIHON_DATA_DIR", filepath.Join(configuration.DataDirectory, "mihon"))
	if !filepath.IsAbs(configuration.MihonDataDirectory) {
		return Config{}, fmt.Errorf("MIHON_DATA_DIR 必须为绝对路径")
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
