<script setup lang="ts">
import { computed } from 'vue'
import type { Term } from '@/entities/comic'
import { AppSelect, type AppSelectOption } from '@/shared/ui/select'
import ManagementDialogShell from './ManagementDialogShell.vue'

interface EditDraft {
  title: string
  originalTitle: string
  author: string
  description: string
  categoryId: string
  tagIds: string[]
  version: number
}

const props = defineProps<{
  open: boolean
  title: string
  busy: boolean
  error: string
  draft: EditDraft
  categories: Term[]
  tags: Term[]
}>()
const emit = defineEmits<{
  close: []
  submit: []
  'update:draft': [value: EditDraft]
}>()

const categoryOptions = computed<AppSelectOption[]>(() => [
  { value: '', label: '未分类' },
  ...props.categories.map((term) => ({ value: term.id, label: term.name })),
])
function patch(value: Partial<EditDraft>) {
  emit('update:draft', { ...props.draft, ...value })
}
function toggleTag(id: string, checked: boolean) {
  patch({
    tagIds: checked ? [...new Set([...props.draft.tagIds, id])] : props.draft.tagIds.filter((value) => value !== id),
  })
}
</script>

<template>
  <ManagementDialogShell
    :open="open"
    :title="title"
    :busy="busy"
    :error="error"
    submit-label="保存资料"
    @close="emit('close')"
    @submit="emit('submit')"
  >
    <label class="mw-field"
      >作品名称（必填）<input
        :value="draft.title"
        required
        autofocus
        @input="patch({ title: ($event.target as HTMLInputElement).value })"
    /></label>
    <div class="mw-field-row">
      <label class="mw-field"
        >原名<input
          :value="draft.originalTitle"
          @input="patch({ originalTitle: ($event.target as HTMLInputElement).value })"
      /></label>
      <label class="mw-field"
        >作者<input :value="draft.author" @input="patch({ author: ($event.target as HTMLInputElement).value })"
      /></label>
    </div>
    <label class="mw-field"
      >分类<AppSelect
        :model-value="draft.categoryId"
        :options="categoryOptions"
        label="分类"
        @update:model-value="patch({ categoryId: String($event ?? '') })" /></label
    ><label class="mw-field"
      >简介<textarea
        :value="draft.description"
        rows="4"
        @input="patch({ description: ($event.target as HTMLTextAreaElement).value })"
      />
    </label>
    <fieldset class="mw-checkbox-list">
      <legend>标签</legend>
      <label v-for="term in tags" :key="term.id"
        ><input
          type="checkbox"
          :checked="draft.tagIds.includes(term.id)"
          @change="toggleTag(term.id, ($event.target as HTMLInputElement).checked)"
        />{{ term.name }}</label
      >
      <p v-if="!tags.length" class="mw-muted">暂无可选标签</p>
    </fieldset>
  </ManagementDialogShell>
</template>

<style scoped>
.mw-field-row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: var(--atlas-space-4);
}
.mw-checkbox-list {
  display: flex;
  flex-wrap: wrap;
  gap: var(--atlas-space-2) var(--atlas-space-4);
}
.mw-checkbox-list label {
  display: flex;
  align-items: center;
  min-height: 24px;
  gap: 6px;
  font-size: 12px;
  color: var(--atlas-muted);
}
@media (max-width: 760px) {
  .mw-field-row {
    grid-template-columns: 1fr;
    gap: 0;
  }
}
</style>
