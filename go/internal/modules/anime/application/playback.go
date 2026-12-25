package application

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"comicatlas.local/backend/internal/modules/anime/application/ports"
	"comicatlas.local/backend/internal/modules/anime/domain"
	"comicatlas.local/backend/internal/modules/anime/internal/playbackproxy"
)

const (
	maxEpisodeDataBytes     = 8192
	maxStreamLookupAttempts = 2
)

// Streams 按已存来源解析线路，只调用所属插件并生成短时候选；不向前端暴露上游地址或请求头。
func (service *Service) Streams(ctx context.Context, sourceID, episodeData string, isMovie bool) ([]domain.StreamCandidate, error) {
	sourceID = strings.TrimSpace(sourceID)
	if sourceID == "" || len(sourceID) > 200 || strings.TrimSpace(episodeData) == "" || len(episodeData) > maxEpisodeDataBytes {
		return nil, domain.NewError(domain.ErrValidation, "线路解析参数无效", nil)
	}
	source, plugin, err := service.resolveEnabledSource(ctx, sourceID)
	if err != nil {
		return nil, err
	}
	if service.playback == nil {
		return nil, domain.NewError(domain.ErrHostUnavailable, "播放代理未配置", errors.New("播放代理未配置"))
	}
	var result domain.StreamResult
	for attempt := 0; attempt < maxStreamLookupAttempts; attempt++ {
		if err = ctx.Err(); err != nil {
			return nil, normalizeHostError(err)
		}
		result, err = service.streamsForPlugin(ctx, plugin, source.ProviderKey, episodeData, isMovie)
		if err != nil {
			return nil, normalizeHostError(err)
		}
		// 插件偶发返回空线路但下一次可恢复；仅对空结果做一次有界重试，保留已有部分线路。
		if len(result.Links) > 0 {
			break
		}
	}
	candidates := service.playback.CreateCandidates(ctx, result.Links)
	if candidates == nil {
		candidates = []domain.StreamCandidate{}
	}
	return candidates, nil
}

// streamsForPlugin 只接受按插件隔离的线路协议，禁止回落到旧的全局提供商查找。
func (service *Service) streamsForPlugin(ctx context.Context, plugin domain.Plugin, providerID, episodeData string, isMovie bool) (domain.StreamResult, error) {
	if scoped, ok := service.host.(ports.CloudStreamPluginScopedHost); ok {
		return scoped.PluginStreams(ctx, plugin, providerID, episodeData, isMovie)
	}
	if scoped, ok := service.pluginHost.(ports.CloudStreamPluginScopedHost); ok {
		return scoped.PluginStreams(ctx, plugin, providerID, episodeData, isMovie)
	}
	return domain.StreamResult{}, domain.NewError(domain.ErrHostUnavailable, "动漫宿主不支持按插件解析线路", errors.New("宿主未实现按插件线路协议"))
}

// Playback 为可播候选创建内存播放会话，并映射不存在、过期与不可播错误为安全业务错误。
func (service *Service) Playback(ctx context.Context, candidateID string) (domain.Playback, error) {
	if service.playback == nil {
		return domain.Playback{}, domain.NewError(domain.ErrHostUnavailable, "播放代理未配置", errors.New("播放代理未配置"))
	}
	if candidateID == "" || len(candidateID) > 512 {
		return domain.Playback{}, domain.NewError(domain.ErrPlaybackNotFound, "", errors.New("候选 id 无效"))
	}
	playback, err := service.playback.CreatePlayback(ctx, candidateID)
	if err != nil {
		switch {
		case errors.Is(err, playbackproxy.ErrExpired):
			return domain.Playback{}, domain.NewError(domain.ErrPlaybackExpired, "", err)
		case errors.Is(err, playbackproxy.ErrNotFound):
			return domain.Playback{}, domain.NewError(domain.ErrPlaybackNotFound, "", err)
		case errors.Is(err, playbackproxy.ErrNotPlayable):
			return domain.Playback{}, domain.NewError(domain.ErrNoPlayableStream, "", err)
		default:
			return domain.Playback{}, domain.NewError(domain.ErrHostUnavailable, "播放会话创建失败", err)
		}
	}
	if playback.Subtitles == nil {
		playback.Subtitles = []domain.PlaybackSubtitle{}
	}
	return playback, nil
}

// ServePlayback 把媒体代理请求委托给内层播放代理，传输层不直接接触令牌或上游地址。
func (service *Service) ServePlayback(response http.ResponseWriter, request *http.Request, token string, subtitleIndex int) int {
	if service.playback == nil {
		playbackproxy.WriteError(response, http.StatusServiceUnavailable, "ANIME_HOST_UNAVAILABLE", "动漫宿主暂不可用")
		return http.StatusServiceUnavailable
	}
	return service.playback.Serve(response, request, token, subtitleIndex)
}
