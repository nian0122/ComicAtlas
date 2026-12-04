package config

import (
	"net/url"
	"strconv"
	"strings"
)

// SourceProxy 返回书源网络请求应使用的本机代理；未配置或不可用时返回 nil。
func SourceProxy() *url.URL {
	return systemSourceProxy()
}

// proxyFromEnvironment 按 HTTPS、HTTP 顺序读取代理环境变量，跳过不可用值。
func proxyFromEnvironment(getenv func(string) string) *url.URL {
	for _, name := range []string{"HTTPS_PROXY", "https_proxy", "HTTP_PROXY", "http_proxy"} {
		if value := strings.TrimSpace(getenv(name)); value != "" {
			if proxy := parseProxyURL(value); proxy != nil {
				return proxy
			}
		}
	}
	return nil
}

// parseWindowsProxyServer 解析 WinINET ProxyServer。
// 支持 "host:port" 与 "http=host:port;https=host:port" 两种格式；
// 只返回可用的 HTTP(S) 代理，SOCKS 或缺少合法端口的配置返回 nil。
func parseWindowsProxyServer(value string) *url.URL {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	if !strings.Contains(value, "=") {
		return parseProxyURL(value)
	}
	entries := make(map[string]string)
	for _, entry := range strings.Split(value, ";") {
		name, address, ok := strings.Cut(entry, "=")
		if !ok {
			continue
		}
		entries[strings.ToLower(strings.TrimSpace(name))] = strings.TrimSpace(address)
	}
	for _, name := range []string{"http", "https"} {
		if address := entries[name]; address != "" {
			return parseProxyURL(address)
		}
	}
	return nil
}

// parseProxyURL 解析单个代理地址；只接受不含凭据、带合法端口且无路径的 HTTP(S) 代理。
func parseProxyURL(value string) *url.URL {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	if !strings.Contains(value, "://") {
		value = "http://" + value
	}
	parsed, err := url.Parse(value)
	if err != nil {
		return nil
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return nil
	}
	if parsed.User != nil || parsed.Hostname() == "" {
		return nil
	}
	if parsed.RawQuery != "" || parsed.Fragment != "" {
		return nil
	}
	if parsed.Path != "" && parsed.Path != "/" {
		return nil
	}
	port, err := strconv.Atoi(parsed.Port())
	if err != nil || port < 1 || port > 65535 {
		return nil
	}
	parsed.Path = ""
	return parsed
}
