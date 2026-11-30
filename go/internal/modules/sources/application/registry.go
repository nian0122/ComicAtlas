package application

import (
	"sort"
	"strings"
	"sync"

	"comicatlas.local/backend/internal/modules/sources/domain"
)

// Registry 保存来源 ID 到提供方实现的映射；同一 ID 只能注册一次。
// 并发读取安全，管理端替换和停用复用同一把锁。
type Registry struct {
	mutex   sync.RWMutex
	entries map[string]registryEntry
}

type registryEntry struct {
	info   domain.SourceInfo
	source Source
}

func NewRegistry() *Registry {
	return &Registry{entries: make(map[string]registryEntry)}
}

func (registry *Registry) Register(source Source) error {
	entry, err := newRegistryEntry(source, true)
	if err != nil {
		return err
	}
	registry.mutex.Lock()
	defer registry.mutex.Unlock()
	if _, exists := registry.entries[entry.info.ID]; exists {
		return ErrConflict
	}
	registry.entries[entry.info.ID] = entry
	return nil
}

func newRegistryEntry(source Source, enabled bool) (registryEntry, error) {
	if source == nil {
		return registryEntry{}, ErrInvalidReference
	}
	info := source.Info()
	info.ID = strings.TrimSpace(info.ID)
	if info.ID == "" || strings.TrimSpace(info.Name) == "" || strings.TrimSpace(info.Version) == "" {
		return registryEntry{}, ErrInvalidReference
	}
	info.Enabled = enabled
	return registryEntry{info: info, source: source}, nil
}

// publish 在持久化成功后一次发布预先校验的来源集合。
func (registry *Registry) publish(entries []registryEntry, retired []string) {
	registry.mutex.Lock()
	defer registry.mutex.Unlock()
	for _, id := range retired {
		delete(registry.entries, id)
	}
	for _, entry := range entries {
		registry.entries[entry.info.ID] = entry
	}
}

// SetEnabled 停用或重新启用来源；停用后新会话按明确错误拒绝。
func (registry *Registry) SetEnabled(sourceID string, enabled bool) error {
	registry.mutex.Lock()
	defer registry.mutex.Unlock()
	current, exists := registry.entries[strings.TrimSpace(sourceID)]
	if !exists {
		return ErrUnknownSource
	}
	current.info.Enabled = enabled
	registry.entries[current.info.ID] = current
	return nil
}

func (registry *Registry) Resolve(sourceID string) (Source, error) {
	registry.mutex.RLock()
	defer registry.mutex.RUnlock()
	current, exists := registry.entries[strings.TrimSpace(sourceID)]
	if !exists {
		return nil, ErrUnknownSource
	}
	if !current.info.Enabled {
		return nil, ErrDisabled
	}
	return current.source, nil
}

// List 按来源 ID 排序返回已启用书源；停用来源不出现在发现列表里。
func (registry *Registry) List() []domain.SourceInfo {
	all := registry.All()
	enabled := make([]domain.SourceInfo, 0, len(all))
	for _, info := range all {
		if info.Enabled {
			enabled = append(enabled, info)
		}
	}
	return enabled
}

// All 返回全部已注册书源（含停用），用于管理端列表。
func (registry *Registry) All() []domain.SourceInfo {
	registry.mutex.RLock()
	result := make([]domain.SourceInfo, 0, len(registry.entries))
	for _, current := range registry.entries {
		result = append(result, current.info)
	}
	registry.mutex.RUnlock()
	sort.Slice(result, func(left, right int) bool { return result[left].ID < result[right].ID })
	return result
}

// Remove 停止注册来源；已开始的会话持有实例，不受影响。
func (registry *Registry) Remove(sourceID string) {
	registry.mutex.Lock()
	defer registry.mutex.Unlock()
	delete(registry.entries, strings.TrimSpace(sourceID))
}
