package application

import (
	"context"
	"errors"
	"sort"

	"comicatlas.local/backend/internal/modules/anime/domain"
)

func (service *Service) settingsMap(ctx context.Context) (map[string]domain.SourceSettings, error) {
	if service.settingsStore == nil {
		return map[string]domain.SourceSettings{}, nil
	}
	settings, err := service.settingsStore.ListSourceSettings(ctx)
	if err != nil {
		return nil, err
	}
	if settings == nil {
		settings = map[string]domain.SourceSettings{}
	}
	return settings, nil
}

func (service *Service) sourceSettings(ctx context.Context, sourceID string) (domain.SourceSettings, bool, error) {
	if service.settingsStore == nil {
		return domain.DefaultSourceSettings(), false, nil
	}
	return service.settingsStore.GetSourceSettings(ctx, sourceID)
}

func settingsOrDefault(settings map[string]domain.SourceSettings, sourceID string) domain.SourceSettings {
	if value, exists := settings[sourceID]; exists {
		return value
	}
	return domain.DefaultSourceSettings()
}

func applySourceItemSettings(item *domain.SourceItem, settings domain.SourceSettings) {
	item.Enabled = settings.Enabled
	item.Hidden = settings.Hidden
	item.Group = settings.Group
	item.SortOrder = settings.SortOrder
}

// finalizeSourceItems 为公开来源列表附加设置、过滤停用来源并按排序值稳定排序。
func (service *Service) finalizeSourceItems(ctx context.Context, items []domain.SourceItem) ([]domain.SourceItem, error) {
	settings, err := service.settingsMap(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]domain.SourceItem, 0, len(items))
	for _, item := range items {
		if item.ID == "" {
			item.Enabled = true
			result = append(result, item)
			continue
		}
		applySourceItemSettings(&item, settingsOrDefault(settings, item.ID))
		if !item.Enabled {
			continue
		}
		result = append(result, item)
	}
	sort.SliceStable(result, func(left, right int) bool {
		return result[left].SortOrder < result[right].SortOrder
	})
	return result, nil
}

// resolveEnabledSource 解析已存来源并拒绝已停用来源；停用时不调用宿主。
func (service *Service) resolveEnabledSource(ctx context.Context, sourceID string) (domain.Source, domain.Plugin, error) {
	source, plugin, err := service.resolveSource(ctx, sourceID)
	if err != nil {
		return domain.Source{}, domain.Plugin{}, err
	}
	settings, exists, err := service.sourceSettings(ctx, sourceID)
	if err != nil {
		return domain.Source{}, domain.Plugin{}, err
	}
	if exists && !settings.Enabled {
		return domain.Source{}, domain.Plugin{}, domain.NewError(domain.ErrSourceUnavailable, "", errors.New("来源已停用"))
	}
	return source, plugin, nil
}

// ManageSources 返回全部已知来源及设置。派生来源缓存缺失（如迁移清空后）时
// 先按需同步一次已安装插件并写回稳定来源；缓存存在时不启动宿主。
func (service *Service) ManageSources(ctx context.Context) ([]domain.SourceItem, error) {
	plugins, err := service.store.ListPlugins(ctx)
	if err != nil {
		return nil, err
	}
	if needsSourceSync(plugins) && service.providerLister() != nil {
		synced, syncErr := service.Sources(ctx)
		if syncErr != nil {
			return nil, syncErr
		}
		plugins, err = service.store.ListPlugins(ctx)
		if err != nil {
			return nil, err
		}
		if !hasAnyStoredSource(plugins) {
			for _, item := range synced {
				if item.Error != "" {
					return nil, domain.NewError(domain.ErrHostUnavailable, item.Error, errors.New("动漫来源同步失败"))
				}
			}
		}
	}
	settings, err := service.settingsMap(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]domain.SourceItem, 0)
	for _, plugin := range plugins {
		for _, source := range plugin.Sources {
			if source.ID == "" || source.ProviderKey == "" {
				continue
			}
			item := sourceItemFor(plugin, source)
			applySourceItemSettings(&item, settingsOrDefault(settings, source.ID))
			items = append(items, item)
		}
	}
	sort.SliceStable(items, func(left, right int) bool {
		return items[left].SortOrder < items[right].SortOrder
	})
	return items, nil
}

func needsSourceSync(plugins []domain.Plugin) bool {
	for _, plugin := range plugins {
		hasSource := false
		for _, source := range plugin.Sources {
			if source.ID != "" && source.ProviderKey != "" {
				hasSource = true
				break
			}
		}
		if !hasSource {
			return true
		}
	}
	return false
}

func hasAnyStoredSource(plugins []domain.Plugin) bool {
	for _, plugin := range plugins {
		for _, source := range plugin.Sources {
			if source.ID != "" && source.ProviderKey != "" {
				return true
			}
		}
	}
	return false
}

// PatchSourceSettings 原子更新单个已知来源的启停、隐藏或排序，并返回最新来源视图。
func (service *Service) PatchSourceSettings(ctx context.Context, sourceID string, patch domain.SourceSettingsPatch) (domain.SourceItem, error) {
	source, plugin, err := service.resolveSource(ctx, sourceID)
	if err != nil {
		return domain.SourceItem{}, err
	}
	if service.settingsStore == nil {
		return domain.SourceItem{}, domain.NewError(domain.ErrHostUnavailable, "来源设置存储未配置", errors.New("来源设置存储未配置"))
	}
	current, exists, err := service.sourceSettings(ctx, sourceID)
	if err != nil {
		return domain.SourceItem{}, err
	}
	if !exists {
		current = domain.DefaultSourceSettings()
	}
	current.SourceID = sourceID
	updated, err := domain.ApplySourceSettings(current, patch)
	if err != nil {
		return domain.SourceItem{}, err
	}
	updated.SourceID = sourceID
	updated.UpdatedAt = service.timestamp()
	if err = service.settingsStore.SaveSourceSettings(ctx, updated); err != nil {
		return domain.SourceItem{}, err
	}
	item := sourceItemFor(plugin, source)
	applySourceItemSettings(&item, updated)
	return item, nil
}

// SetSourceGroups 在一个事务内为一批已知来源设置同一分组。
func (service *Service) SetSourceGroups(ctx context.Context, sourceIDs []string, group string) error {
	if err := domain.ValidateSourceIDs(sourceIDs); err != nil {
		return err
	}
	normalized, err := domain.NormalizeSourceGroup(group)
	if err != nil {
		return err
	}
	if service.settingsStore == nil {
		return domain.NewError(domain.ErrHostUnavailable, "来源设置存储未配置", errors.New("来源设置存储未配置"))
	}
	return service.settingsStore.SetSourceGroups(ctx, sourceIDs, normalized, service.timestamp())
}
