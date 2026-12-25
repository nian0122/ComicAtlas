package imageproxy

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"strconv"

	"comicatlas.local/backend/internal/platform/imagecache"
	"comicatlas.local/backend/internal/platform/outbound"
)

// WriteError 输出统一 API 安全错误信封，不包含上游地址、图片内容或 token。
func WriteError(response http.ResponseWriter, status int, code, message string) {
	response.Header().Set("Content-Type", "application/json; charset=utf-8")
	response.Header().Set("Cache-Control", "no-store")
	response.Header().Set("X-Content-Type-Options", "nosniff")
	response.WriteHeader(status)
	_ = json.NewEncoder(response).Encode(apiErrorEnvelope{Error: apiError{Code: code, Message: message, Details: []string{}}})
}

func (service *Service) writeSafeError(response http.ResponseWriter, request *http.Request, status int, code, message string) int {
	if request.Method == http.MethodHead {
		response.Header().Set("Content-Type", "application/json; charset=utf-8")
		response.Header().Set("Cache-Control", "no-store")
		response.Header().Set("X-Content-Type-Options", "nosniff")
		response.WriteHeader(status)
		return status
	}
	WriteError(response, status, code, message)
	return status
}

// Serve 处理 GET/HEAD 图片代理请求；HEAD 仍校验真实图片字节但不写响应体。
func (service *Service) Serve(response http.ResponseWriter, request *http.Request, token string) int {
	response.Header().Set("X-Content-Type-Options", "nosniff")
	if request.Method != http.MethodGet && request.Method != http.MethodHead {
		response.Header().Set("Allow", "GET, HEAD")
		return service.writeSafeError(response, request, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "请求方法不受支持")
	}
	now := service.now()
	service.prune(now)
	resourceKey, err := service.verifyToken(token, now)
	if err != nil {
		if errors.Is(err, errExpired) {
			return service.writeSafeError(response, request, http.StatusGone, "ANIME_IMAGE_EXPIRED", "图片已过期，请刷新页面重新获取")
		}
		return service.writeSafeError(response, request, http.StatusNotFound, "ANIME_IMAGE_NOT_FOUND", "图片不存在或已失效")
	}
	mapKey := hex.EncodeToString(resourceKey)
	service.mu.Lock()
	entry, exists := service.entries[mapKey]
	if exists && !now.Before(entry.expires) {
		delete(service.entries, mapKey)
		exists = false
	}
	service.mu.Unlock()
	if !exists {
		return service.writeSafeError(response, request, http.StatusNotFound, "ANIME_IMAGE_NOT_FOUND", "图片不存在或已失效")
	}
	// 整个 fetch（含并发槽等待、outbound 重试与响应读取）共享一个总 deadline；到期后不再重试。
	fetchCtx, cancel := context.WithTimeout(request.Context(), service.timeout)
	defer cancel()
	if service.store != nil {
		image, err := service.openCachedImage(fetchCtx, entry.url)
		if err != nil {
			if request.Context().Err() != nil {
				return 499
			}
			return service.writeFetchError(response, request, err)
		}
		defer image.Close()
		return service.writeCachedImage(response, request, image)
	}
	data, contentType, err := service.fetch(fetchCtx, entry.url)
	if err != nil {
		if request.Context().Err() != nil {
			return 499
		}
		return service.writeFetchError(response, request, err)
	}
	return service.writeImage(response, request, data, contentType)
}

func (service *Service) openCachedImage(ctx context.Context, target string) (imagecache.Image, error) {
	key := "anime\x00" + target
	return imagecache.OpenCached(ctx, service.store, service.flights, key, func(ctx context.Context) error {
		data, _, err := service.fetch(ctx, target)
		if err != nil {
			return err
		}
		return service.store.Put(ctx, key, bytes.NewReader(data))
	})
}

func (service *Service) writeCachedImage(response http.ResponseWriter, request *http.Request, image imagecache.Image) int {
	response.Header().Set("Content-Type", image.ContentType)
	response.Header().Set("Cache-Control", "private, no-store")
	response.Header().Set("ETag", image.ETag)
	response.Header().Set("X-Content-Type-Options", "nosniff")
	if image.CacheHit {
		response.Header().Set("X-Image-Cache", "hit")
	} else {
		response.Header().Set("X-Image-Cache", "miss")
	}
	tracked := &statusRecorder{ResponseWriter: response, status: http.StatusOK}
	http.ServeContent(tracked, request, "image", image.ModTime, image.File)
	return tracked.status
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (recorder *statusRecorder) WriteHeader(status int) {
	recorder.status = status
	recorder.ResponseWriter.WriteHeader(status)
}

func (recorder *statusRecorder) Write(data []byte) (int, error) {
	return recorder.ResponseWriter.Write(data)
}

func (service *Service) writeImage(response http.ResponseWriter, request *http.Request, data []byte, contentType string) int {
	response.Header().Set("Content-Type", contentType)
	response.Header().Set("Content-Length", strconv.Itoa(len(data)))
	response.Header().Set("Cache-Control", "private, no-store")
	response.Header().Set("X-Content-Type-Options", "nosniff")
	response.WriteHeader(http.StatusOK)
	if request.Method != http.MethodHead {
		_, _ = response.Write(data)
	}
	return http.StatusOK
}

func (service *Service) fetch(ctx context.Context, target string) ([]byte, string, error) {
	const imageAccept = "image/webp,image/png,image/jpeg,image/gif,image/bmp,image/*;q=0.8,*/*;q=0.5"
	fetched, err := service.client.Get(ctx, target, map[string]string{"Accept": imageAccept})
	if err != nil {
		return nil, "", err
	}
	if fetched.Status < 200 || fetched.Status >= 300 {
		return nil, "", errUpstreamImage
	}
	if !allowedDeclaredImageType(fetched.ContentType) {
		return nil, "", errUnsupportedImg
	}
	contentType := sniffImage(fetched.Body)
	if contentType == "" {
		return nil, "", errUnsupportedImg
	}
	return fetched.Body, contentType, nil
}

func (service *Service) writeFetchError(response http.ResponseWriter, request *http.Request, err error) int {
	var networkError net.Error
	switch {
	case errors.Is(err, errUnsupportedImg), errors.Is(err, imagecache.ErrInvalid):
		return service.writeSafeError(response, request, http.StatusUnprocessableEntity, "ANIME_IMAGE_UNSUPPORTED", "图片格式不受支持或内容无效")
	case errors.Is(err, outbound.ErrOversize), errors.Is(err, imagecache.ErrTooLarge):
		return service.writeSafeError(response, request, http.StatusRequestEntityTooLarge, "ANIME_IMAGE_TOO_LARGE", "图片超过大小上限")
	case errors.Is(err, context.DeadlineExceeded), errors.As(err, &networkError) && networkError.Timeout():
		return service.writeSafeError(response, request, http.StatusGatewayTimeout, "ANIME_IMAGE_TIMEOUT", "图片请求超时")
	default:
		return service.writeSafeError(response, request, http.StatusBadGateway, "ANIME_IMAGE_UNAVAILABLE", "图片暂时不可用")
	}
}
