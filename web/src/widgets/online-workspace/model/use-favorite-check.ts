import { ref } from 'vue'
import { getApiErrorMessage } from '@/shared/api/http'
import { scheduleApi } from '@/entities/schedule'

const SCHEDULE_ID = 'online-favorites-update'

export function useFavoriteCheck(onFinished: () => void) {
  const checking = ref(false)
  const notice = ref('')

  async function check() {
    if (checking.value) return
    checking.value = true
    notice.value = ''
    try {
      const run = await scheduleApi.run(SCHEDULE_ID)
      const deadline = Date.now() + 60_000
      while (Date.now() < deadline) {
        await new Promise((resolve) => setTimeout(resolve, 2000))
        const schedule = await scheduleApi.get(SCHEDULE_ID)
        const finished =
          schedule.runs.find((item) => item.id === run.id) ??
          (schedule.lastRun?.id === run.id ? schedule.lastRun : null)
        if (finished?.finishedAt) {
          notice.value = finished.error ? `检查失败：${finished.error}` : '检查完成，已刷新收藏'
          onFinished()
          return
        }
      }
      notice.value = '检查仍在进行，可稍后刷新或到定时器页查看'
    } catch (cause) {
      notice.value = getApiErrorMessage(cause, '检查失败')
    } finally {
      checking.value = false
    }
  }

  return { checking, notice, check }
}
