export interface FacetCount {
  value: string
  label: string
  count: number
}

export interface CountedSelectOptionsConfig {
  allLabel: string
  allCount: number
  selected?: string
  selectedLabel?: string
}

/**
 * 统计一组条目在各取值上的数量，保持首次出现顺序；同一条目的重复取值只计一次。
 * 调用方传入的 items 应当已经应用“除当前维度外的全部筛选条件”，这样每个维度的计数才会随其他条件收敛。
 */
export function countFacet<T>(
  items: readonly T[],
  valuesOf: (item: T) => readonly string[],
  labelOf: (value: string) => string,
): FacetCount[] {
  const counts = new Map<string, number>()
  for (const item of items) {
    for (const value of new Set(valuesOf(item))) {
      if (!value) continue
      counts.set(value, (counts.get(value) ?? 0) + 1)
    }
  }
  return [...counts.entries()].map(([value, count]) => ({ value, label: labelOf(value), count }))
}

/**
 * 把维度计数转成 AppSelect 选项。已选值在当前其他条件下没有命中时保留为 0，避免控件显示失真的默认项。
 */
export function countedSelectOptions(
  options: readonly FacetCount[],
  config: CountedSelectOptionsConfig,
): { value: string; label: string }[] {
  const result = [
    { value: '', label: `${config.allLabel}（${config.allCount}）` },
    ...options.map((option) => ({ value: option.value, label: `${option.label}（${option.count}）` })),
  ]
  if (config.selected && !options.some((option) => option.value === config.selected)) {
    result.push({ value: config.selected, label: `${config.selectedLabel || config.selected}（0）` })
  }
  return result
}
