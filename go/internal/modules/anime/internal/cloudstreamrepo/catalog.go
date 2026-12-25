// Package cloudstreamrepo 拉取并解析 CloudStream 仓库清单与插件列表。
package cloudstreamrepo

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"comicatlas.local/backend/internal/modules/anime/domain"
	"comicatlas.local/backend/internal/platform/outbound"
)

// Catalog 使用受控公网客户端实时读取仓库目录。
type Catalog struct {
	client *outbound.Client
}

// New 创建仓库目录解析器。
func New(client *outbound.Client) *Catalog {
	return &Catalog{client: client}
}

// Fetch 拉取仓库清单与所有插件列表；坏条目或单个列表失败只记入 Warnings。
func (catalog *Catalog) Fetch(ctx context.Context, repositoryURL string) (domain.RepositoryCatalog, error) {
	result := domain.RepositoryCatalog{URL: repositoryURL, Entries: make([]domain.CatalogEntry, 0)}
	if catalog == nil || catalog.client == nil {
		return result, domain.NewError(domain.ErrCatalogInvalid, "", errors.New("仓库目录客户端未配置"))
	}
	if err := validateHTTPSURL(repositoryURL); err != nil {
		return result, domain.NewError(domain.ErrCatalogInvalid, "", err)
	}
	response, err := catalog.client.Get(ctx, repositoryURL, map[string]string{"Accept": "application/json, */*"})
	if err != nil {
		return result, repositoryFetchError(err)
	}
	if response.URL == nil || response.URL.Scheme != "https" {
		return result, repositoryFetchError(errors.New("仓库最终地址必须为 HTTPS"))
	}
	if response.Status != http.StatusOK {
		return result, repositoryFetchError(fmt.Errorf("仓库返回状态 %d", response.Status))
	}
	var raw manifest
	if err = json.Unmarshal(response.Body, &raw); err != nil {
		return result, domain.NewError(domain.ErrCatalogInvalid, "", errors.New("仓库清单不是有效 JSON"))
	}
	version, ok := flexibleString(raw.ManifestVersion)
	manifestVersion, versionErr := strconv.Atoi(strings.TrimSpace(version))
	if !ok || versionErr != nil || manifestVersion < 1 {
		return result, domain.NewError(domain.ErrCatalogInvalid, "", errors.New("仓库缺少有效 manifestVersion"))
	}
	if len(raw.PluginLists) == 0 {
		return result, domain.NewError(domain.ErrCatalogInvalid, "", errors.New("仓库缺少 pluginLists"))
	}
	var lists []string
	if err = json.Unmarshal(raw.PluginLists, &lists); err != nil || len(lists) == 0 {
		return result, domain.NewError(domain.ErrCatalogInvalid, "", errors.New("仓库 pluginLists 无效"))
	}
	result.Name = strings.TrimSpace(raw.Name)
	result.IconURL = raw.IconURL
	for listIndex, listURL := range lists {
		if err = ctx.Err(); err != nil {
			return result, repositoryFetchError(err)
		}
		if validateHTTPSURL(listURL) != nil {
			result.Warnings = append(result.Warnings, fmt.Sprintf("插件列表 %d 已跳过：仅允许 HTTPS 地址", listIndex+1))
			continue
		}
		listResponse, listErr := catalog.client.Get(ctx, listURL, map[string]string{"Accept": "application/json, */*"})
		if listErr != nil {
			if ctx.Err() != nil {
				return result, repositoryFetchError(ctx.Err())
			}
			result.Warnings = append(result.Warnings, fmt.Sprintf("插件列表 %d 拉取失败", listIndex+1))
			continue
		}
		if listResponse.URL == nil || listResponse.URL.Scheme != "https" {
			result.Warnings = append(result.Warnings, fmt.Sprintf("插件列表 %d 已跳过：最终地址必须为 HTTPS", listIndex+1))
			continue
		}
		if listResponse.Status != http.StatusOK {
			result.Warnings = append(result.Warnings, fmt.Sprintf("插件列表 %d 拉取失败", listIndex+1))
			continue
		}
		var entries []json.RawMessage
		if err = json.Unmarshal(listResponse.Body, &entries); err != nil || entries == nil {
			result.Warnings = append(result.Warnings, fmt.Sprintf("插件列表 %d 内容无效", listIndex+1))
			continue
		}
		for entryIndex, rawEntry := range entries {
			entry, entryErr := parseEntry(repositoryURL, rawEntry)
			if entryErr != nil {
				result.Warnings = append(result.Warnings, fmt.Sprintf("插件列表 %d 第 %d 个条目无效", listIndex+1, entryIndex+1))
				continue
			}
			result.Entries = append(result.Entries, entry)
		}
	}
	return result, nil
}

