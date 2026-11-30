<script setup lang="ts">
import { ManagementIcon } from '@/shared/ui/management'
import { AppSelect, type AppSelectOption, type AppSelectValue } from '@/shared/ui/select'
import ManagementDialogShell from './ManagementDialogShell.vue'

const kindOptions: AppSelectOption[] = [
  { value: 'directories', label: '本地目录' },
  { value: 'archives', label: 'ZIP / CBZ 归档' },
]

defineProps<{
  open: boolean
  title: string
  busy: boolean
  error: string
  kind: 'directories' | 'archives'
  sourcePath: string
  workTitle: string
}>()
const emit = defineEmits<{
  close: []
  submit: []
  scan: []
  'update:kind': [value: 'directories' | 'archives']
  'update:sourcePath': [value: string]
  'update:workTitle': [value: string]
}>()

function changeKind(value: AppSelectValue) {
  emit('update:kind', value as 'directories' | 'archives')
}
</script>

<template>
  <ManagementDialogShell
    :open="open"
    :title="title"
    placement="right"
    :busy="busy"
    :error="error"
    submit-label="开始导入"
    @close="emit('close')"
    @submit="emit('submit')"
  >
    <p class="mw-muted">单本来源支持目录或 ZIP / CBZ；多本导入使用批量入口。</p>
    <button type="button" class="mw-button" :disabled="busy" @click="emit('scan')">
      <ManagementIcon name="folder" :size="14" />批量导入目录或压缩包
    </button>
    <label class="mw-field"
      >导入方式<AppSelect
        :model-value="kind"
        :options="kindOptions"
        label="导入方式"
        @update:model-value="changeKind" /></label
    ><label class="mw-field"
      >来源绝对路径（必填）<input
        :value="sourcePath"
        required
        autofocus
        placeholder="例如 D:\ComicAtlas-import\一本漫画 或 D:\ComicAtlas-import\book.cbz"
        @input="emit('update:sourcePath', ($event.target as HTMLInputElement).value)"
    /></label>
    <p class="mw-muted">填写已配置导入目录内的完整路径。目录导入会移动来源媒体；压缩包导入保留原包。</p>
    <label class="mw-field"
      >作品名称（可选）<input
        :value="workTitle"
        @input="emit('update:workTitle', ($event.target as HTMLInputElement).value)"
    /></label>
  </ManagementDialogShell>
</template>
