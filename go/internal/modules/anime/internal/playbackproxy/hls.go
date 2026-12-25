package playbackproxy

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// RewritePlaylist 逐行重写 HLS 播放列表中的全部 URI 引用，保留标签、属性、空白与换行语义。
// mapURI 接收已按播放列表最终地址解析的 HTTP(S) 绝对地址以及它是否指向播放列表。
func RewritePlaylist(data []byte, base *url.URL, mapURI func(target *url.URL, playlist bool) (string, error)) ([]byte, error) {
	if base == nil || mapURI == nil {
		return nil, errors.New("播放列表重写缺少参数")
	}
	content := string(data)
	bom := ""
	if strings.HasPrefix(content, "\uFEFF") {
		bom = "\uFEFF"
		content = strings.TrimPrefix(content, "\uFEFF")
	}
	var output strings.Builder
	output.WriteString(bom)
	pendingPlaylist := false
	for len(content) > 0 {
		line := content
		ending := ""
		if index := strings.IndexByte(content, '\n'); index >= 0 {
			line = content[:index]
			ending = "\n"
			content = content[index+1:]
			if strings.HasSuffix(line, "\r") {
				line = strings.TrimSuffix(line, "\r")
				ending = "\r\n"
			}
		} else {
			content = ""
		}
		rewritten, nextPending, err := rewritePlaylistLine(line, base, mapURI, pendingPlaylist)
		if err != nil {
			return nil, err
		}
		pendingPlaylist = nextPending
		output.WriteString(rewritten)
		output.WriteString(ending)
	}
	return []byte(output.String()), nil
}

func rewritePlaylistLine(line string, base *url.URL, mapURI func(*url.URL, bool) (string, error), pendingPlaylist bool) (string, bool, error) {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return line, pendingPlaylist, nil
	}
	if strings.HasPrefix(trimmed, "#") {
		if !strings.HasPrefix(trimmed, "#EXT") {
			return line, pendingPlaylist, nil
		}
		tagName := trimmed
		if colon := strings.IndexByte(tagName, ':'); colon >= 0 {
			tagName = tagName[:colon]
		}
		tagName = strings.ToUpper(tagName)
		// EXT-X-IMAGE-STREAM-INF 的地址在 URI 属性中，必须与 EXT-X-STREAM-INF 的下一行 URI 区分处理。
		if tagName == "#EXT-X-STREAM-INF" {
			return line, true, nil
		}
		colon := strings.IndexByte(line, ':')
		if colon < 0 {
			return line, pendingPlaylist, nil
		}
		playlist := isPlaylistAttributeTag(tagName)
		rewritten, err := rewriteURIAttributes(line[colon+1:], func(uri string) (string, error) {
			return resolveAndMapURI(uri, base, playlist, mapURI)
		})
		if err != nil {
			return "", false, err
		}
		return line[:colon+1] + rewritten, pendingPlaylist, nil
	}
	leading := line[:len(line)-len(strings.TrimLeft(line, " \t"))]
	withoutLeading := line[len(leading):]
	trailing := withoutLeading[len(strings.TrimRight(withoutLeading, " \t")):]
	uri := strings.TrimSpace(line)
	mapped, err := resolveAndMapURI(uri, base, pendingPlaylist, mapURI)
	if err != nil {
		return "", false, err
	}
	return leading + mapped + trailing, false, nil
}

func isPlaylistAttributeTag(tagName string) bool {
	switch tagName {
	case "#EXT-X-MEDIA", "#EXT-X-I-FRAME-STREAM-INF", "#EXT-X-IMAGE-STREAM-INF", "#EXT-X-RENDITION-REPORT":
		return true
	default:
		return false
	}
}

// isURIAttributeName 覆盖 HLS 标准中携带 URI 的属性：普通 URI，以及广告素材与内容引导相关属性。
func isURIAttributeName(name string) bool {
	switch strings.ToUpper(strings.TrimSpace(name)) {
	case "URI", "X-ASSET-URI", "X-ASSET-LIST", "SERVER-URI":
		return true
	default:
		return false
	}
}

func resolveAndMapURI(rawURI string, base *url.URL, playlist bool, mapURI func(*url.URL, bool) (string, error)) (string, error) {
	rawURI = strings.TrimSpace(rawURI)
	if rawURI == "" {
		return "", nil
	}
	reference, err := url.Parse(rawURI)
	if err != nil {
		return "", fmt.Errorf("%w: URI 无效", errUnsupported)
	}
	target := base.ResolveReference(reference)
	scheme := strings.ToLower(target.Scheme)
	if (scheme != "http" && scheme != "https") || target.Hostname() == "" {
		return "", fmt.Errorf("%w: 仅允许 HTTP(S) URI", errUnsupported)
	}
	target.Fragment = ""
	return mapURI(target, playlist)
}

func rewriteURIAttributes(body string, replace func(uri string) (string, error)) (string, error) {
	attributes := splitAttributes(body)
	rewritten := make([]string, 0, len(attributes))
	for _, attribute := range attributes {
		equals := strings.IndexByte(attribute, '=')
		if equals < 0 || !isURIAttributeName(attribute[:equals]) {
			rewritten = append(rewritten, attribute)
			continue
		}
		rawValue := attribute[equals+1:]
		leading := rawValue[:len(rawValue)-len(strings.TrimLeft(rawValue, " \t"))]
		trailing := rawValue[len(strings.TrimRight(rawValue, " \t")):]
		value := strings.TrimSpace(rawValue)
		quoted := len(value) >= 2 && value[0] == '"' && value[len(value)-1] == '"'
		if quoted {
			value = value[1 : len(value)-1]
		}
		mapped, err := replace(value)
		if err != nil {
			return "", err
		}
		if quoted {
			mapped = `"` + mapped + `"`
		}
		rewritten = append(rewritten, attribute[:equals+1]+leading+mapped+trailing)
	}
	return strings.Join(rewritten, ","), nil
}

func splitAttributes(body string) []string {
	parts := make([]string, 0, 8)
	start := 0
	inQuote := false
	for index := 0; index < len(body); index++ {
		switch body[index] {
		case '"':
			inQuote = !inQuote
		case ',':
			if !inQuote {
				parts = append(parts, body[start:index])
				start = index + 1
			}
		}
	}
	parts = append(parts, body[start:])
	return parts
}
