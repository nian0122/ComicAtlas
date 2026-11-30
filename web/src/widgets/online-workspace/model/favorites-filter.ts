import type { OnlineFavorite } from '@/entities/online-favorite'

export type FavoriteSort = 'recent' | 'title'

const collator = new Intl.Collator('zh-Hans-CN', { numeric: true, sensitivity: 'base' })

/** 收藏页只做本地筛选与排序；收藏列表由后端一次性返回。 */
export function filterFavorites(items: OnlineFavorite[], keyword: string, sort: FavoriteSort): OnlineFavorite[] {
  const needle = keyword.trim().toLocaleLowerCase()
  const filtered = needle
    ? items.filter((item) => `${item.title} ${item.author}`.toLocaleLowerCase().includes(needle))
    : items
  return [...filtered].sort((left, right) =>
    sort === 'title' ? collator.compare(left.title, right.title) : right.createdAt.localeCompare(left.createdAt),
  )
}
