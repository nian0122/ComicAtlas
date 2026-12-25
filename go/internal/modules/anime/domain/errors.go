package domain

import "errors"

var (
	// ErrHostUnavailable 表示动漫宿主未配置、未就绪或调用失败。
	ErrHostUnavailable = errors.New("host unavailable")
	// ErrPluginNotFound 表示插件或插件来源不存在。
	ErrPluginNotFound = errors.New("plugin not found")
	// ErrPluginLoad 表示宿主无法校验或加载插件包。
	ErrPluginLoad = errors.New("plugin load failed")
	// ErrCatalogInvalid 表示仓库或目录内容不符合 CloudStream 协议。
	ErrCatalogInvalid = errors.New("catalog invalid")
	// ErrCatalogUnavailable 表示仓库目录暂时无法拉取（网络、上游状态或安全策略拒绝）。
	ErrCatalogUnavailable = errors.New("catalog unavailable")
	// ErrDownloadRestricted 表示插件包下载地址被安全策略或上游状态拒绝。
	ErrDownloadRestricted = errors.New("download restricted")
	// ErrPackageHash 表示插件包摘要或内容校验失败。
	ErrPackageHash = errors.New("package hash mismatch")
	// ErrNoPlayableStream 表示没有任何可站内播放的线路。
	ErrNoPlayableStream = errors.New("no playable stream")
	// ErrValidation 表示动漫发现请求的参数不合法。
	ErrValidation = errors.New("anime validation")
	// ErrPlaybackNotFound 表示播放候选或播放资源不存在、已失效或令牌无效。
	ErrPlaybackNotFound = errors.New("playback not found")
	// ErrPlaybackExpired 表示播放候选或播放会话已过期。
	ErrPlaybackExpired = errors.New("playback expired")
	// ErrSourceUnavailable 表示来源已停用或当前不可用。
	ErrSourceUnavailable = errors.New("anime source unavailable")
	// ErrWorkNotFound 表示尚未保存该作品快照。
	ErrWorkNotFound = errors.New("anime work not found")
	// ErrFavoriteNotFound 表示动漫收藏不存在。
	ErrFavoriteNotFound = errors.New("anime favorite not found")
)

var publicMessages = []struct {
	kind    error
	message string
}{
	{ErrHostUnavailable, "动漫宿主暂不可用"},
	{ErrPluginNotFound, "动漫插件不存在"},
	{ErrPluginLoad, "动漫插件加载失败"},
	{ErrCatalogInvalid, "动漫仓库目录无效"},
	{ErrCatalogUnavailable, "动漫仓库暂时无法访问"},
	{ErrDownloadRestricted, "插件下载地址受限"},
	{ErrPackageHash, "插件包校验失败"},
	{ErrNoPlayableStream, "没有可站内播放的线路"},
	{ErrValidation, "动漫请求参数无效"},
	{ErrPlaybackNotFound, "播放会话不存在或已失效"},
	{ErrPlaybackExpired, "播放会话已过期"},
	{ErrSourceUnavailable, "动漫来源不可用"},
	{ErrWorkNotFound, "动漫作品不存在"},
	{ErrFavoriteNotFound, "动漫收藏不存在"},
}

const fallbackPublicMessage = "动漫服务暂时不可用"

// Error 携带业务种类、安全公开文案与仅供内部识别的原因链。
type Error struct {
	kind    error
	message string
	cause   error
}

// NewError 创建带安全公开文案的业务错误；空文案回落到业务种类的固定文案。
func NewError(kind error, message string, cause error) error {
	if message == "" {
		message = messageForKind(kind)
	}
	return &Error{kind: kind, message: message, cause: cause}
}

// Error 只返回可公开给管理端的安全文案，不包含原因文本、路径或上游内容。
func (failure *Error) Error() string { return failure.message }

// Unwrap 保留内部原因链供日志分类，不进入公开文案。
func (failure *Error) Unwrap() error { return failure.cause }

// Is 同时识别业务种类与内部原因，便于调用方按固定种类分支。
func (failure *Error) Is(target error) bool {
	return target == failure.kind || errors.Is(failure.cause, target)
}

// Kind 返回业务错误的固定种类。
func (failure *Error) Kind() error { return failure.kind }

// PublicMessage 返回不包含内部原因、路径或上游内容的安全公开文案。
func PublicMessage(err error) string {
	if err == nil {
		return ""
	}
	var failure *Error
	if errors.As(err, &failure) {
		return failure.message
	}
	for _, entry := range publicMessages {
		if errors.Is(err, entry.kind) {
			return entry.message
		}
	}
	return fallbackPublicMessage
}

func messageForKind(kind error) string {
	for _, entry := range publicMessages {
		if kind != nil && errors.Is(kind, entry.kind) {
			return entry.message
		}
	}
	return fallbackPublicMessage
}
