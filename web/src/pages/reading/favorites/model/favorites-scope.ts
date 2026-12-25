import type { LocationQuery } from 'vue-router'

export type FavoritesScope = 'local' | 'online' | 'anime'

export function readFavoritesScope(query: LocationQuery): FavoritesScope {
  if (query.scope === 'online') return 'online'
  if (query.scope === 'anime') return 'anime'
  return 'local'
}

export function favoritesQuery(scope: FavoritesScope): { scope?: 'online' | 'anime' } {
  if (scope === 'online') return { scope: 'online' }
  if (scope === 'anime') return { scope: 'anime' }
  return {}
}
