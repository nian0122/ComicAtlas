import { languageLabel } from '@/entities/online-source'
import { countFacet, type FacetCount } from '@/shared/lib/filter-facets'
import type { AnimePluginView } from './use-anime-plugins'

export type AnimePluginStatusFilter = 'all' | 'uninstalled' | 'installed' | 'updatable'

export interface AnimePluginFilters {
  query: string
  status: AnimePluginStatusFilter
  repository: string
  language: string
  type: string
}

const typeLabels: Record<string, string> = {
  movie: '电影',
  series: '剧集',
  live: '直播',
  anime: '动漫',
  music: '音乐',
  audiobook: '有声书',
  podcast: '播客',
  others: '其他',
}

export function emptyAnimePluginFilters(): AnimePluginFilters {
  return { query: '', status: 'all', repository: '', language: '', type: '' }
}

function normalizeType(type: string) {
  return type.trim().toLowerCase()
}

export function animePluginTypeLabel(type: string): string {
  const key = normalizeType(type)
  return typeLabels[key] ?? type.trim()
}

export function animePluginTypeSummary(types: string[]): string {
  return types.length ? types.map(animePluginTypeLabel).join('、') : '—'
}

/** 插件目录的本地筛选：搜索名称或 ID，其余维度全部取交集。 */
export function filterAnimePlugins(views: readonly AnimePluginView[], filters: AnimePluginFilters): AnimePluginView[] {
  const keyword = filters.query.trim().toLowerCase()
  const language = filters.language.trim().toLowerCase()
  const type = normalizeType(filters.type)
  return views.filter((view) => {
    if (keyword && !view.name.toLowerCase().includes(keyword) && !view.id.toLowerCase().includes(keyword)) return false
    if (filters.status === 'uninstalled' && view.installed) return false
    if (filters.status === 'installed' && !view.installed) return false
    if (filters.status === 'updatable' && !view.hasUpdate) return false
    if (filters.repository && view.repositoryId !== filters.repository) return false
    if (language && view.language.trim().toLowerCase() !== language) return false
    if (type && !view.types.some((item) => normalizeType(item) === type)) return false
    return true
  })
}

export function animePluginStatusCounts(views: readonly AnimePluginView[]): Record<AnimePluginStatusFilter, number> {
  return {
    all: views.length,
    uninstalled: views.filter((view) => !view.installed).length,
    installed: views.filter((view) => view.installed).length,
    updatable: views.filter((view) => view.hasUpdate).length,
  }
}

export function animePluginRepositoryOptions(views: readonly AnimePluginView[]): FacetCount[] {
  const names = new Map<string, string>()
  for (const view of views) {
    if (view.repositoryId) names.set(view.repositoryId, view.repositoryName || view.repositoryId)
  }
  return countFacet(
    views,
    (view) => (view.repositoryId ? [view.repositoryId] : []),
    (id) => names.get(id) || id,
  )
}

export function animePluginLanguageOptions(views: readonly AnimePluginView[]): FacetCount[] {
  return countFacet(
    views,
    (view) => {
      const code = view.language.trim().toLowerCase()
      return code ? [code] : []
    },
    (code) => languageLabel(code),
  )
}

export function animePluginTypeOptions(views: readonly AnimePluginView[]): FacetCount[] {
  const labels = new Map<string, string>()
  for (const view of views) {
    for (const raw of view.types) {
      const key = normalizeType(raw)
      if (key && !labels.has(key)) labels.set(key, raw.trim())
    }
  }
  return countFacet(
    views,
    (view) => view.types.map(normalizeType).filter((key) => Boolean(key)),
    (key) => typeLabels[key] ?? labels.get(key) ?? key,
  )
}
