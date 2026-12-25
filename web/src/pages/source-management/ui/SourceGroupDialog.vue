<script setup lang="ts">
import { nextTick, ref, watch } from 'vue'
import { AppButton } from '@/shared/ui/button'
import { AppDialog } from '@/shared/ui/dialog'

const props = defineProps<{
  open: boolean
  count: number
  draft: string
  groups: { name: string; count: number }[]
}>()
const emit = defineEmits<{
  close: []
  submit: []
  'update:draft': [value: string]
}>()

function submit() {
  if (!props.draft.trim() || !props.count) return
  emit('submit')
}

function onEnter(event: KeyboardEvent) {
  if (event.isComposing) return
  event.preventDefault()
  submit()
}

const input = ref<HTMLInputElement>()
watch(
  () => props.open,
  (open) => {
    if (open) void nextTick(() => input.value?.focus())
  },
)
</script>

<template>
  <AppDialog :open="open" title="设置书源分组" size="compact" @close="emit('close')">
    <div class="group-body" data-testid="source-group-dialog">
      <p class="group-intro">为 {{ count }} 个书源设置分组。</p>
      <p class="group-intro group-intro-note">
        分组会出现在在线浏览页的「搜索范围」中，搜索时只请求该组来源；选择「未分组」即移回默认分组。
      </p>
      <div v-if="groups.length" class="group-suggestions" role="group" aria-label="已有分组">
        <span>已有分组</span>
        <button
          v-for="group in groups"
          :key="group.name"
          type="button"
          class="group-chip"
          :aria-pressed="draft.trim() === group.name"
          :data-testid="`source-group-chip-${group.name}`"
          @click="emit('update:draft', group.name)"
        >
          {{ group.name }}<span>{{ group.count }}</span>
        </button>
      </div>
      <input
        ref="input"
        :value="draft"
        type="text"
        maxlength="40"
        placeholder="输入自定义分组名"
        aria-label="书源分组名"
        data-testid="source-group-input"
        @input="emit('update:draft', ($event.target as HTMLInputElement).value)"
        @keydown.enter="onEnter"
      />
      <p class="group-hint">最多 40 个字；点选已有分组或输入新分组名后应用。</p>
    </div>
    <footer class="mw-dialog-footer">
      <AppButton @click="emit('close')">取消</AppButton>
      <AppButton
        variant="primary"
        :disabled="!count || !draft.trim()"
        data-testid="source-group-submit"
        @click="submit()"
      >
        应用
      </AppButton>
    </footer>
  </AppDialog>
</template>

<style scoped>
.group-intro {
  margin: 0;
  color: var(--atlas-muted);
  font-size: 12px;
  line-height: 1.7;
}
.group-intro-note {
  margin-bottom: 14px;
}
.group-suggestions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  margin-bottom: 12px;
}
.group-suggestions > span {
  margin-right: 2px;
  color: var(--atlas-faint);
  font-size: 11px;
}
.group-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 30px;
  padding: 0 10px;
  border: 1px solid var(--atlas-line);
  border-radius: 6px;
  background: transparent;
  color: var(--atlas-muted);
  font: inherit;
  font-size: 12px;
  cursor: pointer;
}
.group-chip:hover {
  border-color: var(--atlas-control-border-hover);
  color: var(--atlas-text);
}
.group-chip[aria-pressed='true'] {
  border-color: var(--atlas-accent);
  background: var(--atlas-accent-soft);
  color: var(--atlas-accent);
}
.group-chip span {
  color: inherit;
  font-variant-numeric: tabular-nums;
  opacity: 0.72;
}
.group-chip:focus-visible,
.group-body input:focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: 2px;
}
.group-body input {
  width: 100%;
  height: 42px;
  padding: 0 12px;
  font-size: 13px;
}
.group-hint {
  margin: 8px 0 0;
  color: var(--atlas-faint);
  font-size: 12px;
}
@media (pointer: coarse) {
  .group-chip,
  .group-body input {
    min-height: 44px;
  }
}
</style>
