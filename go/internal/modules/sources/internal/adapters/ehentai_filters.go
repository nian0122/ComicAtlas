package adapters

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"

	"comicatlas.local/backend/internal/modules/sources/application"
	"comicatlas.local/backend/internal/modules/sources/domain"
)

var _ application.Filterer = (*ehentaiSource)(nil)

const (
	ehFilterCategories = iota
	ehFilterLanguage
	ehFilterRating
	ehFilterMinPages
	ehFilterMaxPages
	ehFilterTorrent
	ehFilterExpunged
	ehFilterTags
)

var ehCategories = [...]struct {
	name string
	mask int
}{
	{"同人志", 2}, {"漫画", 4}, {"画师 CG", 8}, {"游戏 CG", 16},
	{"西方作品", 512}, {"非成人", 256}, {"图集", 32}, {"角色扮演", 64},
	{"亚洲真人", 128}, {"杂项", 1},
}

var ehLanguages = [...]struct {
	name string
	tag  string
}{
	{"不限", ""}, {"中文", "chinese"}, {"日文", "japanese"}, {"英文", "english"},
	{"韩文", "korean"}, {"法文", "french"}, {"德文", "german"}, {"西班牙文", "spanish"}, {"俄文", "russian"},
}

func (source *ehentaiSource) Filters(context.Context) ([]domain.SourceFilter, error) {
	return ehFilters(), nil
}

// 每次返回新的默认状态；筛选只属于本次搜索，不写入来源级状态。
func ehFilters() []domain.SourceFilter {
	categories := make([]domain.SourceFilter, len(ehCategories))
	for index, category := range ehCategories {
		categories[index] = domain.SourceFilter{Type: domain.FilterTypeTriState, Name: category.name, State: &domain.FilterState{TriState: new(int)}}
	}
	languages := make([]string, len(ehLanguages))
	for index, language := range ehLanguages {
		languages[index] = language.name
	}
	return []domain.SourceFilter{
		{Type: domain.FilterTypeGroup, Name: "图库分类", Items: categories},
		{Type: domain.FilterTypeSelect, Name: "语言", Values: languages, State: &domain.FilterState{Select: new(int)}},
		{Type: domain.FilterTypeSelect, Name: "最低评分", Values: []string{"不限", "2 星", "3 星", "4 星", "5 星"}, State: &domain.FilterState{Select: new(int)}},
		{Type: domain.FilterTypeText, Name: "最少页数（1–9999）", State: &domain.FilterState{Text: new(string)}},
		{Type: domain.FilterTypeText, Name: "最多页数（1–9999）", State: &domain.FilterState{Text: new(string)}},
		{Type: domain.FilterTypeCheckBox, Name: "必须有种子", State: &domain.FilterState{CheckBox: new(bool)}},
		{Type: domain.FilterTypeCheckBox, Name: "仅浏览已移除（Expunged）图库", State: &domain.FilterState{CheckBox: new(bool)}},
		{Type: domain.FilterTypeText, Name: "标签（支持站点搜索语法）", State: &domain.FilterState{Text: new(string)}},
	}
}

func ehSearchParameters(query domain.SearchQuery) (url.Values, error) {
	if err := domain.ValidateFilterChanges(query.Filters); err != nil {
		return nil, err
	}
	filters := ehFilters()
	seen := make(map[string]bool, len(query.Filters))
	for _, change := range query.Filters {
		position := change.Positions[0]
		if position >= len(filters) {
			return nil, ehFilterError("筛选位置无效")
		}
		filter := &filters[position]
		key := strconv.Itoa(position)
		if filter.Type == domain.FilterTypeGroup {
			if len(change.Positions) != 2 || change.Positions[1] >= len(filter.Items) {
				return nil, ehFilterError("分类位置无效")
			}
			key += "." + strconv.Itoa(change.Positions[1])
			filter = &filter.Items[change.Positions[1]]
		} else if len(change.Positions) != 1 {
			return nil, ehFilterError("筛选位置无效")
		}
		if seen[key] {
			return nil, ehFilterError("筛选位置重复")
		}
		seen[key] = true
		valid := false
		switch filter.Type {
		case domain.FilterTypeTriState:
			valid = change.Value.TriState != nil
		case domain.FilterTypeSelect:
			valid = change.Value.Select != nil && *change.Value.Select < len(filter.Values)
		case domain.FilterTypeText:
			valid = change.Value.Text != nil
		case domain.FilterTypeCheckBox:
			valid = change.Value.CheckBox != nil
		}
		if !valid {
			return nil, ehFilterError("筛选类型或值与控件不匹配")
		}
		value := change.Value
		filter.State = &value
	}

	included, excluded := 0, 0
	for index, category := range ehCategories {
		switch *filters[ehFilterCategories].Items[index].State.TriState {
		case 1:
			included |= category.mask
		case 2:
			excluded |= category.mask
		}
	}
	if included == 0 {
		included = 1023
	}
	allowed := included &^ excluded
	if allowed == 0 {
		return nil, ehFilterError("至少保留一种图库分类")
	}
	parameters := url.Values{"inline_set": {"dm_l"}, "f_cats": {strconv.Itoa(1023 &^ allowed)}}
	terms := []string{strings.TrimSpace(query.Keyword)}
	if language := ehLanguages[*filters[ehFilterLanguage].State.Select].tag; language != "" {
		terms = append(terms, "language:"+language+"$")
	}
	if tags := strings.TrimSpace(*filters[ehFilterTags].State.Text); tags != "" {
		terms = append(terms, tags)
	}
	keyword := strings.TrimSpace(strings.Join(terms, " "))
	if utf8.RuneCountInString(keyword) > 200 {
		return nil, ehFilterError("关键词与筛选表达式合计不能超过 200 字")
	}
	parameters.Set("f_search", keyword)
	if rating := *filters[ehFilterRating].State.Select; rating > 0 {
		parameters.Set("f_srdd", strconv.Itoa(rating+1))
	}
	minimum, err := ehPageLimit(*filters[ehFilterMinPages].State.Text)
	if err != nil {
		return nil, err
	}
	maximum, err := ehPageLimit(*filters[ehFilterMaxPages].State.Text)
	if err != nil {
		return nil, err
	}
	if minimum > 0 && maximum > 0 && minimum > maximum {
		return nil, ehFilterError("最少页数不能大于最多页数")
	}
	if minimum > 0 {
		parameters.Set("f_spf", strconv.Itoa(minimum))
	}
	if maximum > 0 {
		parameters.Set("f_spt", strconv.Itoa(maximum))
	}
	if *filters[ehFilterTorrent].State.CheckBox {
		parameters.Set("f_sto", "on")
	}
	if *filters[ehFilterExpunged].State.CheckBox {
		parameters.Set("f_sh", "on")
	}
	if len(parameters) > 3 {
		parameters.Set("advsearch", "1")
	}
	return parameters, nil
}

func ehPageLimit(text string) (int, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return 0, nil
	}
	for _, character := range text {
		if character < '0' || character > '9' {
			return 0, ehFilterError("页数必须是 1–9999 的整数")
		}
	}
	value, err := strconv.Atoi(text)
	if err != nil || value < 1 || value > 9999 {
		return 0, ehFilterError("页数必须是 1–9999 的整数")
	}
	return value, nil
}

func ehFilterError(message string) error {
	return fmt.Errorf("%w: %s", domain.ErrFilterInvalid, message)
}
