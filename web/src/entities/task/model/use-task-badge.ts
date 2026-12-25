import { onBeforeUnmount, onMounted, ref, type Ref } from 'vue'
import { taskApi } from '../api'
import { createActivePolling } from '@/shared/lib/active-polling'
import type { TaskType } from './types'

export function useTaskBadge(type: TaskType): Ref<number> {
  const active = ref(0)

  async function load() {
    if (typeof document !== 'undefined' && document.hidden) return
    try {
      const summary = await taskApi.summary({ type })
      active.value = summary.running + summary.queued + summary.cancelling
    } catch {
      // 徽标读取失败不影响页面主流程。
    }
  }

  const polling = createActivePolling(load, () => true, 2000)
  onMounted(() => {
    void load()
    polling.start()
  })
  onBeforeUnmount(() => polling.stop())
  return active
}
