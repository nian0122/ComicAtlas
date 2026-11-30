package domain

// 来源筛选控件类型；与 Mihon 扩展的 Filter 子类一一对应。
const (
	FilterTypeHeader    = "header"
	FilterTypeSeparator = "separator"
	FilterTypeSelect    = "select"
	FilterTypeText      = "text"
	FilterTypeCheckBox  = "checkbox"
	FilterTypeTriState  = "tristate"
	FilterTypeGroup     = "group"
	FilterTypeSort      = "sort"
)

const (
	// MaxFilterChanges 限制单次搜索携带的筛选变化数，避免把无界状态转发给宿主。
	MaxFilterChanges = 200
	// MaxFilterDepth 限制位置路径深度；顶层筛选为 1，分组子项为 2，依此类推。
	MaxFilterDepth = 4
	// MaxFilterText 限制文本筛选的字符数。
	MaxFilterText = 500
	// MaxFilterIndex 是位置与下拉序号的上界。
	MaxFilterIndex = 4095
)

// FilterSort 是排序筛选的选中项。
type FilterSort struct {
	Index     int  `json:"index"`
	Ascending bool `json:"ascending"`
}

// FilterState 是一个筛选控件的值；同一时刻只有与控件类型对应的字段有值。
type FilterState struct {
	Select   *int        `json:"select,omitempty"`
	Text     *string     `json:"text,omitempty"`
	CheckBox *bool       `json:"checkBox,omitempty"`
	TriState *int        `json:"triState,omitempty"`
	Sort     *FilterSort `json:"sort,omitempty"`
}

// SourceFilter 是来源声明的筛选控件；分组通过 Items 递归。
// Values 是下拉与排序的展示值，State 是扩展当前默认值。
type SourceFilter struct {
	Type   string         `json:"type"`
	Name   string         `json:"name,omitempty"`
	Values []string       `json:"values,omitempty"`
	State  *FilterState   `json:"state,omitempty"`
	Items  []SourceFilter `json:"items,omitempty"`
}

// FilterChange 是一次筛选变更；Positions 是从根到控件的下标路径。
type FilterChange struct {
	Positions []int       `json:"positions"`
	Value     FilterState `json:"value"`
}
