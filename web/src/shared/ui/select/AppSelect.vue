<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, useId, watch } from 'vue'
import { Check, ChevronDown } from '@lucide/vue'
import type { AppSelectOption, AppSelectValue } from './model'

/*
 * 统一单选下拉：触发器是字段，右侧“索引格”放箭头；面板用 popover 进入顶层，
 * 因此可以覆盖普通页面、滚动容器和原生 dialog，而不依赖 ::picker(select)。
 * 焦点始终留在触发器上，用 aria-activedescendant 通知读屏当前项。
 */
const props = withDefaults(
  defineProps<{
    modelValue: AppSelectValue
    options: AppSelectOption[]
    label: string
    placeholder?: string
    disabled?: boolean
    variant?: 'default' | 'inline'
    size?: 'default' | 'compact'
    id?: string
    testId?: string
    invalid?: boolean
    describedBy?: string
  }>(),
  {
    placeholder: '请选择',
    disabled: false,
    variant: 'default',
    size: 'default',
    id: undefined,
    testId: '',
    invalid: false,
    describedBy: undefined,
  },
)
const emit = defineEmits<{ 'update:modelValue': [value: AppSelectValue]; change: [value: AppSelectValue] }>()
/* 触发器与弹层是两个根节点；外部 class 必须显式落到触发器，宽度与间距才由调用方决定。 */
defineOptions({ inheritAttrs: false })

const uid = useId()
const listboxId = `app-select-${uid}`
const trigger = ref<HTMLButtonElement>()
const popup = ref<HTMLElement>()
const isOpen = ref(false)
const activeIndex = ref(-1)
const triggerWidth = ref(0)
let typeBuffer = ''
let typeTimer: ReturnType<typeof setTimeout> | undefined

const selectedIndex = computed(() => props.options.findIndex((option) => Object.is(option.value, props.modelValue)))
const selectedOption = computed(() => (selectedIndex.value >= 0 ? props.options[selectedIndex.value] : undefined))
const valueLabel = computed(() => selectedOption.value?.label ?? props.placeholder)

function optionId(index: number) {
  return `${listboxId}-option-${index}`
}
function firstEnabled() {
  return props.options.findIndex((option) => !option.disabled)
}
function lastEnabled() {
  for (let index = props.options.length - 1; index >= 0; index -= 1) {
    if (!props.options[index]?.disabled) return index
  }
  return -1
}
function move(step: number) {
  if (!props.options.length) return
  let next = activeIndex.value
  for (let attempt = 0; attempt < props.options.length; attempt += 1) {
    next = (next + step + props.options.length) % props.options.length
    if (!props.options[next]?.disabled) {
      activeIndex.value = next
      scrollActiveIntoView()
      return
    }
  }
}

function scrollActiveIntoView(block: 'start' | 'center' | 'end' | 'nearest' = 'nearest') {
  const index = activeIndex.value
  if (index < 0) return
  const option = document.getElementById(optionId(index))
  option?.scrollIntoView({ block })
}

function position() {
  const anchor = trigger.value?.getBoundingClientRect()
  const panel = popup.value
  if (!anchor || !panel) return
  const pad = 8
  const gap = 6
  const width = Math.min(Math.max(anchor.width, 184), innerWidth - pad * 2)
  const spaceBelow = innerHeight - anchor.bottom - gap - pad
  const spaceAbove = anchor.top - gap - pad
  const maxHeight = Math.max(128, Math.min(342, Math.max(spaceBelow, spaceAbove)))
  const placeAbove = spaceBelow < 148 && spaceAbove > spaceBelow
  panel.style.width = `${width}px`
  panel.style.maxHeight = `${maxHeight}px`
  const height = Math.min(panel.scrollHeight, maxHeight)
  const top = placeAbove ? anchor.top - gap - height : anchor.bottom + gap
  panel.style.top = `${Math.max(pad, Math.min(top, innerHeight - pad - height))}px`
  panel.style.left = `${Math.max(pad, Math.min(anchor.left, innerWidth - pad - width))}px`
}

function openPopup(align: 'start' | 'end' = 'start') {
  if (props.disabled || !props.options.length || isOpen.value) return
  isOpen.value = true
  triggerWidth.value = trigger.value?.offsetWidth ?? 0
  activeIndex.value = selectedIndex.value >= 0 ? selectedIndex.value : firstEnabled()
  void nextTick(() => {
    const panel = popup.value
    if (!panel) return
    if (typeof panel.showPopover === 'function' && !panel.matches(':popover-open')) panel.showPopover()
    else panel.classList.add('is-open')
    position()
    if (align === 'end') {
      const anchor = trigger.value?.getBoundingClientRect()
      if (anchor)
        panel.style.left = `${Math.max(8, Math.min(anchor.right - panel.offsetWidth, innerWidth - 8 - panel.offsetWidth))}px`
    }
    scrollActiveIntoView('center')
  })
  window.addEventListener('scroll', position, true)
  window.addEventListener('resize', position)
  document.addEventListener('pointerdown', onOutsidePointerDown, true)
}

function closePopup(restoreFocus = true) {
  if (!isOpen.value) return
  isOpen.value = false
  const panel = popup.value
  if (panel) {
    if (typeof panel.hidePopover === 'function' && panel.matches(':popover-open')) panel.hidePopover()
    panel.classList.remove('is-open')
  }
  window.removeEventListener('scroll', position, true)
  window.removeEventListener('resize', position)
  document.removeEventListener('pointerdown', onOutsidePointerDown, true)
  if (restoreFocus) trigger.value?.focus()
}

