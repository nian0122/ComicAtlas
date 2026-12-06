// Package extensionstore 解析 Mihon 扩展仓库的新版 Protobuf 与旧版 JSON 索引。
package extensionstore

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"strconv"
	"strings"
	"time"

	"google.golang.org/protobuf/encoding/protowire"

	"comicatlas.local/backend/internal/modules/sources/domain"
	"comicatlas.local/backend/internal/modules/sources/internal/fetch"
)

const maxIndexBytes = 16 << 20

// Catalog 按地址读取仓库元数据并解析扩展索引。
type Catalog struct {
	proxy *url.URL
}

// New 创建目录客户端；代理为空表示直连。
func New(proxy *url.URL) *Catalog { return &Catalog{proxy: proxy} }

// Fetch 读取指定仓库的 repo.json 与索引，返回仓库元数据与扩展清单。
func (catalog *Catalog) Fetch(ctx context.Context, repositoryURL string) (domain.MihonRepositoryCatalog, error) {
	client, err := catalog.client(repositoryURL)
	if err != nil {
		return domain.MihonRepositoryCatalog{}, err
	}
	response, err := client.Get(ctx, repositoryURL, map[string]string{"Accept": "application/json"})
	if err != nil {
		return domain.MihonRepositoryCatalog{}, err
	}
	if response.Status < 200 || response.Status >= 300 {
		return domain.MihonRepositoryCatalog{}, fmt.Errorf("%w: repo.json HTTP %d", domain.ErrCatalogInvalid, response.Status)
	}
	var repo metadata
	if err = json.Unmarshal(response.Body, &repo); err != nil || repo.Meta.SigningKeyFingerprint == "" {
		return domain.MihonRepositoryCatalog{}, fmt.Errorf("%w: repo.json 缺少签名指纹", domain.ErrCatalogInvalid)
	}
	name := repo.Meta.Name
	extensions := []domain.MihonCatalogExtension(nil)
	if repo.IndexV2 != "" {
		indexURL, resolveErr := resolveIndex(repositoryURL, repo.IndexV2)
		if resolveErr != nil {
			return domain.MihonRepositoryCatalog{}, resolveErr
		}
		index, getErr := client.Get(ctx, indexURL, map[string]string{"Accept": "application/octet-stream"})
		if getErr != nil {
			return domain.MihonRepositoryCatalog{}, getErr
		}
		if index.Status < 200 || index.Status >= 300 {
			return domain.MihonRepositoryCatalog{}, fmt.Errorf("%w: 索引 HTTP %d", domain.ErrCatalogInvalid, index.Status)
		}
		payload := index.Body
		if len(payload) >= 2 && payload[0] == 0x1f && payload[1] == 0x8b {
			reader, gzipErr := gzip.NewReader(bytes.NewReader(payload))
			if gzipErr != nil {
				return domain.MihonRepositoryCatalog{}, fmt.Errorf("%w: 索引解压失败", domain.ErrCatalogInvalid)
			}
			defer reader.Close()
			if payload, err = io.ReadAll(io.LimitReader(reader, maxIndexBytes+1)); err != nil {
				return domain.MihonRepositoryCatalog{}, fmt.Errorf("%w: 索引读取失败", domain.ErrCatalogInvalid)
			}
			if len(payload) > maxIndexBytes {
				return domain.MihonRepositoryCatalog{}, fmt.Errorf("%w: 解压后索引过大", domain.ErrCatalogInvalid)
			}
		}
		parsed, storeName, parseErr := parseCatalog(payload)
		if parseErr != nil {
			return domain.MihonRepositoryCatalog{}, parseErr
		}
		extensions = parsed
		if storeName != "" {
			name = storeName
		}
	} else {
		base := strings.TrimSuffix(repositoryURL, "/repo.json")
		index, getErr := client.Get(ctx, base+"/index.min.json", map[string]string{"Accept": "application/json"})
		if getErr != nil {
			return domain.MihonRepositoryCatalog{}, getErr
		}
		if index.Status < 200 || index.Status >= 300 {
			return domain.MihonRepositoryCatalog{}, fmt.Errorf("%w: index.min.json HTTP %d", domain.ErrCatalogInvalid, index.Status)
		}
		if extensions, err = parseLegacyCatalog(index.Body, base); err != nil {
			return domain.MihonRepositoryCatalog{}, err
		}
	}
	if name == "" {
		parsed, _ := url.Parse(repositoryURL)
		name = parsed.Hostname()
	}
	return domain.MihonRepositoryCatalog{Name: name, Fingerprint: repo.Meta.SigningKeyFingerprint, Extensions: extensions}, nil
}

