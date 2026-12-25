package cloudstreamhost

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"comicatlas.local/backend/internal/modules/anime/application/ports"
	"comicatlas.local/backend/internal/modules/anime/domain"
)

var (
	errProtocol                                   = errors.New("宿主协议异常")
	_           ports.CloudStreamHost             = (*Supervisor)(nil)
	_           ports.CloudStreamPluginScopedHost = (*Supervisor)(nil)
)

type hostError struct {
	Status int
	Code   string
}

func (failure *hostError) Error() string {
	return fmt.Sprintf("动漫宿主响应异常（状态 %d，代码 %s）", failure.Status, failure.Code)
}

func (running *runningProcess) health(ctx context.Context) (healthResponse, error) {
	var response healthResponse
	err := running.call(ctx, http.MethodGet, "/v1/health", nil, &response)
	return response, err
}

func (running *runningProcess) listProviders(ctx context.Context) ([]domain.Provider, error) {
	var response providersResponse
	if err := running.call(ctx, http.MethodGet, "/v1/providers", nil, &response); err != nil {
		return nil, err
	}
	return response.Providers, nil
}

func (running *runningProcess) call(ctx context.Context, method, path string, payload any, target any) error {
	var reader io.Reader
	if payload != nil {
		body, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(body)
	}
	request, err := http.NewRequestWithContext(ctx, method, running.baseURL+path, reader)
	if err != nil {
		return err
	}
	request.Header.Set("Accept", "application/json")
	if payload != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	request.Header.Set("Authorization", "Bearer "+running.token)
	response, err := running.client.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(response.Body, maxHostResponseBytes+1))
	if err != nil {
		return err
	}
	if len(raw) > maxHostResponseBytes {
		return fmt.Errorf("%w: 响应超过大小上限", errProtocol)
	}
	if response.StatusCode != http.StatusOK {
		var envelope protocolEnvelope
		if json.Unmarshal(raw, &envelope) == nil && envelope.Error.Code != "" {
			return &hostError{Status: response.StatusCode, Code: envelope.Error.Code}
		}
		return &hostError{Status: response.StatusCode}
	}
	if target == nil {
		return nil
	}
	if err = json.Unmarshal(raw, target); err != nil {
		return fmt.Errorf("%w: 响应内容无效", errProtocol)
	}
	return nil
}

// Home 读取指定提供商首页指定分区的指定页及 hasNext。
func (supervisor *Supervisor) Home(ctx context.Context, providerID string, section, page int) (domain.HomeResult, error) {
	section, ok := domain.NormalizeAnimeSection(section)
	if !ok {
		return domain.HomeResult{}, domain.NewError(domain.ErrValidation, "分页参数无效", errors.New("分区超出范围"))
	}
	page, ok = domain.NormalizeAnimePage(page)
	if !ok {
		return domain.HomeResult{}, domain.NewError(domain.ErrValidation, "分页参数无效", errors.New("页码超出范围"))
	}
	running, err := supervisor.processForProvider(ctx, providerID)
	if err != nil {
		return domain.HomeResult{}, err
	}
	return supervisor.homeOn(ctx, running, providerID, section, page)
}

// PluginHome 只启动并调用所属插件的首页协议指定分区与页，避免同提供商 ID 串到其它插件。
func (supervisor *Supervisor) PluginHome(ctx context.Context, plugin domain.Plugin, providerID string, section, page int) (domain.HomeResult, error) {
	section, ok := domain.NormalizeAnimeSection(section)
	if !ok {
		return domain.HomeResult{}, domain.NewError(domain.ErrValidation, "分页参数无效", errors.New("分区超出范围"))
	}
	page, ok = domain.NormalizeAnimePage(page)
	if !ok {
		return domain.HomeResult{}, domain.NewError(domain.ErrValidation, "分页参数无效", errors.New("页码超出范围"))
	}
	running, err := supervisor.runningForPluginProvider(ctx, plugin, providerID)
	if err != nil {
		return domain.HomeResult{}, err
	}
	return supervisor.homeOn(ctx, running, providerID, section, page)
}

