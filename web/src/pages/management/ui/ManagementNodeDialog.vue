<script setup lang="ts">
import { computed } from 'vue'
import { AppSelect, type AppSelectOption } from '@/shared/ui/select'
import ManagementDialogShell from './ManagementDialogShell.vue'

interface NodeDraft {
  id: string
  kind: 'catalogs' | 'chapters'
  title: string
  parentId: string
  version: number
}
interface NodeOption {
  id: string
  label: string
}

const props = defineProps<{
  open: boolean
  title: string
  busy: boolean
  error: string
  draft: NodeDraft
  nodeError: string
  options: NodeOption[]
}>()
const emit = defineEmits<{
  close: []
  submit: []
  'update:draft': [value: NodeDraft]
  'clear-error': []
}>()
const parentOptions = computed<AppSelectOption[]>(() => [
  { value: '', label: '漫画根目录' },
  ...props.options.map((entry) => ({ value: entry.id, label: entry.label })),
])

const submitLabel = computed(() =>
  props.draft.id ? '保存名称与位置' : props.draft.kind === 'catalogs' ? '创建目录' : '创建章节',
)
const busyLabel = computed(() => (props.draft.id ? '正在保存…' : '正在创建…'))
function patch(value: Partial<NodeDraft>) {
  emit('update:draft', { ...props.draft, ...value })
}
function changeTitle(event: Event) {
  patch({ title: (event.target as HTMLInputElement).value })
  emit('clear-error')
}
</script>

<template>
  <ManagementDialogShell
    :open="open"
    :title="title"
    :busy="busy"
    :error="error"
    :submit-label="submitLabel"
    :busy-label="busyLabel"
    @close="emit('close')"
    @submit="emit('submit')"
  >
    <label class="mw-field">
      {{ draft.kind === 'catalogs' ? '目录名称' : '章节名称' }}
      <input
        id="mw-node-title"
        :value="draft.title"
        autofocus
        autocomplete="off"
        :aria-label="draft.kind === 'catalogs' ? '目录名称' : '章节名称'"
        :aria-invalid="nodeError ? true : undefined"
        :aria-describedby="nodeError ? 'mw-node-title-error' : undefined"
        :placeholder="draft.kind === 'catalogs' ? '例如：第一卷' : '例如：第 1 话'"
        :disabled="busy"
        @input="changeTitle"
      />
      <small v-if="nodeError" id="mw-node-title-error" class="mw-field-error">{{ nodeError }}</small>
    </label>
    <label class="mw-field">
      {{ draft.id ? '所在目录' : '创建位置' }}
      <AppSelect
        :model-value="draft.parentId"
        :options="parentOptions"
        :label="draft.id ? '所在目录' : '创建位置'"
        :disabled="busy"
        @update:model-value="patch({ parentId: String($event ?? '') })"
      />
    </label>
    <p v-if="draft.id" class="mw-muted">仅调整当前漫画内的名称和位置，不移动磁盘文件；目录不能放入自身或其子目录。</p>
    <p v-else class="mw-muted">
      新的{{ draft.kind === 'catalogs' ? '目录' : '章节' }}会追加到所选位置末尾，只调整当前漫画的结构，不移动磁盘文件。
    </p>
  </ManagementDialogShell>
</template>

<style scoped>
.mw-field small.mw-field-error {
  color: var(--atlas-error);
}
</style>
