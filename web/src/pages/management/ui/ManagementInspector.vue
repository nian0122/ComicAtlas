<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import { ManagementIcon, ManagementImage, formatBytes, formatDate } from '@/shared/ui/management'
import {
  StorageUsageSummary,
  describeMediaState,
  describeObservedState,
  operationBlockers,
  type StorageObject,
} from '@/entities/storage'
import type { ComicDetailVO } from '@/entities/comic'
import type { ChapterResponse } from '@/entities/chapter'
import type { FileRow } from '@/widgets/management-files'

const props = defineProps<{
  row: FileRow | null
  detail: ComicDetailVO | null
  selectedMedia: ChapterResponse['items'][number] | null
  storage: StorageObject | null
  storageLoading: boolean
  storageError: string
  writable: boolean
  selectedCount: number
  chapterId: string
  chapterTitle: string
}>()
const emit = defineEmits<{
  close: []
  edit: []
  rename: [kind: 'catalogs' | 'chapters', row: FileRow]
  'set-cover': []
  'replace-media': []
  'retry-storage': []
  'generate-lq': []
  'release-hq': []
  transcode: []
  'refresh-metadata': []
  analysis: [comicId: string]
  sidecar: [comicId: string]
  export: []
  'move-directory': []
  'delete-catalog': [row: FileRow]
  trash: [row: FileRow]
}>()

const inspectingComic = computed(() => props.row?.kind === 'comic')
const inspectedKindLabel = computed(() =>
  props.row ? { comic: '漫画', catalog: '目录', chapter: '章节', image: '图片', video: '视频' }[props.row.kind] : '',
)
const inspectorMeta = computed(() => {
  if (!props.row) return ''
  if (inspectingComic.value && props.detail)
    return [props.detail.author, props.detail.category?.name].filter(Boolean).join(' · ')
  if (props.row.kind === 'chapter') return props.detail?.title ?? ''
  if (props.selectedMedia) return [props.detail?.title, props.chapterTitle].filter(Boolean).join(' · ')
  if (props.row.kind === 'catalog') return props.detail?.title ?? ''
  return ''
})
const selectedNote = computed(() =>
  props.selectedCount > 1 ? `已选 ${props.selectedCount} 项 · 详情仅对应当前对象` : '',
)
const hasInspectionMaintenance = computed(() => !!props.row && ['comic', 'catalog'].includes(props.row.kind))
const canRenameInspection = computed(() => !!props.row && ['catalog', 'chapter'].includes(props.row.kind))
const canTrashInspection = computed(
  () => !!props.row && ['comic', 'chapter', 'image', 'video'].includes(props.row.kind),
)
const mediaHq = computed(() => (props.selectedMedia ? describeMediaState('hq', props.selectedMedia.hqState) : null))
const mediaLq = computed(() =>
  props.selectedMedia?.mediaType === 'image' ? describeMediaState('lq', props.selectedMedia.lq?.state ?? 'none') : null,
)
const mediaObserved = computed(() =>
  props.selectedMedia ? describeObservedState(props.selectedMedia.storageState) : null,
)
const storageHints = computed(() => {
  const storage = props.storage
  if (!storage) return []
  const hints: { name: string; text: string }[] = []
  const taskCodes = new Set([
    'LQ_TASK_ACTIVE',
    'HQ_TASK_ACTIVE',
    'MEDIA_TASK_ACTIVE',
    'EXPORT_TASK_ACTIVE',
    'METADATA_REFRESH_ACTIVE',
    'TRANSCODE_TASK_ACTIVE',
    'UPLOAD_TASK_ACTIVE',
  ])
  const add = (name: string, blockers: string[]) => {
    // 已有任务行时不再重复一条“任务正在执行”的原因；没有可读原因时不留下空提示。
    if (storage.activeTasks.length && blockers.length && blockers.every((code) => taskCodes.has(code))) return
    const text = operationBlockers(blockers)
    if (!text) return
    hints.push({ name, text })
  }
  if (!storage.operations.generateLq.canSubmit) add('生成轻量副本', storage.operations.generateLq.blockers)
  if (!storage.operations.releaseHq.canSubmit) add('释放图片原件', storage.operations.releaseHq.blockers)
  if (storage.inventory.videos > 0 && !storage.operations.transcode.canSubmit)
    add('视频转码', storage.operations.transcode.blockers)
  if (inspectingComic.value && !storage.operations.refreshMetadata.canSubmit)
    add('核对媒体', storage.operations.refreshMetadata.blockers)
  return hints
})
const storageScopeMismatch = computed(() => {
  const scope = props.storage?.inventory
  if (!scope || !props.row || (scope.scopeType !== 'comic' && scope.scopeType !== 'chapter')) return false
  if (inspectingComic.value) return scope.scopeType !== 'comic' || scope.scopeId !== props.row.id
  return scope.scopeType !== 'chapter' || scope.scopeId !== props.row.id
})
const storageScopeNote = computed(() => {
  if (storageScopeMismatch.value)
    return props.storage?.inventory.scopeType === 'comic' ? '作品汇总 · 范围不一致' : '范围未确认'
  return inspectingComic.value ? '按作品登记 · 非磁盘实测' : '按章节登记 · 非磁盘实测'
})
</script>

