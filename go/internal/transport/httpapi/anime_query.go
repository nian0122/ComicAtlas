package httpapi

import (
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"

	animeapp "comicatlas.local/backend/internal/modules/anime/application"
	animedomain "comicatlas.local/backend/internal/modules/anime/domain"
)

// parseAnimeHomeQuery 严格解析首页查询：仅允许 section/page 各至多一次，缺省 section=0、page=1；
// 两参数均为规范十进制（section 0..1000，page 1..1000），拒绝未知/重复/空值/前导零/符号/空白与非数字。
func parseAnimeHomeQuery(raw string) (int, int, bool) {
	section, page := animedomain.AnimeSectionMin, animedomain.AnimePageDefault
	if raw == "" {
		return section, page, true
	}
	parameters, err := url.ParseQuery(raw)
	if err != nil || len(parameters) == 0 {
		return 0, 0, false
	}
	for key, values := range parameters {
		if len(values) != 1 {
			return 0, 0, false
		}
		switch key {
		case "section":
			parsed, ok := parseAnimeCanonicalBounded(values[0], animedomain.AnimeSectionMin, animedomain.AnimeSectionMax)
			if !ok {
				return 0, 0, false
			}
			section = parsed
		case "page":
			parsed, ok := parseAnimeCanonicalBounded(values[0], animedomain.AnimePageMin, animedomain.AnimePageMax)
			if !ok {
				return 0, 0, false
			}
			page = parsed
		default:
			return 0, 0, false
		}
	}
	return section, page, true
}

// parseAnimeSearchQuery 解析搜索查询：keyword 与可选 page 各一次，keyword trim 后非空且 ≤500 字符，page 规范 1..1000。
func parseAnimeSearchQuery(raw string) (string, int, bool) {
	if raw == "" {
		return "", 0, false
	}
	parameters, err := url.ParseQuery(raw)
	if err != nil {
		return "", 0, false
	}
	for key := range parameters {
		if key != "keyword" && key != "page" {
			return "", 0, false
		}
	}
	keywordValues, hasKeyword := parameters["keyword"]
	if !hasKeyword || len(keywordValues) != 1 {
		return "", 0, false
	}
	keyword := strings.TrimSpace(keywordValues[0])
	if keyword == "" || utf8.RuneCountInString(keyword) > 500 {
		return "", 0, false
	}
	page := animedomain.AnimePageDefault
	if pageValues, hasPage := parameters["page"]; hasPage {
		if len(pageValues) != 1 {
			return "", 0, false
		}
		parsed, ok := parseAnimeCanonicalBounded(pageValues[0], animedomain.AnimePageMin, animedomain.AnimePageMax)
		if !ok {
			return "", 0, false
		}
		page = parsed
	}
	return keyword, page, true
}

func parseAnimeCanonicalBounded(raw string, minimum, maximum int) (int, bool) {
	if raw == "" {
		return 0, false
	}
	// 仅允许单个 "0" 作为零值；"00"/"01" 等前导零形式一律拒绝。
	if raw == "0" {
		if minimum <= 0 && 0 <= maximum {
			return 0, true
		}
		return 0, false
	}
	if raw[0] < '1' || raw[0] > '9' {
		return 0, false
	}
	for index := 0; index < len(raw); index++ {
		if raw[index] < '0' || raw[index] > '9' {
			return 0, false
		}
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value < minimum || value > maximum {
		return 0, false
	}
	return value, true
}

// parseAnimeUpdatesQuery 解析管理端更新动态分页：默认 page=1,pageSize=20，拒绝未知/重复/空值/非规范十进制。
func parseAnimeUpdatesQuery(raw string) (int, int, bool) {
	page, pageSize := 1, animeapp.UpdatesDefaultPageSize
	if raw == "" {
		return page, pageSize, true
	}
	parameters, err := url.ParseQuery(raw)
	if err != nil {
		return 0, 0, false
	}
	for key, values := range parameters {
		if key != "page" && key != "pageSize" || len(values) != 1 {
			return 0, 0, false
		}
		switch key {
		case "page":
			parsed, ok := parseAnimeCanonicalBounded(values[0], 1, animeapp.UpdatesMaxPage)
			if !ok {
				return 0, 0, false
			}
			page = parsed
		case "pageSize":
			parsed, ok := parseAnimeCanonicalBounded(values[0], 1, animeapp.UpdatesMaxPageSize)
			if !ok {
				return 0, 0, false
			}
			pageSize = parsed
		}
	}
	return page, pageSize, true
}
