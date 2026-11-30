import { onBeforeUnmount, ref, watch } from 'vue'
import { storageApi, type Statistics, type StorageObject } from '@/entities/storage'
import { getApiErrorMessage } from '@/shared/api/http'

/** 存储明细：当前作品与章节占用分页。 */
export function useStorageDetail(statistics: () => Statistics | null) {
  const current = ref<StorageObject | null>(null),
    chapters = ref<StorageObject[]>([]),
    chapterPage = ref(1),
    chapterTotal = ref(0),
    detailLoading = ref(false),
    error = ref('')
  let detailGeneration = 0,
    disposed = false

  async function inspect(id: string, nextPage = 1) {
    const request = ++detailGeneration
    detailLoading.value = true
    error.value = ''
    chapterPage.value = nextPage
    try {
      const [item, result] = await Promise.all([
        storageApi.comic(id),
        storageApi.chapters(id, { page: nextPage, pageSize: 20, sort: 'totalBytes', order: 'desc' }),
      ])
      if (disposed || request !== detailGeneration) return
      current.value = item
      chapters.value = result.items
      chapterTotal.value = result.total
    } catch (e) {
      if (request === detailGeneration) error.value = getApiErrorMessage(e, '无法读取存储明细')
    } finally {
      if (request === detailGeneration) detailLoading.value = false
    }
  }
  function close() {
    ++detailGeneration
    current.value = null
    chapters.value = []
    detailLoading.value = false
  }
  watch(statistics, () => {
    if (current.value) void inspect(current.value.id, chapterPage.value)
  })
  onBeforeUnmount(() => {
    disposed = true
    ++detailGeneration
  })

  return { current, chapters, chapterPage, chapterTotal, detailLoading, error, inspect, close }
}
