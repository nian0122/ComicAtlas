/**
 * 焦点环只跟随最近一次真实输入方式显示。
 * WebKit 在触屏或鼠标操作后用脚本聚焦（原生 dialog 自动聚焦、倍速滑块等）
 * 仍会命中 :focus-visible，误显示键盘焦点框；这里只记录输入方式，
 * 由 app/styles/index.css 统一收起非键盘焦点环，所有控件共同遵循。
 */
const MODIFIER_KEYS = new Set(['Shift', 'Control', 'Alt', 'Meta', 'CapsLock'])

export function installFocusModality(target: Document = document): () => void {
  const root = target.documentElement
  function onPointerDown() {
    root.dataset.focusModality = 'pointer'
  }
  function onKeyDown(event: KeyboardEvent) {
    if (MODIFIER_KEYS.has(event.key)) return
    root.dataset.focusModality = 'keyboard'
  }
  target.addEventListener('pointerdown', onPointerDown, true)
  target.addEventListener('keydown', onKeyDown, true)
  return () => {
    target.removeEventListener('pointerdown', onPointerDown, true)
    target.removeEventListener('keydown', onKeyDown, true)
  }
}

export function usesKeyboardFocus(): boolean {
  return document.documentElement.dataset.focusModality === 'keyboard'
}
