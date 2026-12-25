import { computed, ref } from 'vue'
import { useOnlineFavorites, type OnlineFavoriteInput } from '@/entities/online-favorite'

export interface WorkFavoriteSnapshot {
  sourceId: string
  sourceName: string
  workKey: string
  title: string
  author: string
  cover: string
}

/** 收藏快照只写在线作品自己的字段；缺来源或作品键时不提交半条记录。 */
export function workFavoriteInput(snapshot: WorkFavoriteSnapshot): OnlineFavoriteInput | null {
  if (!snapshot.sourceId || !snapshot.workKey) return null
  return {
    sourceId: snapshot.sourceId,
    workKey: snapshot.workKey,
    title: snapshot.title || snapshot.workKey,
    author: snapshot.author,
    cover: snapshot.cover,
    sourceName: snapshot.sourceName,
  }
}

/** 应用栏、检查器与阅读端预览共用同一份收藏/追更状态与动作。 */
export function useWorkFavorite(current: () => WorkFavoriteSnapshot) {
  const favorites = useOnlineFavorites()
  const favorite = computed(() => {
    const { sourceId, workKey } = current()
    return favorites.isFavorite(sourceId, workKey)
  })
  const favoritePending = computed(() => {
    const { sourceId, workKey } = current()
    return favorites.isPending(sourceId, workKey)
  })
  const favoriteItem = computed(() => {
    const { sourceId, workKey } = current()
    return favorites.items.find((item) => item.sourceId === sourceId && item.workKey === workKey)
  })
  const trackingSaving = ref(false)

  async function toggleTracking() {
    if (!favoriteItem.value || trackingSaving.value) return
    const { sourceId, workKey } = current()
    trackingSaving.value = true
    await favorites.saveTracking(sourceId, workKey, !favoriteItem.value.autoDownload)
    trackingSaving.value = false
  }

  function toggle() {
    const input = workFavoriteInput(current())
    if (input) void favorites.toggle(input)
  }

  return {
    favorite,
    favoritePending,
    favoriteItem,
    toggle,
    toggleTracking,
    trackingSaving,
    message: computed(() => favorites.message),
    messageError: computed(() => favorites.messageError),
  }
}
