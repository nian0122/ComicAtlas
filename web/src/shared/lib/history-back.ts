import { useRouter } from 'vue-router'

export function isScopedBack(back: unknown, prefixes: string | string[]): boolean {
  if (typeof back !== 'string') return false
  const list = Array.isArray(prefixes) ? prefixes : [prefixes]
  return list.some((prefix) => back.startsWith(prefix))
}

/**
 * 工作区内的返回：上一页仍属于同一条入口时沿浏览器历史回退，保留进入前的查询状态；
 * 直接深链或新标签打开时没有可退历史，交给调用方重建目标。
 */
export function useScopedBack(prefix: string | string[]) {
  const router = useRouter()
  return (fallback: () => void) => {
    if (isScopedBack(window.history.state?.back, prefix)) {
      router.back()
      return
    }
    fallback()
  }
}
