export const UNGROUPED = '未分组'

export interface SourceGroup<T> {
  name: string
  items: T[]
}

interface GroupableSource {
  group?: string
  name: string
  id?: string
}

const collator = new Intl.Collator('zh-Hans-CN', { numeric: true, sensitivity: 'base' })

/** 分组显示名：空分组与字面「未分组」都是默认分组「未分组」。 */
export function sourceGroupName(source: { group?: string }): string {
  const name = (source.group ?? '').trim()
  return name === '' || name === UNGROUPED ? UNGROUPED : name
}

/** 提交给后端的分组名：「未分组」就是默认分组，落库为空字符串。 */
export function groupStorageName(name: string): string {
  const trimmed = name.trim()
  return trimmed === UNGROUPED ? '' : trimmed
}

/** 自定义分组按名称排序，「未分组」固定最后；组内先按来源名、再按标识排序。 */
export function groupBySourceGroup<T extends GroupableSource>(sources: T[]): SourceGroup<T>[] {
  const groups = new Map<string, T[]>()
  for (const source of sources) {
    const name = sourceGroupName(source)
    const items = groups.get(name)
    if (items) items.push(source)
    else groups.set(name, [source])
  }
  return [...groups.entries()]
    .map(([name, items]) => ({
      name,
      items: [...items].sort(
        (left, right) => collator.compare(left.name, right.name) || collator.compare(left.id ?? '', right.id ?? ''),
      ),
    }))
    .sort((left, right) => {
      if (left.name === UNGROUPED) return 1
      if (right.name === UNGROUPED) return -1
      return collator.compare(left.name, right.name)
    })
}

/** 搜索范围列出全部实际存在的分组（含默认分组「未分组」），空分组不产生选项。 */
export function sourceGroupOptions<T extends GroupableSource>(sources: T[]): { name: string; count: number }[] {
  return groupBySourceGroup(sources).map((group) => ({ name: group.name, count: group.items.length }))
}

/** 按分组过滤；空字符串仍表示「全部书源」，「未分组」只命中没有分组的来源。 */
export function filterBySourceGroup<T extends { group?: string }>(sources: T[], group: string): T[] {
  if (!group) return sources
  return sources.filter((source) => sourceGroupName(source) === group)
}
