<script setup lang="ts">
import { ref, watch } from 'vue'
import { ChapterCard, type ChapterCardView } from '@/shared/ui/chapter-browser'
import { ManagementIcon, ManagementImage, formatBytes } from '@/shared/ui/management'
import ManagementVideoSample from './ManagementVideoSample.vue'
import type { FileRow } from '../model/types'
const props = defineProps<{
  rows: FileRow[]
  selected: string[]
  active: string
  mode: 'list' | 'grid'
  busy: boolean
  loading: boolean
  selectionMode: boolean
  inspecting: boolean
  tileSize: number
  emptyTitle: string
  emptyMessage: string
}>()
const emit = defineEmits<{
  open: [row: FileRow]
  focus: [row: FileRow]
  details: [row: FileRow]
  select: [id: string, range: boolean]
  selectAll: []
}>()
const collection = ref<HTMLElement>()
const failedImages = ref(new Map<string, Set<string>>())
const pendingImages = ref(new Set<string>())
const imageVersions = ref<Record<string, number>>({})
watch(
  () => props.rows,
  (rows, previous) => {
    const ids = new Set(
      rows
        .filter((row) =>
          previous.some(
            (old) =>
              old.id === row.id &&
              old.cover === row.cover &&
              JSON.stringify(old.previewImages) === JSON.stringify(row.previewImages),
          ),
        )
        .map((row) => row.id),
    )
    failedImages.value = new Map([...failedImages.value].filter(([id]) => ids.has(id)))
    pendingImages.value = new Set([...pendingImages.value].filter((id) => ids.has(id)))
    imageVersions.value = Object.fromEntries(Object.entries(imageVersions.value).filter(([id]) => ids.has(id)))
  },
)
function imageFailed(id: string, image: string) {
  pendingImages.value.delete(id)
  const failures = failedImages.value.get(id) ?? new Set<string>()
  failures.add(image)
  failedImages.value.set(id, failures)
}
function imageReady(id: string, image: string) {
  const failures = failedImages.value.get(id)
  failures?.delete(image)
  if (failures?.size) return
  const row = collection.value?.querySelector<HTMLElement>(`[data-file-id="${CSS.escape(id)}"]`)
  if (document.activeElement === row?.querySelector('.mw-image-retry'))
    row?.querySelector<HTMLElement>('.mw-file-title')?.focus({ preventScroll: true })
  pendingImages.value.delete(id)
  failedImages.value.delete(id)
}
function reloadImage(id: string) {
  if (pendingImages.value.has(id)) return
  pendingImages.value.add(id)
  imageVersions.value[id] = (imageVersions.value[id] ?? 0) + 1
}
function isChapterRow(row: FileRow) {
  return row.kind === 'catalog' || row.kind === 'chapter'
}
function chapterItem(row: FileRow): ChapterCardView {
  return {
    id: row.id,
    title: row.title,
    index: row.index ?? '',
    preview: row.previewImages[0] ?? null,
    meta: [{ text: row.subtitle }],
    kind: row.kind === 'catalog' ? 'catalog' : 'chapter',
  }
}
const icons = { comic: 'book', catalog: 'folder', chapter: 'openFolder', image: 'image', video: 'video' } as const
const hqLabels: Record<string, string> = {
  available: '原件齐全',
  mixed: '原件不全',
  releasing: '释放中',
  released: '已释放',
  empty: '无原件',
}
const lqLabels: Record<string, string> = {
  ready: '副本就绪',
  partial: '副本不全',
  missing: '缺副本',
  empty: '无副本',
}
function ledgerHq(row: FileRow) {
  return row.hq ? (hqLabels[row.hq] ?? row.hq) : '—'
}
function ledgerLq(row: FileRow) {
  return row.lq ? (lqLabels[row.lq] ?? row.lq) : '—'
}
function activate(row: FileRow) {
  emit('open', row)
}
/** 网格内用方向键在封面间移动；标题与详情仍保留自己的键盘语义。 */
function onGridKeydown(event: KeyboardEvent) {
  if (props.mode !== 'grid') return
  if (!['ArrowLeft', 'ArrowRight', 'ArrowUp', 'ArrowDown', 'Home', 'End'].includes(event.key)) return
  const current = (event.target as HTMLElement | null)?.closest<HTMLElement>('.mw-tile-cover')
  if (!current) return
  const covers = [...(collection.value?.querySelectorAll<HTMLElement>('.mw-tile-cover') ?? [])].filter(
    (item) => item.offsetParent !== null,
  )
  const index = covers.indexOf(current)
  if (index < 0) return
  const next = (() => {
    if (event.key === 'Home') return 0
    if (event.key === 'End') return covers.length - 1
    if (event.key === 'ArrowLeft') return index - 1
    if (event.key === 'ArrowRight') return index + 1
    const from = current.getBoundingClientRect()
    const candidates = covers
      .map((item, i) => ({ item, i, rect: item.getBoundingClientRect() }))
      .filter((entry) => {
        if (entry.i === index) return false
        const vertical = event.key === 'ArrowUp' ? entry.rect.bottom <= from.top + 8 : entry.rect.top >= from.bottom - 8
        if (!vertical) return false
        return entry.rect.right > from.left && entry.rect.left < from.right
      })
    const ordered = candidates.sort((a, b) =>
      event.key === 'ArrowUp' ? b.rect.bottom - a.rect.bottom : a.rect.top - b.rect.top,
    )
    return ordered[0]?.i ?? -1
  })()
  if (next < 0 || next >= covers.length) return
  event.preventDefault()
  covers[next]?.focus()
}
</script>
<template>
  <div v-if="loading" class="mw-loading" role="status">
    <ManagementIcon name="loading" class="mw-spin" />正在读取资料…
  </div>
  <div v-else-if="!rows.length" class="mw-empty mw-files-empty">
    <ManagementIcon name="folder" :size="40" />
    <h2>{{ emptyTitle }}</h2>
    <p>{{ emptyMessage }}</p>
  </div>
  <div
    v-else
    ref="collection"
    class="mw-file-collection"
    :class="[mode === 'grid' ? 'mw-file-grid' : 'mw-file-list', { 'mw-selection-mode': selectionMode }]"
    :style="{ '--mw-tile-size': `${tileSize}px` }"
    @keydown="onGridKeydown"
  >
    <template v-for="row in rows" :key="row.id">
      <ChapterCard
        v-if="isChapterRow(row)"
        :item="chapterItem(row)"
        :file-id="row.id"
        :selected="selected.includes(row.id)"
        :active="active === row.id"
        :current="inspecting && active === row.id"
        :busy="busy"
        :selection-mode="selectionMode"
        :layout="mode"
        :preview-failed="failedImages.has(row.id)"
        :preview-pending="pendingImages.has(row.id)"
        :preview-version="imageVersions[row.id] ?? 0"
        @open="activate(row)"
        @focus="emit('focus', row)"
        @select="emit('select', row.id, $event)"
        @inspect="emit('details', row)"
        @preview-failed="imageFailed(row.id, 'preview')"
        @preview-ready="imageReady(row.id, 'preview')"
        @preview-retry="reloadImage(row.id)"
      />
      <article
        v-else
        :data-file-id="row.id"
        :class="{
          active: active === row.id,
          selected: selected.includes(row.id),
          current: inspecting && active === row.id,
        }"
      >
        <label class="mw-file-check"
          ><input
            type="checkbox"
            :aria-label="`选择${row.title}`"
            :checked="selected.includes(row.id)"
            :disabled="busy"
            :tabindex="selectionMode ? 0 : -1"
            @click="emit('select', row.id, $event.shiftKey)"
        /></label>
        <button
          class="mw-tile-cover"
          :class="`mw-kind-${row.kind}`"
          :aria-label="`${row.kind === 'image' || row.kind === 'video' ? '预览' : '打开'}${row.title}`"
          :aria-current="inspecting && active === row.id ? 'true' : undefined"
          @click="activate(row)"
          @focus="emit('focus', row)"
        >
          <span
            v-if="row.previewImages.length"
            class="mw-node-mosaic"
            :class="{ 'mw-single-image': row.previewImages.length === 1 }"
            ><ManagementImage
              v-for="(src, index) in row.previewImages"
              :key="`${row.id}:${index}:${imageVersions[row.id] ?? 0}`"
              :src="src"
              :alt="`${row.title}预览${index + 1}`"
              @failed="imageFailed(row.id, String(index))"
              @ready="imageReady(row.id, String(index))"
          /></span>
          <ManagementImage
            v-else-if="row.cover"
            :key="`${row.id}:${imageVersions[row.id] ?? 0}`"
            :src="row.cover"
            :alt="row.title"
            @failed="imageFailed(row.id, 'cover')"
            @ready="imageReady(row.id, 'cover')"
          />
          <ManagementVideoSample
            v-else-if="row.kind === 'video' && mode === 'grid'"
            :key="row.videoSource"
            :source="row.videoSource"
          />
          <ManagementIcon v-else-if="row.kind === 'video'" name="video" :size="24" />
          <span v-else class="mw-no-preview"
            ><ManagementIcon :name="icons[row.kind]" :size="32" /><small>暂无预览</small></span
          >
          <span v-if="row.index" class="mw-media-index">{{ row.index }}</span>
          <span v-if="inspecting && active === row.id" class="mw-file-current" aria-hidden="true">当前查看</span>
        </button>
        <div class="mw-file-caption">
          <div class="mw-file-copy">
            <button
              class="mw-file-title"
              :class="{ 'mw-video-title': row.kind === 'video' }"
              :title="row.title"
              :aria-label="row.title"
              tabindex="-1"
              @click="activate(row)"
            >
              <template v-if="row.kind === 'video'"
                ><span>{{ row.title.slice(0, -8) }}</span
                ><span>{{ row.title.slice(-8) }}</span></template
              >
              <template v-else>{{ row.title }}</template></button
            ><small>{{ row.subtitle }}</small>
            <button
              v-if="failedImages.has(row.id)"
              class="mw-button mw-image-retry"
              :aria-label="`重新加载${row.title}预览`"
              :aria-disabled="pendingImages.has(row.id)"
              @click="reloadImage(row.id)"
            >
              <ManagementIcon
                :name="pendingImages.has(row.id) ? 'loading' : 'refresh'"
                :class="{ 'mw-spin': pendingImages.has(row.id) }"
                :size="14"
              />{{ pendingImages.has(row.id) ? '正在重新加载' : '重试预览' }}
            </button>
          </div>
          <div v-if="mode === 'list' && row.kind === 'comic'" class="mw-file-ledger">
            <span class="mw-file-ledger-bytes" :title="row.bytes !== null ? formatBytes(row.bytes) : undefined">{{
              row.bytes !== null ? formatBytes(row.bytes) : '—'
            }}</span>
            <span class="mw-file-ledger-state">{{ ledgerHq(row) }}</span>
            <span class="mw-file-ledger-state">{{ ledgerLq(row) }}</span>
          </div>
          <button
            class="mw-file-details mw-file-details-overlay"
            :aria-label="`查看${row.title}详情`"
            aria-keyshortcuts="D"
            title="查看详情（D）"
            :disabled="busy"
            @click="emit('details', row)"
          >
            <ManagementIcon name="info" :size="17" />
          </button>
        </div>
      </article>
    </template>
  </div>
