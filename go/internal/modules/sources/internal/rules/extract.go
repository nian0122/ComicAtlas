package rules

import (
	"encoding/json"
	"net/url"
	"strconv"
	"strings"
)

// Lookup 按点号路径读取 JSON 值，支持段内下标写法（如 items[0]）。
func Lookup(root any, path string) (any, bool) {
	if path == "" {
		return nil, false
	}
	current := root
	for _, segment := range strings.Split(path, ".") {
		name, indexes := splitSegment(segment)
		if name != "" {
			object, ok := current.(map[string]any)
			if !ok {
				return nil, false
			}
			current, ok = object[name]
			if !ok {
				return nil, false
			}
		}
		for _, index := range indexes {
			array, ok := current.([]any)
			if !ok || index < 0 || index >= len(array) {
				return nil, false
			}
			current = array[index]
		}
	}
	return current, true
}

func splitSegment(segment string) (string, []int) {
	name := segment
	var indexes []int
	for {
		open := strings.IndexByte(name, '[')
		if open < 0 {
			break
		}
		close := strings.IndexByte(name[open:], ']')
		if close < 0 {
			break
		}
		index, err := strconv.Atoi(name[open+1 : open+close])
		if err != nil {
			break
		}
		indexes = append(indexes, index)
		name = name[:open] + name[open+close+1:]
	}
	return name, indexes
}

// Text 返回字段的文本表示；缺失或不可表示时返回空字符串。
func Text(root any, path string) string {
	value, ok := Lookup(root, path)
	if !ok {
		return ""
	}
	return ValueText(value)
}

// ValueText 把 JSON 标量转换为文本；对象和数组返回空字符串。
func ValueText(value any) string {
	switch current := value.(type) {
	case string:
		return current
	case json.Number:
		return current.String()
	case float64:
		return strconv.FormatFloat(current, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(current)
	case nil:
		return ""
	default:
		return ""
	}
}

// Number 返回字段的整数表示；缺失或不是整数时 ok 为 false。
func Number(root any, path string) (int, bool) {
	value, ok := Lookup(root, path)
	if !ok {
		return 0, false
	}
	switch current := value.(type) {
	case json.Number:
		parsed, err := current.Int64()
		if err != nil {
			return 0, false
		}
		return int(parsed), true
	case float64:
		return int(current), true
	case string:
		parsed, err := strconv.Atoi(strings.TrimSpace(current))
		if err != nil {
			return 0, false
		}
		return parsed, true
	default:
		return 0, false
	}
}

// List 返回数组字段；缺失或不是数组时 ok 为 false。
func List(root any, path string) ([]any, bool) {
	value, ok := Lookup(root, path)
	if !ok {
		return nil, false
	}
	array, ok := value.([]any)
	return array, ok
}

// Texts 把数组字段逐项转换为文本，忽略空项。
func Texts(root any, path string) []string {
	array, ok := List(root, path)
	if !ok {
		return nil
	}
	texts := make([]string, 0, len(array))
	for _, item := range array {
		if text := ValueText(item); text != "" {
			texts = append(texts, text)
		}
	}
	return texts
}

// CheckExpect 校验上游业务状态；返回失败文案与是否通过。
func CheckExpect(root any, expect *Expectation) (string, bool) {
	if expect == nil {
		return "", true
	}
	actual := Text(root, expect.Path)
	for _, allowed := range expect.Equals {
		if actual == allowed {
			return "", true
		}
	}
	message := ""
	if expect.Message != "" {
		message = strings.TrimSpace(Text(root, expect.Message))
	}
	return message, false
}

// Resolve 将上游返回的相对地址解析为绝对地址，并按规则要求改写协议。
func Resolve(base *url.URL, reference, scheme string) (string, bool) {
	if reference == "" {
		return "", false
	}
	parsed, err := url.Parse(reference)
	if err != nil {
		return "", false
	}
	resolved := base.ResolveReference(parsed)
	if scheme != "" {
		resolved.Scheme = scheme
	}
	if resolved.Scheme != "http" && resolved.Scheme != "https" {
		return "", false
	}
	return resolved.String(), true
}
