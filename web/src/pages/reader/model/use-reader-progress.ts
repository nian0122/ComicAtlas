import { ref, type ComputedRef, type Ref } from 'vue'
import type { useReaderStore } from '@/features/reader-navigation'
import { getApiErrorMessage } from '@/shared/api/http'

type ReaderStore = ReturnType<typeof useReaderStore>
type ReadingAnchor = { comicId: string; chapterId: string; mediaId: string }

/** 阅读进度：快照、串行保存、读完锚点与页面关闭时的 keepalive 写入。 */
export function useReaderProgress(
  store: ReaderStore,
  ready: Ref<boolean>,
  finalChapter: ComputedRef<boolean>,
  anchorPage: () => number,
) {
  const completedAnchor = ref<ReadingAnchor | null>(null)
  const completionSaved = ref(false)
  let saveTimer: ReturnType<typeof setTimeout> | undefined,
    saveChain = Promise.resolve(),
    lastWrite: { key: string } | undefined

  function snapshot() {
    if (completedAnchor.value?.comicId === store.comicId) return completedAnchor.value
    const media = store.pages[anchorPage() - 1]
    return media
      ? {
          comicId: store.comicId,
          chapterId: store.chapterId,
          mediaId: media.id,
        }
      : null
  }
  function persist() {
    clearTimeout(saveTimer)
    if (!ready.value || store.progressLoadError) return
    const value = snapshot()
    if (!value) return
    const key = JSON.stringify([value.comicId, value.chapterId, value.mediaId])
    if (lastWrite?.key === key) return
    const write = { key }
    lastWrite = write
    // 同一客户端写入串行化，防止快速翻页的旧响应覆盖最新进度。
    saveChain = saveChain
      .catch(() => {})
      .then(async () => {
        try {
          await store.saveProgress(value)
          if (completedAnchor.value === value) completionSaved.value = true
          if (store.comicId === value.comicId) store.progressSaveError = null
        } catch (reason) {
          if (lastWrite === write) lastWrite = undefined
          if (store.comicId === value.comicId) store.progressSaveError = getApiErrorMessage(reason, '进度保存失败')
        }
      })
  }
  function complete() {
    const last = store.pages.at(-1)
    if (!finalChapter.value || !last || store.progressLoadError || completedAnchor.value) return
    // 服务端用末章末页判断读完，回翻只移动当前视口。
    completedAnchor.value = { comicId: store.comicId, chapterId: store.chapterId, mediaId: last.id }
    persist()
  }
  function schedulePersist() {
    clearTimeout(saveTimer)
    saveTimer = setTimeout(persist, 700)
  }
  function cancelScheduled() {
    clearTimeout(saveTimer)
  }
  /** 换作品时清掉上一部的读完锚点。 */
  function resetCompletion() {
    if (completedAnchor.value && completedAnchor.value.comicId !== store.comicId) {
      completedAnchor.value = null
      completionSaved.value = false
    }
  }
  function pagehide() {
    const value = snapshot()
    if (ready.value && !store.progressLoadError && value && !completionSaved.value) store.saveProgressKeepalive(value)
  }

  return {
    completedAnchor,
    completionSaved,
    snapshot,
    persist,
    complete,
    schedulePersist,
    cancelScheduled,
    resetCompletion,
    pagehide,
  }
}
