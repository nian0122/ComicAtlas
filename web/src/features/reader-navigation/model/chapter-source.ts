import type { ChapterResponse } from '@/entities/chapter'

export interface ReaderChapterSourceOptions {
  loadChapter: (chapterId: string) => Promise<ChapterResponse>
  maxCachedChapters?: number
  maxEmptySteps?: number
}

export interface ReaderChapterSource {
  load(chapterId: string): Promise<ChapterResponse>
  resolveAdjacent(
    startId: string,
    direction: 1 | -1,
    usable: (chapter: ChapterResponse) => boolean,
  ): Promise<ChapterResponse | undefined>
  clear(): void
}

export function createReaderChapterSource({
  loadChapter,
  maxCachedChapters = 6,
  maxEmptySteps = 8,
}: ReaderChapterSourceOptions): ReaderChapterSource {
  const cache = new Map<string, Promise<ChapterResponse>>()

  function load(chapterId: string): Promise<ChapterResponse> {
    const cached = cache.get(chapterId)
    if (cached) {
      cache.delete(chapterId)
      cache.set(chapterId, cached)
      return cached
    }
    const pending = loadChapter(chapterId)
    cache.set(chapterId, pending)
    void pending.catch(() => {
      if (cache.get(chapterId) === pending) cache.delete(chapterId)
    })
    while (cache.size > maxCachedChapters) {
      const oldest = cache.keys().next().value
      if (!oldest) break
      cache.delete(oldest)
    }
    return pending
  }

  async function resolveAdjacent(
    startId: string,
    direction: 1 | -1,
    usable: (chapter: ChapterResponse) => boolean,
  ): Promise<ChapterResponse | undefined> {
    const visited = new Set<string>()
    let chapterId: string | null = startId
    while (chapterId && !visited.has(chapterId) && visited.size < maxEmptySteps) {
      visited.add(chapterId)
      const data = await load(chapterId)
      if (usable(data)) return data
      chapterId = direction > 0 ? data.nextChapterId : data.previousChapterId
    }
    return undefined
  }

  return {
    load,
    resolveAdjacent,
    clear: () => cache.clear(),
  }
}
