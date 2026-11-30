//go:build desktop

package webserve

import (
	"bytes"
	"io/fs"
	"net/http"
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
				target = managementURL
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
