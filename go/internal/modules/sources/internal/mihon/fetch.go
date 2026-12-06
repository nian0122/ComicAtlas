// Package mihon 实现 Mihon 扩展包的下载与来源适配器。
package mihon

import (
	"bytes"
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
	"time"

	"comicatlas.local/backend/internal/modules/sources/internal/fetch"
)

// 扩展包体积上限；超过即拒绝，避免把异常响应写进缓存。
const maxPackageBytes = 32 << 20

// Fetcher 把关扩展包下载：只访问条目所属仓库与 GitHub 发布主机，按内容摘要落盘。
type Fetcher struct {
	directory string
	proxy     *url.URL
}

// NewFetcher 创建下载器；扩展包缓存位于宿主数据目录的 apk 子目录。
func NewFetcher(dataDirectory string, proxy *url.URL) (*Fetcher, error) {
	return &Fetcher{directory: filepath.Join(dataDirectory, "apk"), proxy: proxy}, nil
}

// Download 下载扩展包并返回本地路径与 SHA-256；已缓存同一内容时直接复用。
// 允许主机由条目所属仓库决定，避免安装链路被目录中的任意地址带离仓库与 GitHub。
func (fetcher *Fetcher) Download(ctx context.Context, rawURL, repositoryURL string) (string, string, error) {
	hosts := []string{"github.com", "raw.githubusercontent.com", "objects.githubusercontent.com", "release-assets.githubusercontent.com", "codeload.github.com"}
	if parsed, err := url.Parse(repositoryURL); err == nil && parsed.Hostname() != "" {
		hosts = append(hosts, parsed.Hostname())
	}
	client, err := fetch.New(fetch.Options{Hosts: hosts, Timeout: 60 * time.Second, MaxBytes: maxPackageBytes, MaxConcurrent: 1, Proxy: fetcher.proxy})
	if err != nil {
		return "", "", err
	}
	response, err := client.Get(ctx, rawURL, map[string]string{"Accept": "application/vnd.android.package-archive"})
	if err != nil {
		return "", "", err
	}
	if response.Status != http.StatusOK {
		return "", "", fmt.Errorf("%w: %d", fetch.ErrStatus, response.Status)
	}
	if len(response.Body) < 4 || !bytes.HasPrefix(response.Body, []byte("PK")) {
		return "", "", errors.New("扩展包不是有效的 APK")
	}
	digest := sha256.Sum256(response.Body)
	hash := hex.EncodeToString(digest[:])
	if err = os.MkdirAll(fetcher.directory, 0o750); err != nil {
		return "", "", err
	}
	path := filepath.Join(fetcher.directory, hash+".apk")
	if cached, readErr := os.ReadFile(path); readErr == nil && bytes.Equal(cached, response.Body) {
		return path, hash, nil
	}
	temp, err := os.CreateTemp(fetcher.directory, "download-*.apk")
	if err != nil {
		return "", "", err
	}
	tempPath := temp.Name()
	defer os.Remove(tempPath)
	if _, err = io.Copy(temp, bytes.NewReader(response.Body)); err != nil {
		temp.Close()
		return "", "", err
	}
	if err = temp.Sync(); err != nil {
		temp.Close()
		return "", "", err
	}
	if err = temp.Close(); err != nil {
		return "", "", err
	}
	if err = os.Chmod(tempPath, 0o640); err != nil {
		return "", "", err
	}
	if err = os.Rename(tempPath, path); err != nil {
		return "", "", err
	}
	return path, hash, nil
}
