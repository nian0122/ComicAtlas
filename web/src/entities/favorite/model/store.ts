import { ref } from 'vue'
import { defineStore } from 'pinia'
import { createPagedWindow } from '@/shared/lib/stale-paged-window'
import { favoritesApi, type FavoriteItem } from '../api'

export const FAVORITES_PAGE_SIZE = 48

/** 本地喜欢的分页与排序；阅读端收藏页和管理端收藏共用同一份状态。 */
export const useFavoritesStore = defineStore('favorites', () => {
  const oldest = ref(false)
  const paged = createPagedWindow<FavoriteItem>({
    pageSize: FAVORITES_PAGE_SIZE,
    keyOf: (item) => item.targetId,
    errorMessage: '收藏加载失败',
    fetchPage: (page, pageSize) => favoritesApi.list(oldest.value, page, pageSize),
  })
  return { oldest, ...paged }
})
