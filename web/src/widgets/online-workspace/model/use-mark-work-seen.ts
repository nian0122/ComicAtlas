import { computed, ref, watch } from 'vue'
import { useOnlineFavorites } from '@/entities/online-favorite'

/** 进入在线作品时把新章节提示标记为已读；同一作品只上报一次，失败由收藏存储回滚。 */
export function useMarkWorkSeen(sourceId: () => string, workKey: () => string) {
  const favorites = useOnlineFavorites()
  const favoriteItem = computed(() =>
    favorites.items.find((item) => item.sourceId === sourceId() && item.workKey === workKey()),
  )
  const requested = ref(false)
  watch(
    () => favoriteItem.value?.newChapters ?? 0,
    (count) => {
      if (count <= 0 || !favoriteItem.value || requested.value) return
      requested.value = true
      void favorites.seen(sourceId(), workKey())
    },
    { immediate: true },
  )
}
