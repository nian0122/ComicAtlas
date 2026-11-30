import type { LocationQuery } from 'vue-router'

export type ManagementFavoritesScope = 'online' | 'local' | 'updates'

/** 管理端收藏默认本地；在线收藏与更新动态是并列范围。 */
export function readManagementFavoritesScope(query: LocationQuery): ManagementFavoritesScope {
  if (query.scope === 'online') return 'online'
  if (query.scope === 'updates') return 'updates'
  return 'local'
}

export function managementFavoritesQuery(scope: ManagementFavoritesScope): { scope?: 'online' | 'updates' } {
  if (scope === 'online') return { scope: 'online' }
  if (scope === 'updates') return { scope: 'updates' }
  return {}
}
