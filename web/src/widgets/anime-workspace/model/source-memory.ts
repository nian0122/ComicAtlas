/** 上次使用的动漫来源只是本地偏好，不参与后端契约；存储不可用时静默跳过。 */
export const ANIME_LAST_SOURCE_KEY = 'comicatlas.anime.last-source'
const MAX_SOURCE_ID = 200

type MemoryStorage = Pick<Storage, 'getItem' | 'setItem'>

function resolveStorage(storage?: MemoryStorage): MemoryStorage | null {
  if (storage) return storage
  return typeof localStorage === 'undefined' ? null : localStorage
}

export function readLastAnimeSource(storage?: MemoryStorage): string {
  const target = resolveStorage(storage)
  if (!target) return ''
  try {
    const value = target.getItem(ANIME_LAST_SOURCE_KEY)
    return typeof value === 'string' ? value.trim().slice(0, MAX_SOURCE_ID) : ''
  } catch {
    return ''
  }
}

export function rememberLastAnimeSource(sourceId: string, storage?: MemoryStorage): void {
  const target = resolveStorage(storage)
  const value = sourceId.trim().slice(0, MAX_SOURCE_ID)
  if (!target) return
  try {
    if (value) target.setItem(ANIME_LAST_SOURCE_KEY, value)
    else target.setItem(ANIME_LAST_SOURCE_KEY, '')
  } catch {
    // 本地存储不可用只影响“上次使用”入口，不阻断浏览。
  }
}
