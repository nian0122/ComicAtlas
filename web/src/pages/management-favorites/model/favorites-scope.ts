import type { LocationQuery } from 'vue-router'

export type ManagementFavoritesScope = 'online' | 'local' | 'updates' | 'anime' | 'anime-updates'

type QueryScope = 'online' | 'updates' | 'anime' | 'anime-updates'

/** 管理端收藏默认本地；在线漫画、更新动态、动漫收藏与动漫更新是并列范围。 */
export function readManagementFavoritesScope(query: LocationQuery): ManagementFavoritesScope {
  const value = query.scope
  if (value === 'online' || value === 'updates' || value === 'anime' || value === 'anime-updates') return value
  return 'local'
}

export function managementFavoritesQuery(scope: ManagementFavoritesScope): { scope?: QueryScope } {
  if (scope === 'local') return {}
  return { scope }
}
