<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import type { OnlineChapter } from '@/entities/online-source'
import { ChapterCard, chapterIndex, type ChapterCardMeta, type ChapterCardView } from '@/shared/ui/chapter-browser'
import { loadChapterPreview } from '../model/chapter-preview'
import { chapterDownloadLabel, chapterUploadedLabel, downloadTaskLabel } from '../model/download-status'
import type { DownloadTaskState } from '../model/use-work-downloads'
import OnlineChapterMenu from './OnlineChapterMenu.vue'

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

const uploaded = computed(() => chapterUploadedLabel(props.chapter.uploadedAt))

function requestStatus() {
  if (props.imported === undefined && !props.statusPending) emit('status', props.chapter.key)
}

const taskLabel = computed(() => downloadTaskLabel(props.taskState))

const stateLabel = computed(() => chapterDownloadLabel(props, '未下载'))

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
        <OnlineChapterMenu
          :chapter="chapter"
          :position="position"
          :selected="selected"
          :imported="imported"
          :pending="pending"
          :task-state="taskState"
          :read="read"
          :bookmarked="bookmarked"
          idle-download-label="保存到本地作品"
          @toggle="emit('toggle', $event)"
          @browser="emit('openInBrowser', $event)"
          @download="emit('download', $event)"
          @toggle-bookmark="emit('toggleBookmark', $event)"
          @toggle-read="emit('toggleRead', $event)"
          @mark-previous-read="emit('markPreviousRead', $event)"
        />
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
