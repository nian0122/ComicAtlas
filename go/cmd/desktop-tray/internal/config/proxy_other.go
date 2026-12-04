//go:build !windows && !linux

package config

import "net/url"

// systemSourceProxy 在未支持的平台上不启用书源代理。
func systemSourceProxy() *url.URL { return nil }
