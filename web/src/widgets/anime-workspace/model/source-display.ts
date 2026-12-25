import type { AnimeSource } from '@/entities/anime'
import { groupByLanguage, languageLabel, type LanguageGroup } from '@/entities/online-source'

const collator = new Intl.Collator('zh-Hans-CN', { numeric: true, sensitivity: 'base' })

/** 来源排序：sortOrder 越小越靠前，同值按名称自然排序，再以 ID 稳定兜底。 */
export function sortAnimeSources(sources: readonly AnimeSource[]): AnimeSource[] {
  return [...sources].sort(
    (left, right) =>
      left.sortOrder - right.sortOrder ||
      collator.compare(left.name, right.name) ||
      collator.compare(left.id, right.id),
  )
}

/** 来源目录排除隐藏来源后再排序。隐藏来源仍保留在工作区来源表中供深链与收藏解析。 */
export function directoryAnimeSources(sources: readonly AnimeSource[]): AnimeSource[] {
  return sortAnimeSources(sources.filter((source) => !source.hidden))
}

/**
 * 目录分组：显式 group 优先作为自定义分组，其余按展示语言分组；
 * 自定义分组按名称排序在前，语言分组沿用既有语言顺序，组内保持 sortOrder 顺序。
 */
export function groupAnimeSources(sources: readonly AnimeSource[]): LanguageGroup<AnimeSource>[] {
  const visible = directoryAnimeSources(sources)
  const custom = new Map<string, AnimeSource[]>()
  const languageItems: AnimeSource[] = []
  for (const source of visible) {
    const group = source.group.trim()
    if (!group) {
      languageItems.push(source)
      continue
    }
    const items = custom.get(group)
    if (items) items.push(source)
    else custom.set(group, [source])
  }
  const customGroups = [...custom.entries()]
    .sort(([left], [right]) => collator.compare(left, right))
    .map(([label, items]) => ({ label, items }))
  return [...customGroups, ...groupByLanguage(languageItems)]
}

/** 来源卡副标题：插件名与语言，插件与来源同名时不重复显示。 */
export function animeSourceMeta(source: AnimeSource): string {
  const plugin = source.pluginName.trim()
  return [plugin && plugin !== source.name.trim() ? plugin : '', languageLabel(source.language)]
    .filter(Boolean)
    .join(' · ')
}
