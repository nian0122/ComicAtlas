import type { LocationQuery } from 'vue-router'

export type FavoritesScope = 'local' | 'online'

export function readFavoritesScope(query: LocationQuery): FavoritesScope {
  return query.scope === 'online' ? 'online' : 'local'
}

export function favoritesQuery(scope: FavoritesScope): { scope?: 'online' } {
  return scope === 'online' ? { scope: 'online' } : {}
}
