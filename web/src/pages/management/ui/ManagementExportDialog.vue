<script setup lang="ts">
import { AppSelect, type AppSelectOption } from '@/shared/ui/select'
import ManagementDialogShell from './ManagementDialogShell.vue'

interface ExportDraft {
  id: string
  title: string
  format: 'cbz' | 'zip'
  multipart: boolean
  partMiB: number
}

const props = defineProps<{
  open: boolean
  title: string
  busy: boolean
  error: string
  draft: ExportDraft
}>()
const emit = defineEmits<{
  close: []
  submit: []
  'update:draft': [value: ExportDraft]
}>()

const formatOptions: AppSelectOption[] = [
  { value: 'cbz', label: 'CBZ 漫画归档' },
  { value: 'zip', label: 'ZIP 归档' },
]
function patch(value: Partial<ExportDraft>) {
  emit('update:draft', { ...props.draft, ...value })
}
</script>

<template>
  <ManagementDialogShell
    :open="open"
    :title="title"
    :busy="busy"
    :error="error"
    submit-label="生成归档"
    @close="emit('close')"
    @submit="emit('submit')"
  >
    <p>导出范围：{{ draft.title }} 的全部活动目录、章节与媒体。</p>
    <label class="mw-field"
      >归档格式<AppSelect
        :model-value="draft.format"
        :options="formatOptions"
        label="归档格式"
        :disabled="busy"
        @update:model-value="patch({ format: $event as 'cbz' | 'zip' })"
    /></label>
    <label class="mw-select-page"
      ><input
        type="checkbox"
        :checked="draft.multipart"
        :disabled="busy"
        @change="patch({ multipart: ($event.target as HTMLInputElement).checked })"
      />按大小分卷</label
    >
    <label v-if="draft.multipart" class="mw-field"
      >分卷大小（MiB，必填）<input
        :value="draft.partMiB"
        type="number"
        min="0.0625"
        max="4095.999999"
        step="any"
        required
        :disabled="busy"
        @input="patch({ partMiB: Number(($event.target as HTMLInputElement).value) })"
    /></label>
    <p class="mw-muted">
      生成内容与资料的归档快照，源文件保留。完成后在任务详情查看服务端文件位置；分卷需取得全部卷。支持 64 KiB 至 4 GiB
      以下的卷大小。
    </p>
  </ManagementDialogShell>
</template>
