//go:build linux

package config

import (
	"net/url"
	"os"
)

// systemSourceProxy 读取桌面会话的代理环境变量；未设置时返回 nil。
func systemSourceProxy() *url.URL {
	return proxyFromEnvironment(os.Getenv)
}
