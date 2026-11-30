import type { ObjectDirective } from 'vue'

const selected = '[aria-selected="true"], [aria-pressed="true"], [aria-current="page"]'
const cleanups = new WeakMap<HTMLElement, () => void>()
const DRAG_THRESHOLD = 4

function mount(element: HTMLElement) {
  let frame = 0
  let pending: HTMLElement | null = null
  let pointerId: number | null = null
  let pointerStartX = 0
  let pointerStartLeft = 0
  let dragging = false
  let suppressClick = false
  function reveal(target: HTMLElement | null) {
    if (!target || !element.contains(target) || element.scrollWidth <= element.clientWidth) return
    const viewport = element.getBoundingClientRect()
    const item = target.getBoundingClientRect()
    if (item.left < viewport.left) element.scrollLeft += item.left - viewport.left
    else if (item.right > viewport.right) element.scrollLeft += item.right - viewport.right
  }
  function schedule(target: HTMLElement | null = null) {
    pending = target ?? pending
    cancelAnimationFrame(frame)
    frame = requestAnimationFrame(() => {
      const focused = document.activeElement
      reveal(
        pending ??
          (focused instanceof HTMLElement && element.contains(focused)
            ? focused
            : element.querySelector<HTMLElement>(selected)),
      )
      pending = null
    })
  }
  function onWheel(event: WheelEvent) {
    // 横向触控板、Shift 横滚与 Ctrl 缩放继续由浏览器处理。
    if (event.ctrlKey || event.shiftKey || event.deltaX || !event.deltaY) return
    const limit = element.scrollWidth - element.clientWidth
    if (limit <= 0) return
    const unit = event.deltaMode === 1 ? 16 : event.deltaMode === 2 ? element.clientWidth : 1
    const next = Math.max(0, Math.min(limit, element.scrollLeft + event.deltaY * unit))
    if (Math.abs(next - element.scrollLeft) < 0.5) return
    event.preventDefault()
    element.scrollLeft = next
  }
  function onFocus(event: FocusEvent) {
    if (event.target instanceof HTMLElement) reveal(event.target)
  }
  /*
   * 鼠标按住拖动横移；触摸继续交给原生滚动。
   * 不在 pointerdown 立即捕获指针，否则普通点击会被改派到容器、链接失效；
   * 超过阈值后才捕获，并在随后的 click 捕获阶段拦掉这次拖动。
   */
  function onPointerDown(event: PointerEvent) {
    if (event.pointerType === 'touch' || event.button !== 0) return
    if (element.scrollWidth <= element.clientWidth) return
    pointerId = event.pointerId
    pointerStartX = event.clientX
    pointerStartLeft = element.scrollLeft
    dragging = false
  }
  function onPointerMove(event: PointerEvent) {
    if (pointerId === null || event.pointerId !== pointerId) return
    const distance = event.clientX - pointerStartX
    if (!dragging) {
      if (Math.abs(distance) < DRAG_THRESHOLD) return
      dragging = true
      suppressClick = true
      element.setPointerCapture(event.pointerId)
      element.classList.add('is-horizontal-dragging')
    }
    event.preventDefault()
    element.scrollLeft = pointerStartLeft - distance
  }
  function onPointerEnd(event: PointerEvent) {
    if (pointerId === null || event.pointerId !== pointerId) return
    if (element.hasPointerCapture(event.pointerId)) element.releasePointerCapture(event.pointerId)
    pointerId = null
    dragging = false
    element.classList.remove('is-horizontal-dragging')
    // click 紧随 pointerup 派发；先让当次 click 被拦掉，再恢复下一次点击。
    if (suppressClick) setTimeout(() => (suppressClick = false), 0)
  }
  function onClick(event: MouseEvent) {
    if (!suppressClick) return
    suppressClick = false
    event.preventDefault()
    event.stopPropagation()
  }
  function onDragStart(event: DragEvent) {
    // 横向书架里按住拖动用于滚屏，不触发图片/链接的原生拖拽。
    event.preventDefault()
  }
  const mutations = new MutationObserver((records) => {
    const changed = records
      .map((record) => record.target)
      .reverse()
      .find((target) => target instanceof HTMLElement && target.matches(selected))
    if (changed instanceof HTMLElement) schedule(changed)
    else if (records.some((record) => record.type === 'childList')) schedule()
  })
  mutations.observe(element, {
    subtree: true,
    childList: true,
    attributes: true,
    attributeFilter: ['aria-selected', 'aria-pressed', 'aria-current'],
  })
  const size = new ResizeObserver(() => schedule())
  size.observe(element)
  element.addEventListener('wheel', onWheel, { passive: false })
  element.addEventListener('focusin', onFocus)
  element.addEventListener('pointerdown', onPointerDown)
  element.addEventListener('pointermove', onPointerMove)
  element.addEventListener('pointerup', onPointerEnd)
  element.addEventListener('pointercancel', onPointerEnd)
  element.addEventListener('click', onClick, true)
  element.addEventListener('dragstart', onDragStart)
  schedule()
  cleanups.set(element, () => {
    cancelAnimationFrame(frame)
    mutations.disconnect()
    size.disconnect()
    element.removeEventListener('wheel', onWheel)
    element.removeEventListener('focusin', onFocus)
    element.removeEventListener('pointerdown', onPointerDown)
    element.removeEventListener('pointermove', onPointerMove)
    element.removeEventListener('pointerup', onPointerEnd)
    element.removeEventListener('pointercancel', onPointerEnd)
    element.removeEventListener('click', onClick, true)
    element.removeEventListener('dragstart', onDragStart)
  })
}

/** 横向列表共用滚轮、焦点与选中项定位，不改变页面的纵向位置。 */
export const vHorizontalScroll: ObjectDirective<HTMLElement, boolean | undefined> = {
  mounted(element, { value }) {
    if (value !== false) mount(element)
  },
  updated(element, { value, oldValue }) {
    if ((value !== false) === (oldValue !== false)) return
    cleanups.get(element)?.()
    cleanups.delete(element)
    if (value !== false) mount(element)
  },
  beforeUnmount(element) {
    cleanups.get(element)?.()
    cleanups.delete(element)
  },
}
