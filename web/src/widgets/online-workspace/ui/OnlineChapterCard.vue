<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import type { OnlineChapter } from '@/entities/online-source'
import { formatDate } from '@/shared/ui/management'
import { ChapterCard, chapterIndex, type ChapterCardMeta, type ChapterCardView } from '@/shared/ui/chapter-browser'
import { loadChapterPreview } from '../model/chapter-preview'
import type { DownloadTaskState } from '../model/use-work-downloads'
import OnlineIcon from './OnlineIcon.vue'

const props = withDefaults(
  defineProps<{
    sourceId: string
    workKey: string
    chapter: OnlineChapter
    selected: boolean
    imported: string | null | undefined
    position: number
    pending?: boolean
    taskState?: DownloadTaskState
    statusPending?: boolean
    read?: boolean
    bookmarked?: boolean
    layout?: 'grid' | 'list'
    /** 右侧检查器正在查看这一章；只弱高亮卡片，不改变选择。 */
    inspected?: boolean
  }>(),
  {
    pending: false,
    taskState: undefined,
    statusPending: false,
    read: false,
    bookmarked: false,
    layout: 'grid',
    inspected: false,
  },
)
const emit = defineEmits<{
  toggle: [key: string]
  inspect: [chapter: OnlineChapter]
  open: [chapter: OnlineChapter]
  status: [key: string]
  toggleRead: [chapter: OnlineChapter]
  toggleBookmark: [chapter: OnlineChapter]
  markPreviousRead: [chapter: OnlineChapter]
  download: [chapter: OnlineChapter]
  openInBrowser: [chapter: OnlineChapter]
}>()

const uploaded = computed(() => {
  const value = props.chapter.uploadedAt
  if (!value) return ''
  return Number.isNaN(new Date(value).getTime()) ? '' : formatDate(value)
})

function requestStatus() {
  if (props.imported === undefined && !props.statusPending) emit('status', props.chapter.key)
}

const taskLabel = computed(() => {
  const state = props.taskState
  if (!state) return ''
  switch (state.status) {
    case 'queued':
      return '排队中'
    case 'running':
      return state.totalCount ? `下载中 ${state.completedCount}/${state.totalCount}` : '下载中'
    case 'cancelling':
      return '暂停中'
    case 'cancelled':
      return '已暂停'
    case 'failed':
      return '下载失败'
    default:
      return ''
  }
})

function downloadLabel() {
  if (props.imported) return '已下载'
  if (taskLabel.value) return taskLabel.value
  if (props.pending) return '已提交'
  return '保存到本地作品'
}

const stateLabel = computed(() => {
  if (props.imported) return '已下载'
  if (taskLabel.value) return taskLabel.value
  if (props.pending) return '已提交'
  return '未下载'
})

const stateTone = computed<'success' | 'warning' | 'faint'>(() => {
  if (props.imported) return 'success'
  if (taskLabel.value || props.pending) return 'warning'
  return 'faint'
})

const meta = computed<ChapterCardMeta[]>(() => {
  const tokens: ChapterCardMeta[] = [
    { text: stateLabel.value, tone: stateTone.value, testId: `chapter-state-${props.chapter.key}` },
  ]
  if (props.read) tokens.push({ text: '已读', tone: 'faint' })
  if (props.bookmarked) tokens.push({ text: '书签', testId: `chapter-bookmark-${props.chapter.key}` })
  if (uploaded.value) tokens.push({ text: uploaded.value, tone: 'faint' })
  return tokens
})

const previews = ref<string[]>([])
const previewLoading = ref(false)

const card = computed<ChapterCardView>(() => ({
  id: props.chapter.key,
  title: props.chapter.title || '未命名章节',
  index: chapterIndex(props.position),
  preview: previews.value[0] ?? null,
  meta: meta.value,
  kind: 'chapter',
}))

let observer: IntersectionObserver | undefined
let controller: AbortController | undefined
let previewRequested = false
let disposed = false

