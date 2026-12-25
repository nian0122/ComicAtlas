<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import type { MediaItemInfo } from '@/entities/media'
import type {
  ReaderDirection,
  ReaderFit,
  ReaderMode,
  ReaderPageMeasures,
  ReaderPointer,
  ReaderPosition,
  ReaderQuality,
  ReaderStripItem,
} from '@/features/reader-navigation'
import ReaderStripStage from './ReaderStripStage.vue'
import ReaderPagedStage from './ReaderPagedStage.vue'

const props = defineProps<{
  pages: MediaItemInfo[]
  items: ReaderStripItem[]
  position: ReaderPosition | null
  session: number
  current: number
  mode: ReaderMode
  direction: ReaderDirection
  fit: ReaderFit
  gap: boolean
  quality: ReaderQuality
  enabled: boolean
  preparingNext: boolean
  preparedImage?: { source: string; url: string }
  measures: ReaderPageMeasures
  firstTapGuard?: boolean
}>()
const emit = defineEmits<{
  position: [page: number]
  stripPosition: [position: ReaderPosition]
  nearEnd: []
  toggle: []
  open: []
  prepareNext: []
  chapterEnd: [value: boolean]
}>()
const strip = ref<InstanceType<typeof ReaderStripStage>>()
const paged = ref<InstanceType<typeof ReaderPagedStage>>()
const width = ref(typeof window === 'undefined' ? 0 : window.innerWidth)

function measure() {
  width.value = window.innerWidth
}
function jump(page: number, insetTop = 0) {
  if (props.mode === 'strip') {
    const chapterId = props.position?.chapterId
    if (chapterId) void strip.value?.jump({ chapterId, page }, insetTop)
  } else paged.value?.jump(page)
}
function seek(page: number, insetTop = 0) {
  if (props.mode === 'strip') {
    const chapterId = props.position?.chapterId
    if (chapterId) void strip.value?.seek({ chapterId, page }, insetTop)
  } else paged.value?.jump(page)
}
function jumpToPosition(position: ReaderPointer, insetTop = 0) {
  if (props.mode === 'strip') void strip.value?.jump(position, insetTop)
  else paged.value?.jump(position.page)
}
function next() {
  if (props.mode !== 'strip') paged.value?.next()
}
function previous() {
  if (props.mode !== 'strip') paged.value?.previous()
}
function upgradeCurrent() {
  if (props.mode === 'strip') strip.value?.upgradeCurrent()
  else paged.value?.upgradeCurrent()
}
onMounted(() => window.addEventListener('resize', measure))
onBeforeUnmount(() => window.removeEventListener('resize', measure))
defineExpose({ jump, seek, jumpToPosition, next, previous, upgradeCurrent })
</script>
<template>
  <ReaderStripStage
    v-if="mode === 'strip'"
    ref="strip"
    :items="items"
    :position="position"
    :session="session"
    :gap="gap"
    :quality="quality"
    :enabled="enabled"
    :measures="measures"
    @position="emit('stripPosition', $event)"
    @near-end="emit('nearEnd')"
    @toggle="emit('toggle')"
    @open="emit('open')"
  />
  <ReaderPagedStage
    v-else
    ref="paged"
    :pages="pages"
    :current="current"
    :mode="mode === 'double' ? 'double' : 'single'"
    :direction="direction"
    :fit="fit"
    :quality="quality"
    :width="width"
    :enabled="enabled"
    :prepared-image="preparedImage"
    :measures="measures"
    :first-tap-guard="firstTapGuard"
    @position="emit('position', $event)"
    @toggle="emit('toggle')"
    @open="emit('open')"
    @prepare-next="emit('prepareNext')"
    @chapter-end="emit('chapterEnd', $event)"
  />
</template>
