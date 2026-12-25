import type { AnimeManagedSource } from '@/entities/anime'
import { languageLabel } from '@/entities/online-source'
import { countFacet, type FacetCount } from '@/shared/lib/filter-facets'

export type AnimeSourceStatusFilter = 'all' | 'enabled' | 'disabled' | 'hidden'

export interface AnimeSourceFilters {
  query: string
  status: AnimeSourceStatusFilter
  plugin: string
  language: string
  /** '' 为全部；默认分组使用独立哨兵，其余值带 group: 前缀，避免与真实分组名冲突。 */
  group: string
}

const UNGROUPED = '__ungrouped__'
const GROUP_PREFIX = 'group:'

export function emptyAnimeSourceFilters(): AnimeSourceFilters {
  return { query: '', status: 'all', plugin: '', language: '', group: '' }
}

export function animeSourceGroupFilterValue(group: string): string {
  const name = group.trim()
  return name ? `${GROUP_PREFIX}${name}` : UNGROUPED
}

export function animeSourceGroupFilterLabel(value: string): string {
  if (value === UNGROUPED) return '未分组'
  return value.startsWith(GROUP_PREFIX) ? value.slice(GROUP_PREFIX.length) : value
}

/** 动漫来源的本地筛选：搜索名称、ID、所属插件、插件 ID 或分组，其余维度取交集。 */
export function filterAnimeSources(
  sources: readonly AnimeManagedSource[],
  filters: AnimeSourceFilters,
): AnimeManagedSource[] {
  const keyword = filters.query.trim().toLowerCase()
  const language = filters.language.trim().toLowerCase()
  return sources.filter((source) => {
    if (keyword) {
      const haystack = [source.name, source.pluginName, source.pluginId, source.id, source.group]
        .join('\n')
        .toLowerCase()
      if (!haystack.includes(keyword)) return false
    }
    if (filters.status === 'enabled' && !source.enabled) return false
    if (filters.status === 'disabled' && source.enabled) return false
    if (filters.status === 'hidden' && !source.hidden) return false
    if (filters.plugin && source.pluginId !== filters.plugin) return false
    if (language && source.language.trim().toLowerCase() !== language) return false
    if (filters.group && animeSourceGroupFilterValue(source.group) !== filters.group) return false
    return true
  })
}

export function animeSourceStatusCounts(
  sources: readonly AnimeManagedSource[],
): Record<AnimeSourceStatusFilter, number> {
  return {
    all: sources.length,
    enabled: sources.filter((source) => source.enabled).length,
    disabled: sources.filter((source) => !source.enabled).length,
    hidden: sources.filter((source) => source.hidden).length,
  }
}

export function animeSourcePluginOptions(sources: readonly AnimeManagedSource[]): FacetCount[] {
  const names = new Map<string, string>()
  for (const source of sources) names.set(source.pluginId, source.pluginName || source.pluginId)
  return countFacet(
    sources,
    (source) => (source.pluginId ? [source.pluginId] : []),
    (id) => names.get(id) || id,
  )
}

export function animeSourceLanguageOptions(sources: readonly AnimeManagedSource[]): FacetCount[] {
  return countFacet(
    sources,
    (source) => {
      const code = source.language.trim().toLowerCase()
      return code ? [code] : []
    },
    (code) => languageLabel(code),
  )
}

export function animeSourceGroupOptions(sources: readonly AnimeManagedSource[]): FacetCount[] {
  return countFacet(sources, (source) => [animeSourceGroupFilterValue(source.group)], animeSourceGroupFilterLabel)
}
