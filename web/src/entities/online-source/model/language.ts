/** 扩展来源的语言代码到界面标签；未知代码保留原值，空值归入「其他」。 */
const labels: Record<string, string> = {
  zh: '中文',
  'zh-hans': '中文',
  'zh-cn': '中文',
  'zh-sg': '中文',
  'zh-hant': '繁體中文',
  'zh-tw': '繁體中文',
  'zh-hk': '繁體中文',
  en: '英文',
  ja: '日文',
  ko: '韩文',
  es: '西班牙文',
  fr: '法文',
  de: '德文',
  it: '意大利文',
  pt: '葡萄牙文',
  'pt-br': '葡萄牙文',
  ru: '俄文',
  uk: '乌克兰文',
  pl: '波兰文',
  tr: '土耳其文',
  ar: '阿拉伯文',
  hi: '印地文',
  th: '泰文',
  vi: '越南文',
  id: '印尼文',
  all: '多语言',
  multi: '多语言',
}

/** 语言分组的固定顺序：常用语言在前，未登记语言按标签排序。 */
const order = ['中文', '繁體中文', '英文', '日文', '韩文', '多语言']

export function languageLabel(code?: string): string {
  const key = (code ?? '').trim().toLowerCase()
  if (!key) return '其他'
  return labels[key] ?? labels[key.split('-')[0] ?? ''] ?? key.toUpperCase()
}

function compareLanguage(left: string, right: string): number {
  const leftIndex = order.indexOf(left)
  const rightIndex = order.indexOf(right)
  if (leftIndex >= 0 || rightIndex >= 0) {
    if (leftIndex < 0) return 1
    if (rightIndex < 0) return -1
    return leftIndex - rightIndex
  }
  if (left === '其他') return 1
  if (right === '其他') return -1
  return left.localeCompare(right, 'zh')
}

export interface LanguageGroup<T> {
  label: string
  items: T[]
}

/** 按展示语言分组；调用方保留原始顺序，组内顺序不变。 */
export function groupByLanguage<T extends { language?: string }>(items: T[]): LanguageGroup<T>[] {
  const groups = new Map<string, T[]>()
  for (const item of items) {
    const label = languageLabel(item.language)
    const group = groups.get(label)
    if (group) group.push(item)
    else groups.set(label, [item])
  }
  return [...groups.entries()]
    .map(([label, grouped]) => ({ label, items: grouped }))
    .sort((left, right) => compareLanguage(left.label, right.label))
}

export function languageOptions<T extends { language?: string }>(items: T[]): { label: string; count: number }[] {
  return groupByLanguage(items).map((group) => ({ label: group.label, count: group.items.length }))
}
