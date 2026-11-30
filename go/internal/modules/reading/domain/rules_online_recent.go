package domain

import (
	"strings"
	"unicode/utf8"
)

// NormalizeOnlineSnapshot 去首尾空白并校验长度与控制字符；空值表示本次没有该信息。
func NormalizeOnlineSnapshot(snapshot OnlineProgressSnapshot) (OnlineProgressSnapshot, bool) {
	snapshot.Title = strings.TrimSpace(snapshot.Title)
	snapshot.Cover = strings.TrimSpace(snapshot.Cover)
	snapshot.ChapterTitle = strings.TrimSpace(snapshot.ChapterTitle)
	if !validSnapshotText(snapshot.Title, 500) || !validSnapshotText(snapshot.Cover, 2048) ||
		!validSnapshotText(snapshot.ChapterTitle, 500) {
		return OnlineProgressSnapshot{}, false
	}
	return snapshot, true
}

func validSnapshotText(value string, limit int) bool {
	if utf8.RuneCountInString(value) > limit {
		return false
	}
	for _, current := range value {
		if current < 0x20 || current == 0x7f {
			return false
		}
	}
	return true
}