func (supervisor *Supervisor) homeOn(ctx context.Context, running *runningProcess, providerID string, section, page int) (domain.HomeResult, error) {
	callCtx, cancel := context.WithTimeout(ctx, supervisor.callTimeout)
	defer cancel()
	var response homeResponse
	if err := running.call(callCtx, http.MethodPost, "/v1/home", homeRequest{ProviderID: providerID, Section: section, Page: page}, &response); err != nil {
		if shouldRestartProcess(callCtx, err) {
			supervisor.stopRunning(running)
		}
		return domain.HomeResult{}, mapCallError(err)
	}
	return domain.NormalizeHomeResult(domain.HomeResult{Tabs: response.Tabs, Items: response.Items, HasNext: response.HasNext}), nil
}

// Search 调用指定提供商关键词搜索指定页与 hasNext。
func (supervisor *Supervisor) Search(ctx context.Context, providerID, query string, page int) (domain.SearchResult, error) {
	page, ok := domain.NormalizeAnimePage(page)
	if !ok {
		return domain.SearchResult{}, domain.NewError(domain.ErrValidation, "分页参数无效", errors.New("页码超出范围"))
	}
	running, err := supervisor.processForProvider(ctx, providerID)
	if err != nil {
		return domain.SearchResult{}, err
	}
	return supervisor.searchOn(ctx, running, providerID, query, page)
}

// PluginSearch 只启动并调用所属插件的搜索协议。
func (supervisor *Supervisor) PluginSearch(ctx context.Context, plugin domain.Plugin, providerID, query string, page int) (domain.SearchResult, error) {
	page, ok := domain.NormalizeAnimePage(page)
	if !ok {
		return domain.SearchResult{}, domain.NewError(domain.ErrValidation, "分页参数无效", errors.New("页码超出范围"))
	}
	running, err := supervisor.runningForPluginProvider(ctx, plugin, providerID)
	if err != nil {
		return domain.SearchResult{}, err
	}
	return supervisor.searchOn(ctx, running, providerID, query, page)
}

func (supervisor *Supervisor) searchOn(ctx context.Context, running *runningProcess, providerID, query string, page int) (domain.SearchResult, error) {
	callCtx, cancel := context.WithTimeout(ctx, supervisor.callTimeout)
	defer cancel()
	var response searchResponse
	if err := running.call(callCtx, http.MethodPost, "/v1/search", searchRequest{ProviderID: providerID, Query: query, Page: page}, &response); err != nil {
		if shouldRestartProcess(callCtx, err) {
			supervisor.stopRunning(running)
		}
		return domain.SearchResult{}, mapCallError(err)
	}
	return domain.NormalizeSearchResult(domain.SearchResult{Items: response.Items, HasNext: response.HasNext}), nil
}

// Media 读取作品详情并把宿主 plot 映射为 Description。
func (supervisor *Supervisor) Media(ctx context.Context, providerID, url string) (domain.MediaDetail, error) {
	running, err := supervisor.processForProvider(ctx, providerID)
	if err != nil {
		return domain.MediaDetail{}, err
	}
	return supervisor.mediaOn(ctx, running, providerID, url)
}

// PluginMedia 只启动并调用所属插件的详情协议。
func (supervisor *Supervisor) PluginMedia(ctx context.Context, plugin domain.Plugin, providerID, url string) (domain.MediaDetail, error) {
	running, err := supervisor.runningForPluginProvider(ctx, plugin, providerID)
	if err != nil {
		return domain.MediaDetail{}, err
	}
	return supervisor.mediaOn(ctx, running, providerID, url)
}

func (supervisor *Supervisor) mediaOn(ctx context.Context, running *runningProcess, providerID, url string) (domain.MediaDetail, error) {
	callCtx, cancel := context.WithTimeout(ctx, supervisor.callTimeout)
	defer cancel()
	var response hostMedia
	if err := running.call(callCtx, http.MethodPost, "/v1/media", mediaRequest{ProviderID: providerID, URL: url}, &response); err != nil {
		if shouldRestartProcess(callCtx, err) {
			supervisor.stopRunning(running)
		}
		return domain.MediaDetail{}, mapCallError(err)
	}
	detail := domain.MediaDetail{
		Name: response.Name, URL: response.URL, PosterURL: response.PosterURL, Description: response.Plot,
		Year: response.Year, Tags: response.Tags, Type: response.Type, Episodes: response.Episodes,
	}
	if detail.Tags == nil {
		detail.Tags = []string{}
	}
	if detail.Episodes == nil {
		detail.Episodes = []domain.Episode{}
	}
	return detail, nil
}

