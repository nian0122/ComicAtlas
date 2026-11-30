package application

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"comicatlas.local/backend/internal/modules/sources/application/ports"
	"comicatlas.local/backend/internal/modules/sources/domain"
)

const (
	maxSourceGroupRunes = 40
	maxGroupSourceCount = 200
)

// RuleCompiler 解析并校验规则原文，返回不可变书源实现；由 bootstrap 注入。
type RuleCompiler func([]byte) (Source, error)

// Rules 管理规则持久化与内存切换：先完整校验，持久化成功后再原子替换。
type Rules struct {
	changes  sync.Mutex
	registry *Registry
	store    ports.RuleStore
	compile  RuleCompiler
}

func NewRules(registry *Registry, store ports.RuleStore, compile RuleCompiler) *Rules {
	return &Rules{registry: registry, store: store, compile: compile}
}

func (rules *Rules) List(ctx context.Context) ([]ports.StoredRule, error) {
	return rules.store.ListRules(ctx)
}

// Reload 校验、持久化并替换同 ID 书源；任一前序步骤失败都保留旧实现。
func (rules *Rules) Reload(ctx context.Context, payload []byte) (domain.SourceInfo, error) {
	infos, err := rules.apply(ctx, []RuleDraft{{Payload: payload}}, nil, true)
	if err != nil {
		return domain.SourceInfo{}, err
	}
	return infos[0], nil
}

// RuleDraft 同时支持原始规则和导出文件中的身份及启停信息。
type RuleDraft struct {
	ID, Version string
	Payload     []byte
	Enabled     *bool
}

func (rules *Rules) Import(ctx context.Context, drafts []RuleDraft, metas []ports.OnlineSourceMeta) ([]domain.SourceInfo, error) {
	return rules.apply(ctx, drafts, metas, false)
}

func (rules *Rules) apply(ctx context.Context, drafts []RuleDraft, metas []ports.OnlineSourceMeta, requireExisting bool) ([]domain.SourceInfo, error) {
	rules.changes.Lock()
	defer rules.changes.Unlock()
	if len(drafts) == 0 {
		return nil, fmt.Errorf("%w: 缺少书源规则", ErrRuleInvalid)
	}
	known := map[string]domain.SourceInfo{}
	for _, info := range rules.registry.All() {
		known[info.ID] = info
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	entries := make([]registryEntry, 0, len(drafts))
	stored := make([]ports.StoredRule, 0, len(drafts))
	infos := make([]domain.SourceInfo, 0, len(drafts))
	seen := map[string]bool{}
	for _, draft := range drafts {
		if len(draft.Payload) > 256<<10 {
			return nil, fmt.Errorf("%w: 单条规则超过 256 KiB", ErrRuleInvalid)
		}
		source, err := rules.compile(draft.Payload)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrRuleInvalid, err)
		}
		entry, err := newRegistryEntry(source, true)
		if err != nil {
			return nil, err
		}
		id := entry.info.ID
		current, exists := known[id]
		if !domain.IsRuleID(id) || seen[id] {
			return nil, fmt.Errorf("%w: 来源标识冲突 %s", ErrRuleInvalid, id)
		}
		if requireExisting && !exists {
			return nil, ErrUnknownSource
		}
		if (draft.ID != "" && draft.ID != id) || (draft.Version != "" && draft.Version != entry.info.Version) {
			return nil, ErrRuleInvalid
		}
		if exists {
			entry.info.Enabled = current.Enabled
		}
		if draft.Enabled != nil {
			entry.info.Enabled = *draft.Enabled
		}
		stored = append(stored, ports.StoredRule{SourceID: id, Version: entry.info.Version, Payload: draft.Payload, Enabled: entry.info.Enabled, UpdatedAt: now})
		entries = append(entries, entry)
		infos = append(infos, entry.info)
		seen[id] = true
	}
	for i, m := range metas {
		if len(m.SourceID) == 0 || len(m.SourceID) > 64 || strings.ContainsFunc(m.SourceID, unicode.IsControl) || !validGroup(m.Group) {
			return nil, ErrRuleInvalid
		}
		metas[i].UpdatedAt = now
	}
	if err := rules.store.SaveRules(ctx, stored, metas...); err != nil {
		return nil, err
	}
	rules.registry.publish(entries, nil)
	return infos, nil
}

// Export 返回当前持久化的规则与元数据，供管理端备份或迁移。
func (rules *Rules) Export(ctx context.Context) ([]ports.StoredRule, []ports.OnlineSourceMeta, error) {
	stored, err := rules.store.ListRules(ctx)
	if err != nil {
		return nil, nil, err
	}
	metas, err := rules.store.ListMeta(ctx)
	if err != nil {
		return nil, nil, err
	}
	return stored, metas, nil
}

