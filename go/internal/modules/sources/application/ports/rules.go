package ports

import (
	"context"
	"errors"
)

// 规则存储与错误；管理端据此区分「来源不存在」和持久化失败。
var ErrRuleNotFound = errors.New("书源规则不存在")

// StoredRule 是持久化的书源规则；payload 为管理端上传的规则原文。
type StoredRule struct {
	SourceID  string
	Version   string
	Payload   []byte
	Enabled   bool
	UpdatedAt string
}

// RuleStore 持久化书源规则；写入成功后才能切换内存中的实现。
type RuleStore interface {
	SaveRules(ctx context.Context, rules []StoredRule, meta ...OnlineSourceMeta) error
	BuiltinEnabled(ctx context.Context, id string) (bool, error)
	SetRuleEnabled(ctx context.Context, sourceID string, enabled bool) error
	ListRules(ctx context.Context) ([]StoredRule, error)
	// DeleteRule 在单个事务内删除规则与元数据；规则不存在返回 ErrRuleNotFound。
	DeleteRule(ctx context.Context, sourceID string) error
	// Seeded 报告默认规则是否已经播种过；默认规则只播种一次。
	Seeded(ctx context.Context) (bool, error)
	// MarkSeeded 记录默认规则已播种；重复调用保留首次时间。
	MarkSeeded(ctx context.Context, at string) error
	SaveMeta(ctx context.Context, meta OnlineSourceMeta) error
	// SetGroup 在单个事务内更新一批来源的分组；未写入过的来源插入默认排序与可见状态。
	SetGroup(ctx context.Context, sourceIDs []string, group, updatedAt string) error
	ListMeta(ctx context.Context) ([]OnlineSourceMeta, error)
}

// OnlineSourceMeta 是来源的管理元数据：分组、排序与隐藏。
type OnlineSourceMeta struct {
	SourceID  string
	Group     string
	SortOrder int
	Hidden    bool
	UpdatedAt string
}
