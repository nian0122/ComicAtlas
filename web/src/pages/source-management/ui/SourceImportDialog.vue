<script setup lang="ts">
import { AppDialog } from '@/shared/ui/dialog'
import { ManagementIcon } from '@/shared/ui/management'

defineProps<{ open: boolean; draft: string; importing: boolean; errors: string[] }>()
const emit = defineEmits<{
  close: []
  import: []
  files: [event: Event]
  'update:draft': [value: string]
}>()
</script>

<template>
  <AppDialog :open="open" title="导入书源规则" size="form" :busy="importing" @close="emit('close')">
    <div class="import-body" data-testid="import-dialog">
      <p class="import-intro">
        粘贴规则或书源备份，也可以选择多个 JSON 文件。全部规则校验通过后一次写入；任一失败整批不生效。
      </p>
      <label class="import-file">
        <ManagementIcon name="upload" :size="15" />
        <span>选择 JSON 文件</span>
        <input
          type="file"
          multiple
          accept=".json,application/json"
          data-testid="import-files"
          @change="emit('files', $event)"
        />
      </label>
      <textarea
        :value="draft"
        class="import-draft"
        rows="10"
        spellcheck="false"
        placeholder='粘贴规则 JSON，例如 {"id":"example","name":"示例来源",...}'
        aria-label="书源规则原文"
        data-testid="import-draft"
        @input="emit('update:draft', ($event.target as HTMLTextAreaElement).value)"
      />
      <div v-if="errors.length" class="import-errors" role="alert" data-testid="import-errors">
        <strong>规则未通过校验</strong>
        <ul>
          <li v-for="message in errors" :key="message">{{ message }}</li>
        </ul>
      </div>
    </div>
    <footer class="mw-dialog-footer">
      <button class="mw-button" :disabled="importing" @click="emit('close')">取消</button>
      <button
        class="mw-button mw-button-primary"
        :disabled="importing || !draft.trim()"
        data-testid="import-submit"
        @click="emit('import')"
      >
        {{ importing ? '正在校验并导入…' : '导入' }}
      </button>
    </footer>
  </AppDialog>
</template>

<style scoped>
.import-intro {
  margin: 0 0 14px;
  color: var(--atlas-muted);
  font-size: 12px;
  line-height: 1.7;
}
.import-file {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 10px;
  color: var(--atlas-muted);
  font-size: 12px;
  cursor: pointer;
}
.import-file:hover {
  color: var(--atlas-text);
}
.import-file input[type='file'] {
  max-width: 240px;
  color: var(--atlas-faint);
  font-size: 11px;
}
.import-draft {
  width: 100%;
  min-height: 220px;
  padding: 12px;
  font-family: 'Cascadia Code', 'Consolas', monospace;
  font-size: 12px;
  line-height: 1.6;
  resize: vertical;
}
.import-errors {
  margin-top: 12px;
  padding: 10px 12px;
  border: 1px solid color-mix(in srgb, var(--atlas-error) 40%, var(--atlas-line));
  border-radius: var(--atlas-radius-control);
  background: var(--atlas-error-surface);
  color: var(--atlas-error);
  font-size: 12px;
  line-height: 1.6;
}
.import-errors strong {
  font-weight: 600;
}
.import-errors ul {
  margin: 6px 0 0;
  padding-left: 18px;
}
</style>
