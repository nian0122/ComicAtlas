import { onBeforeUnmount, onMounted, readonly, ref, type Ref } from 'vue'

const COMPACT_QUERY = '(max-width: 899px)'

/**
 * 阅读端以 900px 作为手机单列断点；需要随视口切换结构或控件的组件共用同一来源。
 * 挂载前返回 false，挂载后立即与 matchMedia 同步，卸载时移除监听。
 */
export function useCompactViewport(query = COMPACT_QUERY): Readonly<Ref<boolean>> {
  const compact = ref(false)
  let media: MediaQueryList | undefined

  function sync(event?: MediaQueryListEvent) {
    compact.value = event?.matches ?? media?.matches ?? false
  }

  onMounted(() => {
    media = window.matchMedia(query)
    sync()
    media.addEventListener('change', sync)
  })
  onBeforeUnmount(() => media?.removeEventListener('change', sync))

  return readonly(compact)
}
