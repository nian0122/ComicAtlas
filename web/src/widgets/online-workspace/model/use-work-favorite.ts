import { computed, ref } from 'vue'
import { useOnlineFavorites, type OnlineFavoriteInput } from '@/entities/online-favorite'
import type { WorkDetailModel } from './use-work-detail'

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

/** 应用栏与右侧检查器共用同一份收藏/追更状态与动作。 */
export function useWorkFavorite(model: WorkDetailModel, sourceId: () => string, sourceName: () => string) {
  const favorites = useOnlineFavorites()
  const workKey = computed(() => model.selectedWork.value?.workKey ?? '')
  const favorite = computed(() => favorites.isFavorite(sourceId(), workKey.value))
  const favoritePending = computed(() => favorites.isPending(sourceId(), workKey.value))
  const favoriteItem = computed(() =>
    favorites.items.find((item) => item.sourceId === sourceId() && item.workKey === workKey.value),
  )
  const trackingSaving = ref(false)

  async function toggleTracking() {
    if (!favoriteItem.value || trackingSaving.value) return
    trackingSaving.value = true
    await favorites.saveTracking(sourceId(), workKey.value, !favoriteItem.value.autoDownload)
    trackingSaving.value = false
  }

  function toggle() {
    const input = workFavoriteInput({
      sourceId: sourceId(),
      sourceName: sourceName(),
      workKey: workKey.value,
      title: model.detail.value?.title || model.selectedWork.value?.title || '',
      author: model.detail.value?.author || model.selectedWork.value?.author || '',
      cover: model.selectedWork.value?.cover || '',
    })
    if (input) void favorites.toggle(input)
  }

  return { favorite, favoritePending, favoriteItem, toggle, toggleTracking, trackingSaving }
}
