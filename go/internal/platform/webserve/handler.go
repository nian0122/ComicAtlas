//go:build desktop

package webserve

import (
	"bytes"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"path"
	"strings"
)

const (
	immutableCacheControl = "public, max-age=31536000, immutable"
	noCacheControl        = "no-cache"
)

var contentTypeByExtension = map[string]string{
	".js":    "text/javascript; charset=utf-8",
	".css":   "text/css; charset=utf-8",
	".svg":   "image/svg+xml",
	".json":  "application/json; charset=utf-8",
	".ico":   "image/x-icon",
	".png":   "image/png",
	".jpg":   "image/jpeg",
	".jpeg":  "image/jpeg",
	".webp":  "image/webp",
	".woff2": "font/woff2",
}

func newHandler(assets fs.FS, role Role, managementURL string, api http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestPath := r.URL.Path
		if requestPath == managementEntry {
			target := "/manage"
			if role == Reading {
				target = readingManagementURL(r, managementURL)
			}
			http.Redirect(w, r, target, http.StatusFound)
			return
		}
		if strings.HasPrefix(requestPath, "/api/v1/") || strings.HasPrefix(requestPath, "/health/") {
			api.ServeHTTP(w, r)
			return
		}
		if strings.HasPrefix(requestPath, "/api/") || strings.HasPrefix(requestPath, "/files/") {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
			return
		}
		if !validStaticPath(r) {
			http.NotFound(w, r)
			return
		}
		if strings.HasPrefix(requestPath, "/assets/") {
			if !serveStaticFile(w, r, assets, strings.TrimPrefix(requestPath, "/"), immutableCacheControl) {
				http.NotFound(w, r)
			}
			return
		}
		name := strings.TrimPrefix(requestPath, "/")
		if name != "" && name != "index.html" && serveStaticFile(w, r, assets, name, noCacheControl) {
			return
		}
		if !serveStaticFile(w, r, assets, "index.html", noCacheControl) {
			http.NotFound(w, r)
		}
	})
}

// readingManagementURL 把回环管理地址换成本次请求的主机，使局域网设备从阅读页进入管理端。
// 管理端绑定具体地址时保留配置地址，不按请求主机猜测。
func readingManagementURL(request *http.Request, configured string) string {
	parsed, err := url.Parse(configured)
	if err != nil || parsed.Hostname() == "" {
		return configured
	}
	ip := net.ParseIP(parsed.Hostname())
	if ip == nil || !ip.IsLoopback() && !ip.IsUnspecified() {
		return configured
	}
	requestHost := requestLocalHost(request)
	if requestHost == "" {
		return configured
	}
	if port := parsed.Port(); port != "" {
		parsed.Host = net.JoinHostPort(requestHost, port)
	} else {
		parsed.Host = requestHost
	}
	return parsed.String()
}

// requestLocalHost 返回客户端实际连接的本机地址，避免信任可伪造的 Host 头；
// 非标准服务器没有写入连接上下文时退回请求 Host。
func requestLocalHost(request *http.Request) string {
	if address, ok := request.Context().Value(http.LocalAddrContextKey).(net.Addr); ok {
		if host, _, err := net.SplitHostPort(address.String()); err == nil && host != "" {
			return host
		}
	}
	host := strings.Trim(request.Host, "[]")
	if splitHost, _, err := net.SplitHostPort(request.Host); err == nil {
		host = splitHost
	}
	return host
}

func validStaticPath(r *http.Request) bool {
	escaped := strings.ToLower(r.URL.EscapedPath())
	if strings.Contains(escaped, "%2f") || strings.Contains(escaped, "%5c") {
		return false
	}
	if !strings.HasPrefix(r.URL.Path, "/") {
		return false
	}
	for _, segment := range strings.Split(r.URL.Path, "/") {
		if segment == "." || segment == ".." || strings.ContainsAny(segment, "\\\x00") {
			return false
		}
	}
	return true
}

func serveStaticFile(w http.ResponseWriter, r *http.Request, assets fs.FS, name, cacheControl string) bool {
	info, err := fs.Stat(assets, name)
	if err != nil || info.IsDir() {
		return false
	}
	data, err := fs.ReadFile(assets, name)
	if err != nil {
		return false
	}
	if contentType, ok := contentTypeByExtension[strings.ToLower(path.Ext(name))]; ok {
		w.Header().Set("Content-Type", contentType)
	}
	w.Header().Set("Cache-Control", cacheControl)
	http.ServeContent(w, r, name, info.ModTime(), bytes.NewReader(data))
	return true
}
