// Package keiyoushi 解析 Keiyoushi 扩展仓库的 repo.json 与新索引。
package keiyoushi

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"

	"google.golang.org/protobuf/encoding/protowire"

	"comicatlas.local/backend/internal/modules/sources/domain"
	"comicatlas.local/backend/internal/modules/sources/internal/fetch"
)

// ErrCatalog 表示仓库元数据或索引不符合约定。
var ErrCatalog = errors.New("扩展仓库目录无效")

const maxIndexBytes = 16 << 20

// Catalog 读取仓库元数据并解析扩展索引。
type Catalog struct {
	repositoryURL string
	client        *fetch.Client
}

// New 创建目录客户端；只允许仓库自身与 GitHub 索引/重定向主机。
func New(repositoryURL string, proxy *url.URL) (*Catalog, error) {
	parsed, err := url.Parse(repositoryURL)
	if err != nil || parsed.Scheme != "https" && parsed.Scheme != "http" || parsed.Hostname() == "" {
		return nil, fmt.Errorf("%w: 仓库地址无效", ErrCatalog)
	}
	hosts := []string{parsed.Hostname(), "raw.githubusercontent.com", "github.com", "objects.githubusercontent.com"}
	client, err := fetch.New(fetch.Options{Hosts: hosts, Timeout: 30 * time.Second, MaxBytes: maxIndexBytes, MaxConcurrent: 2, Proxy: proxy})
	if err != nil {
		return nil, err
	}
	return &Catalog{repositoryURL: repositoryURL, client: client}, nil
}

// Fetch 读取 repo.json 与索引，返回目录快照；签名指纹来自仓库元数据。
func (catalog *Catalog) Fetch(ctx context.Context) (domain.MihonCatalog, error) {
	response, err := catalog.client.Get(ctx, catalog.repositoryURL, map[string]string{"Accept": "application/json"})
	if err != nil {
		return domain.MihonCatalog{}, err
	}
	if response.Status < 200 || response.Status >= 300 {
		return domain.MihonCatalog{}, fmt.Errorf("%w: repo.json HTTP %d", ErrCatalog, response.Status)
	}
	var repo metadata
	if err = json.Unmarshal(response.Body, &repo); err != nil || repo.IndexV2 == "" || repo.Meta.SigningKeyFingerprint == "" {
		return domain.MihonCatalog{}, fmt.Errorf("%w: repo.json 缺少索引或签名指纹", ErrCatalog)
	}
	indexURL, err := catalog.resolveIndex(repo.IndexV2)
	if err != nil {
		return domain.MihonCatalog{}, err
	}
	index, err := catalog.client.Get(ctx, indexURL, map[string]string{"Accept": "application/octet-stream"})
	if err != nil {
		return domain.MihonCatalog{}, err
	}
	payload := index.Body
	if index.Status < 200 || index.Status >= 300 {
		return domain.MihonCatalog{}, fmt.Errorf("%w: 索引 HTTP %d", ErrCatalog, index.Status)
	}
	if len(payload) >= 2 && payload[0] == 0x1f && payload[1] == 0x8b {
		reader, gzipErr := gzip.NewReader(bytes.NewReader(payload))
		if gzipErr != nil {
			return domain.MihonCatalog{}, fmt.Errorf("%w: 索引解压失败", ErrCatalog)
		}
		defer reader.Close()
		if payload, err = io.ReadAll(io.LimitReader(reader, maxIndexBytes+1)); err != nil {
			return domain.MihonCatalog{}, fmt.Errorf("%w: 索引读取失败", ErrCatalog)
		}
		if len(payload) > maxIndexBytes {
			return domain.MihonCatalog{}, fmt.Errorf("%w: 解压后索引过大", ErrCatalog)
		}
	}
	extensions, name, err := parseCatalog(payload)
	if err != nil {
		return domain.MihonCatalog{}, err
	}
	return domain.MihonCatalog{Name: name, Fingerprint: repo.Meta.SigningKeyFingerprint, Extensions: extensions}, nil
}

func (catalog *Catalog) resolveIndex(raw string) (string, error) {
	index, err := url.Parse(raw)
	if err != nil || index.Hostname() == "" || index.Scheme != "https" && index.Scheme != "http" {
		return "", fmt.Errorf("%w: 索引地址无效", ErrCatalog)
	}
	repository, _ := url.Parse(catalog.repositoryURL)
	if index.Hostname() == repository.Hostname() {
		return index.String(), nil
	}
	// GitHub raw 页面会跨域重定向；把 /raw/ 改为 raw.githubusercontent.com 的等价地址。
	if index.Host == "github.com" && index.Scheme == "https" {
		parts := strings.SplitN(strings.TrimPrefix(index.EscapedPath(), "/"), "/", 4)
		if len(parts) == 4 && parts[0] != "" && parts[1] != "" && parts[2] == "raw" && strings.Contains(parts[3], "/") {
			return "https://raw.githubusercontent.com/" + parts[0] + "/" + parts[1] + "/" + parts[3], nil
		}
	}
	if index.Hostname() != "raw.githubusercontent.com" {
		return "", fmt.Errorf("%w: 未知索引主机", ErrCatalog)
	}
	return index.String(), nil
}