func parseEntry(repositoryURL string, rawEntry json.RawMessage) (domain.CatalogEntry, error) {
	var raw rawPlugin
	if len(rawEntry) == 0 || json.Unmarshal(rawEntry, &raw) != nil {
		return domain.CatalogEntry{}, errors.New("条目不是有效 JSON 对象")
	}
	name := strings.TrimSpace(raw.Name)
	if name == "" {
		return domain.CatalogEntry{}, errors.New("条目缺少名称")
	}
	if err := validateHTTPSURL(raw.URL); err != nil {
		return domain.CatalogEntry{}, err
	}
	version, ok := flexibleString(raw.Version)
	if !ok || strings.TrimSpace(version) == "" {
		return domain.CatalogEntry{}, errors.New("条目缺少版本")
	}
	status := ""
	if len(raw.Status) > 0 && string(raw.Status) != "null" {
		status, ok = flexibleString(raw.Status)
		if !ok {
			return domain.CatalogEntry{}, errors.New("条目状态无效")
		}
	}
	types, err := parseTypes(raw.TVTypes, raw.Types)
	if err != nil {
		return domain.CatalogEntry{}, err
	}
	internalName := strings.TrimSpace(raw.InternalName)
	if internalName == "" {
		internalName = name
	}
	key := sha256.Sum256([]byte(repositoryURL + "\x00" + internalName))
	return domain.CatalogEntry{
		ID:          hex.EncodeToString(key[:]),
		Name:        name,
		URL:         raw.URL,
		Version:     version,
		Description: raw.Description,
		Language:    raw.Language,
		Types:       types,
		IconURL:     raw.IconURL,
		FileHash:    raw.FileHash,
		Status:      status,
	}, nil
}

func parseTypes(primary, fallback json.RawMessage) ([]string, error) {
	parse := func(raw json.RawMessage) ([]string, bool) {
		if len(raw) == 0 || string(raw) == "null" {
			return nil, true
		}
		var values []string
		if err := json.Unmarshal(raw, &values); err != nil {
			return nil, false
		}
		return values, true
	}
	values, ok := parse(primary)
	if !ok {
		return nil, errors.New("条目类型无效")
	}
	if len(values) == 0 {
		values, ok = parse(fallback)
		if !ok {
			return nil, errors.New("条目类型无效")
		}
	}
	if values == nil {
		values = []string{}
	}
	return values, nil
}

// flexibleString 接受 JSON 字符串或数字，CloudStream 不同仓库对版本与状态字段的类型并不统一。
func flexibleString(raw json.RawMessage) (string, bool) {
	if len(raw) == 0 {
		return "", false
	}
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return "", false
	}
	if trimmed[0] == '"' {
		var text string
		if json.Unmarshal(raw, &text) != nil {
			return "", false
		}
		return text, true
	}
	decoder := json.NewDecoder(strings.NewReader(trimmed))
	decoder.UseNumber()
	var value any
	if decoder.Decode(&value) != nil {
		return "", false
	}
	switch typed := value.(type) {
	case json.Number:
		return typed.String(), true
	default:
		return "", false
	}
}

func validateHTTPSURL(raw string) error {
	if strings.TrimSpace(raw) != raw || raw == "" || len(raw) > 2048 {
		return errors.New("地址无效")
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "https" || parsed.Hostname() == "" || parsed.User != nil || parsed.Opaque != "" {
		return errors.New("地址必须为不含凭据的 HTTPS 地址")
	}
	if parsed.Fragment != "" {
		return errors.New("地址不能包含片段")
	}
	return nil
}

func repositoryFetchError(cause error) error {
	return domain.NewError(domain.ErrCatalogUnavailable, "", cause)
}
