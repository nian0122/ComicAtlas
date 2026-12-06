/** 扩展索引声明的内容分级；规则与内置来源没有该声明。 */
export const CONTENT_WARNINGS = ['SAFE', 'MIXED', 'NSFW'] as const
export type ContentWarning = (typeof CONTENT_WARNINGS)[number]

const labels: Record<ContentWarning, string> = {
  SAFE: '安全',
  MIXED: '混合',
  NSFW: '成人',
}

/** 只认三个上游取值；未知、空值或未声明返回空串，不伪造分级。 */
export function contentWarningLabel(warning?: string): string {
  switch (warning) {
    case 'SAFE':
      return labels.SAFE
    case 'MIXED':
      return labels.MIXED
    case 'NSFW':
      return labels.NSFW
    default:
      return ''
  }
}

export interface ContentWarningOption {
  value: ContentWarning
  label: string
  count: number
}

/** 按已知分级统计条目数；未声明或未知值不计入任何分级。 */
export function contentWarningOptions(items: { contentWarning?: string }[]): ContentWarningOption[] {
  return CONTENT_WARNINGS.map((value) => ({
    value,
    label: contentWarningLabel(value),
    count: items.filter((item) => item.contentWarning === value).length,
  }))
}
