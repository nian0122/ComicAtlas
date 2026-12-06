function orderLabel(order: number | null | undefined) {
  return Number.isInteger(order) && (order ?? 0) > 0 ? String(order).padStart(2, '0') : ''
}

/** 章节卡左下角的全局顺序；未知顺序不生成占位数字。 */
export function chapterIndex(order: number | null | undefined) {
  return orderLabel(order)
}

/** 目录卡沿用同一位置，用「卷」区分层级。 */
export function catalogIndex(order: number | null | undefined) {
  const label = orderLabel(order)
  return label ? `卷 ${label}` : ''
}