// SetMeta 保存来源排序与隐藏，并保留已有分组；未知来源明确拒绝。
func (rules *Rules) SetMeta(ctx context.Context, meta ports.OnlineSourceMeta) error {
	found := false
	for _, info := range rules.registry.All() {
		if info.ID == meta.SourceID {
			found = true
			break
		}
	}
	if !found {
		return ErrUnknownSource
	}
	if meta.UpdatedAt == "" {
		meta.UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
	}
	return rules.store.SaveMeta(ctx, meta)
}

// Metas 返回全部来源元数据；发现列表据此投影分组并过滤隐藏来源。
func (rules *Rules) Metas(ctx context.Context) ([]ports.OnlineSourceMeta, error) {
	return rules.store.ListMeta(ctx)
}

func validGroup(group string) bool {
	return utf8.RuneCountInString(group) <= maxSourceGroupRunes && !strings.ContainsFunc(group, unicode.IsControl)
}

// AssignGroup 在单个事务内把一批来源归入同一分组；空分组表示移出分组。
// 任一来源未知则整批拒绝，避免部分写入。
func (rules *Rules) AssignGroup(ctx context.Context, sourceIDs []string, group string) error {
	if len(sourceIDs) == 0 || len(sourceIDs) > maxGroupSourceCount {
		return ErrGroupInvalid
	}
	group = strings.TrimSpace(group)
	if !validGroup(group) {
		return ErrGroupInvalid
	}
	known := make(map[string]struct{})
	for _, info := range rules.registry.All() {
		known[info.ID] = struct{}{}
	}
	unique := make([]string, 0, len(sourceIDs))
	seen := make(map[string]struct{}, len(sourceIDs))
	for _, sourceID := range sourceIDs {
		sourceID = strings.TrimSpace(sourceID)
		if sourceID == "" || len(sourceID) > 64 || strings.ContainsFunc(sourceID, unicode.IsControl) {
			return ErrGroupInvalid
		}
		if _, ok := known[sourceID]; !ok {
			return ErrUnknownSource
		}
		if _, duplicate := seen[sourceID]; duplicate {
			continue
		}
		seen[sourceID] = struct{}{}
		unique = append(unique, sourceID)
	}
	return rules.store.SetGroup(ctx, unique, group, time.Now().UTC().Format(time.RFC3339Nano))
}

// SetEnabled 先持久化启停状态，再切换内存；持久化失败时保持不变。
func (rules *Rules) SetEnabled(ctx context.Context, sourceID string, enabled bool) error {
	rules.changes.Lock()
	defer rules.changes.Unlock()
	if err := rules.store.SetRuleEnabled(ctx, sourceID, enabled); err != nil {
		if errors.Is(err, ports.ErrRuleNotFound) {
			return ErrUnknownSource
		}
		return err
	}
	return rules.registry.SetEnabled(sourceID, enabled)
}

// Rule 返回 JSON 规则的原文与版本；内置适配器与扩展来源返回 ErrSourceFixed。
func (rules *Rules) Rule(ctx context.Context, sourceID string) (ports.StoredRule, error) {
	if !domain.IsRuleID(sourceID) {
		return ports.StoredRule{}, sourceFixedError(sourceID)
	}
	stored, err := rules.store.ListRules(ctx)
	if err != nil {
		return ports.StoredRule{}, err
	}
	for _, rule := range stored {
		if rule.SourceID == sourceID {
			return rule, nil
		}
	}
	return ports.StoredRule{}, ErrUnknownSource
}

// Delete 删除 JSON 规则与元数据，成功后从注册表移除；内置与扩展来源返回 ErrSourceFixed。
func (rules *Rules) Delete(ctx context.Context, sourceID string) error {
	rules.changes.Lock()
	defer rules.changes.Unlock()
	if !domain.IsRuleID(sourceID) {
		return sourceFixedError(sourceID)
	}
	if err := rules.store.DeleteRule(ctx, sourceID); err != nil {
		if errors.Is(err, ports.ErrRuleNotFound) {
			return ErrUnknownSource
		}
		return err
	}
	rules.registry.Remove(sourceID)
	return nil
}

// sourceFixedError 说明非规则来源为何没有可编辑或可删除的规则原文。
func sourceFixedError(sourceID string) error {
	if domain.IsExtensionID(sourceID) {
		return fmt.Errorf("%w: 扩展来源由扩展包管理，请在扩展页卸载", ErrSourceFixed)
	}
	return fmt.Errorf("%w: 内置适配器没有规则原文，只能停用", ErrSourceFixed)
}
