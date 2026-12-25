package httpapi

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"

	animedomain "comicatlas.local/backend/internal/modules/anime/domain"
)

// 阅读权限取决于监听端口，不使用客户端地址或可伪造的代理/访问模式头。
func readingAllowed(request *http.Request) bool {
	if request.URL.RawPath != "" || request.URL.EscapedPath() != request.URL.Path {
		return false
	}
	if request.RequestURI != "" && !strings.HasPrefix(request.RequestURI, "/") {
		return false
	}
	parts := strings.Split(request.URL.Path, "/")
	if len(parts) < 4 || parts[0] != "" || parts[1] != "api" || parts[2] != "v1" {
		return false
	}
	resource := parts[3:]
	method := request.Method
	if resource[0] == "online-sources" {
		return onlineReadingAllowed(resource, method, request.URL.RawQuery)
	}
	if resource[0] == "anime" {
		return animeReadingAllowed(resource, method, request.URL.RawQuery)
	}
	if !readingQueryAllowed(resource, request.URL.RawQuery) {
		return false
	}
	if len(resource) == 1 && method == "GET" {
		switch resource[0] {
		case "comics", "categories", "tags", "history", "favorites":
			return true
		}
	}
	if len(resource) < 2 || !readingID(resource[0], resource[1]) {
		return false
	}
	if len(resource) == 2 && resource[0] == "comics" && method == "GET" {
		return true
	}
	if len(resource) != 3 {
		return false
	}
	switch resource[0] {
	case "comics":
		switch resource[2] {
		case "cover":
			return method == "GET" || method == "HEAD"
		case "structure":
			return method == "GET"
		case "reading-progress", "reaction":
			return method == "GET" || method == "PUT"
		}
	case "chapters":
		if resource[2] == "reader" {
			return method == "GET"
		}
		if resource[2] == "reaction" {
			return method == "GET" || method == "PUT"
		}
	case "media":
		if resource[2] == "content" {
			return method == "GET" || method == "HEAD"
		}
		if resource[2] == "reaction" {
			return method == "GET" || method == "PUT"
		}
	}
	return false
}

// animeReadingAllowed 只放行阅读端的动漫发现、播放会话与同源媒体代理接口；动漫管理路由始终拒绝。
func animeReadingAllowed(resource []string, method, rawQuery string) bool {
	if len(resource) < 2 {
		return false
	}
	switch resource[1] {
	case "favorites":
		if rawQuery != "" {
			return false
		}
		switch {
		case len(resource) == 2:
			return method == http.MethodGet || method == http.MethodPut
		case len(resource) == 4:
			return method == http.MethodDelete && validAnimePathID(resource[2]) && animedomain.ValidOpaqueKey(resource[3])
		case len(resource) == 5 && resource[4] == "seen":
			return method == http.MethodPost && validAnimePathID(resource[2]) && animedomain.ValidOpaqueKey(resource[3])
		}
		return false
	case "progress":
		if rawQuery != "" {
			return false
		}
		if len(resource) == 3 && resource[2] == "query" {
			return method == http.MethodPost
		}
		if len(resource) == 2 {
			return method == http.MethodPut
		}
		return false
	case "sources":
		if len(resource) == 2 {
			return method == http.MethodGet && rawQuery == ""
		}
		if len(resource) == 4 && validAnimePathID(resource[2]) && method == http.MethodGet {
			switch resource[3] {
			case "home":
				_, _, ok := parseAnimeHomeQuery(rawQuery)
				return ok
			case "search":
				_, _, ok := parseAnimeSearchQuery(rawQuery)
				return ok
			}
		}
	case "media":
		if len(resource) == 3 && rawQuery == "" && method == http.MethodPost {
			return resource[2] == "detail" || resource[2] == "streams"
		}
	case "playback":
		if rawQuery != "" {
			return false
		}
		switch {
		case len(resource) == 2:
			return method == http.MethodPost
		case len(resource) == 3:
			return (method == http.MethodGet || method == http.MethodHead) && validPlaybackTokenPath(resource[2])
		case len(resource) == 5 && resource[3] == "sub":
			if method != http.MethodGet && method != http.MethodHead {
				return false
			}
			index, err := strconv.Atoi(resource[4])
			return err == nil && index >= 0 && index <= 4096 && strconv.Itoa(index) == resource[4] && validPlaybackTokenPath(resource[2])
		}
	case "image":
		if len(resource) == 3 && rawQuery == "" {
			token := resource[2]
			// 与图片代理处理器一致：非空、最长 512 字节且通过不透明路径标识校验。
			return (method == http.MethodGet || method == http.MethodHead) && token != "" && len(token) <= 512 && validAnimePathID(token)
		}
	}
	return false
}

