package application

import (
	"context"
	"strings"

	"comicatlas.local/backend/internal/modules/sources/domain"
)

// LoginCookieSetter 是可选的登录 Cookie 能力；只有扩展来源实现。
// 站点登录需要人机校验时无法由纯 HTTP 完成，由用户在浏览器登录后把 Cookie 交给宿主。
type LoginCookieSetter interface {
	ImportLoginCookies(context.Context, string) (domain.MihonLoginCookies, error)
	ClearLoginCookies(context.Context) error
}

// maxLoginCookieBytes 限制粘贴的 Cookie 头长度，避免把异常输入转发给宿主。
const maxLoginCookieBytes = 8192

// ImportLoginCookies 把浏览器登录后的 Cookie 头交给来源宿主；格式由宿主最终校验。
func (service *Service) ImportLoginCookies(ctx context.Context, sourceID, header string) (domain.MihonLoginCookies, error) {
	header = strings.TrimSpace(header)
	if !validLoginCookieHeader(header) {
		return domain.MihonLoginCookies{}, ErrLoginCookieInvalid
	}
	source, err := service.resolve(sourceID)
	if err != nil {
		return domain.MihonLoginCookies{}, err
	}
	setter, ok := source.(LoginCookieSetter)
	if !ok {
		return domain.MihonLoginCookies{}, ErrLoginUnsupported
	}
	return setter.ImportLoginCookies(ctx, header)
}

// ClearLoginCookies 清除来源主机已有的登录 Cookie。
func (service *Service) ClearLoginCookies(ctx context.Context, sourceID string) error {
	source, err := service.resolve(sourceID)
	if err != nil {
		return err
	}
	setter, ok := source.(LoginCookieSetter)
	if !ok {
		return ErrLoginUnsupported
	}
	return setter.ClearLoginCookies(ctx)
}

// validLoginCookieHeader 只校验传输契约：非空、长度、控制字符与基本键值形状；
// Cookie 名称与值的语义由宿主按扩展的请求链校验。
func validLoginCookieHeader(header string) bool {
	if header == "" || len(header) > maxLoginCookieBytes || !strings.Contains(header, "=") {
		return false
	}
	for _, character := range header {
		if character < 0x20 || character == 0x7f {
			return false
		}
	}
	return true
}
