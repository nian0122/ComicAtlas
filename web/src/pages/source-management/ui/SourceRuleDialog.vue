<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { AppDialog } from '@/shared/ui/dialog'
import { ManagementIcon } from '@/shared/ui/management'

const props = defineProps<{
  open: boolean
  name: string
  sourceId: string
  version: string
  draft: string
  loading: boolean
  saving: boolean
  deleting: boolean
  error: string
}>()
const emit = defineEmits<{
  close: []
  save: []
  delete: []
  'update:draft': [value: string]
}>()

const confirmingDelete = ref(false)
const confirmingDiscard = ref(false)
const savedDraft = ref('')
const dirty = computed(() => props.open && !props.loading && props.draft !== savedDraft.value)

watch(
  () => [props.open, props.loading] as const,
  ([open, loading]) => {
    if (!open) {
      confirmingDelete.value = false
      confirmingDiscard.value = false
      return
    }
    if (!loading) savedDraft.value = props.draft
  },
  { immediate: true },
)

/** X、Esc、遮罩与「取消」都走同一条关闭路径，有未保存改动时先确认。 */
function requestClose() {
  if (props.saving || props.deleting) return
  if (dirty.value) {
    confirmingDiscard.value = true
    return
  }
  emit('close')
}

function discard() {
  confirmingDiscard.value = false
  emit('close')
}
</script>

<template>
  <AppDialog :open="open" title="编辑书源规则" size="form" :busy="saving || deleting" @close="requestClose()">
    <div class="rule-body" data-testid="source-rule-dialog">
      <p class="rule-meta">
        <strong>{{ name }}</strong>
        <span class="rule-id">{{ sourceId }}</span>
        <span>v{{ version }}</span>
      </p>
      <p class="rule-intro">来源 ID 不能修改；保存后仍保持当前启停、分组与隐藏状态。</p>
      <textarea
        :value="draft"
        class="rule-draft"
        rows="14"
        spellcheck="false"
        :disabled="loading || saving || deleting"
        aria-label="书源规则原文"
        data-testid="source-rule-draft"
        @input="emit('update:draft', ($event.target as HTMLTextAreaElement).value)"
      />
      <p v-if="loading" class="rule-hint" role="status">正在读取规则…</p>
      <div v-if="error" class="rule-errors" role="alert" data-testid="source-rule-error">{{ error }}</div>
    </div>
    <footer class="mw-dialog-footer rule-footer">
      <template v-if="!confirmingDelete && !confirmingDiscard">
        <button
          class="mw-button mw-button-danger"
          :disabled="loading || saving || deleting"
          data-testid="source-rule-delete"
          @click="confirmingDelete = true"
        >
          <ManagementIcon name="trash" :size="15" />删除规则
        </button>
        <span class="rule-footer-spacer" />
        <button class="mw-button" :disabled="saving || deleting" @click="requestClose()">取消</button>
        <button
          class="mw-button mw-button-primary"
          :disabled="loading || saving || deleting || !draft.trim()"
          data-testid="source-rule-save"
          @click="emit('save')"
        >
          {{ saving ? '正在保存…' : '保存' }}
        </button>
      </template>
      <div v-else-if="confirmingDelete" class="rule-confirm" role="alert">
        <p>删除后该来源会从书源列表与在线发现中移除；已导入到本地的作品保留，此操作不可撤销。</p>
        <div class="rule-confirm-actions">
          <button class="mw-button" :disabled="deleting" @click="confirmingDelete = false">取消</button>
          <button
            class="mw-button mw-button-danger"
            :disabled="deleting"
            data-testid="source-rule-confirm-delete"
            @click="emit('delete')"
          >
            {{ deleting ? '正在删除…' : '确认删除' }}
          </button>
        </div>
      </div>
      <div v-else class="rule-confirm rule-discard" role="alert" data-testid="source-rule-discard-prompt">
        <p>有未保存的规则修改，关闭后会丢失。</p>
        <div class="rule-confirm-actions">
          <button class="mw-button mw-button-primary" @click="confirmingDiscard = false">继续编辑</button>
          <button class="mw-button mw-button-danger" data-testid="source-rule-discard" @click="discard()">
            放弃修改
          </button>
        </div>
      </div>
    </footer>
  </AppDialog>
</template>

<style scoped>
.rule-body {
  display: flex;
  flex-direction: column;
  gap: 10px;
  min-width: 0;
}
.rule-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 8px;
  margin: 0;
  color: var(--atlas-muted);
  font-size: 12px;
}
.rule-meta strong {
  color: var(--atlas-text);
  font-size: 14px;
  font-weight: 600;
}
.rule-id {
  font-family: 'Cascadia Code', 'Consolas', monospace;
  font-size: 11px;
}
.rule-intro {
  margin: 0;
  color: var(--atlas-faint);
  font-size: 12px;
  line-height: 1.7;
}
.rule-draft {
  width: 100%;
  min-height: 240px;
  padding: 12px;
  font-family: 'Cascadia Code', 'Consolas', monospace;
  font-size: 12px;
  line-height: 1.6;
  resize: vertical;
}
.rule-hint {
  margin: 0;
  color: var(--atlas-muted);
  font-size: 12px;
}
.rule-errors {
  padding: 10px 12px;
  border: 1px solid color-mix(in srgb, var(--atlas-error) 40%, var(--atlas-line));
  border-radius: var(--atlas-radius-control);
  background: var(--atlas-error-surface);
  color: var(--atlas-error);
  font-size: 12px;
  line-height: 1.6;
}
.rule-footer {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}
.rule-footer-spacer {
  flex: 1;
}
.rule-confirm {
  width: 100%;
  padding: 12px;
  border: 1px solid color-mix(in srgb, var(--atlas-error) 40%, var(--atlas-line));
  border-radius: var(--atlas-radius-control);
  background: var(--atlas-error-surface);
}
.rule-confirm p {
  margin: 0 0 10px;
  color: var(--atlas-text);
  font-size: 12px;
  line-height: 1.6;
}
.rule-confirm-actions {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 8px;
}
</style>