<template>
  <div class="mw-inspector-head">
    <span>详细信息</span
    ><button class="mw-icon-button" aria-label="关闭详情面板" @click="emit('close')">
      <ManagementIcon name="close" :size="16" />
    </button>
  </div>
  <div class="mw-inspector-body">
    <template v-if="detail && row">
      <div class="mw-preview">
        <ManagementImage
          :src="
            selectedMedia
              ? selectedMedia.previewUrl
              : (row.previewImages[0] ?? (inspectingComic ? detail.coverUrl : null))
          "
          :alt="row.title || detail.title"
        /><span>{{ inspectedKindLabel }}</span>
      </div>
      <header class="mw-inspector-intro">
        <h2>{{ row.title }}</h2>
        <p v-if="inspectorMeta" class="mw-inspector-meta">{{ inspectorMeta }}</p>
        <p v-if="selectedNote" class="mw-inspector-selection">{{ selectedNote }}</p>
      </header>
      <div class="mw-inspector-primary">
        <RouterLink
          v-if="row.kind !== 'catalog'"
          class="mw-button mw-inspector-read"
          :to="
            row.kind === 'chapter' || chapterId
              ? {
                  path: `/reader/${row.kind === 'chapter' ? row.id : chapterId}`,
                  query: selectedMedia ? { media: selectedMedia.id } : {},
                }
              : `/comic/${detail.id}`
          "
          ><ManagementIcon name="book" :size="15" />{{ inspectingComic ? '打开阅读详情' : '从这里阅读' }}</RouterLink
        >
        <div v-if="inspectingComic || canRenameInspection || selectedMedia" class="mw-inspector-secondary">
          <button v-if="inspectingComic" class="mw-button" :disabled="!writable" @click="emit('edit')">
            <ManagementIcon name="edit" :size="14" />编辑漫画资料</button
          ><button
            v-if="canRenameInspection"
            class="mw-button"
            :disabled="!writable"
            @click="emit('rename', row.kind === 'catalog' ? 'catalogs' : 'chapters', row)"
          >
            重命名 / 移动</button
          ><button
            v-if="selectedMedia?.mediaType === 'image'"
            class="mw-button"
            :disabled="!writable"
            @click="emit('set-cover')"
          >
            <ManagementIcon name="image" :size="14" />设为漫画封面</button
          ><button v-if="selectedMedia" class="mw-button" :disabled="!writable" @click="emit('replace-media')">
            替换此媒体文件
          </button>
        </div>
      </div>
      <section
        v-if="inspectingComic || row.kind === 'chapter'"
        class="mw-inspector-section mw-inspector-storage"
        aria-labelledby="mw-inspector-storage-title"
      >
        <div class="mw-inspector-section-head">
          <h3 id="mw-inspector-storage-title">存储状态</h3>
          <span class="mw-inspector-section-note" title="登记状态来自资料库，不代表磁盘文件实际存在">{{
            storageScopeNote
          }}</span>
          <button
            class="mw-icon-button"
            :aria-label="storageLoading ? '正在重新读取登记' : '重新读取登记'"
            title="重新读取登记"
            :disabled="storageLoading"
            @click="emit('retry-storage')"
          >
            <ManagementIcon name="refresh" :size="14" :class="{ 'mw-spin': storageLoading }" />
          </button>
        </div>
        <p v-if="storageScopeMismatch" class="mw-inspector-hint is-attention">
          存储明细范围与当前对象不一致，已隐藏明细与操作；请重新读取登记。
        </p>
        <StorageUsageSummary v-else-if="storage" :object="storage" :hide-covers="row.kind === 'chapter'" />
        <p v-else-if="storageLoading" class="mw-inspector-pending" role="status">
          <ManagementIcon name="loading" :size="14" class="mw-spin" />正在读取存储状态…
        </p>
        <div v-else-if="storageError" class="mw-inspector-storage-error" role="alert">
          <p>{{ storageError }}</p>
          <button class="mw-button" @click="emit('retry-storage')">重新读取</button>
        </div>
        <p v-else class="mw-inspector-pending">
          <ManagementIcon name="info" :size="14" />尚未读取存储状态<button
            class="mw-button"
            @click="emit('retry-storage')"
          >
            读取
          </button>
        </p>
        <template v-if="storage && !storageScopeMismatch">
          <div class="mw-inspector-storage-actions">
            <button
              class="mw-button"
              :disabled="!writable || !storage.operations.generateLq.canSubmit"
              @click="emit('generate-lq')"
            >
              生成轻量副本</button
            ><button
              class="mw-button is-caution"
              title="仅释放已有轻量副本的图片；缺副本的图片不参与释放"
              :disabled="!writable || !storage.operations.releaseHq.canSubmit"
              @click="emit('release-hq')"
            >
              释放图片原件</button
            ><button
              v-if="storage.inventory.videos > 0"
              class="mw-button"
              :disabled="!writable || !storage.operations.transcode.canSubmit"
              @click="emit('transcode')"
            >
              视频转码</button
            ><button
              v-if="inspectingComic"
              class="mw-button"
              title="重新登记媒体文件信息，不删除内容"
              :disabled="!writable || !storage.operations.refreshMetadata.canSubmit"
              @click="emit('refresh-metadata')"
            >
              核对媒体
            </button>
          </div>
          <p v-for="hint in storageHints" :key="hint.name" class="mw-inspector-hint">
            <span>{{ hint.name }}</span
            >{{ hint.text }}
          </p>
        </template>
      </section>
      <section
        v-if="selectedMedia && mediaHq"
        class="mw-inspector-section mw-inspector-storage"
        aria-labelledby="mw-inspector-file-storage-title"
      >
        <div class="mw-inspector-section-head">
          <h3 id="mw-inspector-file-storage-title">存储状态</h3>
          <span class="mw-inspector-section-note" title="登记状态来自资料库，不代表磁盘文件实际存在"
            >按文件登记 · 非磁盘实测</span
          >
        </div>
        <dl class="mw-inspector-file-facts">
          <div>
            <dt>登记大小</dt>
            <dd>{{ formatBytes(selectedMedia.size) }}</dd>
          </div>
          <div>
            <dt>原件</dt>
            <dd :class="`is-${mediaHq.tone}`">{{ mediaHq.label }}</dd>
          </div>
          <div v-if="mediaObserved">
            <dt>上次核对</dt>
            <dd :class="`is-${mediaObserved.tone}`" :title="mediaObserved.detail">{{ mediaObserved.label }}</dd>
          </div>
          <div v-if="mediaLq">
            <dt>轻量副本</dt>
            <dd :class="`is-${mediaLq.tone}`">{{ mediaLq.label }}</dd>
          </div>
          <div v-else>
            <dt>轻量副本</dt>
            <dd class="is-muted">视频不适用</dd>
          </div>
        </dl>
        <button
          v-if="selectedMedia.mediaType === 'video'"
          class="mw-button"
          :disabled="!writable"
          @click="emit('transcode')"
        >
          视频转码
        </button>
      </section>
      <div v-if="canTrashInspection" class="mw-inspector-danger-zone">
        <button class="mw-inspector-danger" :disabled="!writable" @click="emit('trash', row)">
          <ManagementIcon name="trash" :size="14" />移入回收站
        </button>
      </div>
      <details v-if="hasInspectionMaintenance" class="mw-inspector-maintenance">
        <summary>维护与文件操作</summary>
        <p class="mw-muted">仅处理当前{{ inspectedKindLabel }}：{{ row.title }}。</p>
        <div class="mw-inspector-actions">
          <template v-if="inspectingComic">
            <button class="mw-button" :disabled="!writable" @click="emit('analysis', detail.id)">AI 候选分析</button
            ><button class="mw-button" title="把本地资料同步到作品目录旁的侧车文件" @click="emit('sidecar', detail.id)">
              侧车同步状态</button
            ><button class="mw-button" :disabled="!writable" @click="emit('export')">导出整部漫画</button
            ><button class="mw-button" :disabled="!writable" @click="emit('move-directory')">
              移出整部漫画到文件夹
            </button>
          </template>
          <button
            v-if="row.kind === 'catalog'"
            class="mw-button mw-button-danger"
            :disabled="!writable"
            @click="emit('delete-catalog', row)"
          >
            删除目录
          </button>
        </div>
      </details>
      <details class="mw-info-section">
        <summary>对象标识</summary>
        <p class="mw-id">{{ row.id }}</p>
      </details>
      <section class="mw-info-section">
        <h3>基本信息</h3>
        <dl class="mw-properties">
          <template v-if="row.kind === 'chapter' && row.count != null">
            <dt>媒体数量</dt>
            <dd>{{ row.count }}</dd>
          </template>
          <template v-if="row.kind === 'catalog'">
            <dt>直接子项</dt>
            <dd>{{ row.count }}</dd>
          </template>
          <template v-if="inspectingComic">
            <dt>作者</dt>
            <dd>{{ detail.author || '未填写' }}</dd>
            <dt>分类</dt>
            <dd>{{ detail.category?.name || '未分类' }}</dd>
            <dt>章节数量</dt>
            <dd>{{ detail.chapters.length }}</dd>
            <dt>添加时间</dt>
            <dd>{{ formatDate(detail.createdAt) }}</dd>
          </template>
          <template v-if="selectedMedia">
            <dt>媒体顺序</dt>
            <dd>{{ selectedMedia.pageNumber }}</dd>
            <template v-if="selectedMedia.width && selectedMedia.height">
              <dt>画面尺寸</dt>
              <dd>{{ selectedMedia.width }} × {{ selectedMedia.height }}</dd>
            </template>
          </template>
        </dl>
      </section>
      <section v-if="inspectingComic" class="mw-info-section">
        <h3>作品标签 <ManagementIcon name="tag" :size="13" /></h3>
        <div class="mw-tags">
          <span v-for="tag in detail.tags" :key="tag.id">{{ tag.name }}</span
          ><small v-if="!detail.tags.length" class="mw-muted">尚未添加标签</small>
        </div>
      </section>
      <section v-if="inspectingComic" class="mw-info-section">
        <h3>作品简介</h3>
        <p class="mw-inspector-description">{{ detail.description || '这部作品还没有简介。' }}</p>
      </section>
    </template>
    <div v-else class="mw-empty">
      <ManagementIcon name="info" :size="36" />
      <p>打开卡片详情，查看当前对象的信息</p>
    </div>
  </div>