</template>

<style scoped>
.mw-media-index {
  position: absolute;
  left: 8px;
  bottom: 6px;
  z-index: 2;
  padding: 1px 5px;
  border-radius: 4px;
  background: #080808cc;
  color: var(--atlas-text);
  font-family: var(--atlas-mono);
  font-size: 11px;
  line-height: 1.5;
  font-variant-numeric: tabular-nums;
  pointer-events: none;
}
.mw-files-empty {
  padding-block: 40px;
}
.mw-files-empty h2 {
  color: var(--atlas-text);
}
.mw-image-retry {
  min-height: var(--atlas-control-compact);
  margin-top: 8px;
  font-size: 12px;
  max-width: 100%;
}
.mw-no-preview {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 9px;
  flex-direction: column;
  font-size: 11px;
}
.mw-video-title > span:first-child {
  overflow: hidden;
  text-overflow: ellipsis;
}
.mw-video-title > span:last-child {
  flex-shrink: 0;
}
.mw-node-mosaic {
  display: grid;
  width: 100%;
  height: 100%;
  grid-template-columns: 2fr 1fr;
  grid-template-rows: 1fr 1fr;
  gap: 3px;
}
.mw-node-mosaic > :first-child {
  grid-row: 1/3;
}
.mw-node-mosaic > :nth-child(2):last-child {
  grid-row: 1/3;
  grid-column: 2;
}
.mw-node-mosaic.mw-single-image {
  grid-template-columns: 1fr;
}
.mw-file-ledger {
  display: none;
}
.mw-file-list .mw-file-ledger {
  display: flex;
  align-items: center;
  gap: 16px;
  flex: 0 0 auto;
  color: var(--atlas-muted);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
}
.mw-file-ledger-bytes {
  min-width: 64px;
  text-align: right;
  color: var(--atlas-text);
}
.mw-file-ledger-state {
  min-width: 58px;
  white-space: nowrap;
}
</style>
