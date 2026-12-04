export interface ResultPageBlock<T> {
  key: string
  page: number
  items: T[]
}

/**
 * 单源结果按真实加载页切块：书源每页条数由来源决定，不能用固定 pageSize 去切片。
 * starts 记录每次成功加载在结果数组里的起始下标，页块边界即下一次加载的起点。
 */
export function buildResultPageBlocks<T>(starts: number[], items: T[]): ResultPageBlock<T>[] {
  const blocks: ResultPageBlock<T>[] = []
  for (let index = 0; index < starts.length; index += 1) {
    const start = starts[index]
    if (start == null || start < 0 || start >= items.length) break
    const next = starts[index + 1] ?? items.length
    if (next <= start) break
    blocks.push({
      key: `page:${index + 1}`,
      page: index + 1,
      items: items.slice(start, Math.min(next, items.length)),
    })
  }
  return blocks
}

/** 来源接口只返回 hasNext、没有总数；页码只覆盖已加载页，并保留一个下一页入口。 */
export function resultPageCount(loadedPages: number, hasNext: boolean): number {
  return Math.max(1, Math.max(0, Math.floor(loadedPages)) + (hasNext ? 1 : 0))
}

export type PageIntent = 'scroll' | 'load' | 'none'

/** 已加载页只做定位，下一页才发请求，越界或指向当前范围之外时忽略。 */
export function pageIntent(target: number, loadedPages: number, hasNext: boolean): PageIntent {
  const page = Math.floor(target)
  if (page < 1 || page > resultPageCount(loadedPages, hasNext)) return 'none'
  return page > loadedPages ? 'load' : 'scroll'
}