</template>

<style scoped>
.mw-inspector-head {
  position: sticky;
  top: 0;
  z-index: 1;
  height: var(--mw-appbar-height);
  padding: 0 21px;
  display: flex;
  align-items: center;
  gap: 8px;
  border-bottom: 1px solid var(--atlas-line);
  background: var(--mw-panel);
  font-size: 12px;
  color: var(--atlas-muted);
}
.mw-inspector-head .mw-icon-button {
  margin-left: auto;
}
.mw-inspector-body {
  padding: 22px;
}
.mw-preview {
  background: var(--mw-navigation-surface);
  border-radius: 6px;
  min-height: 150px;
  max-height: 200px;
  display: flex;
  justify-content: center;
  align-items: center;
  padding: 12px;
  color: var(--atlas-muted);
  overflow: hidden;
}
.mw-preview img {
  object-fit: contain;
  max-height: 168px;
  max-width: 100%;
  box-shadow: 3px 6px 12px var(--atlas-shadow);
  border-radius: 2px;
}
.mw-preview video {
  max-height: 172px;
  max-width: 100%;
}
.mw-inspector-body h2 {
  margin: 19px 0 6px;
  font-size: 16px;
  font-weight: 600;
  line-height: 1.5;
  overflow-wrap: anywhere;
}
.mw-info-section {
  padding: 15px 0;
  border-top: 1px solid var(--atlas-line);
}
.mw-info-section h3 {
  font-size: 11px;
  color: var(--atlas-muted);
  font-weight: 400;
  margin: 0 0 11px;
  display: flex;
  justify-content: space-between;
}
.mw-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 5px;
}
.mw-tags > span {
  font-size: 10px;
  padding: 3px 7px;
  background: var(--atlas-raised);
  color: var(--atlas-muted);
  border: 1px solid var(--atlas-line);
  border-radius: 3px;
}
.mw-inspector-description {
  font-size: 12px;
  color: var(--atlas-muted);
  line-height: 1.8;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}
