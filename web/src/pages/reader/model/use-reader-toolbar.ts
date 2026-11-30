import { nextTick, ref, watch, type Ref } from 'vue'

/** 阅读工具栏与抽屉：显隐、自动收起、滚动/手势收起与抽屉互斥。 */
export function useReaderToolbar(readerRoot: Ref<HTMLElement | undefined>) {
  const toolbar = ref(false),
    sheet = ref<'catalog' | 'settings' | 'mark' | 'jump' | ''>('')
  let hideTimer: ReturnType<typeof setTimeout> | undefined
  /** 抽屉关闭时浏览器会把焦点还给触发按钮；这不算用户主动操作，不能永久暂停自动隐藏。 */
  let sheetClosedAt = 0
  const FOCUS_RESTORE_WINDOW = 600
  const HIDE_AFTER_SHEET_WINDOW = 10_000

  function hide() {
    if (!toolbar.value) return
    const active = document.activeElement
    if (sheet.value) return
    const inChrome = !!active?.closest('.reader-chrome')
    const restoredFocus = inChrome && sheetClosedAt > 0 && Date.now() - sheetClosedAt < HIDE_AFTER_SHEET_WINDOW
    if (inChrome && !restoredFocus) return
    collapse()
  }
  function collapse() {
    toolbar.value = false
    sheetClosedAt = 0
    void nextTick(() => readerRoot.value?.focus({ preventScroll: true }))
  }
  function showToolbar() {
    if (toolbar.value) {
      collapse()
      return
    }
    toolbar.value = true
    scheduleHide()
  }
  function scheduleHide() {
    clearTimeout(hideTimer)
    hideTimer = setTimeout(hide, 4500)
  }
  function revealToolbar() {
    if (sheet.value) return
    toolbar.value = true
    scheduleHide()
  }
  function pauseHide() {
    // 抽屉关闭后紧跟的 focusin 是焦点归还，不取消已排定的隐藏；用户随后主动聚焦才暂停。
    if (sheetClosedAt && Date.now() - sheetClosedAt < FOCUS_RESTORE_WINDOW) return
    clearTimeout(hideTimer)
    sheetClosedAt = 0
  }
  function resumeHide() {
    if (toolbar.value && !sheet.value) scheduleHide()
  }
  function hideByScroll() {
    if (!toolbar.value || sheet.value) return
    collapse()
  }
  function open(kind: 'catalog' | 'settings' | 'mark' | 'jump') {
    sheet.value = kind
    clearTimeout(hideTimer)
    sheetClosedAt = 0
  }
  watch(sheet, (value) => {
    if (value) {
      clearTimeout(hideTimer)
      sheetClosedAt = 0
      return
    }
    if (toolbar.value) {
      sheetClosedAt = Date.now()
      scheduleHide()
    }
  })
  function dispose() {
    clearTimeout(hideTimer)
  }

  return {
    toolbar,
    sheet,
    collapse,
    showToolbar,
    revealToolbar,
    pauseHide,
    resumeHide,
    hideByScroll,
    open,
    dispose,
  }
}