// runningForPluginProvider 通过所属插件的 ensurePlugin 懒启动，并核对该插件确实声明了提供商。
func (supervisor *Supervisor) runningForPluginProvider(ctx context.Context, plugin domain.Plugin, providerID string) (*runningProcess, error) {
	running, err := supervisor.ensurePlugin(ctx, plugin)
	if err != nil {
		return nil, err
	}
	for _, provider := range running.providers {
		if provider.ID == providerID {
			return running, nil
		}
	}
	return nil, domain.NewError(domain.ErrPluginNotFound, "", errors.New("未找到提供商"))
}

// Streams 调用插件解析线路；streams 使用更长的独立超时。
func (supervisor *Supervisor) Streams(ctx context.Context, providerID, data string, isMovie bool) (domain.StreamResult, error) {
	running, err := supervisor.processForProvider(ctx, providerID)
	if err != nil {
		return domain.StreamResult{}, err
	}
	return supervisor.streamsOn(ctx, running, providerID, data, isMovie)
}

// PluginStreams 只启动并调用所属插件解析线路，并核对该插件确实声明了提供商。
func (supervisor *Supervisor) PluginStreams(ctx context.Context, plugin domain.Plugin, providerID, data string, isMovie bool) (domain.StreamResult, error) {
	running, err := supervisor.runningForPluginProvider(ctx, plugin, providerID)
	if err != nil {
		return domain.StreamResult{}, err
	}
	return supervisor.streamsOn(ctx, running, providerID, data, isMovie)
}

func (supervisor *Supervisor) streamsOn(ctx context.Context, running *runningProcess, providerID, data string, isMovie bool) (domain.StreamResult, error) {
	callCtx, cancel := context.WithTimeout(ctx, supervisor.streamsTimeout)
	defer cancel()
	var response streamsResponse
	if err := running.call(callCtx, http.MethodPost, "/v1/streams", streamsRequest{ProviderID: providerID, Data: data, IsMovie: isMovie}, &response); err != nil {
		if shouldRestartProcess(callCtx, err) {
			supervisor.stopRunning(running)
		}
		return domain.StreamResult{}, mapCallError(err)
	}
	links := response.Links
	if links == nil {
		links = []domain.StreamLink{}
	}
	for index := range links {
		if links[index].Subtitles == nil {
			links[index].Subtitles = []domain.Subtitle{}
		}
	}
	return domain.StreamResult{Links: links, TimedOut: response.TimedOut}, nil
}

func shouldRestartProcess(ctx context.Context, err error) bool {
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) || ctx.Err() != nil {
		return true
	}
	var failure *hostError
	if errors.As(err, &failure) {
		return failure.Status == http.StatusGatewayTimeout
	}
	return true
}

func mapCallError(err error) error {
	if err == nil {
		return nil
	}
	var failure *hostError
	if errors.As(err, &failure) {
		switch failure.Status {
		case http.StatusBadRequest:
			// 宿主仅对请求契约或未声明分区返回 400 INVALID_REQUEST，属于可修正参数错误，不是进程故障。
			if failure.Code == "INVALID_REQUEST" {
				return domain.NewError(domain.ErrValidation, "请求参数无效", err)
			}
			return domain.NewError(domain.ErrHostUnavailable, "", err)
		case http.StatusNotFound:
			return domain.NewError(domain.ErrPluginNotFound, "", err)
		case http.StatusUnauthorized, http.StatusForbidden:
			return domain.NewError(domain.ErrHostUnavailable, "", err)
		case http.StatusGatewayTimeout:
			return domain.NewError(domain.ErrHostUnavailable, "插件调用超时", err)
		case http.StatusNotImplemented:
			return domain.NewError(domain.ErrHostUnavailable, "当前插件不支持该操作", err)
		case http.StatusBadGateway:
			return domain.NewError(domain.ErrHostUnavailable, "插件调用失败", err)
		default:
			return domain.NewError(domain.ErrHostUnavailable, "", err)
		}
	}
	if errors.Is(err, errProtocol) {
		return domain.NewError(domain.ErrHostUnavailable, "动漫宿主响应异常", err)
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return domain.NewError(domain.ErrHostUnavailable, "动漫宿主响应超时", err)
	}
	return domain.NewError(domain.ErrHostUnavailable, "", err)
}
