package playbackproxy

import (
	"context"
	"encoding/hex"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"

	"comicatlas.local/backend/internal/platform/outbound"
)

// Serve 处理 GET/HEAD 播放代理请求；subtitleIndex 小于 0 表示媒体或播放列表，否则为字幕序号。
// 返回最终 HTTP 状态供传输层审计；响应只输出安全错误与白名单响应头，不记录上游地址或令牌。
func (service *Service) Serve(response http.ResponseWriter, request *http.Request, token string, subtitleIndex int) int {
	response.Header().Set("X-Content-Type-Options", "nosniff")
	if request.Method != http.MethodGet && request.Method != http.MethodHead {
		response.Header().Set("Allow", "GET, HEAD")
		WriteError(response, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "请求方法不受支持")
		return http.StatusMethodNotAllowed
	}
	now := service.now()
	// 每次代理请求轻量清理过期候选/会话，及时释放资源表内存与配额。
	service.prune(now)
	claims, err := service.verifyToken(token, now)
	if err != nil {
		return writePlaybackError(response, err)
	}
	switch claims.Kind {
	case kindRoot:
		sess, lookupErr := service.lookupSession(claims, now)
		if lookupErr != nil {
			return writePlaybackError(response, lookupErr)
		}
		if subtitleIndex >= 0 {
			return service.serveSubtitle(response, request, sess, subtitleIndex)
		}
		if sess.protocol == "hls" {
			return service.servePlaylist(response, request, sess, sess.url)
		}
		return service.serveStream(response, request, sess, sess.url, false)
	case kindChildPlaylist, kindChildRaw:
		if subtitleIndex >= 0 {
			return writePlaybackError(response, ErrNotFound)
		}
		sess, lookupErr := service.lookupSession(claims, now)
		if lookupErr != nil {
			return writePlaybackError(response, lookupErr)
		}
		mapKey := string(claims.Kind) + ":" + hex.EncodeToString(claims.ResourceKey)
		sess.mu.Lock()
		target, exists := sess.resources[mapKey]
		sess.mu.Unlock()
		if !exists {
			return writePlaybackError(response, ErrNotFound)
		}
		if claims.Kind == kindChildPlaylist {
			return service.servePlaylist(response, request, sess, target)
		}
		return service.serveStream(response, request, sess, target, true)
	default:
		return writePlaybackError(response, ErrNotFound)
	}
}

func (service *Service) lookupSession(claims tokenClaims, now time.Time) (*session, error) {
	service.mu.Lock()
	sess, exists := service.sessions[hex.EncodeToString(claims.ID)]
	service.mu.Unlock()
	if !exists {
		return nil, ErrNotFound
	}
	if !now.Before(sess.expires) {
		return nil, ErrExpired
	}
	return sess, nil
}

func (service *Service) servePlaylist(response http.ResponseWriter, request *http.Request, sess *session, upstreamURL string) int {
	fetchCtx, cancel := context.WithTimeout(request.Context(), service.playlistTimeout)
	defer cancel()
	fetched, err := service.client.Get(fetchCtx, upstreamURL, sess.headers)
	if err != nil {
		if request.Context().Err() != nil {
			return 499
		}
		return writePlaybackError(response, err)
	}
	if fetched.Status < 200 || fetched.Status >= 300 {
		return writePlaybackError(response, errUpstream)
	}
	base := fetched.URL
	if base == nil {
		if base, err = url.Parse(upstreamURL); err != nil {
			return writePlaybackError(response, errUnsupported)
		}
	}
	rewritten, err := RewritePlaylist(fetched.Body, base, func(target *url.URL, playlist bool) (string, error) {
		child, tokenErr := service.childToken(sess, target.String(), playlist)
		if tokenErr != nil {
			return "", tokenErr
		}
		return service.playbackPath + "/" + child, nil
	})
	if err != nil {
		return writePlaybackError(response, err)
	}
	if int64(len(rewritten)) > service.maxPlaylist {
		return writePlaybackError(response, errUpstream)
	}
	response.Header().Set("Content-Type", "application/vnd.apple.mpegurl; charset=utf-8")
	response.Header().Set("Cache-Control", "no-cache, no-store")
	response.Header().Set("X-Content-Type-Options", "nosniff")
	response.Header().Set("Content-Length", strconv.Itoa(len(rewritten)))
	response.WriteHeader(http.StatusOK)
	if request.Method != http.MethodHead {
		if _, writeErr := response.Write(rewritten); writeErr != nil {
			return streamFailureStatus(request)
		}
	}
	return http.StatusOK
}

