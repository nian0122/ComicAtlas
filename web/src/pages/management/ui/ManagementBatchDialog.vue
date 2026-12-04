<script setup lang="ts">
import { computed } from 'vue'
import { BatchPreviewList, BatchPreviewSummary, formatBytes, formatDate } from '@/shared/ui/management'
import { batchItemStatusLabel, type BatchItem, type BatchPreview } from '@/features/manage-items'
import type { FileRow } from '@/widgets/management-files'
import type { TrashEntry } from '@/entities/trash'
import ManagementDialogShell from './ManagementDialogShell.vue'

const props = defineProps<{
  open: boolean
  title: string
  busy: boolean
  error: string
  preview: BatchPreview | null
  items: BatchItem[]
  total: number
  receiptPending: boolean
  transcodeAcknowledged: boolean
  purgeAcknowledged: boolean
  trashEntries: TrashEntry[]
  libraryRows: FileRow[]
}>()
const emit = defineEmits<{
  close: []
  submit: []
  more: []
  'update:transcodeAcknowledged': [value: boolean]
  'update:purgeAcknowledged': [value: boolean]
}>()

const unit = computed(() =>
  ['chapter_trash', 'media_trash', 'trash_restore', 'trash_purge'].includes(props.preview?.operation ?? '')
    ? '项'
    : '部',
)
const submitLabel = computed(() => {
  return (
    (
      {
        comic_trash: '确认回收',
        chapter_trash: '确认回收',
        media_trash: '确认回收',
        trash_restore: '确认恢复',
        trash_purge: '永久清理',
        video_transcode: '开始视频转码',
        metadata_refresh: '开始核对媒体',
      } as Record<string, string>
    )[props.preview?.operation ?? ''] ?? '提交任务'
  )
})
const disabled = computed(
  () =>
    !props.preview?.eligibleCount ||
    (props.preview?.operation === 'trash_purge' && !props.purgeAcknowledged) ||
    (props.preview?.operation === 'video_transcode' && !props.transcodeAcknowledged),
)
function previewItemLabel(item: BatchItem) {
  return batchItemStatusLabel(item)
}
function restorePlacement(item: BatchItem) {
  if (item.targetType === 'comic') return '恢复到漫画库'
  if (item.targetType === 'chapter') return '追加到原目录末尾'
  return '追加到原章节末尾'
}
function previewCover(item: BatchItem) {
  if (item.entryId) return props.trashEntries.find((entry) => entry.id === item.entryId)?.coverUrl ?? null
  const row = props.libraryRows.find((entry) => entry.id === item.targetId)
  return row?.previewImages[0] ?? row?.cover ?? null
}
const rows = computed(() =>
  props.items.map((item) => {
    const meta: string[] = []
    if (props.preview?.operation === 'trash_restore' && !item.coveredBy) meta.push(restorePlacement(item))
    if (props.preview?.operation === 'video_transcode') meta.push(`登记视频 ${item.videoCount ?? 0} 个`)
    if (props.preview?.operation === 'metadata_refresh')
      meta.push(`登记图片 ${item.imageCount ?? 0} 张 · 视频 ${item.videoCount ?? 0} 个`)
    return {
      key: `${item.targetType}-${item.targetId}-${item.position}`,
      title: item.title,
      cover: previewCover(item),
      meta: meta.join(' · ') || undefined,
      status: previewItemLabel(item),
      errorCode: item.errorCode ?? undefined,
    }
  }),
)
const expiresLabel = computed(() => (props.preview ? formatDate(props.preview.expiresAt) : ''))
const danger = computed(() =>
  ['comic_trash', 'chapter_trash', 'media_trash', 'trash_purge', 'video_transcode'].includes(
    props.preview?.operation ?? '',
  ),
)
</script>