func (catalog *Catalog) client(repositoryURL string) (*fetch.Client, error) {
	parsed, err := url.Parse(repositoryURL)
	if err != nil || parsed.Scheme != "https" || parsed.Hostname() == "" {
		return nil, fmt.Errorf("%w: 仓库地址无效", domain.ErrCatalogInvalid)
	}
	hosts := []string{parsed.Hostname(), "raw.githubusercontent.com", "github.com", "objects.githubusercontent.com"}
	return fetch.New(fetch.Options{Hosts: hosts, Timeout: 30 * time.Second, MaxBytes: maxIndexBytes, MaxConcurrent: 2, Proxy: catalog.proxy})
}

func resolveIndex(repositoryURL, raw string) (string, error) {
	index, err := url.Parse(raw)
	// 索引同样只接受 HTTPS，避免仓库元数据与扩展包被明文替换；同主机索引仍放行。
	if err != nil || index.Hostname() == "" || index.Scheme != "https" {
		return "", fmt.Errorf("%w: 索引地址无效", domain.ErrCatalogInvalid)
	}
	repository, _ := url.Parse(repositoryURL)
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
		return "", fmt.Errorf("%w: 未知索引主机", domain.ErrCatalogInvalid)
	}
	return index.String(), nil
}

// parseLegacyCatalog 解析旧版 index.min.json，APK 与图标按仓库目录约定拼接。
func parseLegacyCatalog(payload []byte, base string) ([]domain.MihonCatalogExtension, error) {
	var entries []legacyExtension
	if err := json.Unmarshal(payload, &entries); err != nil {
		return nil, fmt.Errorf("%w: index.min.json 无效", domain.ErrCatalogInvalid)
	}
	extensions := make([]domain.MihonCatalogExtension, 0, len(entries))
	for _, entry := range entries {
		if entry.PackageName == "" {
			return nil, fmt.Errorf("%w: 扩展缺少包名", domain.ErrCatalogInvalid)
		}
		api := legacyExtensionAPI(entry.Version)
		sources := make([]domain.MihonCatalogSource, 0, len(entry.Sources))
		for _, source := range entry.Sources {
			sources = append(sources, domain.MihonCatalogSource{
				ID:       parseLegacySourceID(source.ID),
				Name:     source.Name,
				Language: source.Language,
				BaseURL:  source.BaseURL,
			})
		}
		extensions = append(extensions, domain.MihonCatalogExtension{
			Name:           strings.TrimPrefix(entry.Name, "Tachiyomi: "),
			PackageName:    entry.PackageName,
			VersionName:    entry.Version,
			VersionCode:    entry.VersionCode,
			ExtensionAPI:   api,
			APKURL:         base + "/apk/" + entry.APK,
			IconURL:        base + "/icon/" + entry.PackageName + ".png",
			ContentWarning: legacyContentWarning(entry.NSFW),
			Sources:        sources,
		})
	}
	return extensions, nil
}

func parseLegacySourceID(raw json.RawMessage) int64 {
	if len(raw) == 0 {
		return 0
	}
	var number int64
	if json.Unmarshal(raw, &number) == nil {
		return number
	}
	var text string
	if json.Unmarshal(raw, &text) != nil {
		return 0
	}
	number, _ = strconv.ParseInt(text, 10, 64)
	return number
}

