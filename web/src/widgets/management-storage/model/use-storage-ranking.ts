import { onBeforeUnmount, ref, watch } from 'vue'
import { storageApi, type Statistics, type StorageObject } from '@/entities/storage'
import { getApiErrorMessage } from '@/shared/api/http'
import { useSelection } from '@/shared/lib/selection'
import type { AppSelectValue } from '@/shared/ui/select'
import type { StorageAttention, StorageSort } from './storage-derive'

/** 存储排行：分页读取、关键词/排序/关注筛选与选集。 */
export function useStorageRanking(statistics: () => Statistics | null) {
  const records = ref<StorageObject[]>([])
  const selection = useSelection(records),
    selected = selection.selected,
    allSelected = selection.allSelected,
    partial = selection.partial
  const page = ref(1),
    loadedPage = ref(1),
    total = ref(0),
    keyword = ref(''),
    sort = ref<StorageSort>('totalBytes'),
    attention = ref<StorageAttention | ''>(''),
    loading = ref(true),
    loadingMore = ref(false),
    hasLoaded = ref(false),
    listError = ref(''),
    appendError = ref('')
  let generation = 0,
    loadedQuery = '',
    disposed = false

  async function load(append = false) {
    if (append && (loading.value || loadingMore.value || !!listError.value || records.value.length >= total.value))
      return
    const request = ++generation
    if (append) loadingMore.value = true
    else {
      loading.value = true
      loadingMore.value = false
      appendError.value = ''
      listError.value = ''
    }
    const target = append ? loadedPage.value + 1 : page.value
    const order: 'asc' | 'desc' = sort.value === 'title' ? 'asc' : 'desc'
    const query = {
      page: target,
      pageSize: 20,
      keyword: keyword.value,
      sort: sort.value,
      order,
      attention: attention.value || undefined,
    }
    const signature = JSON.stringify({
      keyword: keyword.value,
      sort: sort.value,
      order,
      attention: attention.value || '',
    })
    if (!append && signature !== loadedQuery) {
      records.value = []
      total.value = 0
      selection.clear()
      hasLoaded.value = false
    }
    try {
      const result = await storageApi.comics(query)
      if (disposed || generation !== request) return
      const lastPage = Math.max(1, Math.ceil(result.total / 20))
      if (!append && page.value > lastPage) {
        page.value = lastPage
        loadedPage.value = lastPage
        await load()
        return
      }
      if (append) {
        records.value = [
          ...records.value,
          ...result.items.filter((item) => !records.value.some((row) => row.id === item.id)),
        ]
        loadedPage.value = target
      } else {
        records.value = result.items
        page.value = target
        loadedPage.value = target
        selection.retain(result.items.map((item) => item.id))
      }
      total.value = result.total
      hasLoaded.value = true
      loadedQuery = signature
    } catch (e) {
      if (!disposed && generation === request) {
        if (append) appendError.value = getApiErrorMessage(e, '追加作品占用失败')
        else listError.value = getApiErrorMessage(e, '无法读取作品占用')
      }
    } finally {
      if (!disposed && generation === request) {
        if (append) loadingMore.value = false
        else loading.value = false
      }
    }
  }
  function searchStorage() {
    page.value = 1
    loadedPage.value = 1
    void load()
  }
  function changeSort(value: AppSelectValue) {
    sort.value = value as StorageSort
    page.value = 1
    loadedPage.value = 1
    void load()
  }
  function setAttention(value: StorageAttention) {
    attention.value = attention.value === value ? '' : value
    page.value = 1
    loadedPage.value = 1
    void load()
  }
  function clearAttention() {
    if (!attention.value) return
    attention.value = ''
    page.value = 1
    loadedPage.value = 1
    void load()
  }
  function changePage(next: number) {
    if (loading.value) return
    page.value = next
    loadedPage.value = next
    void load()
  }
  function loadMore() {
    void load(true)
  }
  watch(statistics, () => {
    void load()
  })
  void load()
  onBeforeUnmount(() => {
    disposed = true
    ++generation
  })

  return {
    records,
    selection,
    selected,
    allSelected,
    partial,
    page,
    total,
    keyword,
    sort,
    attention,
    loading,
    loadingMore,
    hasLoaded,
    listError,
    appendError,
    load,
    searchStorage,
    changeSort,
    setAttention,
    clearAttention,
    changePage,
    loadMore,
  }
}
