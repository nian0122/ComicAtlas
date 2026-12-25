<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import { ManagementIcon } from '@/shared/ui/management'
const props = withDefaults(
  defineProps<{
    section: string
    title: string
    meta?: string
    activeTasks: number
    inspector: boolean
    outline: boolean
    busy: boolean
    works?: boolean
    /** 应用栏进入作品/书源后，区域名称随当前对象变化。 */
    worksLabel?: string
    refreshing?: boolean
    refreshable?: boolean
  }>(),
  { meta: '', works: false, worksLabel: '当前漫画', refreshing: false, refreshable: true },
)
const emit = defineEmits<{ section: [value: string]; refresh: []; 'inspector-close': [] }>()
const collapsed = ref(localStorage.getItem('comicatlas.management.sidebar') === 'closed')
watch(collapsed, (value) => localStorage.setItem('comicatlas.management.sidebar', value ? 'closed' : 'open'))

/** 检查器在窄屏是覆盖抽屉；用模态语义、遮罩、焦点圈和滚动锁兜住它。 */
const inspectorPanel = ref<HTMLElement>()
const inspectorNarrow = ref(false)
let inspectorReturn: HTMLElement | null = null
let inspectorMedia: MediaQueryList | undefined
function syncInspectorNarrow(event?: MediaQueryListEvent) {
  inspectorNarrow.value = event?.matches ?? inspectorMedia?.matches ?? false
}
function onInspectorKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape') {
    // 检查器里打开的嵌套对话框自己处理 Esc，不在这里连带关闭抽屉。
    if ((event.target as Element | null)?.closest?.('dialog')) return
    event.preventDefault()
    emit('inspector-close')
    return
  }
  if (!inspectorNarrow.value) return
  if (event.key !== 'Tab') return
  const panel = inspectorPanel.value
  if (!panel) return
  const items = [
    ...panel.querySelectorAll<HTMLElement>(
      'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), summary, [tabindex]:not([tabindex="-1"])',
    ),
  ].filter(
    (element) =>
      element.getClientRects().length > 0 && (element.tagName === 'SUMMARY' || !element.closest('details:not([open])')),
  )
  if (!items.length) return
  const first = items[0]!
  const last = items[items.length - 1]!
  if (event.shiftKey && document.activeElement === first) {
    event.preventDefault()
    last.focus()
  } else if (!event.shiftKey && document.activeElement === last) {
    event.preventDefault()
    first.focus()
  }
}
watch(
  () => props.inspector,
  async (open) => {
    if (open) {
      inspectorReturn = document.activeElement instanceof HTMLElement ? document.activeElement : null
      if (inspectorNarrow.value) {
        await nextTick()
        // 页面可以自己把焦点放到标题或首个控件；只在这类显式落点缺席时才聚焦面板兜底。
        if (inspectorPanel.value?.contains(document.activeElement)) return
        inspectorPanel.value?.focus({ preventScroll: true })
      }
    } else if (inspectorReturn) {
      const target = inspectorReturn
      inspectorReturn = null
      // 窄屏打开时工作区被标记 inert；必须等 DOM 撤销后再回焦，否则 focus() 会静默失败。
      await nextTick()
      if (target.isConnected) target.focus({ preventScroll: true })
    }
  },
)
watch(
  () => props.inspector && inspectorNarrow.value,
  (locked) => document.body.classList.toggle('mw-inspector-locked', locked),
)
/** 详情面板是浮层：Esc 在页面任意焦点位置都应先关闭它，而不只限于焦点在面板内。 */
function onDocumentKeydown(event: KeyboardEvent) {
  if (event.key !== 'Escape' || !props.inspector || event.defaultPrevented) return
  // 原生对话框自己处理 Esc；即使对话框刚关闭，焦点事件仍来自对话框内部，不能再连带关面板。
  if (document.querySelector('dialog[open]')) return
  if ((event.target as Element | null)?.closest?.('dialog')) return
  emit('inspector-close')
}
onMounted(() => {
  inspectorMedia = window.matchMedia('(max-width: 900px)')
  syncInspectorNarrow()
  inspectorMedia.addEventListener('change', syncInspectorNarrow)
  document.addEventListener('keydown', onDocumentKeydown)
})
onBeforeUnmount(() => {
  inspectorMedia?.removeEventListener('change', syncInspectorNarrow)
  document.removeEventListener('keydown', onDocumentKeydown)
  document.body.classList.remove('mw-inspector-locked')
})
const navigation = [
  [
    { id: 'library', title: '漫画管理', icon: 'library' },
    { id: 'favorites', title: '收藏', icon: 'bookmark' },
    { id: 'online', title: '在线', icon: 'globe' },
    { id: 'anime', title: '动漫管理', icon: 'video' },
    { id: 'sources', title: '书源管理', icon: 'upload' },
  ],
  [
    { id: 'tasks', title: '任务中心', icon: 'task' },
    { id: 'storage', title: '存储统计', icon: 'storage' },
    { id: 'timers', title: '定时器', icon: 'clock' },
    { id: 'trash', title: '回收站', icon: 'trash' },
  ],
  [{ id: 'system', title: '设置', icon: 'settings' }],
] as const
</script>
<template>
  <div
    class="mw-scope mw-app"
    :class="{
      'mw-with-inspector': inspector,
      'mw-sidebar-collapsed': collapsed,
      'mw-app-has-works': works,
    }"
  >
    <a class="mw-skip-link" href="#mw-main">跳到主要内容</a>
    <aside class="mw-sidebar" :inert="inspector && inspectorNarrow">
      <div class="mw-sidebar-head">
        <RouterLink to="/manage" class="mw-brand" aria-label="ComicAtlas 漫画管理"
          ><span class="mw-brand-name">ComicAtlas<small>漫画管理</small></span
          ><span class="mw-brand-compact" aria-hidden="true">CA</span></RouterLink
        >
        <button
          class="mw-icon-button mw-sidebar-toggle"
          :aria-label="collapsed ? '展开位置导航' : '收起位置导航'"
          :aria-expanded="!collapsed"
          @click="collapsed = !collapsed"
        >
          <ManagementIcon :name="collapsed ? 'right' : 'back'" />
        </button>
      </div>
      <nav class="mw-navigation" aria-label="管理主导航">
        <template v-for="(group, groupIndex) in navigation" :key="groupIndex">
          <div v-if="groupIndex" class="mw-nav-divider" aria-hidden="true"></div>
          <button
            v-for="item in group"
            :key="item.id"
            :aria-label="item.title"
            :aria-describedby="item.id === 'tasks' && activeTasks ? 'mw-nav-task-count' : undefined"
            :title="item.title"
            :disabled="busy"
            :class="{ active: section === item.id }"
            :aria-current="section === item.id ? 'page' : undefined"
            @click="$emit('section', item.id)"
          >
            <ManagementIcon :name="item.icon" /><span>{{ item.title }}</span
            ><span v-if="item.id === 'tasks' && activeTasks" class="mw-nav-count">{{ activeTasks }}</span
            ><span v-if="item.id === 'tasks' && activeTasks" id="mw-nav-task-count" class="mw-visually-hidden"
              >{{ activeTasks }} 个活动任务</span
            >
          </button>
        </template>
      </nav>
      <template v-if="outline">
        <div class="mw-tree-head"><span>当前作品目录</span><ManagementIcon name="folder" :size="14" /></div>
        <div class="mw-outline"><slot name="tree" /></div>
      </template>
      <div class="mw-sidebar-bottom">
        <RouterLink class="mw-reader-link" to="/library" aria-label="进入阅读端"
          ><ManagementIcon name="book" :size="16" /><span>进入阅读端</span><ManagementIcon name="external" :size="14"
        /></RouterLink>
      </div>
    </aside>
    <section class="mw-workspace" :inert="inspector && inspectorNarrow">
      <header class="mw-appbar" :role="works ? 'region' : undefined" :aria-label="works ? worksLabel : undefined">
        <button
          v-if="collapsed"
          class="mw-icon-button mw-appbar-expand"
          aria-label="展开位置导航"
          @click="collapsed = false"
        >
          <ManagementIcon name="menu" />
        </button>
        <slot name="heading">
          <div class="mw-appbar-copy">
            <div class="mw-title-line">
              <h1 :title="title">{{ title }}</h1>
              <span v-if="meta" class="mw-muted" aria-live="polite">{{ meta }}</span>
            </div>
          </div>
        </slot>
        <div class="mw-appbar-actions">
          <slot name="actions" />
          <button
            v-if="refreshable"
            class="mw-icon-button mw-appbar-refresh"
            type="button"
            aria-label="刷新当前页面"
            title="刷新当前页面"
            :disabled="busy || refreshing"
            @click="emit('refresh')"
          >
            <ManagementIcon name="refresh" :class="{ 'mw-spin': refreshing }" />
          </button>
        </div>
      </header>
      <main id="mw-main" class="mw-workspace-main" tabindex="-1"><slot /></main>
    </section>
    <div
      v-if="inspector && inspectorNarrow"
      class="mw-inspector-backdrop"
      aria-hidden="true"
      @click="emit('inspector-close')"
    ></div>
    <aside
      v-if="inspector"
      id="mw-inspector"
      ref="inspectorPanel"
      class="mw-inspector"
      tabindex="-1"
      :role="inspectorNarrow ? 'dialog' : undefined"
      :aria-modal="inspectorNarrow ? 'true' : undefined"
      aria-label="详细信息"
      @keydown="onInspectorKeydown"
    >
      <slot name="inspector" />
    </aside>
    <slot name="overlay" />
  </div>
</template>

<style src="./management.css"></style>
<style src="../../../shared/ui/management/management-grid.css"></style>
<style src="../../../shared/ui/management/management-ledger.css"></style>