func onlineReadingAllowed(resource []string, method, rawQuery string) bool {
	if len(resource) == 1 {
		return method == http.MethodGet && rawQuery == ""
	}
	if resource[1] == "favorites" {
		switch {
		case len(resource) == 2:
			return (method == http.MethodGet || method == http.MethodPut) && rawQuery == ""
		case len(resource) == 4 && onlineReadingKeys(resource[2], resource[3]):
			return method == http.MethodDelete && rawQuery == ""
		case len(resource) == 5 && resource[4] == "seen" && onlineReadingKeys(resource[2], resource[3]):
			return method == http.MethodPost && rawQuery == ""
		}
		return false
	}
	if !onlineReadingKeys(resource[1]) {
		return false
	}
	if len(resource) == 3 {
		switch resource[2] {
		case "sections", "categories", "filters":
			return method == http.MethodGet && rawQuery == ""
		case "search":
			return method == http.MethodPost && rawQuery == ""
		case "browse":
			return method == http.MethodGet && onlineBrowseQuery(rawQuery)
		case "image":
			_, ok := onlineImageQuery(rawQuery)
			return method == http.MethodGet && ok
		}
		return false
	}
	if len(resource) < 4 || resource[2] != "works" || !onlineReadingKeys(resource[3]) {
		return false
	}
	if len(resource) == 4 {
		return method == http.MethodGet && rawQuery == ""
	}
	if len(resource) == 5 {
		switch resource[4] {
		case "chapters", "states", "binding", "imports":
			return method == http.MethodGet && rawQuery == ""
		}
		return false
	}
	if len(resource) < 7 || resource[4] != "chapters" || !onlineReadingKeys(resource[5]) {
		return false
	}
	// 阅读端直接以同源地址取章节图片，因此页图片与页清单同属阅读接口。
	if len(resource) == 8 {
		return resource[6] == "pages" && method == http.MethodGet && rawQuery == "" && onlinePageIndex(resource[7])
	}
	if len(resource) != 7 {
		return false
	}
	switch resource[6] {
	case "pages":
		return method == http.MethodGet && rawQuery == ""
	case "progress":
		return (method == http.MethodGet || method == http.MethodPut) && rawQuery == ""
	case "read", "bookmark":
		return method == http.MethodPut && rawQuery == ""
	}
	return false
}

// onlinePageIndex 只接受十进制页序号，页序号是否在范围内由路由处理。
func onlinePageIndex(value string) bool {
	if value == "" {
		return false
	}
	for _, current := range value {
		if current < '0' || current > '9' {
			return false
		}
	}
	return true
}

func onlineBrowseQuery(raw string) bool {
	parameters, err := url.ParseQuery(raw)
	if err != nil {
		return false
	}
	allowed := map[string]bool{"section": true, "category": true, "page": true, "pageSize": true}
	for key, values := range parameters {
		if !allowed[key] || len(values) != 1 {
			return false
		}
	}
	return true
}

// onlineImageQuery 只接受单个非空 url 查询值；地址协议与长度由书源服务校验。
func onlineImageQuery(raw string) (string, bool) {
	parameters, err := url.ParseQuery(raw)
	if err != nil || len(parameters) != 1 {
		return "", false
	}
	values, ok := parameters["url"]
	if !ok || len(values) != 1 {
		return "", false
	}
	target := strings.TrimSpace(values[0])
	return target, target != ""
}

// onlineReadingKeys 复用在线路由的不透明键校验，不复制长度与控制字符规则。
func onlineReadingKeys(values ...string) bool {
	for _, value := range values {
		if _, ok := onlineKey(value); !ok {
			return false
		}
	}
	return true
}

func readingID(kind, id string) bool {
	prefix := ""
	switch kind {
	case "comics":
		prefix = "comic_"
	case "chapters":
		prefix = "chapter_"
	case "media":
		prefix = "media_"
		if strings.HasPrefix(id, "upload_media_") {
			prefix = "upload_media_"
		}
	default:
		return false
	}
	// 一次性迁移保留正 int64 标识；只接受规范十进制，避免放行别名或静态管理路径。
	if len(id) > 0 && len(id) <= 19 && id[0] >= '1' && id[0] <= '9' {
		_, err := strconv.ParseInt(id, 10, 64)
		return err == nil
	}
	if !strings.HasPrefix(id, prefix) || len(id) != len(prefix)+32 {
		return false
	}
	for _, c := range id[len(prefix):] {
		if (c < 'a' || c > 'f') && (c < '0' || c > '9') {
			return false
		}
	}
	return true
}

func readingQueryAllowed(resource []string, raw string) bool {
	parameters, err := url.ParseQuery(raw)
	if err != nil {
		return false
	}
	keys := ""
	if len(resource) == 1 {
		switch resource[0] {
		case "comics":
			keys = " page pageSize keyword categoryId tagId readStatus sort order "
		case "categories", "tags":
			keys = " page pageSize keyword "
		case "history":
			keys = " page pageSize kind "
		case "favorites":
			keys = " page pageSize targetType value oldest "
		}
	}
	if len(resource) == 3 && resource[0] == "media" && resource[2] == "content" {
		keys = " quality "
	}
	for key, values := range parameters {
		if !strings.Contains(keys, " "+key+" ") || (len(values) != 1 && !(len(resource) == 1 && resource[0] == "comics" && key == "tagId")) {
			return false
		}
	}
	return true
}
