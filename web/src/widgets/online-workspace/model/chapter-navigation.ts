import { useRouter, type RouteLocationRaw } from 'vue-router'
import type { OnlineChapter } from '@/entities/online-source'

export interface ChapterReaderTarget {
  sourceId: string
  workKey: string
  chapterKey: string
  /** 已入库章节的本地章节 ID；空值表示还在来源侧。 */
  chapterId?: string | null
  /** 阅读端入口带 from=reader 时，在线阅读器返回仍回到阅读端。 */
  from?: string
}

/**
 * 章节只有一个阅读入口：已入库进本地阅读器，否则进在线阅读器。
 * 地址编码、来源/作品/章节参数只在这里拼一次，列表、菜单和详情面板共用。
 */
export function chapterReaderTarget(target: ChapterReaderTarget): RouteLocationRaw {
  if (target.chapterId) return `/reader/${encodeURIComponent(target.chapterId)}`
  const query: Record<string, string> = {
    source: target.sourceId,
    work: target.workKey,
    chapter: target.chapterKey,
  }
  if (target.from) query.from = target.from
  return { name: 'reader-online', query }
}

export function useChapterNavigation() {
  const router = useRouter()

  function openChapter(
    chapter: OnlineChapter,
    sourceId: string,
    workKey: string,
    chapterImports: Record<string, string | null | undefined>,
  ) {
    void router.push(
      chapterReaderTarget({
        sourceId,
        workKey,
        chapterKey: chapter.key,
        chapterId: chapterImports[chapter.key],
      }),
    )
  }

  function openInBrowser(chapter: OnlineChapter, sourceId: string, workKey: string) {
    const href = router.resolve(chapterReaderTarget({ sourceId, workKey, chapterKey: chapter.key })).href
    window.open(href, '_blank', 'noopener,noreferrer')
  }

  return { openChapter, openInBrowser }
}
