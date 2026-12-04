<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import type { MediaItemInfo } from '@/entities/media'
import type {
  ReaderDirection,
  ReaderFit,
  ReaderMode,
  ReaderPageMeasures,
  ReaderQuality,
} from '@/features/reader-navigation'
import ReaderStripStage from './ReaderStripStage.vue'
import ReaderPagedStage from './ReaderPagedStage.vue'

const props = defineProps<{
  pages: MediaItemInfo[]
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
function jump(page: number) {
  if (props.mode === 'strip') void strip.value?.jump(page)
  else paged.value?.jump(page)
}
function seek(page: number, insetTop = 0) {
  if (props.mode === 'strip') strip.value?.seek(page, insetTop)
  else paged.value?.jump(page)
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
defineExpose({ jump, seek, next, previous, upgradeCurrent })
</script>
<template>
  <ReaderStripStage
    v-if="mode === 'strip'"
    ref="strip"
    :pages="pages"
    :current="current"
    :gap="gap"
    :quality="quality"
    :enabled="enabled"
    :preparing-next="preparingNext"
    :prepared-image="preparedImage"
    :measures="measures"
    @position="emit('position', $event)"
    @toggle="emit('toggle')"
    @open="emit('open')"
    @prepare-next="emit('prepareNext')"
    @chapter-end="emit('chapterEnd', $event)"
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
