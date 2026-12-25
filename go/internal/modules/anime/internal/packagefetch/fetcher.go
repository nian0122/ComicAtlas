// Package packagefetch 下载 CloudStream 插件包到临时文件并校验基本 ZIP 结构。
package packagefetch

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"

	"comicatlas.local/backend/internal/modules/anime/domain"
	"comicatlas.local/backend/internal/platform/outbound"
)

// Fetcher 使用公共出站客户端下载插件包；所有下载文件都落在专用临时目录。
type Fetcher struct {
	client        *outbound.Client
	tempDirectory string
}

// New 创建下载器；tempDirectory 为空时使用系统临时目录，调用方应传入应用数据目录下的专用目录。
func New(client *outbound.Client, tempDirectory string) *Fetcher {
	return &Fetcher{client: client, tempDirectory: tempDirectory}
}

// Download 下载插件包并返回绝对临时路径与实际 SHA-256；任何失败都会清理临时文件。
func (fetcher *Fetcher) Download(ctx context.Context, target string, maxBytes int64) (string, string, error) {
	if fetcher == nil || fetcher.client == nil || maxBytes < 2 {
		return "", "", domain.NewError(domain.ErrDownloadRestricted, "", errors.New("插件包下载参数无效"))
	}
	parsedTarget, err := url.Parse(target)
	if err != nil || parsedTarget.Scheme != "https" || parsedTarget.Hostname() == "" {
		return "", "", domain.NewError(domain.ErrDownloadRestricted, "", errors.New("插件包仅允许 HTTPS 地址"))
	}
	directory := fetcher.tempDirectory
	if directory == "" {
		directory = os.TempDir()
	}
	if err := os.MkdirAll(directory, 0o750); err != nil {
		return "", "", fmt.Errorf("创建插件包临时目录失败: %w", err)
	}
	absoluteDirectory, err := filepath.Abs(directory)
	if err != nil {
		return "", "", fmt.Errorf("解析插件包临时目录失败: %w", err)
	}
	file, err := os.CreateTemp(absoluteDirectory, "package-*.cs3")
	if err != nil {
		return "", "", fmt.Errorf("创建插件包临时文件失败: %w", err)
	}
	path := file.Name()
	cleanup := true
	defer func() {
		_ = file.Close()
		if cleanup {
			_ = os.Remove(path)
		}
	}()
	stream, err := fetcher.client.OpenLimit(ctx, target, map[string]string{"Accept": "application/octet-stream, */*"}, maxBytes)
	if err != nil {
		return "", "", domain.NewError(domain.ErrDownloadRestricted, "", err)
	}
	defer stream.Close()
	if stream.URL == nil || stream.URL.Scheme != "https" {
		return "", "", domain.NewError(domain.ErrDownloadRestricted, "", errors.New("插件包重定向目标必须为 HTTPS"))
	}
	if stream.Status != http.StatusOK {
		return "", "", domain.NewError(domain.ErrDownloadRestricted, "", fmt.Errorf("插件包下载状态异常: %d", stream.Status))
	}
	header := make([]byte, 2)
	if _, err = io.ReadFull(stream.Body, header); err != nil {
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			return "", "", domain.NewError(domain.ErrPackageHash, "", errors.New("插件包内容不完整"))
		}
		return "", "", downloadReadError(err)
	}
	if string(header) != "PK" {
		return "", "", domain.NewError(domain.ErrPackageHash, "", errors.New("插件包不是 ZIP 格式"))
	}
	hasher := sha256.New()
	if _, err = hasher.Write(header); err != nil {
		return "", "", fmt.Errorf("计算插件包摘要失败: %w", err)
	}
	if _, err = file.Write(header); err != nil {
		return "", "", fmt.Errorf("写入插件包失败: %w", err)
	}
	remaining := maxBytes - int64(len(header))
	written, err := io.Copy(io.MultiWriter(file, hasher), io.LimitReader(stream.Body, remaining+1))
	if err != nil {
		return "", "", downloadReadError(err)
	}
	if written > remaining {
		return "", "", domain.NewError(domain.ErrDownloadRestricted, "", fmt.Errorf("插件包超过 %d 字节", maxBytes))
	}
	if err = file.Close(); err != nil {
		return "", "", fmt.Errorf("关闭插件包临时文件失败: %w", err)
	}
	cleanup = false
	return path, hex.EncodeToString(hasher.Sum(nil)), nil
}

func downloadReadError(err error) error {
	return domain.NewError(domain.ErrDownloadRestricted, "", err)
}
