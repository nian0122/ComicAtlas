package domain

import (
	"regexp"
	"strconv"

	"comicatlas.local/backend/internal/platform/stableid"
)

var onlineSourcePattern = regexp.MustCompile(`^[a-z][a-z0-9-]{0,63}$`)

// OnlineComicID 由来源和作品键派生本地漫画标识，与导入路径共用 comic_ 前缀。
func OnlineComicID(sourceID, workKey string) string {
	return "comic_" + stableid.Hex("online-work\x00"+sourceID+"\x00"+workKey)
}

// OnlineChapterID 由来源、作品和章节键派生本地章节标识，与导入路径共用 chapter_ 前缀。
func OnlineChapterID(sourceID, workKey, chapterKey string) string {
	return "chapter_" + stableid.Hex("online-chapter\x00"+sourceID+"\x00"+workKey+"\x00"+chapterKey)
}

// OnlineMediaID 由来源、作品、章节键和页序号派生本地媒体标识，与导入路径共用 media_ 前缀。
func OnlineMediaID(sourceID, workKey, chapterKey string, page int) string {
	return "media_" + stableid.Hex("online-media\x00"+sourceID+"\x00"+workKey+"\x00"+chapterKey+"\x00"+strconv.Itoa(page))
}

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
