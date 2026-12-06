import { comicCoverUrl, type ComicDetailVO, type NodePreview, type NodePreviewRef } from '@/entities/comic'
import { catalogIndex, chapterIndex } from '@/shared/ui/chapter-browser'
import { formatBytes } from '@/shared/ui/management'
import type { ChapterResponse } from '@/entities/chapter'
import type { StorageObject, StorageQuery } from '@/entities/storage'
import type { FileRow } from '@/widgets/management-files'
import type { LibraryFilters } from './library-filters'

export const NODE_PAGE_SIZE = 50
export const LIBRARY_PAGE_SIZE = 20
/** 预览接口单次最多接收的目录/章节节点数。 */
export const PREVIEW_BATCH_SIZE = 50

/** 只补尚无预览的目录/章节行，并按预览接口的单次上限切批。 */
export function buildPreviewBatches(rows: FileRow[], previews: ReadonlyMap<string, NodePreview>): NodePreviewRef[][] {
  const pending: NodePreviewRef[] = []
  for (const row of rows) {
    if (row.kind !== 'catalog' && row.kind !== 'chapter') continue
    if (previews.has(row.kind + ':' + row.id)) continue
    pending.push({ type: row.kind, id: row.id })
  }
  const batches: NodePreviewRef[][] = []
  for (let start = 0; start < pending.length; start += PREVIEW_BATCH_SIZE)
    batches.push(pending.slice(start, start + PREVIEW_BATCH_SIZE))
  return batches
}

/** 分批取回预览后合并，保留先前页块已取到的结果。 */
export function mergePreviews(
  current: ReadonlyMap<string, NodePreview>,
  incoming: readonly NodePreview[],
): Map<string, NodePreview> {
  const merged = new Map(current)
  for (const item of incoming) merged.set(item.type + ':' + item.id, item)
  return merged
}

/** 目录/章节行需要携带 sortOrder 参与同级排序，FileRow 对外不暴露该字段。 */
type OrderedRow = FileRow & { order: number }

export interface TreeEntry {
  id: string
  title: string
  kind: 'catalog' | 'chapter'
  depth: number
}

export interface SourceRowsInput {
  root: boolean
  records: StorageObject[]
  chapterId: string
  chapter: ChapterResponse | null
  detail: ComicDetailVO | null
  catalogId: string
  nodePreviews: ReadonlyMap<string, NodePreview>
}

export interface RowsInput {
  orderDraft: FileRow[] | null
  root: boolean
  sourceRows: FileRow[]
  nodePage: number
  loadedPage: number
}

export interface ScopeKeyInput {
  section: string
  comicId: string
  chapterId: string
  catalogId: string
  page: number
  nodePage: number
  filters: LibraryFilters
  taskType: string
  taskStatus: string
  taskKeyword: string
  taskOldest: boolean
  taskGroupPages: Record<string, number>
  selectedTaskId: string
  trashPage: number
  trashKeyword: string
}

/** 直接子项数量：一次遍历建立 parentId 索引，避免每个节点重扫全量目录与章节。 */
export function buildChildCounts(detail: ComicDetailVO | null): Map<string | null, number> {
  const counts = new Map<string | null, number>()
  if (!detail) return counts
  const add = (parent: string | null) => counts.set(parent, (counts.get(parent) ?? 0) + 1)
  for (const catalog of detail.catalogs) add(catalog.parentId)
  for (const chapter of detail.chapters) add(chapter.catalogId)
  return counts
}

export function buildSourceRows(input: SourceRowsInput): FileRow[] {
  const { root, records, chapterId, chapter, detail, catalogId, nodePreviews } = input
  if (root) {
    return records.map((comic) => ({
      id: comic.id,
      title: comic.title,
      kind: 'comic' as const,
      subtitle: `${comic.inventory.chapters} 个章节 · ${comic.inventory.images + comic.inventory.videos} 个媒体`,
      cover: comicCoverUrl(comic.id),
      previewImages: [],
      bytes: comic.totalBytes,
      count: comic.inventory.images + comic.inventory.videos,
      hq: comic.hqStatus,
      lq: comic.lqStatus,
    }))
  }
  if (chapterId) {
    return (chapter?.items ?? []).map((media) => ({
      id: media.id,
      title: media.fileName,
      kind: media.mediaType,
      subtitle:
        media.width && media.height
          ? `${media.width} × ${media.height} · ${formatBytes(media.size)}`
          : `第 ${media.pageNumber} 项`,
      index: String(media.pageNumber).padStart(2, '0'),
      cover: media.mediaType === 'video' ? null : media.previewUrl,
      videoSource: media.mediaType === 'video' ? media.contentUrl : undefined,
      previewImages: [],
      bytes: media.size,
      count: null,
      hq: media.hqState,
      lq: media.lq?.state ?? 'none',
    }))
  }
  if (!detail) return []
  const counts = buildChildCounts(detail)
  const parent = catalogId || null
  const rows: OrderedRow[] = [
    ...detail.catalogs
      .filter((catalog) => catalog.parentId === parent)
      .map((catalog) => ({
        id: catalog.id,
        title: catalog.title,
        kind: 'catalog' as const,
        subtitle: `${counts.get(catalog.id) ?? 0} 个子项`,
        index: catalogIndex(catalog.sortOrder),
        cover: null,
        previewImages: nodePreviews.get('catalog:' + catalog.id)?.images.map((image) => image.previewUrl) ?? [],
        bytes: null,
        count: counts.get(catalog.id) ?? 0,
        hq: null,
        lq: null,
        order: catalog.sortOrder,
      })),
    ...detail.chapters
      .filter((chapterItem) => chapterItem.catalogId === parent)
      .map((chapterItem) => {
        const preview = nodePreviews.get('chapter:' + chapterItem.id)
        return {
          id: chapterItem.id,
          title: chapterItem.title,
          kind: 'chapter' as const,
          subtitle: preview ? `${preview.mediaCount} 个媒体` : '章节',
          index: chapterIndex(chapterItem.globalOrder),
          cover: null,
          previewImages: preview?.images.map((image) => image.previewUrl) ?? [],
          bytes: null,
          count: preview?.mediaCount ?? null,
          hq: null,
          lq: null,
          order: chapterItem.sortOrder,
        }
      }),
  ]
  return rows.sort((a, b) => a.order - b.order)
}

