import { onBeforeUnmount, onMounted, ref, type Ref } from 'vue'
import { taskApi } from '../api'
import type { TaskType } from './types'

export function useTaskBadge(type: TaskType): Ref<number> {
  const active = ref(0)
  let timer: ReturnType<typeof setInterval> | undefined

  async function load() {
    if (typeof document !== 'undefined' && document.hidden) return
    try {
      const summary = await taskApi.summary({ type })
      active.value = summary.running + summary.queued + summary.cancelling
    } catch {
      // 徽标读取失败不影响页面主流程。
    }
  }

  onMounted(() => {
    void load()
    timer = setInterval(() => {
      void load()
    }, 4000)
  })
  onBeforeUnmount(() => {
    if (timer !== undefined) clearInterval(timer)
  })
  return active
}