func (service *Service) serveStream(response http.ResponseWriter, request *http.Request, sess *session, upstreamURL string, rawChild bool) int {
	if rawChild {
		if err := sess.acquire(request.Context()); err != nil {
			WriteError(response, http.StatusServiceUnavailable, "ANIME_PLAYBACK_BUSY", "播放会话并发已满")
			return http.StatusServiceUnavailable
		}
		defer sess.release()
	}
	headers := cloneHeaders(sess.headers)
	headers["Accept-Encoding"] = "identity"
	if rangeHeader := request.Header.Get("Range"); rangeHeader != "" {
		if len(rangeHeader) > 1024 || strings.ContainsAny(rangeHeader, "\r\n") {
			WriteError(response, http.StatusBadRequest, "VALIDATION_ERROR", "请求范围无效")
			return http.StatusBadRequest
		}
		headers["Range"] = rangeHeader
	}
	if ifRange := request.Header.Get("If-Range"); ifRange != "" {
		if len(ifRange) > 1024 || strings.ContainsAny(ifRange, "\r\n") {
			WriteError(response, http.StatusBadRequest, "VALIDATION_ERROR", "请求范围无效")
			return http.StatusBadRequest
		}
		headers["If-Range"] = ifRange
	}
	stream, err := service.client.OpenStream(request.Context(), outbound.StreamRequest{
		Method: request.Method, URL: upstreamURL, Headers: headers, Limit: -1,
	})
	if err != nil {
		if request.Context().Err() != nil {
			return 499
		}
		return writePlaybackError(response, err)
	}
	defer stream.Close()
	if stream.Status == http.StatusRequestedRangeNotSatisfiable {
		response.Header().Set("Cache-Control", "private, no-store")
		response.Header().Set("X-Content-Type-Options", "nosniff")
		if contentRange := stream.Header.Get("Content-Range"); contentRange != "" {
			response.Header().Set("Content-Range", contentRange)
		}
		response.WriteHeader(http.StatusRequestedRangeNotSatisfiable)
		return http.StatusRequestedRangeNotSatisfiable
	}
	if stream.Status != http.StatusOK && stream.Status != http.StatusPartialContent {
		return writePlaybackError(response, errUpstream)
	}
	for _, name := range []string{"Content-Length", "Content-Range", "Accept-Ranges", "Last-Modified", "ETag", "Content-Encoding", "Content-Language", "Content-Disposition"} {
		if value := stream.Header.Get(name); value != "" {
			response.Header().Set(name, value)
		}
	}
	response.Header().Set("Content-Type", safeStreamContentType(stream.Header.Get("Content-Type"), upstreamURL))
	response.Header().Set("Cache-Control", "private, no-store")
	response.Header().Set("X-Content-Type-Options", "nosniff")
	response.WriteHeader(stream.Status)
	if request.Method == http.MethodHead {
		return stream.Status
	}
	controller := http.NewResponseController(response)
	buffer := make([]byte, 32*1024)
	for {
		count, readErr := stream.Body.Read(buffer)
		if count > 0 {
			if _, writeErr := response.Write(buffer[:count]); writeErr != nil {
				return streamFailureStatus(request)
			}
			if flushErr := controller.Flush(); flushErr != nil && !errors.Is(flushErr, http.ErrNotSupported) {
				return streamFailureStatus(request)
			}
		}
		if readErr != nil {
			if errors.Is(readErr, io.EOF) {
				return stream.Status
			}
			return streamFailureStatus(request)
		}
	}
}

// streamFailureStatus 在下游写失败或上游中途读失败时返回非成功状态，避免访问日志伪报 200/206。
func streamFailureStatus(request *http.Request) int {
	if request != nil && request.Context().Err() != nil {
		return 499
	}
	return http.StatusInternalServerError
}