func parseCatalog(payload []byte) ([]domain.MihonCatalogExtension, string, error) {
	var extensions []domain.MihonCatalogExtension
	var hasList bool
	var storeName string
	for len(payload) > 0 {
		number, wire, tagLength := protowire.ConsumeTag(payload)
		if tagLength < 0 {
			return nil, "", fmt.Errorf("%w: 索引编码无效", ErrCatalog)
		}
		payload = payload[tagLength:]
		switch {
		case number == 1 && wire == protowire.BytesType:
			value, length := protowire.ConsumeBytes(payload)
			if length < 0 {
				return nil, "", ErrCatalog
			}
			storeName = string(value)
			payload = payload[length:]
		case number == 101 && wire == protowire.BytesType:
			value, length := protowire.ConsumeBytes(payload)
			if length < 0 {
				return nil, "", ErrCatalog
			}
			list, err := parseExtensionList(value)
			if err != nil {
				return nil, "", err
			}
			extensions = append(extensions, list...)
			hasList = true
			payload = payload[length:]
		default:
			length := protowire.ConsumeFieldValue(number, wire, payload)
			if length < 0 {
				return nil, "", ErrCatalog
			}
			payload = payload[length:]
		}
	}
	if storeName == "" || !hasList {
		return nil, "", ErrCatalog
	}
	return extensions, storeName, nil
}

// 仓库的字段 101 是列表消息；列表内的字段 1 才是重复出现的扩展包。
func parseExtensionList(payload []byte) ([]domain.MihonCatalogExtension, error) {
	entries := make([]domain.MihonCatalogExtension, 0)
	for len(payload) > 0 {
		number, wire, dataLen := protowire.ConsumeField(payload)
		if dataLen < 0 {
			return nil, ErrCatalog
		}
		if number == 1 && wire == protowire.BytesType {
			_, _, tagLen := protowire.ConsumeTag(payload)
			value, _ := protowire.ConsumeBytes(payload[tagLen:dataLen])
			entry, err := parseExtension(value)
			if err != nil || entry.PackageName == "" {
				return nil, ErrCatalog
			}
			entries = append(entries, entry)
		}
		payload = payload[dataLen:]
	}
	return entries, nil
}

func parseExtension(payload []byte) (domain.MihonCatalogExtension, error) {
	var extension domain.MihonCatalogExtension
	for len(payload) > 0 {
		number, wire, tagLength := protowire.ConsumeTag(payload)
		if tagLength < 0 {
			return extension, ErrCatalog
		}
		payload = payload[tagLength:]
		if wire == protowire.BytesType {
			value, length := protowire.ConsumeBytes(payload)
			if length < 0 {
				return extension, ErrCatalog
			}
			switch number {
			case 1:
				extension.Name = string(value)
			case 2:
				extension.PackageName = string(value)
			case 3:
				extension.APKURL, extension.IconURL = parseAPK(value)
			case 4:
				extension.ExtensionAPI = string(value)
			case 6:
				extension.VersionName = string(value)
			case 8:
				extension.Sources = append(extension.Sources, parseSource(value))
			}
			payload = payload[length:]
			continue
		}
		if number == 5 && wire == protowire.VarintType {
			value, length := protowire.ConsumeVarint(payload)
			if length < 0 {
				return extension, ErrCatalog
			}
			extension.VersionCode = int64(value)
			payload = payload[length:]
			continue
		}
		length := protowire.ConsumeFieldValue(number, wire, payload)
		if length < 0 {
			return extension, ErrCatalog
		}
		payload = payload[length:]
	}
	return extension, nil
}

func parseAPK(payload []byte) (string, string) {
	var apkURL, iconURL string
	for len(payload) > 0 {
		number, wire, tagLength := protowire.ConsumeTag(payload)
		if tagLength < 0 {
			return apkURL, iconURL
		}
		payload = payload[tagLength:]
		if wire != protowire.BytesType {
			length := protowire.ConsumeFieldValue(number, wire, payload)
			if length < 0 {
				return apkURL, iconURL
			}
			payload = payload[length:]
			continue
		}
		value, length := protowire.ConsumeBytes(payload)
		if length < 0 {
			return apkURL, iconURL
		}
		switch number {
		case 1:
			apkURL = string(value)
		case 2:
			iconURL = string(value)
		}
		payload = payload[length:]
	}
	return apkURL, iconURL
}

func parseSource(payload []byte) domain.MihonCatalogSource {
	var source domain.MihonCatalogSource
	for len(payload) > 0 {
		number, wire, tagLength := protowire.ConsumeTag(payload)
		if tagLength < 0 {
			return source
		}
		payload = payload[tagLength:]
		if wire == protowire.VarintType {
			value, length := protowire.ConsumeVarint(payload)
			if length < 0 {
				return source
			}
			if number == 1 {
				source.ID = int64(value)
			}
			payload = payload[length:]
			continue
		}
		if wire != protowire.BytesType {
			length := protowire.ConsumeFieldValue(number, wire, payload)
			if length < 0 {
				return source
			}
			payload = payload[length:]
			continue
		}
		value, length := protowire.ConsumeBytes(payload)
		if length < 0 {
			return source
		}
		switch number {
		case 2:
			source.Name = string(value)
		case 3:
			source.Language = string(value)
		case 4:
			source.BaseURL = string(value)
		}
		payload = payload[length:]
	}
	return source
}
