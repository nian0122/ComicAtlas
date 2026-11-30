package domain

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

var favoriteSourceID = regexp.MustCompile(`^[a-z][a-z0-9-]{0,63}$`)

// ValidFavorite 校验收藏快照：键沿用在线来源路由范围，文本限制在可展示范围且不含控制字符。
func ValidFavorite(favorite OnlineFavorite) bool {
	if !ValidFavoriteKey(favorite.SourceID, favorite.WorkKey) {
		return false
	}
	title := strings.TrimSpace(favorite.Title)
	if title == "" || utf8.RuneCountInString(title) > 500 || !validFavoriteText(title) {
		return false
	}
	return utf8.RuneCountInString(favorite.Author) <= 200 && validFavoriteText(favorite.Author) &&
		utf8.RuneCountInString(favorite.Cover) <= 2048 && validFavoriteText(favorite.Cover)
}

// ValidFavoriteKey 校验来源 ID 与作品键；作品键是不透明标识，不解释为路径。
func ValidFavoriteKey(sourceID, workKey string) bool {
	return favoriteSourceID.MatchString(sourceID) && validFavoriteKey(workKey)
}

func validFavoriteKey(value string) bool {
	if value == "" || value == "." || value == ".." || utf8.RuneCountInString(value) > 200 {
		return false
	}
	for _, current := range value {
		if current < 0x20 || current == 0x7f || current == '/' || current == '\\' {
			return false
		}
	}
	return true
}

func validFavoriteText(value string) bool {
	for _, current := range value {
		if current < 0x20 || current == 0x7f {
			return false
		}
	}
	return true
}
