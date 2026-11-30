package domain

import "regexp"

var onlineSourcePattern = regexp.MustCompile(`^[a-z][a-z0-9-]{0,63}$`)

// ValidOnlineRef 校验来源、作品与章节键，与在线阅读接口保持同一范围。
func ValidOnlineRef(ref OnlineChapterRef) bool {
	return onlineSourcePattern.MatchString(ref.SourceID) && validOnlineKey(ref.WorkKey) && validOnlineKey(ref.ChapterKey)
}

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
