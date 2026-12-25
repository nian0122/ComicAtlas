import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { readOnlineMedium, withOnlineMedium, type OnlineMedium } from './query'

/** 在线页漫画/动漫切换：medium 写入 URL query，刷新、前进后退与深链共用同一份状态。 */
export function useOnlineMedium() {
  const route = useRoute()
  const router = useRouter()
  const medium = computed<OnlineMedium>(() => readOnlineMedium(route.query))

  async function setMedium(next: OnlineMedium) {
    if (next === medium.value) return
    const query = withOnlineMedium(route.query, next)
    await router.push({ path: route.path, query, hash: route.hash })
  }

  return { medium, setMedium }
}
