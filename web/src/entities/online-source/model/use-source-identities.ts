import { ref } from 'vue'
import { mihonExtensionApi } from '../api'

export interface SourceIdentity {
  iconUrl: string
  extensionName: string
  packageName: string
}

/**
 * 扩展来源的图标与所属扩展名称。
 * 扩展宿主不可用时返回空表，调用方回退到字母/规则图标；不阻塞来源列表。
 */
export function useSourceIdentities() {
  const identities = ref<Record<string, SourceIdentity>>({})
  const loaded = ref(false)

  async function load() {
    try {
      const status = await mihonExtensionApi.status()
      const next: Record<string, SourceIdentity> = {}
      for (const extension of status.installed) {
        for (const source of extension.sources) {
          next[source.id] = {
            iconUrl: extension.iconUrl ?? '',
            extensionName: extension.name || extension.packageName,
            packageName: extension.packageName,
          }
        }
      }
      identities.value = next
    } catch {
      identities.value = {}
    } finally {
      loaded.value = true
    }
  }

  return { identities, loaded, load }
}