<template>
  <ManagementDialogShell
    :open="open"
    :title="title"
    :busy="busy"
    :error="error"
    :submit-label="submitLabel"
    :disabled="disabled"
    :danger="danger"
    @close="emit('close')"
    @submit="emit('submit')"
  >
    <template v-if="preview">
      <BatchPreviewSummary
        :selected="preview.selectedCount"
        :eligible="preview.eligibleCount"
        :blocked="preview.blockedCount"
        :unit="unit"
      />
      <p class="mw-muted">以下是本次操作的预览。确认后提交后台任务，请在任务中心检查逐项结果。</p>
      <p v-if="preview.operation === 'metadata_refresh'" class="mw-muted">
        按作品核对已登记媒体，记录缺失或变更；没有可核对媒体的作品会跳过。此操作不是磁盘占用扫描，逐项结果在任务中心查看。
      </p>
      <p v-if="preview.operation === 'trash_restore'" class="mw-muted">
        恢复后追加到原位置末尾，不保证回收前的序号：章节回到原目录末尾，媒体回到原章节末尾；阅读进度跟随媒体身份。祖先仍被回收时，需要先恢复祖先。
      </p>
      <p v-if="preview.operation === 'media_trash'" class="mw-muted">
        媒体回收只处理活动内容：已回收或所属章节、作品已回收的媒体不在范围内。回收会移入回收站并可在回收站恢复，喜欢／不喜欢标记保留。
      </p>
      <p v-if="preview.operation === 'chapter_trash'" class="mw-muted">
        章节回收会连同其下媒体一起移入回收站；恢复时按原顺序追加到原位置末尾，喜欢／不喜欢标记保留。
      </p>
      <p v-if="preview.operation === 'comic_trash'" class="mw-muted">
        漫画回收会连同目录、章节和媒体一起移入回收站；可在回收站恢复，喜欢／不喜欢标记保留。
      </p>
      <template v-if="preview.operation === 'video_transcode'">
        <p class="mw-muted">
          按作品冻结登记视频范围；没有视频的作品不会执行。转码为
          H.264/AAC，可能替换旧视频文件；已经兼容的视频由后端核对后跳过。已受理子任务不可取消，取消批次只停止未分派项并等待其余任务结束。
        </p>
        <label class="mw-select-page"
          ><input
            type="checkbox"
            :checked="transcodeAcknowledged"
            :disabled="busy || receiptPending"
            @change="emit('update:transcodeAcknowledged', ($event.target as HTMLInputElement).checked)"
          />我理解批量视频转码会更新旧文件，已受理的视频任务不可取消。</label
        >
      </template>
      <div v-if="preview.operation === 'trash_purge' && preview.purge" class="mw-error">
        <strong>永久清理后无法恢复</strong>
        <p>
          实际范围 {{ preview.purge.entryCount }} 个回收条目 · {{ preview.purge.fileCount }} 个登记文件 · 预计登记量
          {{ formatBytes(preview.purge.registeredBytes) }}
        </p>
        <p>
          其中
          {{ preview.purge.unmeasuredFiles }}
          个文件尚未计量。父条目清理会包含其独立回收的子条目，覆盖范围不重复计算。
        </p>
        <p>
          漫画和章节按托管目录整体删除，目录内未登记文件也会一并删除；媒体只删除清单文件，不删除章节目录中的其他内容。
        </p>
      </div>
      <BatchPreviewList :rows="rows" :total="total" :loading-more="busy" @more="emit('more')" />
      <p class="mw-muted">预览有效至 {{ expiresLabel }}</p>
      <label v-if="preview.operation === 'trash_purge'" class="mw-select-page"
        ><input
          type="checkbox"
          :checked="purgeAcknowledged"
          :disabled="busy || receiptPending"
          @change="emit('update:purgeAcknowledged', ($event.target as HTMLInputElement).checked)"
        />我已核对所选及覆盖内容，理解永久清理后无法恢复。</label
      >
    </template>
  </ManagementDialogShell>
</template>