.mw-inspector-actions {
  display: grid;
  gap: 8px;
  margin-top: 18px;
}
.mw-inspector-actions .mw-button {
  width: 100%;
}
.mw-inspector-intro {
  margin-top: 16px;
}
.mw-inspector-intro h2 {
  margin: 0 0 6px;
}
.mw-inspector-meta {
  margin: 0;
  color: var(--atlas-muted);
  font-size: 12px;
  line-height: 1.55;
  overflow-wrap: anywhere;
}
.mw-inspector-selection {
  margin: 7px 0 0;
  color: var(--atlas-warning);
  font-size: 11px;
}
.mw-inspector-primary {
  display: grid;
  gap: 8px;
  margin: 14px 0 4px;
}
.mw-inspector-primary .mw-button,
.mw-inspector-primary .mw-inspector-danger {
  width: 100%;
  justify-content: center;
}
.mw-inspector-read {
  font-weight: 600;
}
.mw-inspector-secondary {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 8px;
}
.mw-inspector-secondary .mw-button {
  padding: 8px 10px;
  font-size: 12px;
}
.mw-inspector-secondary .mw-button:only-child {
  grid-column: 1 / -1;
}
.mw-inspector-danger-zone {
  padding: 8px 0 2px;
  border-top: 1px solid var(--atlas-line);
}
.mw-inspector-danger {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  min-height: 34px;
  padding: 8px;
  border: 1px solid transparent;
  border-radius: var(--atlas-radius-control);
  background: transparent;
  color: var(--atlas-error);
  font: inherit;
  font-size: 12px;
  cursor: pointer;
  transition:
    background-color var(--atlas-control-transition),
    border-color var(--atlas-control-transition);
}
.mw-inspector-danger-zone .mw-inspector-danger {
  width: 100%;
}
.mw-inspector-danger:hover:not(:disabled) {
  background: var(--atlas-error-surface);
  border-color: color-mix(in srgb, var(--atlas-error) 35%, var(--atlas-line));
}
.mw-inspector-danger:disabled {
  opacity: var(--atlas-control-disabled-opacity);
  cursor: not-allowed;
}
.mw-inspector-section {
  padding: 16px 0;
  border-top: 1px solid var(--atlas-line);
}
.mw-inspector-section-head {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 12px;
}
.mw-inspector-section-head h3 {
  margin: 0;
  color: var(--atlas-text);
  font-size: 12px;
  font-weight: 600;
}
.mw-inspector-section-note {
  color: var(--atlas-faint);
  font-size: 11px;
}
.mw-inspector-section-head .mw-icon-button {
  width: 32px;
  height: 32px;
  margin-left: auto;
  margin-right: -6px;
}
.mw-inspector-storage-actions {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 6px;
  margin-top: 14px;
}
.mw-inspector-storage-actions .mw-button {
  min-height: 34px;
  padding: 6px 8px;
  font-size: 12px;
}
.mw-inspector-storage-actions .mw-button:last-child:nth-child(odd) {
  grid-column: 1 / -1;
}
.mw-inspector-storage-actions .mw-button.is-caution {
  color: var(--atlas-warning);
  border-color: color-mix(in srgb, var(--atlas-warning) 28%, var(--atlas-line));
}
.mw-inspector-storage-actions .mw-button.is-caution:hover:not(:disabled) {
  background: color-mix(in srgb, var(--atlas-warning) 8%, transparent);
  border-color: color-mix(in srgb, var(--atlas-warning) 45%, var(--atlas-line));
}
.mw-inspector-hint.is-attention {
  color: var(--atlas-warning);
}
.mw-inspector-hint {
  margin: 7px 0 0;
  color: var(--atlas-muted);
  font-size: 11px;
  line-height: 1.55;
  overflow-wrap: anywhere;
}
.mw-inspector-hint span {
  margin-right: 4px;
  color: var(--atlas-faint);
}
.mw-inspector-pending {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 0;
  padding: 14px 0;
  color: var(--atlas-muted);
  font-size: 12px;
}
.mw-inspector-pending .mw-button {
  min-height: 30px;
  margin-left: auto;
  padding: 4px 10px;
  font-size: 12px;
}
.mw-inspector-storage-error {
  padding: 12px;
  border: 1px solid color-mix(in srgb, var(--atlas-error) 30%, var(--atlas-line));
  border-radius: 8px;
  background: var(--atlas-error-surface);
}
.mw-inspector-storage-error p {
  margin: 0 0 8px;
  color: var(--atlas-error);
  font-size: 11px;
}
.mw-inspector-storage-error .mw-button {
  width: 100%;
  min-height: 32px;
  padding: 6px;
  font-size: 12px;
}
.mw-inspector-file-facts {
  display: grid;
  gap: 8px;
  margin: 0 0 12px;
}
.mw-inspector-file-facts > div {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 10px;
}
.mw-inspector-file-facts dt {
  color: var(--atlas-muted);
  font-size: 11px;
}
.mw-inspector-file-facts dd {
  margin: 0;
  color: var(--atlas-text);
  font-size: 12px;
  font-variant-numeric: tabular-nums;
}
.mw-inspector-file-facts dd.is-good {
  color: var(--atlas-success);
}
.mw-inspector-file-facts dd.is-warn {
  color: var(--atlas-warning);
}
.mw-inspector-file-facts dd.is-muted {
  color: var(--atlas-muted);
}
.mw-inspector-storage .mw-button {
  width: 100%;
}
.mw-info-section > summary {
  color: var(--atlas-muted);
  font-size: 11px;
  cursor: pointer;
}
@media (min-width: 1600px) {
  .mw-inspector-body {
    padding: var(--atlas-space-6);
  }
}
@media (max-width: 760px) {
  .mw-inspector-body {
    max-height: calc(100dvh - 65px);
  }
}
.mw-preview {
  position: relative;
  padding-bottom: 30px;
}
.mw-preview > span {
  position: absolute;
  bottom: 6px;
  left: 10px;
  font-size: 10px;
  letter-spacing: 1px;
}
.mw-inspector-maintenance {
  padding: 14px 0;
  border-top: 1px solid var(--atlas-line);
  margin-bottom: 0;
}
.mw-inspector-maintenance summary {
  color: var(--atlas-muted);
  font-size: 12px;
  cursor: pointer;
}
.mw-inspector-maintenance .mw-inspector-actions {
  margin-top: 12px;
}
</style>