func fallbackContentType(rawURL string) string {
	extension := ""
	if parsed, err := url.Parse(rawURL); err == nil {
		extension = strings.ToLower(path.Ext(parsed.Path))
	}
	switch extension {
	case ".mp4", ".m4v":
		return "video/mp4"
	case ".webm":
		return "video/webm"
	case ".ts":
		return "video/mp2t"
	case ".m4s":
		return "video/iso.segment"
	case ".m3u8":
		return "application/vnd.apple.mpegurl"
	case ".mp3":
		return "audio/mpeg"
	case ".aac":
		return "audio/aac"
	case ".m4a":
		return "audio/mp4"
	case ".ogg":
		return "audio/ogg"
	case ".ogv":
		return "video/ogg"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".webp":
		return "image/webp"
	}
	return "application/octet-stream"
}

// safeStreamContentType 只保留安全媒体/清单 MIME，未知或危险类型（如 text/html、image/svg+xml）降级为二进制流。
func safeStreamContentType(value, rawURL string) string {
	if strings.TrimSpace(value) == "" {
		return fallbackContentType(rawURL)
	}
	mediaType, parameters, err := mime.ParseMediaType(value)
	if err != nil {
		return "application/octet-stream"
	}
	mediaType = strings.ToLower(mediaType)
	if !safeStreamMediaType(mediaType) {
		return "application/octet-stream"
	}
	if formatted := mime.FormatMediaType(mediaType, parameters); formatted != "" {
		return formatted
	}
	return mediaType
}

func safeStreamMediaType(mediaType string) bool {
	if strings.HasPrefix(mediaType, "video/") || strings.HasPrefix(mediaType, "audio/") {
		return true
	}
	switch mediaType {
	case "application/octet-stream", "binary/octet-stream", "application/mp4", "application/webm",
		"application/ogg", "application/x-matroska", "application/json", "application/vnd.apple.mpegurl", "application/x-mpegurl",
		"image/jpeg", "image/png", "image/webp", "image/gif", "image/avif", "image/bmp":
		return true
	default:
		return false
	}
}

func (service *Service) serveSubtitle(response http.ResponseWriter, request *http.Request, sess *session, index int) int {
	if index < 0 || index >= len(sess.subtitles) {
		return writePlaybackError(response, ErrNotFound)
	}
	subtitle := sess.subtitles[index]
	fetchCtx, cancel := context.WithTimeout(request.Context(), service.subtitleTimeout)
	defer cancel()
	fetched, err := service.client.Get(fetchCtx, subtitle.url, subtitle.headers)
	if err != nil {
		if request.Context().Err() != nil {
			return 499
		}
		return writePlaybackError(response, err)
	}
	if fetched.Status != http.StatusOK {
		return writePlaybackError(response, errUpstream)
	}
	var converted []byte
	switch subtitle.format {
	case "vtt":
		if !isWebVTT(fetched.Body) {
			WriteError(response, http.StatusUnprocessableEntity, "ANIME_PLAYBACK_UNSUPPORTED", "字幕格式不受支持")
			return http.StatusUnprocessableEntity
		}
		converted = fetched.Body
	case "srt":
		converted, err = SRTToVTT(fetched.Body)
		if err != nil {
			WriteError(response, http.StatusUnprocessableEntity, "ANIME_PLAYBACK_UNSUPPORTED", "字幕格式不受支持")
			return http.StatusUnprocessableEntity
		}
	default:
		WriteError(response, http.StatusUnprocessableEntity, "ANIME_PLAYBACK_UNSUPPORTED", "字幕格式不受支持")
		return http.StatusUnprocessableEntity
	}
	response.Header().Set("Content-Type", "text/vtt; charset=utf-8")
	response.Header().Set("Content-Length", strconv.Itoa(len(converted)))
	response.Header().Set("Cache-Control", "private, no-store")
	response.Header().Set("X-Content-Type-Options", "nosniff")
	response.WriteHeader(http.StatusOK)
	if request.Method != http.MethodHead {
		if _, writeErr := response.Write(converted); writeErr != nil {
			return streamFailureStatus(request)
		}
	}
	return http.StatusOK
}
