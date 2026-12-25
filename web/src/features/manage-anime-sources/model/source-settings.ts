import type { AnimeManagedSource } from '@/entities/anime'

export const ANIME_SOURCE_GROUP_MAX = 40
export const ANIME_SOURCE_SORT_MIN = -1_000_000
export const ANIME_SOURCE_SORT_MAX = 1_000_000

const collator = new Intl.Collator('zh-Hans-CN', { numeric: true, sensitivity: 'base' })

/** 与阅读端来源目录一致的顺序：sortOrder 越小越靠前，同值按名称再按 ID 稳定兜底。 */
export function orderedManagedSources(sources: readonly AnimeManagedSource[]): AnimeManagedSource[] {
  return [...sources].sort(
    (left, right) =>
      left.sortOrder - right.sortOrder ||
      collator.compare(left.name, right.name) ||
      collator.compare(left.id, right.id),
  )
}

export function normalizeSourceGroup(value: string): string {
  return value.trim()
}

export function validateSourceGroup(value: string): string {
  if (normalizeSourceGroup(value).length > ANIME_SOURCE_GROUP_MAX) {
    return `分组名称最多 ${ANIME_SOURCE_GROUP_MAX} 个字符`
  }
  return ''
}

/** 当前来源中出现的自定义分组，空串表示未分组，不产生选项。 */
export function existingSourceGroups(sources: readonly AnimeManagedSource[]): string[] {
  const names = new Set<string>()
  for (const source of sources) {
    const group = normalizeSourceGroup(source.group)
    if (group) names.add(group)
  }
  return [...names].sort((left, right) => collator.compare(left, right))
}
