import type { LocationQuery, RouteLocationRaw } from 'vue-router'

export type AnimeManagementTab = 'plugins' | 'repositories' | 'sources'

/** 动漫管理页签只认显式的仓库/来源页签，其余缺省、重复参数或未知值都回到插件。 */
export function readAnimeManagementTab(query: LocationQuery): AnimeManagementTab {
  if (query.tab === 'repositories') return 'repositories'
  if (query.tab === 'sources') return 'sources'
  return 'plugins'
}

/** 默认页签不写查询参数，仓库与来源页签写入各自的规范查询值。 */
export function animeManagementTabLocation(tab: AnimeManagementTab): RouteLocationRaw {
  if (tab === 'repositories') return { name: 'anime-management', query: { tab: 'repositories' } }
  if (tab === 'sources') return { name: 'anime-management', query: { tab: 'sources' } }
  return { name: 'anime-management' }
}