// legacyExtensionAPI 取版本号前两段作为扩展 API："1.6" 保持不变，"1.6.88" 归为 "1.6"。
func legacyExtensionAPI(version string) string {
	parts := strings.Split(version, ".")
	if len(parts) < 2 {
		return version
	}
	return parts[0] + "." + parts[1]
}

// legacyContentWarning 把旧版 index.min.json 的二进制 nsfw 标记映射为稳定取值：
// 0 为安全、1 为成人；2 按成人防御性处理，其它未知取值留空。
func legacyContentWarning(nsfw int) string {
	switch nsfw {
	case 0:
		return domain.ContentWarningSafe
	case 1, 2:
		return domain.ContentWarningNSFW
	default:
		return ""
	}
}

func parseCatalog(payload []byte) ([]domain.MihonCatalogExtension, string, error) {
	var extensions []domain.MihonCatalogExtension
	var hasList bool
	var storeName string
	for len(payload) > 0 {
		number, wire, tagLength := protowire.ConsumeTag(payload)
		if tagLength < 0 {
			return nil, "", fmt.Errorf("%w: 索引编码无效", domain.ErrCatalogInvalid)
		}
		payload = payload[tagLength:]
		switch {
		case number == 1 && wire == protowire.BytesType:
			value, length := protowire.ConsumeBytes(payload)
			if length < 0 {
				return nil, "", domain.ErrCatalogInvalid
			}
			storeName = string(value)
			payload = payload[length:]
		case number == 101 && wire == protowire.BytesType:
			value, length := protowire.ConsumeBytes(payload)
			if length < 0 {
				return nil, "", domain.ErrCatalogInvalid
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
				return nil, "", domain.ErrCatalogInvalid
			}
			payload = payload[length:]
		}
	}
	if storeName == "" || !hasList {
		return nil, "", domain.ErrCatalogInvalid
	}
	return extensions, storeName, nil
}

// 仓库的字段 101 是列表消息；列表内的字段 1 才是重复出现的扩展包。
func parseExtensionList(payload []byte) ([]domain.MihonCatalogExtension, error) {
	entries := make([]domain.MihonCatalogExtension, 0)
	for len(payload) > 0 {
		number, wire, dataLen := protowire.ConsumeField(payload)
		if dataLen < 0 {
			return nil, domain.ErrCatalogInvalid
		}
		if number == 1 && wire == protowire.BytesType {
			_, _, tagLen := protowire.ConsumeTag(payload)
			value, _ := protowire.ConsumeBytes(payload[tagLen:dataLen])
			entry, err := parseExtension(value)
			if err != nil || entry.PackageName == "" {
				return nil, domain.ErrCatalogInvalid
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
			return extension, domain.ErrCatalogInvalid
		}
		payload = payload[tagLength:]
		if wire == protowire.BytesType {
			value, length := protowire.ConsumeBytes(payload)
			if length < 0 {
				return extension, domain.ErrCatalogInvalid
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
		if wire == protowire.VarintType {
			value, length := protowire.ConsumeVarint(payload)
			if length < 0 {
				return extension, domain.ErrCatalogInvalid
			}
			switch number {
			case 5:
				extension.VersionCode = int64(value)
			case 7:
				extension.ContentWarning = contentWarning(value)
			}
			payload = payload[length:]
			continue
		}
		length := protowire.ConsumeFieldValue(number, wire, payload)
		if length < 0 {
			return extension, domain.ErrCatalogInvalid
		}
		payload = payload[length:]
	}
	return extension, nil
}

// contentWarning 把 Protobuf 索引的分级枚举映射为稳定取值：1=SAFE、2=MIXED、3=NSFW。
// 0 或未知枚举留空，不猜测为安全。
func contentWarning(value uint64) string {
	switch value {
	case 1:
		return domain.ContentWarningSafe
	case 2:
		return domain.ContentWarningMixed
	case 3:
		return domain.ContentWarningNSFW
	default:
		return ""
	}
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
