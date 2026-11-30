<script setup lang="ts">
import { computed } from 'vue'
import { ManagementImage } from '@/shared/ui/management'
import { AppSelect, type AppSelectOption } from '@/shared/ui/select'
import type { FileRow } from '@/widgets/management-files'
import ManagementDialogShell from './ManagementDialogShell.vue'

interface NodeOption {
  id: string
  label: string
}

const props = defineProps<{
  open: boolean
  title: string
  busy: boolean
  error: string
  positionLabel: string
  rows: FileRow[]
  target: string
  options: NodeOption[]
  allowRoot: boolean
}>()
const targetOptions = computed<AppSelectOption[]>(() => [
  props.allowRoot ? { value: '', label: '漫画根目录' } : { value: '', label: '请选择目录', disabled: true },
  ...props.options.map((entry) => ({ value: entry.id, label: entry.label })),
])
const emit = defineEmits<{
  close: []
  submit: []
  'update:target': [value: string]
}>()
</script>

<template>
  <ManagementDialogShell
    :open="open"
    :title="title"
    :busy="busy"
    :error="error"
    submit-label="移动所选内容"
    @close="emit('close')"
    @submit="emit('submit')"
  >
    <p>当前位置：{{ positionLabel }}</p>
    <div class="mw-preview-thumbs">
      <ManagementImage
        v-for="row in rows.slice(0, 8)"
        :key="row.id"
        :src="row.previewImages[0] || row.cover"
        :alt="row.title"
      />
    </div>
    <p class="mw-muted">已选 {{ rows.length }} 项，按当前顺序追加到目标目录末尾。目录内部内容随目录一起移动。</p>
    <label class="mw-field"
      >目标目录<AppSelect
        :model-value="target"
        :options="targetOptions"
        label="目标目录"
        :disabled="busy"
        @update:model-value="emit('update:target', String($event ?? ''))"
    /></label>
    <p class="mw-muted">仅移动本漫画内部结构，不移动或删除磁盘文件。</p>
  </ManagementDialogShell>
</template>

<style scoped>
.mw-preview-thumbs {
  display: flex;
  gap: 8px;
  margin: 16px 0;
}
.mw-preview-thumbs > * {
  width: 48px;
  height: 64px;
  object-fit: contain;
  border-radius: 6px;
  background: var(--atlas-bg);
}
</style>