function onOutsidePointerDown(event: PointerEvent) {
  const target = event.target as Node | null
  if (!target) return
  if (trigger.value?.contains(target) || popup.value?.contains(target)) return
  closePopup(false)
}

function choose(index: number) {
  const option = props.options[index]
  if (!option || option.disabled) return
  if (!Object.is(option.value, props.modelValue)) {
    emit('update:modelValue', option.value)
    emit('change', option.value)
  }
  closePopup(true)
}

function toggle() {
  if (isOpen.value) closePopup(true)
  else openPopup()
}

function onKeydown(event: KeyboardEvent) {
  if (props.disabled) return
  const { key } = event
  if (!isOpen.value) {
    if (key === 'ArrowDown' || key === 'ArrowUp' || key === 'Enter' || key === ' ') {
      event.preventDefault()
      openPopup()
      if (key === 'ArrowUp') {
        activeIndex.value = lastEnabled()
        void nextTick(() => scrollActiveIntoView('center'))
      }
      return
    }
    if (key === 'Home' || key === 'End') {
      event.preventDefault()
      openPopup()
      activeIndex.value = key === 'Home' ? firstEnabled() : lastEnabled()
      return
    }
    return
  }
  switch (key) {
    case 'ArrowDown':
      event.preventDefault()
      move(1)
      break
    case 'ArrowUp':
      event.preventDefault()
      move(-1)
      break
    case 'Home':
      event.preventDefault()
      activeIndex.value = firstEnabled()
      scrollActiveIntoView()
      break
    case 'End':
      event.preventDefault()
      activeIndex.value = lastEnabled()
      scrollActiveIntoView()
      break
    case 'Enter':
    case ' ':
      event.preventDefault()
      choose(activeIndex.value)
      break
    case 'Escape':
      event.preventDefault()
      event.stopPropagation()
      closePopup(true)
      break
    case 'Tab':
      closePopup(false)
      break
    default:
      if (key.length === 1 && !event.ctrlKey && !event.metaKey && !event.altKey) {
        typeBuffer += key.toLowerCase()
        clearTimeout(typeTimer)
        typeTimer = setTimeout(() => (typeBuffer = ''), 500)
        const match = props.options.findIndex(
          (option) => !option.disabled && option.label.toLowerCase().startsWith(typeBuffer),
        )
        if (match >= 0) {
          activeIndex.value = match
          scrollActiveIntoView()
        }
      }
  }
}

function onDialogClose() {
  closePopup(false)
}

watch(
  () => props.modelValue,
  () => {
    if (isOpen.value && selectedIndex.value >= 0) activeIndex.value = selectedIndex.value
  },
)
watch(
  () => props.disabled,
  (disabled) => {
    if (disabled) closePopup(false)
  },
)

onMounted(() => trigger.value?.closest('dialog')?.addEventListener('close', onDialogClose))
onBeforeUnmount(() => {
  clearTimeout(typeTimer)
  trigger.value?.closest('dialog')?.removeEventListener('close', onDialogClose)
  closePopup(false)
})
</script>

<template>
  <button
    v-bind="$attrs"
    :id="id"
    ref="trigger"
    type="button"
    class="app-select-trigger"
    :class="[`app-select--${variant}`, { 'is-small': size === 'compact', 'is-open': isOpen }]"
    role="combobox"
    aria-haspopup="listbox"
    :aria-expanded="isOpen"
    :aria-controls="listboxId"
    :aria-label="label"
    :aria-activedescendant="isOpen && activeIndex >= 0 ? optionId(activeIndex) : undefined"
    :aria-invalid="invalid || undefined"
    :aria-describedby="describedBy"
    :disabled="disabled"
    :data-testid="testId || undefined"
    :data-value="modelValue === null ? '' : String(modelValue)"
    data-menu-keep-open
    @click="toggle"
    @keydown="onKeydown"
  >
    <span class="app-select-value" :class="{ 'is-placeholder': selectedIndex < 0 }">{{ valueLabel }}</span>
    <span class="app-select-cell" aria-hidden="true"><ChevronDown :size="15" /></span>
  </button>
  <div
    :id="listboxId"
    ref="popup"
    popover="manual"
    class="app-select-popup"
    role="listbox"
    :aria-label="label"
    :style="{ '--app-select-trigger-width': `${triggerWidth}px` }"
    data-menu-keep-open
    @click.prevent
  >
    <div
      v-for="(option, index) in options"
      :id="optionId(index)"
      :key="`${typeof option.value}-${String(option.value)}`"
      class="app-select-option"
      :class="{ 'is-active': index === activeIndex, 'is-selected': index === selectedIndex }"
      role="option"
      :aria-selected="index === selectedIndex"
      :aria-disabled="option.disabled || undefined"
      :data-value="option.value === null ? '' : String(option.value)"
      @click="choose(index)"
      @mousemove="!option.disabled && (activeIndex = index)"
    >
      <span class="app-select-option-label">{{ option.label }}</span>
      <Check v-if="index === selectedIndex" class="app-select-check" :size="15" aria-hidden="true" />
    </div>
  </div>
</template>
