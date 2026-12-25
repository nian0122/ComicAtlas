package domain

const (
	// AnimePageDefault 是动漫首页/搜索缺省页码。
	AnimePageDefault = 1
	// AnimePageMin 与 AnimePageMax 是动漫分页合法范围。
	AnimePageMin = 1
	AnimePageMax = 1000
	// AnimeSectionMin 与 AnimeSectionMax 是动漫首页分区下标合法范围。
	AnimeSectionMin = 0
	AnimeSectionMax = 1000
)

// NormalizeAnimePage 将缺省页（0）归一化为 1，并校验页码在 1..1000。
func NormalizeAnimePage(page int) (int, bool) {
	if page == 0 {
		return AnimePageDefault, true
	}
	if page < AnimePageMin || page > AnimePageMax {
		return 0, false
	}
	return page, true
}

// NormalizeAnimeSection 校验首页分区下标在 0..1000，合法时保留原值。
func NormalizeAnimeSection(section int) (int, bool) {
	if section < AnimeSectionMin || section > AnimeSectionMax {
		return 0, false
	}
	return section, true
}

// NormalizeHomeResult 补齐 tabs/items 空数组，并在没有任何条目时将 HasNext 视为 false，防止空页死循环。
func NormalizeHomeResult(result HomeResult) HomeResult {
	if result.Tabs == nil {
		result.Tabs = []HomeTab{}
	}
	if result.Items == nil {
		result.Items = []MediaSummary{}
	}
	if len(result.Items) == 0 {
		result.HasNext = false
	}
	return result
}

// NormalizeSearchResult 补齐 items 空数组，并在结果为空时将 HasNext 视为 false，防止空页死循环。
func NormalizeSearchResult(result SearchResult) SearchResult {
	if result.Items == nil {
		result.Items = []MediaSummary{}
	}
	if len(result.Items) == 0 {
		result.HasNext = false
	}
	return result
}
