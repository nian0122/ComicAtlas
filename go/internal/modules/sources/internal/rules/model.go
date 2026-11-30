// Package rules 解析书源规则数据并提供纯字段提取；规则本身不发起网络请求。
package rules

// Rule 是单个书源的完整规则；解析后不可变，运行期只读。
type Rule struct {
	ID           string            `json:"id"`
	Name         string            `json:"name"`
	Version      string            `json:"version"`
	Hosts        []string          `json:"hosts"`
	Headers      map[string]string `json:"headers,omitempty"`
	Search       SearchRule        `json:"search"`
	Detail       DetailRule        `json:"detail"`
	Chapters     ChaptersRule      `json:"chapters"`
	Pages        PagesRule         `json:"pages"`
	ImageHeaders map[string]string `json:"imageHeaders,omitempty"`
	// AssetScheme 非空时把上游返回的封面与页面地址改写到该协议，
	// 用于上游同时提供 HTTP/HTTPS 且只声明了 HTTPS 主机的情况。
	AssetScheme string `json:"assetScheme,omitempty"`
}

// Request 描述一次上游请求；URL 与查询值支持 {keyword}、{page}、{pageSize}、
// {workKey}、{chapterKey} 和 {index} 占位符，按所在位置转义后替换。
type Request struct {
	Method  string            `json:"method"`
	URL     string            `json:"url"`
	Query   map[string]string `json:"query,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
}

// Expectation 校验上游业务状态；不在允许值内按书源请求失败处理。
type Expectation struct {
	Path   string   `json:"path"`
	Equals []string `json:"equals"`
	// Message 读取上游错误文案的字段路径，用于失败提示，可为空。
	Message string `json:"message,omitempty"`
}

// SearchRule 描述搜索与分页；Count 为空时以本页是否填满判断下一页。
type SearchRule struct {
	Request Request      `json:"request"`
	Expect  *Expectation `json:"expect,omitempty"`
	Items   string       `json:"items"`
	WorkKey string       `json:"workKey"`
	Title   string       `json:"title"`
	Author  string       `json:"author,omitempty"`
	Cover   string       `json:"cover,omitempty"`
	Count   string       `json:"count,omitempty"`
}

// DetailRule 描述作品详情字段；缺失字段保持空值，不伪造数据。
type DetailRule struct {
	Request     Request      `json:"request"`
	Expect      *Expectation `json:"expect,omitempty"`
	Title       string       `json:"title"`
	Author      string       `json:"author,omitempty"`
	Description string       `json:"description,omitempty"`
	State       string       `json:"state,omitempty"`
	Genres      string       `json:"genres,omitempty"`
}

// ChaptersRule 描述章节清单；数组顺序即阅读顺序，标题不参与排序。
type ChaptersRule struct {
	Request    Request      `json:"request"`
	Expect     *Expectation `json:"expect,omitempty"`
	Items      string       `json:"items"`
	Key        string       `json:"key"`
	Title      string       `json:"title"`
	UploadedAt string       `json:"uploadedAt,omitempty"`
}

// PagesRule 描述章节页面清单；Order 为空时按数组顺序，非空时按该整数字段升序。
type PagesRule struct {
	Request Request      `json:"request"`
	Expect  *Expectation `json:"expect,omitempty"`
	Items   string       `json:"items"`
	Image   string       `json:"image"`
	Width   string       `json:"width,omitempty"`
	Height  string       `json:"height,omitempty"`
	Order   string       `json:"order,omitempty"`
}