/** 预览只在卡片接近视口时取一次；离开后不把书源瞬时失败固化为空。 */
function loadPreview() {
  if (previewRequested || !props.sourceId || !props.workKey) return
  previewRequested = true
  previewLoading.value = true
  controller = new AbortController()
  void loadChapterPreview(props.sourceId, props.workKey, props.chapter.key, controller.signal)
    .then((urls) => {
      if (disposed || controller?.signal.aborted) return
      previews.value = urls
    })
    .catch(() => {
      if (disposed || controller?.signal.aborted) return
      previews.value = []
    })
    .finally(() => {
      if (!disposed && !controller?.signal.aborted) previewLoading.value = false
    })
}

const root = ref<HTMLElement>()
function observe() {
  if (!root.value || typeof IntersectionObserver === 'undefined') {
    loadPreview()
    return
  }
  observer = new IntersectionObserver(
    (entries) => {
      if (!entries.some((entry) => entry.isIntersecting)) return
      observer?.disconnect()
      observer = undefined
      loadPreview()
    },
    { rootMargin: '320px 0px' },
  )
  observer.observe(root.value)
}

onMounted(() => {
  observe()
  requestStatus()
})
watch(
  () => props.statusPending,
  (pending) => {
    if (!pending) requestStatus()
  },
)
onBeforeUnmount(() => {
  disposed = true
  controller?.abort()
  observer?.disconnect()
})
</script>

<template>
  <div ref="root" class="online-chapter-card-wrap">
    <ChapterCard
      class="online-chapter-card"
      :class="{ 'is-read': read }"
      :item="card"
      :selected="selected"
      :inspected="inspected"
      :disabled="Boolean(imported) || pending || Boolean(taskState)"
      :layout="layout"
      :preview-loading="previewLoading"
      :test-id="`chapter-row-${chapter.key}`"
      :inspect-test-id="`chapter-inspect-${chapter.key}`"
      :menu-test-id="`chapter-menu-${chapter.key}`"
      @open="emit('open', chapter)"
      @inspect="emit('inspect', chapter)"
      @select="emit('toggle', chapter.key)"
    >
      <template #menu>
        <button
          type="button"
          class="atlas-menu-item"
          :data-testid="`chapter-action-select-${chapter.key}`"
          @click="emit('toggle', chapter.key)"
        >
          <OnlineIcon name="check" :size="15" />{{ selected ? '取消选择' : '选择' }}
        </button>
        <button
          type="button"
          class="atlas-menu-item"
          :data-testid="`chapter-action-browser-${chapter.key}`"
          @click="emit('openInBrowser', chapter)"
        >
          <OnlineIcon name="external" :size="15" />在浏览器打开
        </button>
        <button
          type="button"
          class="atlas-menu-item"
          :disabled="Boolean(imported) || pending || Boolean(taskState)"
          :data-testid="`chapter-action-download-${chapter.key}`"
          @click="emit('download', chapter)"
        >
          <OnlineIcon name="download" :size="15" />{{ downloadLabel() }}
        </button>
        <button
          type="button"
          class="atlas-menu-item"
          :data-testid="`chapter-action-bookmark-${chapter.key}`"
          @click="emit('toggleBookmark', chapter)"
        >
          <OnlineIcon name="tag" :size="15" />{{ bookmarked ? '移除书签' : '添加书签' }}
        </button>
        <button
          type="button"
          class="atlas-menu-item"
          :data-testid="`chapter-action-read-${chapter.key}`"
          @click="emit('toggleRead', chapter)"
        >
          <OnlineIcon name="success" :size="15" />{{ read ? '取消已读' : '标记为已读' }}
        </button>
        <button
          type="button"
          class="atlas-menu-item"
          :disabled="position <= 1"
          :data-testid="`chapter-action-previous-${chapter.key}`"
          @click="emit('markPreviousRead', chapter)"
        >
          <OnlineIcon name="layers" :size="15" />之前全部标记为已读
        </button>
      </template>
    </ChapterCard>
  </div>
</template>

<style scoped>
.online-chapter-card-wrap {
  min-width: 0;
}
.online-chapter-card.is-read :deep(.chapter-title) {
  color: var(--atlas-faint);
}
/* 在线章节卡展示的是来源首张页面：用页面比例并保留完整画面，不裁成横版条带。 */
.online-chapter-card :deep(.mw-tile-cover.mw-kind-chapter) {
  aspect-ratio: 2 / 3;
}
.online-chapter-card :deep(.chapter-preview img) {
  object-fit: contain;
}
</style>
