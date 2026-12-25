package httpapi

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	animedomain "comicatlas.local/backend/internal/modules/anime/domain"
)

// animeStreamsRequest 是解析动漫线路的请求体；episodeData 为插件返回的不透明剧集标识。
type animeStreamsRequest struct {
	SourceID    string `json:"sourceId"`
	EpisodeData string `json:"episodeData"`
	IsMovie     bool   `json:"isMovie"`
}

// animeStreamsView 是线路候选响应；候选只含元数据与不透明 id，不含上游地址与请求头。
type animeStreamsView struct {
	Candidates []animedomain.StreamCandidate `json:"candidates"`
}

// animePlaybackRequest 是创建播放会话的请求体。
type animePlaybackRequest struct {
	CandidateID string `json:"candidateId"`
}

const animePlaybackWriteIdleTimeout = 30 * time.Second

// serveAnimePlayback 分发线路解析、播放会话与媒体代理路由；阅读端按访问策略允许发现与播放所需的线路解析、会话创建及媒体/字幕代理，管理与安装接口仅管理入口可用。
func (application *Application) serveAnimePlayback(response http.ResponseWriter, request *http.Request, resource []string) (int, bool) {
	if len(resource) == 3 && resource[1] == "media" && resource[2] == "streams" {
		if !onlineMethod(response, request, http.MethodPost) {
			return http.StatusMethodNotAllowed, true
		}
		var body animeStreamsRequest
		if !decodeBody(response, request, &body) {
			return http.StatusBadRequest, true
		}
		body.SourceID = strings.TrimSpace(body.SourceID)
		if body.SourceID == "" || len(body.SourceID) > 200 || !validAnimePathID(body.SourceID) ||
			strings.TrimSpace(body.EpisodeData) == "" || len(body.EpisodeData) > 8192 {
			return fail(response, http.StatusBadRequest, "VALIDATION_ERROR", "线路解析参数无效"), true
		}
		candidates, err := application.Anime.Streams(request.Context(), body.SourceID, body.EpisodeData, body.IsMovie)
		if err != nil {
			return animeError(response, err), true
		}
		if candidates == nil {
			candidates = []animedomain.StreamCandidate{}
		}
		writeData(response, animeStreamsView{Candidates: candidates})
		return http.StatusOK, true
	}
	if len(resource) >= 2 && resource[1] == "playback" {
		switch {
		case len(resource) == 2:
			if !onlineMethod(response, request, http.MethodPost) {
				return http.StatusMethodNotAllowed, true
			}
			var body animePlaybackRequest
			if !decodeBody(response, request, &body) {
				return http.StatusBadRequest, true
			}
			if body.CandidateID == "" || len(body.CandidateID) > 512 || !validAnimePathID(body.CandidateID) {
				return fail(response, http.StatusBadRequest, "VALIDATION_ERROR", "播放候选参数无效"), true
			}
			playback, err := application.Anime.Playback(request.Context(), body.CandidateID)
			if err != nil {
				return animeError(response, err), true
			}
			if playback.Subtitles == nil {
				playback.Subtitles = []animedomain.PlaybackSubtitle{}
			}
			writeData(response, playback)
			return http.StatusOK, true
		case len(resource) == 3:
			if !onlineMethod(response, request, http.MethodGet, http.MethodHead) {
				return http.StatusMethodNotAllowed, true
			}
			token := resource[2]
			if !validPlaybackTokenPath(token) {
				return fail(response, http.StatusNotFound, "ANIME_PLAYBACK_NOT_FOUND", "播放资源不存在或已失效"), true
			}
			return application.serveAnimePlaybackResource(response, request, token, -1), true
		case len(resource) == 5 && resource[3] == "sub":
			if !onlineMethod(response, request, http.MethodGet, http.MethodHead) {
				return http.StatusMethodNotAllowed, true
			}
			token := resource[2]
			index, err := strconv.Atoi(resource[4])
			if err != nil || index < 0 || index > 4096 || strconv.Itoa(index) != resource[4] || !validPlaybackTokenPath(token) {
				return fail(response, http.StatusNotFound, "ANIME_PLAYBACK_NOT_FOUND", "播放资源不存在或已失效"), true
			}
			return application.serveAnimePlaybackResource(response, request, token, index), true
		default:
			return fail(response, http.StatusNotFound, "NOT_FOUND", "资源不存在"), true
		}
	}
	return 0, false
}

func validPlaybackTokenPath(token string) bool {
	return token != "" && len(token) <= 512 && validAnimePathID(token)
}

// newAnimePlaybackResponseWriter 包装播放/字幕响应，在每次 WriteHeader/Write 时刷新空闲写 deadline 并保留 Unwrap 以便 Flush 穿透。
func newAnimePlaybackResponseWriter(response http.ResponseWriter, writeIdleTimeout time.Duration) *statusWriter {
	return &statusWriter{ResponseWriter: response, status: http.StatusOK, writeIdleTimeout: writeIdleTimeout}
}

// serveAnimePlaybackResource 用带空闲写刷新与状态跟踪的响应包装调用播放代理；写失败返回代理的错误状态而非伪成功。
func (application *Application) serveAnimePlaybackResource(response http.ResponseWriter, request *http.Request, token string, subtitleIndex int) int {
	tracked := newAnimePlaybackResponseWriter(response, animePlaybackWriteIdleTimeout)
	status := application.Anime.ServePlayback(tracked, request, token, subtitleIndex)
	if status == http.StatusOK && tracked.status != http.StatusOK {
		return tracked.status
	}
	return status
}
