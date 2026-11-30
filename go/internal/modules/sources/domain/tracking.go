package domain

import (
	"strings"
	"unicode/utf8"
)

type Binding string

const (
	BindingNone    Binding = "none"
	BindingActive  Binding = "active"
	BindingTrashed Binding = "trashed"
)

// FavoriteTrack 是收藏的追更状态；LastError 只保存固定安全文案。
type FavoriteTrack struct {
	SourceID           string
	WorkKey            string
	AutoDownload       bool
	BaselineDone       bool
	LastCheckedAt      string
	LastError          string
	LatestChapterKey   string
	LatestChapterTitle string
	UpdatedAt          string
}

// FavoriteState 是收藏页读取的完整视图；下载数来自活动来源映射。
type FavoriteState struct {
	OnlineFavorite
	ComicID            string
	Binding            Binding
	DownloadedChapters int
	NewChapters        int
	Track              FavoriteTrack
}

// FavoriteUpdate 是一条尚未确认看过的新章节；按首次发现时间倒序组成更新动态。
type FavoriteUpdate struct {
	SourceID     string
	WorkKey      string
	WorkTitle    string
	Author       string
	Cover        string
	ChapterKey   string
	ChapterTitle string
	FirstSeenAt  string
	Read         bool
}

// FavoriteUpdatePage 是更新动态的持久分页结果。
type FavoriteUpdatePage struct {
	Items    []FavoriteUpdate
	Page     int
	PageSize int
	Total    int
}

// ValidFavoriteTrack 校验追踪键与固定字段长度；布尔字段由类型保证。
func ValidFavoriteTrack(track FavoriteTrack) bool {
	if !ValidFavoriteKey(track.SourceID, track.WorkKey) {
		return false
	}
	if utf8.RuneCountInString(track.LastError) > 200 || !validFavoriteText(track.LastError) {
		return false
	}
	if track.LatestChapterKey != "" && !validFavoriteKey(track.LatestChapterKey) {
		return false
	}
	if utf8.RuneCountInString(track.LatestChapterTitle) > 500 || !validFavoriteText(track.LatestChapterTitle) {
		return false
	}
	return true
}

// TruncateChapterTitle 移除控制字符并截断到 500 字符，供追踪表展示字段使用。
func TruncateChapterTitle(value string) string {
	var builder strings.Builder
	count := 0
	for _, current := range value {
		if current < 0x20 || current == 0x7f {
			continue
		}
		if count == 500 {
			break
		}
		builder.WriteRune(current)
		count++
	}
	return builder.String()
}
