<script setup lang="ts">
import { computed } from 'vue'
import { batchItemStatusLabel, type BatchItem } from '@/features/manage-items'
import { BatchPreviewList, BatchPreviewSummary, formatDate } from '@/shared/ui/management'
import { AppDialog } from '@/shared/ui/dialog'
import type { RecycleGroup } from '../model/recycle'
import type { RecycleSummary } from '../model/use-reaction-recycle'

const props = defineProps<{
  open: boolean
  busy: boolean
  error: string
  summary: RecycleSummary
  items: BatchItem[]
  previews: Record<string, string | null>
  groupCount: number
  pendingCount: number
  expiresAt: string
  canSubmit: boolean
  targetTypes: RecycleGroup['targetType'][]
}>()
const emit = defineEmits<{ close: []; submit: [] }>()

const scopeNote = computed(() => {
  if (props.targetTypes.includes('comic')) return '漫画回收会连同目录、章节和媒体一起移入回收站。'
  if (props.targetTypes.includes('chapter'))
    return '章节回收会连同其下媒体一起移入回收站，恢复时按原顺序追加到原位置末尾。'
  if (props.targetTypes.includes('media')) return '媒体回收只处理活动内容，可在回收站恢复。'
  return ''
})
const rows = computed(() =>
  props.items.map((item) => ({
    key: `${item.targetType}-${item.targetId}-${item.position}`,
    title: item.title,
    cover: props.previews[item.targetId] ?? null,
    status: batchItemStatusLabel(item),
    errorCode: item.errorCode ?? undefined,
  })),
)
</script>

<template>
  <AppDialog :open="open" title="移入回收站" :busy="busy" @close="emit('close')">
    <BatchPreviewSummary
      :selected="summary.selectedCount"
      :eligible="summary.eligibleCount"
      :blocked="summary.blockedCount"
      unit="项"
    />
    <p class="mw-muted">
      回收会移入回收站并可在回收站恢复；喜欢／不喜欢标记保留，媒体文件不会立即删除。{{
        groupCount > 1 ? '本次包含多种对象类型，将分别受理，部分类型失败不会撤销已受理任务。' : ''
      }}
    </p>
    <p v-if="scopeNote" class="mw-muted">{{ scopeNote }}</p>
    <p v-if="error" class="mw-error" role="alert">{{ error }}</p>
    <BatchPreviewList :rows="rows" :total="rows.length" />
    <p class="mw-muted">预览有效至 {{ formatDate(expiresAt) }}</p>
    <form @submit.prevent="emit('submit')">
      <footer class="mw-dialog-footer">
        <button type="button" class="mw-button" :disabled="busy" @click="emit('close')">取消</button
        ><button type="submit" class="mw-button mw-button-danger" :disabled="busy || !canSubmit || !pendingCount">
          {{ busy ? '正在提交…' : pendingCount ? '确认移入回收站' : '已全部提交' }}
        </button>
      </footer>
    </form>
  </AppDialog>
</template>
