<script setup lang="ts">
import { computed } from 'vue'
import type { OnlineChapter } from '@/entities/online-source'
import { chapterDownloadLabel } from '../model/download-status'
import type { DownloadTaskState } from '../model/use-work-downloads'
import OnlineIcon from './OnlineIcon.vue'

const props = withDefaults(
  defineProps<{
    chapter: OnlineChapter
    position: number
    selected: boolean
    imported?: string | null
    pending?: boolean
    taskState?: DownloadTaskState
    read?: boolean
    bookmarked?: boolean
    idleDownloadLabel: string
  }>(),
  {
    imported: undefined,
    pending: false,
    taskState: undefined,
    read: false,
    bookmarked: false,
  },
)
const emit = defineEmits<{
  toggle: [key: string]
  browser: [chapter: OnlineChapter]
  download: [chapter: OnlineChapter]
  toggleBookmark: [chapter: OnlineChapter]
  toggleRead: [chapter: OnlineChapter]
  markPreviousRead: [chapter: OnlineChapter]
}>()

const downloadLabel = computed(() => chapterDownloadLabel(props, props.idleDownloadLabel))
const downloadDisabled = computed(() => Boolean(props.imported) || props.pending || Boolean(props.taskState))
</script>

<template>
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
    @click="emit('browser', chapter)"
  >
    <OnlineIcon name="external" :size="15" />在浏览器打开
  </button>
  <button
    type="button"
    class="atlas-menu-item"
    :disabled="downloadDisabled"
    :data-testid="`chapter-action-download-${chapter.key}`"
    @click="emit('download', chapter)"
  >
    <OnlineIcon name="download" :size="15" />{{ downloadLabel }}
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
