import { computed, ref } from 'vue'
import { onlineSourceApi } from '../api'
import type { OnlineSource } from './types'
import { getApiErrorMessage } from '@/shared/api/http'

const LAST_SOURCE_KEY = 'comicatlas.online.source'

/**
 * 在线工作区共用的已启用书源清单，并记住上次进入的来源。
 * 上次来源只用于落地页快捷入口，不自动跳过书源网格。
 */
export function useOnlineSources() {
  const sources = ref<OnlineSource[]>([])
  const loading = ref(false)
  const error = ref('')
  const lastSourceId = ref(typeof localStorage === 'undefined' ? '' : (localStorage.getItem(LAST_SOURCE_KEY) ?? ''))

  const lastSource = computed(() => sources.value.find((source) => source.id === lastSourceId.value) ?? null)

  function remember(id: string) {
    if (!sources.value.some((source) => source.id === id)) return
    lastSourceId.value = id
    if (typeof localStorage !== 'undefined') localStorage.setItem(LAST_SOURCE_KEY, id)
  }

  async function load() {
    loading.value = true
    error.value = ''
    try {
      sources.value = await onlineSourceApi.list()
    } catch (cause) {
      error.value = getApiErrorMessage(cause, '书源列表读取失败')
      sources.value = []
    } finally {
      loading.value = false
    }
  }

  return { sources, loading, error, lastSourceId, lastSource, load, remember }
}
