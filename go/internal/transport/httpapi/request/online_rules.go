package request

// OnlineRule 是书源规则上传请求，rule 为规则原文。
type OnlineRule struct {
	Rule string `json:"rule"`
}

// OnlineRuleToggle 是书源启停请求。
type OnlineRuleToggle struct {
	Enabled bool `json:"enabled"`
}

// OnlineRuleBatch 是批量规则导入请求。
type OnlineRuleBatch struct {
	Rules []OnlineRuleDraft `json:"rules"`
	Meta  []SourceMeta      `json:"meta,omitempty"`
}

type OnlineRuleDraft struct {
	ID      string `json:"id,omitempty"`
	Version string `json:"version,omitempty"`
	Payload string `json:"payload"`
	Enabled *bool  `json:"enabled,omitempty"`
}

type SourceMeta struct {
	ID        string `json:"id"`
	Group     string `json:"group"`
	SortOrder int    `json:"sortOrder"`
	Hidden    bool   `json:"hidden"`
	UpdatedAt string `json:"updatedAt"`
}

// OnlineRuleMeta 是来源排序与隐藏更新请求；未提供的字段保持不变。
type OnlineRuleMeta struct {
	SortOrder *int  `json:"sortOrder,omitempty"`
	Hidden    *bool `json:"hidden,omitempty"`
}

// OnlineRuleGroup 是把一批来源归入同一分组的请求；空 group 表示移出分组。
type OnlineRuleGroup struct {
	SourceIDs []string `json:"sourceIds"`
	Group     string   `json:"group"`
}

// MihonRepositoryAdd 是添加扩展仓库的请求。
type MihonRepositoryAdd struct {
	URL string `json:"url"`
}

// MihonRepositoryConfirm 是扩展仓库签名指纹轮换的显式确认请求。
type MihonRepositoryConfirm struct {
	Fingerprint string `json:"fingerprint"`
}
