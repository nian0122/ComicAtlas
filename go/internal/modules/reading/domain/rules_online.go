package domain

import "regexp"

var onlineSourcePattern = regexp.MustCompile(`^[a-z][a-z0-9-]{0,63}$`)

// ValidOnlineRef 校验来源、作品与章节键；键是不透明标识，只限制长度和字符范围。
func ValidOnlineRef(sourceID, workKey, chapterKey string) bool {
	if !onlineSourcePattern.MatchString(sourceID) {
		return false
	}
	return validOnlineKey(workKey) && validOnlineKey(chapterKey)
}

// ValidOnlinePage 校验在线页码；页码从 1 开始，与本地阅读进度上限一致。
func ValidOnlinePage(page int) bool { return page >= 1 && page <= 1000000 }

func validOnlineKey(value string) bool {
	if len(value) == 0 || len(value) > 200 || value == "." || value == ".." {
		return false
	}
	for _, current := range value {
		if current < 0x20 || current == 0x7f || current == '/' || current == '\\' {
			return false
		}
	}
	return true
}