export type NodeSort = 'manual' | 'title'

/** 内容层排序只切换浏览顺序；手动顺序是默认，不复制或改写源行。 */
export function sortNodeRows<T extends { title: string }>(rows: T[], sort: NodeSort): T[] {
  if (sort === 'manual') return rows
  return [...rows].sort((left, right) => left.title.localeCompare(right.title, 'zh-Hans-CN', { numeric: true }))
}

export function buildRows(input: RowsInput): FileRow[] {
  if (input.orderDraft) return input.orderDraft
  if (input.root) return input.sourceRows
  return input.sourceRows.slice((input.nodePage - 1) * NODE_PAGE_SIZE, input.loadedPage * NODE_PAGE_SIZE)
}

/** 目录树逐层展开；同层按 sortOrder 排序，seen 与深度上限阻止脏数据成环。 */
export function buildTree(detail: ComicDetailVO | null): TreeEntry[] {
  if (!detail) return []
  const children = new Map<string | null, { id: string; title: string; kind: TreeEntry['kind']; sortOrder: number }[]>()
  const push = (
    parent: string | null,
    entry: { id: string; title: string; kind: TreeEntry['kind']; sortOrder: number },
  ) => {
    const list = children.get(parent)
    if (list) list.push(entry)
    else children.set(parent, [entry])
  }
  for (const catalog of detail.catalogs)
    push(catalog.parentId, { id: catalog.id, title: catalog.title, kind: 'catalog', sortOrder: catalog.sortOrder })
  for (const chapter of detail.chapters)
    push(chapter.catalogId, { id: chapter.id, title: chapter.title, kind: 'chapter', sortOrder: chapter.sortOrder })
  for (const list of children.values()) list.sort((a, b) => a.sortOrder - b.sortOrder)
  const result: TreeEntry[] = []
  const seen = new Set<string>()
  const walk = (parent: string | null, depth: number) => {
    if (depth > 100) return
    for (const child of children.get(parent) ?? []) {
      if (seen.has(child.id)) continue
      seen.add(child.id)
      result.push({ id: child.id, title: child.title, kind: child.kind, depth })
      if (child.kind === 'catalog') walk(child.id, depth + 1)
    }
  }
  walk(null, 0)
  return result
}

export function buildBreadcrumbs(
  detail: ComicDetailVO | null,
  catalogId: string,
  chapterId: string,
): { id: string; title: string }[] {
  const result: { id: string; title: string }[] = []
  if (!detail) return result
  const catalogs = new Map(detail.catalogs.map((catalog) => [catalog.id, catalog]))
  let id =
    catalogId ||
    (chapterId ? (detail.chapters.find((chapter) => chapter.id === chapterId)?.catalogId ?? null) : null) ||
    null
  const seen = new Set<string>()
  while (id && !seen.has(id)) {
    seen.add(id)
    const entry = catalogs.get(id)
    if (!entry) break
    result.unshift({ id: entry.id, title: entry.title })
    id = entry.parentId
  }
  return result
}

export function buildLibraryQuery(filters: LibraryFilters, page: number): StorageQuery {
  return {
    page,
    pageSize: LIBRARY_PAGE_SIZE,
    keyword: filters.keyword,
    categoryId: filters.category,
    uncategorized: filters.uncategorized || undefined,
    tagId: filters.untagged ? [] : filters.tagIds,
    tagMode: filters.untagged ? 'none' : filters.tagIds.length ? filters.tagMode : undefined,
    hqStatus: filters.hq,
    lqStatus: filters.lq,
    attention: filters.attention || undefined,
    sort: filters.sort,
    order: filters.sortOrder,
  }
}

/** 刷新上下文指纹：只有这些输入变化时，刷新才恢复滚动与焦点。 */
export function buildScopeKey(state: ScopeKeyInput): string {
  const filters = state.filters
  return JSON.stringify([
    state.section,
    state.comicId,
    state.chapterId,
    state.catalogId,
    state.page,
    state.nodePage,
    filters.keyword,
    filters.category,
    filters.uncategorized,
    filters.tagIds,
    filters.tagMode,
    filters.untagged,
    filters.hq,
    filters.lq,
    filters.attention,
    filters.sort,
    filters.sortOrder,
    state.taskType,
    state.taskStatus,
    state.taskKeyword,
    state.taskOldest,
    state.taskGroupPages,
    state.selectedTaskId,
    state.trashPage,
    state.trashKeyword,
  ])
}
