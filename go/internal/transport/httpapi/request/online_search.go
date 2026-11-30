package request

import sourcesdomain "comicatlas.local/backend/internal/modules/sources/domain"

// OnlineSearch 是源内搜索请求；filters 为来源筛选变化，空表示不筛选。
type OnlineSearch struct {
	Keyword  string                       `json:"keyword,omitempty"`
	Page     int                          `json:"page,omitempty"`
	PageSize int                          `json:"pageSize,omitempty"`
	Filters  []sourcesdomain.FilterChange `json:"filters,omitempty"`
}
